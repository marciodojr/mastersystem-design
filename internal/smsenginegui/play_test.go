package smsenginegui

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
)

func TestPlayRequiresExactlyOneROMPath(t *testing.T) {
	for _, args := range [][]string{nil, {"-bad"}, {"one.sms", "two.sms"}} {
		var stdout, stderr bytes.Buffer
		started := false
		code := runPlay(args, &stdout, &stderr, func(*emulator.Machine, string) error {
			started = true
			return nil
		})
		if code != 2 || started || !strings.Contains(stderr.String(), "Usage: smsengine play <rom-file>") {
			t.Fatalf("args %v: code=%d started=%v stdout=%q stderr=%q", args, code, started, stdout.String(), stderr.String())
		}
	}
}

func TestPlayHelpDoesNotStartFrontend(t *testing.T) {
	var stdout, stderr bytes.Buffer
	started := false
	code := runPlay([]string{"--help"}, &stdout, &stderr, func(*emulator.Machine, string) error {
		started = true
		return nil
	})
	if code != 0 || started || !strings.Contains(stdout.String(), "Usage: smsengine play <rom-file>") || stderr.Len() != 0 {
		t.Fatalf("help: code=%d started=%v stdout=%q stderr=%q", code, started, stdout.String(), stderr.String())
	}
}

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
			var stdout, stderr bytes.Buffer
			started := false
			code := runPlay([]string{test.path}, &stdout, &stderr, func(*emulator.Machine, string) error {
				started = true
				return nil
			})
			if code != 1 || started || !strings.Contains(stderr.String(), test.want) || !strings.Contains(stderr.String(), test.path) {
				t.Fatalf("code=%d started=%v stderr=%q", code, started, stderr.String())
			}
		})
	}
}

func TestPlayConstructsMachineBeforeFrontendAndPropagatesStartupError(t *testing.T) {
	romPath := filepath.Join(t.TempDir(), "test.sms")
	if err := os.WriteFile(romPath, make([]byte, 8*1024), 0600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	wantErr := errors.New("window startup failed")
	code := runPlay([]string{romPath}, &stdout, &stderr, func(machine *emulator.Machine, _ string) error {
		if machine.FrameNumber() != 0 {
			t.Fatalf("machine frame number = %d, want constructed machine", machine.FrameNumber())
		}
		return wantErr
	})
	if code != 1 || !strings.Contains(stderr.String(), "start playback") || !strings.Contains(stderr.String(), wantErr.Error()) {
		t.Fatalf("code=%d stderr=%q", code, stderr.String())
	}
}
