package gui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
)

func TestPlayReportsROMReadAndConstructionErrorsBeforeFrontend(t *testing.T) {
	missingPath := filepath.Join(t.TempDir(), "missing.sms")
	for _, test := range []struct {
		name string
		path string
		data []byte
		want string
	}{
		{name: "read", path: missingPath, want: "read ROM"},
		{name: "invalid image", path: filepath.Join(t.TempDir(), "invalid.sms"), data: []byte{0}, want: "construct machine"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if test.data != nil {
				if err := os.WriteFile(test.path, test.data, 0600); err != nil {
					t.Fatal(err)
				}
			}

			started := false
			err := runPlayer(test.path, func(*emulator.Machine, string) error {
				started = true
				return nil
			})
			if err == nil || started || !strings.Contains(err.Error(), test.want) || !strings.Contains(err.Error(), test.path) {
				t.Fatalf("started=%v err=%v", started, err)
			}
		})
	}
}

func TestPlayConstructsMachineBeforeFrontendAndPropagatesStartupError(t *testing.T) {
	romPath := filepath.Join(t.TempDir(), "test.sms")
	if err := os.WriteFile(romPath, make([]byte, 8*1024), 0600); err != nil {
		t.Fatal(err)
	}

	wantErr := errors.New("window startup failed")
	err := runPlayer(romPath, func(machine *emulator.Machine, title string) error {
		if title != "SMS Engine — Play" {
			t.Errorf("unexpected window title %q", title)
		}
		if machine.FrameNumber() != 0 {
			t.Fatalf("machine frame number = %d, want constructed machine", machine.FrameNumber())
		}
		return wantErr
	})
	if !errors.Is(err, wantErr) || !strings.Contains(err.Error(), "start playback") || !strings.Contains(err.Error(), wantErr.Error()) {
		t.Fatalf("err=%v", err)
	}
}
