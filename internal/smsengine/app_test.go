package smsengine

import (
	"bytes"
	"strings"
	"testing"
)

func TestProjectOnlyEditors(t *testing.T) {
	var out, diagnostic bytes.Buffer
	if code := Run([]string{"--help"}, &out, &diagnostic); code != 0 || !strings.Contains(out.String(), "  open ") {
		t.Fatal("open missing from help")
	}
	for _, name := range []string{"tiles", "sound", "workspace", "gallery", "unknown"} {
		if strings.Contains(out.String(), "  "+name+" ") {
			t.Errorf("%s still advertised", name)
		}
		diagnostic.Reset()
		if code := Run([]string{name, "-project", "old.json"}, &out, &diagnostic); code != 2 || !strings.Contains(diagnostic.String(), "  open ") {
			t.Errorf("%s returned %d, %s", name, code, diagnostic.String())
		}
	}
}

func TestOpenProjectCommand(t *testing.T) {
	var out, diagnostic bytes.Buffer
	usage := "smsengine open <folder> [flags]"
	if code := Run([]string{"open", "--help"}, &out, &diagnostic); code != 0 || !strings.Contains(out.String(), usage) || !strings.Contains(out.String(), "--library-dir") || diagnostic.Len() != 0 {
		t.Fatalf("help returned %d, %q, %q", code, out.String(), diagnostic.String())
	}
	for _, args := range [][]string{{"open"}, {"open", "one", "two"}, {"open", "-library-dir", "library", "folder"}} {
		out.Reset()
		diagnostic.Reset()
		if code := Run(args, &out, &diagnostic); code != 2 || !strings.Contains(diagnostic.String(), usage) || out.Len() != 0 {
			t.Fatalf("%v returned %d, %q, %q", args, code, out.String(), diagnostic.String())
		}
	}
}

func TestCommandHelp(t *testing.T) {
	for _, name := range []string{"build", "asset-declarations", "assets", "play"} {
		var out, diagnostic bytes.Buffer
		code := Run([]string{name, "--help"}, &out, &diagnostic)
		if code != 0 || !strings.Contains(out.String(), "Usage:\n  smsengine "+name) || diagnostic.Len() != 0 {
			t.Errorf("%s help returned %d, %q, %q", name, code, out.String(), diagnostic.String())
		}
	}
}

func TestPlayArguments(t *testing.T) {
	for _, args := range [][]string{nil, {"-bad"}, {"one.sms", "two.sms"}} {
		var out, diagnostic bytes.Buffer
		if code := Run(append([]string{"play"}, args...), &out, &diagnostic); code != 2 || out.Len() != 0 || !strings.Contains(diagnostic.String(), "Usage:\n  smsengine play <rom-file>") {
			t.Errorf("args %v returned %d, %q, %q", args, code, out.String(), diagnostic.String())
		}
	}
}

func TestPlayMissingROM(t *testing.T) {
	var out, diagnostic bytes.Buffer
	if code := Run([]string{"play", "missing.sms"}, &out, &diagnostic); code != 1 || out.Len() != 0 || !strings.Contains(diagnostic.String(), "smsengine play: read ROM") {
		t.Errorf("missing ROM returned %d, %q, %q", code, out.String(), diagnostic.String())
	}
}
