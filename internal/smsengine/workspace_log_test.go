package smsengine

import (
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

func TestWorkspaceEventFormatting(t *testing.T) {
	stamp := time.Date(2026, time.December, 10, 14, 49, 8, 142000000, time.UTC)
	record := slog.NewRecord(stamp, slog.LevelInfo, "ROM generated", 0)
	record.AddAttrs(slog.Int("size", 32768), slog.Duration("duration", 124*time.Millisecond), slog.String("name", "Pickup Room"))
	if got, want := formatWorkspaceEvent(record, "BUILD", true), "14:49:08.142 INFO  [BUILD]   ROM generated size=32768 duration=124ms name=\"Pickup Room\""; got != want {
		t.Fatalf("formatted log = %q, want %q", got, want)
	}
	record = slog.NewRecord(stamp, logTrace, "Instruction reached", 0)
	record.AddAttrs(slog.String("value", "a\nb"))
	if got := formatWorkspaceEvent(record, "CPU", false); got != "TRACE [CPU] Instruction reached value=\"a\\nb\"" {
		t.Fatalf("trace event = %q", got)
	}
}

func TestWorkspaceDebugDoesNotReplaceStatus(t *testing.T) {
	var w workspace
	w.event(slog.LevelInfo, "PROJECT", "Project opened", slog.String("name", "Pickup Room"))
	w.event(slog.LevelDebug, "MAP", "Map loaded", slog.Int("width", 32))
	if len(w.log) != 2 || !strings.Contains(w.log[1].text, "DEBUG [MAP]") {
		t.Fatalf("debug event missing from log: %+v", w.log)
	}
	if got := w.latest.text; got != "INFO [PROJECT] Project opened name=\"Pickup Room\"" {
		t.Fatalf("latest status = %q", got)
	}
	w.event(slog.LevelWarn, "MAP", "Destination contains hidden artwork")
	if w.latest.level != slog.LevelWarn || w.statusBar().Kind != ui.StatusWarning {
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
	w.room.markDirty()
	w.selectTab(playTab)
	w.click(w.emulatorActionBounds(0).Min)
	w.runQueuedBuild()
	if status := w.statusBar(); status.Kind != ui.StatusProgress || !status.Unsaved || status.ROMLoaded {
		t.Fatalf("unexpected queued status: %+v", status)
	}

	w.buildStatusDrawn = true
	w.runQueuedBuild()
	if status := w.statusBar(); status.Kind != ui.StatusSuccess || !status.Unsaved {
		t.Fatalf("unexpected build result: %+v", status)
	}

	w.reportSave()
	if status := w.statusBar(); status.Kind != ui.StatusSuccess || status.Unsaved {
		t.Fatalf("unexpected save result: %+v", status)
	}
}
