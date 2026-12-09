package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
)

func TestRunPlayDispatch(t *testing.T) {
	rom := filepath.Join(t.TempDir(), "game.sms")
	if err := os.WriteFile(rom, make([]byte, 8*1024), 0600); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name    string
		args    []string
		code    int
		started bool
		message string
	}{
		{name: "help", args: []string{"--help"}, message: usage},
		{name: "play help", args: []string{"play", "-h"}, message: "Usage: smsengine play <rom-file>"},
		{name: "no arguments", code: 2, message: usage},
		{name: "unknown command", args: []string{"open", rom}, code: 2, message: usage},
		{name: "missing ROM", args: []string{"play", rom + ".missing"}, code: 1, message: "read ROM"},
		{name: "play", args: []string{"play", rom}, started: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			started := false
			code := run(test.args, &stdout, &stderr, func(machine *emulator.Machine) error {
				started = true
				if machine.Now() != 0 {
					t.Fatalf("machine started at tick %d, want reset", machine.Now())
				}
				return nil
			})
			output := stdout.String()
			if test.code != 0 {
				output = stderr.String()
			}
			if code != test.code || started != test.started || !strings.Contains(output, test.message) {
				t.Fatalf("code=%d started=%t stdout=%q stderr=%q", code, started, &stdout, &stderr)
			}
		})
	}
}
