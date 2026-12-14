package gui

import (
	"bytes"
	"strings"
	"testing"
)

func TestPlayArguments(t *testing.T) {
	for _, args := range [][]string{nil, {"-bad"}, {"one.sms", "two.sms"}} {
		var out, diagnostic bytes.Buffer
		if code := Play(args, &out, &diagnostic); code != 2 || out.Len() != 0 || !strings.Contains(diagnostic.String(), "Usage: smsengine play <rom-file>") {
			t.Errorf("args %v returned %d, %q, %q", args, code, out.String(), diagnostic.String())
		}
	}
}

func TestPlayMissingROM(t *testing.T) {
	var out, diagnostic bytes.Buffer
	if code := Play([]string{"missing.sms"}, &out, &diagnostic); code != 1 || out.Len() != 0 || !strings.Contains(diagnostic.String(), "smsengine: read ROM") {
		t.Errorf("missing ROM returned %d, %q, %q", code, out.String(), diagnostic.String())
	}
}
