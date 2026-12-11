package smsengine

import (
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

func TestLogWrapAndSelectionPreserveOriginalLines(t *testing.T) {
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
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
