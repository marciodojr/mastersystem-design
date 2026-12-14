package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestProjectOnlyEditors(t *testing.T) {
	var out, diagnostic bytes.Buffer
	if code := run([]string{"--help"}, &out, &diagnostic); code != 0 || !strings.Contains(out.String(), "open <folder>") {
		t.Fatal("open missing from help")
	}
	for _, name := range []string{"tiles", "sound", "workspace"} {
		if strings.Contains(out.String(), "  "+name+" ") {
			t.Errorf("%s still advertised", name)
		}
		diagnostic.Reset()
		if code := run([]string{name, "-project", "old.json"}, &out, &diagnostic); code != 2 || !strings.Contains(diagnostic.String(), "open <folder>") {
			t.Errorf("%s returned %d, %s", name, code, diagnostic.String())
		}
	}
}

func TestOpenProjectCommand(t *testing.T) {
	var out, diagnostic bytes.Buffer
	usage := "smsengine open [options] <folder>"
	if code := run([]string{"open", "--help"}, &out, &diagnostic); code != 0 || !strings.Contains(out.String(), usage) || !strings.Contains(out.String(), "-library-dir") || diagnostic.Len() != 0 {
		t.Fatalf("help returned %d, %q, %q", code, out.String(), diagnostic.String())
	}
	for _, args := range [][]string{{"open"}, {"open", "one", "two"}, {"open", "-invalid"}} {
		out.Reset()
		diagnostic.Reset()
		if code := run(args, &out, &diagnostic); code != 2 || !strings.Contains(diagnostic.String(), usage) || out.Len() != 0 {
			t.Fatalf("%v returned %d, %q, %q", args, code, out.String(), diagnostic.String())
		}
	}
}
