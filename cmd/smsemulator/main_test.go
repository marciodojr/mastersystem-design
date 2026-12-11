//go:build desktop

package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
)

func TestRunRequiresExactlyOneROMPath(t *testing.T) {
	for _, args := range [][]string{nil, {"one.sms", "two.sms"}} {
		var stdout, stderr bytes.Buffer
		started := false
		code := run(args, &stdout, &stderr, func(*emulator.Machine) error {
			started = true
			return nil
		})
		if code == 0 || started || !strings.Contains(stderr.String(), "exactly one ROM path") {
			t.Fatalf("args %v: code=%d started=%v stdout=%q stderr=%q", args, code, started, stdout.String(), stderr.String())
		}
	}
}

func TestRunHelpDoesNotStartFrontend(t *testing.T) {
	var stdout, stderr bytes.Buffer
	started := false
	code := run([]string{"--help"}, &stdout, &stderr, func(*emulator.Machine) error {
		started = true
		return nil
	})
	if code != 0 || started || !strings.Contains(stdout.String(), "Usage: smsemulator <rom-file>") || stderr.Len() != 0 {
		t.Fatalf("help: code=%d started=%v stdout=%q stderr=%q", code, started, stdout.String(), stderr.String())
	}
}

func TestRunReportsROMReadAndConstructionErrorsBeforeFrontend(t *testing.T) {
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
			code := run([]string{test.path}, &stdout, &stderr, func(*emulator.Machine) error {
				started = true
				return nil
			})
			if code == 0 || started || !strings.Contains(stderr.String(), test.want) || !strings.Contains(stderr.String(), test.path) {
				t.Fatalf("code=%d started=%v stderr=%q", code, started, stderr.String())
			}
		})
	}
}

func TestRunConstructsMachineBeforeFrontendAndPropagatesStartupError(t *testing.T) {
	romPath := filepath.Join(t.TempDir(), "test.sms")
	if err := os.WriteFile(romPath, make([]byte, 8*1024), 0600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	wantErr := errors.New("window startup failed")
	code := run([]string{romPath}, &stdout, &stderr, func(machine *emulator.Machine) error {
		if machine.FrameNumber() != 0 {
			t.Fatalf("machine frame number = %d, want constructed machine", machine.FrameNumber())
		}
		return wantErr
	})
	if code == 0 || !strings.Contains(stderr.String(), "start frontend") || !strings.Contains(stderr.String(), wantErr.Error()) {
		t.Fatalf("code=%d stderr=%q", code, stderr.String())
	}
}
