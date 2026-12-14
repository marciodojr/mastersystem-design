package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunHelpAndUnknownCommands(t *testing.T) {
	for _, test := range []struct {
		name string
		args []string
		code int
		out  string
	}{
		{"assets without command", []string{"assets"}, 2, "choose a command"},
		{"legacy generation", []string{"assets", "generate", "-theme", "grass"}, 2, "unknown shorthand"},
		{"legacy import", []string{"assets", "tileset", "-source", "art.png", "project.json"}, 2, "unknown shorthand"},
		{"legacy coordinate", []string{"assets", "tileset", "project.json", "-x", "2"}, 2, "unknown shorthand"},
		{"output flags", []string{"build", "--help"}, 0, "-o, --output"},
		{"completion", []string{"completion", "bash"}, 0, "smsengine-cli"},
		{"help", []string{"--help"}, 0, "Usage:\n  smsengine-cli"},
		{"no arguments", nil, 2, "Usage:\n  smsengine-cli"},
		{"unknown command", []string{"open"}, 2, "Usage:\n  smsengine-cli"},
		{"build help", []string{"build", "-h"}, 0, "Usage:\n  smsengine-cli build"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			got := Run("smsengine-cli", test.args, &stdout, &stderr)
			output := stdout.String()
			if test.code != 0 {
				output = stderr.String()
			}
			if got != test.code || !strings.Contains(output, test.out) {
				t.Fatalf("run(%q) = %d, stdout=%q stderr=%q", test.args, got, &stdout, &stderr)
			}
		})
	}
}
