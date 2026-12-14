package logs

import (
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func TestWorkspaceEventFormatting(t *testing.T) {
	stamp := time.Date(2026, time.December, 10, 14, 49, 8, 142000000, time.UTC)
	record := slog.NewRecord(stamp, slog.LevelInfo, "ROM generated", 0)
	record.AddAttrs(slog.Int("size", 32768), slog.Duration("duration", 124*time.Millisecond), slog.String("name", "Pickup Room"))
	if got, want := formatWorkspaceEvent(record, "BUILD", true), "14:49:08.142 INFO  [BUILD]   ROM generated size=32768 duration=124ms name=\"Pickup Room\""; got != want {
		t.Fatalf("formatted log = %q, want %q", got, want)
	}
	record = slog.NewRecord(stamp, shell.LogTrace, "Instruction reached", 0)
	record.AddAttrs(slog.String("value", "a\nb"))
	if got := formatWorkspaceEvent(record, "CPU", false); got != "TRACE [CPU] Instruction reached value=\"a\\nb\"" {
		t.Fatalf("trace event = %q", got)
	}
}

func TestWarningSourceForEveryTab(t *testing.T) {
	for tab, want := range map[shell.Tab]string{
		shell.TilesTab: "TILES", shell.PalettesTab: "PALETTES", shell.SpritesTab: "SPRITES", shell.EntitiesTab: "ENTITY",
		shell.SoundTab: "SOUND", shell.MapTab: "MAP", shell.PlayTab: "EMU", shell.LogTab: "PROJECT",
	} {
		l := Editor{State: &shell.State{Tab: tab}}
		l.Warn(errors.New("test"))
		if !strings.Contains(l.Latest.Text, "["+want+"]") {
			t.Errorf("tab %d: %s", tab, l.Latest.Text)
		}
	}
}
