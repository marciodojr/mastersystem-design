package editor

import (
	"log/slog"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func TestWorkspaceDebugDoesNotReplaceStatus(t *testing.T) {
	var w workspace
	w.bindEditors()
	w.Logs.Event(slog.LevelInfo, "PROJECT", "Project opened", slog.String("name", "Pickup Room"))
	w.Logs.Event(slog.LevelDebug, "MAP", "Map loaded", slog.Int("width", 32))
	if len(w.Logs.Lines) != 2 || !strings.Contains(w.Logs.Lines[1].Text, "DEBUG [MAP]") {
		t.Fatalf("debug event missing from log: %+v", w.Logs.Lines)
	}
	if got := w.Logs.Latest.Text; got != "INFO [PROJECT] Project opened name=\"Pickup Room\"" {
		t.Fatalf("latest status = %q", got)
	}
	w.Logs.Event(slog.LevelWarn, "MAP", "Destination contains hidden artwork")
	if w.Logs.Latest.Level != slog.LevelWarn || w.statusBar().Kind != ui.StatusWarning {
		t.Fatal("warning must update the status")
	}
}

func TestWorkspaceStatusRetainsUnsavedIndicatorAcrossResults(t *testing.T) {
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	w.Map.Room.MarkDirty()
	w.selectTab(shell.PlayTab)
	w.click(w.EmulatorActionBounds(0).Min)
	w.runQueuedBuild()
	if status := w.statusBar(); status.Kind != ui.StatusProgress || !status.Unsaved || status.ROMLoaded {
		t.Fatalf("unexpected queued status: %+v", status)
	}

	w.BuildStatusDrawn = true
	w.runQueuedBuild()
	if status := w.statusBar(); status.Kind != ui.StatusSuccess || !status.Unsaved {
		t.Fatalf("unexpected build result: %+v", status)
	}

	w.reportSave()
	if status := w.statusBar(); status.Kind != ui.StatusSuccess || status.Unsaved {
		t.Fatalf("unexpected save result: %+v", status)
	}
}
