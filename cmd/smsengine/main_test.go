package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestProjectOnlyEditors(t *testing.T) {
	var out, diagnostic bytes.Buffer
	if code := run([]string{"--help"}, &out, &diagnostic); code != 0 || !strings.Contains(out.String(), "workspace <folder>") {
		t.Fatal("workspace missing from help")
	}
	for _, name := range []string{"tiles", "sound"} {
		if strings.Contains(out.String(), "  "+name+" ") {
			t.Errorf("%s still advertised", name)
		}
		diagnostic.Reset()
		if code := run([]string{name, "-project", "old.json"}, &out, &diagnostic); code != 2 || !strings.Contains(diagnostic.String(), "workspace <folder>") {
			t.Errorf("%s returned %d, %s", name, code, diagnostic.String())
		}
	}
}
