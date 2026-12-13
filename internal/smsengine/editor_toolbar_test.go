package smsengine

import (
	"image"
	"log/slog"
	"strings"
	"testing"
)

func TestWorkspaceTileHistoryKeepsIndependentSnapshots(t *testing.T) {
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	before := w.editorCheckpoint(tilesTab)
	project, _ := w.tiles.Snapshot()
	project.Tiles[0][0] = 4
	w.recordEditorHistory(tilesTab, *before)
	for _, redo := range []bool{false, true, false, true} {
		w.restoreEditorHistory(redo)
		project, _ = w.tiles.Snapshot()
		want := byte(0)
		if redo {
			want = 4
		}
		if project.Tiles[0][0] != want {
			t.Fatalf("redo %v restored %d, want %d", redo, project.Tiles[0][0], want)
		}
	}
	project.Tiles[0][0] = 3
	w.restoreEditorHistory(false)
	w.restoreEditorHistory(true)
	project, _ = w.tiles.Snapshot()
	if project.Tiles[0][0] != 4 {
		t.Fatal("editing restored data mutated a history snapshot")
	}
}

func logFilterIndex(t *testing.T, id string) int {
	t.Helper()
	for i, f := range logFilters {
		if f.id == id {
			return i
		}
	}
	t.Fatalf("missing filter %q", id)
	return -1
}

func TestLogWrapAndSelectionPreserveOriginalLines(t *testing.T) {
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	w.setLogFilter(logSelection{}.choose(0, false))
	w.log = []logLine{{text: strings.Repeat("é", 140)}, {text: "second line"}}
	w.size.X = 260
	w.wrapLog()
	narrow := len(w.logRows)
	w.size.X = 1120
	w.wrapLog()
	if len(w.logRows) >= narrow {
		t.Fatal("increasing the window width did not reflow the log")
	}
	w.logAnchor, w.logCaret = logPosition{1, 6}, logPosition{0, 136}
	if got := w.selectedLogText(); got != "éééé\nsecond" {
		t.Fatalf("copied %q", got)
	}
	w.tab = logTab
	if w.canRestoreEditorHistory(false) || w.canRestoreEditorHistory(true) {
		t.Fatal("Log history must be disabled")
	}
}

func TestLogScrollbarTracksReadingPosition(t *testing.T) {
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	w.setLogFilter(logSelection{}.choose(0, false))
	for range 60 {
		w.log = append(w.log, logLine{text: "one log event"})
	}
	w.wrapLog()

	tail := w.logScrollbar()
	if tail.Thumb.Empty() || tail.Thumb.Max.Y != tail.Track.Max.Y || tail.Track.Overlaps(w.logTextBounds()) {
		t.Fatalf("unexpected scrollbar at the latest event: %+v", tail)
	}
	w.logOffset = len(w.logRows)
	start := w.logScrollbar()
	if start.Thumb.Min.Y != start.Track.Min.Y {
		t.Fatalf("scrollbar did not reach the first event: %+v", start)
	}
}

func TestLogSeverityFilterAppliesToRowsAndCopiedText(t *testing.T) {
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	w.log = []logLine{
		{level: slog.LevelDebug, text: "debug"},
		{level: slog.LevelWarn, text: "warning"},
		{level: slog.LevelInfo, text: "info"},
		{level: slog.LevelError, text: "error"},
	}
	w.wrapLog()
	var selected logSelection
	selected[logFilterIndex(t, "warning")] = true
	selected[logFilterIndex(t, "error")] = true
	w.setLogFilter(selected)
	w.wrapLog()
	if len(w.logRows) != 2 || w.logRows[0].line != 1 || w.logRows[1].line != 3 {
		t.Fatalf("unexpected filtered rows: %+v", w.logRows)
	}
	w.logAnchor, w.logCaret = logPosition{1, 0}, logPosition{3, 5}
	if got := w.selectedLogText(); got != "warning\nerror" {
		t.Fatalf("copied %q", got)
	}
	w.setLogFilter(logSelection{}.choose(0, false))
	w.wrapLog()
	if len(w.logRows) != 4 || w.selectedLogText() != "" {
		t.Fatal("clearing the filter should restore all rows and clear the selection")
	}
}

func TestFolderDialogRequiresDiscardConfirmation(t *testing.T) {
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	current, destination := t.TempDir(), t.TempDir()
	if err := w.open(current); err != nil {
		t.Fatal(err)
	}
	w.room.markDirty()
	w.tab = mapTab
	w.folder = destination
	w.showDialog(folderDialog)
	dialog := w.dialogLayout()
	click := func(bounds image.Rectangle) {
		t.Helper()
		if err := w.updateDialog(bounds.Min, true); err != nil {
			t.Fatal(err)
		}
	}
	click(dialog.Confirm)
	if w.dialog != replaceDialog || w.project.root != current {
		t.Fatal("dirty workspace switched without confirmation")
	}
	click(dialog.Cancel)
	click(dialog.Cancel)
	if w.dialog != noDialog || w.tab != mapTab || w.project.root != current || !w.room.dirty {
		t.Fatal("cancel should return to Map and preserve unsaved changes")
	}
	w.showDialog(folderDialog)
	click(dialog.Confirm)
	click(dialog.Confirm)
	if w.dialog != noDialog || w.project.root != destination || w.room.dirty || w.tab != tilesTab {
		t.Fatal("confirmed switch should load the destination workspace")
	}
}

func TestSessionViewBindings(t *testing.T) {
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	w.Layout(minWidth, minHeight)
	if w.logFilter != defaultLogFilter {
		t.Fatal("default severity not applied")
	}
	menu := w.logFilterMenu()
	if menu.MultiSelect != logMultiSelect || !w.updateLogFilter(menu.Trigger().Min, true) {
		t.Fatal("severity menu failed to open")
	}
	row := logFilterIndex(t, "error") + 1
	if !w.updateLogFilter(menu.Row(row).Min, true) || w.logFilterOpen != menu.MultiSelect || w.logFilter != defaultLogFilter.choose(row, menu.MultiSelect) {
		t.Fatal("severity selection failed")
	}
	if w.logFilterOpen && (!w.updateLogFilter(image.Point{}, true) || w.logFilterOpen) {
		t.Fatal("outside click did not dismiss severity menu")
	}
	if b := w.playbackBounds(); !b.In(w.contentBounds()) || b.Min.Y != w.secondaryToolbar().Bounds.Max.Y+playbackPadding || b.Min.X != playbackPadding {
		t.Fatal(b)
	}
	if !w.folderBounds().In(w.dialogLayout().Body) {
		t.Fatal("folder input outside modal")
	}
}

func TestLogLevelSelections(t *testing.T) {
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	w.log = []logLine{{level: logTrace, text: "trace"}, {level: slog.LevelDebug, text: "debug"}, {level: slog.LevelInfo, text: "info"}, {level: slog.LevelWarn, text: "warn"}, {level: slog.LevelError, text: "error"}}
	all := logSelection{}.choose(0, true)
	debug := logFilterIndex(t, "debug") + 1
	errorRow := logFilterIndex(t, "error") + 1
	cases := []struct {
		selection logSelection
		want      string
	}{
		{all, "trace\ndebug\ninfo\nwarn\nerror"},
		{all.choose(0, true), ""},
		{logSelection{}.choose(debug, true).choose(errorRow, true), "debug\nerror"},
		{all.choose(debug, true), "trace\ninfo\nwarn\nerror"},
		{all.choose(debug, false), "debug"},
		{all.choose(debug, false).choose(errorRow, false), "error"},
		{all.choose(0, false), "trace\ndebug\ninfo\nwarn\nerror"},
	}
	for _, tc := range cases {
		w.setLogFilter(tc.selection)
		w.wrapLog()
		w.logAnchor, w.logCaret = logPosition{}, logPosition{4, 5}
		var rows []string
		for _, row := range w.logRows {
			rows = append(rows, w.log[row.line].text)
		}
		if got := strings.Join(rows, "\n"); got != tc.want || w.selectedLogText() != tc.want {
			t.Fatalf("%v: rows %q copied %q want %q", tc.selection, got, w.selectedLogText(), tc.want)
		}
	}
}
