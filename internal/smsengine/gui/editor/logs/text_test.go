package logs

import (
	"image"
	"log/slog"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func testLog(t *testing.T) *Editor {
	t.Helper()
	face, err := ui.LogFont()
	if err != nil {
		t.Fatal(err)
	}
	return &Editor{State: &shell.State{Tab: shell.LogTab, Size: image.Pt(1160, 820)}, TextFace: face, LogFilter: shell.DefaultLogFilter}
}

func logFilterIndex(t *testing.T, id string) int {
	t.Helper()
	for i, f := range shell.LogFilters {
		if f.ID == id {
			return i
		}
	}
	t.Fatalf("missing filter %q", id)
	return -1
}

func TestLogWrapAndSelectionPreserveOriginalLines(t *testing.T) {
	w := testLog(t)
	w.SetLogFilter(Selection{}.Choose(0, false))
	w.Lines = []Line{{Text: strings.Repeat("é", 140)}, {Text: "second line"}}
	w.Size.X = 260
	w.WrapLog()
	narrow := len(w.logRows)
	w.Size.X = 1120
	w.WrapLog()
	if len(w.logRows) >= narrow {
		t.Fatal("increasing the window width did not reflow the log")
	}
	w.logAnchor, w.logCaret = logPosition{1, 6}, logPosition{0, 136}
	if got := w.SelectedLogText(); got != "éééé\nsecond" {
		t.Fatalf("copied %q", got)
	}

}

func TestLogScrollbarTracksReadingPosition(t *testing.T) {
	w := testLog(t)
	w.SetLogFilter(Selection{}.Choose(0, false))
	for range 60 {
		w.Lines = append(w.Lines, Line{Text: "one log event"})
	}
	w.WrapLog()

	tail := w.LogScrollbar()
	if tail.Thumb.Empty() || tail.Thumb.Max.Y != tail.Track.Max.Y || tail.Track.Overlaps(w.LogTextBounds()) {
		t.Fatalf("unexpected scrollbar at the latest event: %+v", tail)
	}
	w.LogOffset = len(w.logRows)
	start := w.LogScrollbar()
	if start.Thumb.Min.Y != start.Track.Min.Y {
		t.Fatalf("scrollbar did not reach the first event: %+v", start)
	}
}

func TestLogSeverityFilterAppliesToRowsAndCopiedText(t *testing.T) {
	w := testLog(t)
	w.Lines = []Line{
		{Level: slog.LevelDebug, Text: "debug"},
		{Level: slog.LevelWarn, Text: "warning"},
		{Level: slog.LevelInfo, Text: "info"},
		{Level: slog.LevelError, Text: "error"},
	}
	w.WrapLog()
	var selected Selection
	selected[logFilterIndex(t, "warning")] = true
	selected[logFilterIndex(t, "error")] = true
	w.SetLogFilter(selected)
	w.WrapLog()
	if len(w.logRows) != 2 || w.logRows[0].Line != 1 || w.logRows[1].Line != 3 {
		t.Fatalf("unexpected filtered rows: %+v", w.logRows)
	}
	w.logAnchor, w.logCaret = logPosition{1, 0}, logPosition{3, 5}
	if got := w.SelectedLogText(); got != "warning\nerror" {
		t.Fatalf("copied %q", got)
	}
	w.SetLogFilter(Selection{}.Choose(0, false))
	w.WrapLog()
	if len(w.logRows) != 4 || w.SelectedLogText() != "" {
		t.Fatal("clearing the filter should restore all rows and clear the selection")
	}
}

func TestLogLevelSelections(t *testing.T) {
	w := testLog(t)
	w.Lines = []Line{{Level: shell.LogTrace, Text: "trace"}, {Level: slog.LevelDebug, Text: "debug"}, {Level: slog.LevelInfo, Text: "info"}, {Level: slog.LevelWarn, Text: "warn"}, {Level: slog.LevelError, Text: "error"}}
	all := Selection{}.Choose(0, true)
	debug := logFilterIndex(t, "debug") + 1
	errorRow := logFilterIndex(t, "error") + 1
	cases := []struct {
		selection Selection
		want      string
	}{
		{all, "trace\ndebug\ninfo\nwarn\nerror"},
		{all.Choose(0, true), ""},
		{Selection{}.Choose(debug, true).Choose(errorRow, true), "debug\nerror"},
		{all.Choose(debug, true), "trace\ninfo\nwarn\nerror"},
		{all.Choose(debug, false), "debug"},
		{all.Choose(debug, false).Choose(errorRow, false), "error"},
		{all.Choose(0, false), "trace\ndebug\ninfo\nwarn\nerror"},
	}
	for _, tc := range cases {
		w.SetLogFilter(tc.selection)
		w.WrapLog()
		w.logAnchor, w.logCaret = logPosition{}, logPosition{4, 5}
		var rows []string
		for _, row := range w.logRows {
			rows = append(rows, w.Lines[row.Line].Text)
		}
		if got := strings.Join(rows, "\n"); got != tc.want || w.SelectedLogText() != tc.want {
			t.Fatalf("%v: rows %q copied %q want %q", tc.selection, got, w.SelectedLogText(), tc.want)
		}
	}
}
