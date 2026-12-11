package smsenginecli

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
		{"help", []string{"--help"}, 0, "Usage: smsengine-cli"},
		{"no arguments", nil, 2, "Usage: smsengine-cli"},
		{"unknown command", []string{"open"}, 2, "Usage: smsengine-cli"},
		{"build help", []string{"build", "-h"}, 0, "Usage: smsengine-cli build"},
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
