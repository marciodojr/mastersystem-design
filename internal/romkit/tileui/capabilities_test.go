package tileui

import (
	"strings"
	"testing"
)

func TestScopedCommands(t *testing.T) {
	for scope, want := range map[Scope]string{Editor: "tile.editor.fit", Generator: "tile.generator.fit", Library: "tile.library.fit"} {
		if got, err := scope.ResolveCommand("fit"); err != nil || got != want {
			t.Errorf("%s fit = %q, %v", scope, got, err)
		}
	}
	for _, scope := range []Scope{Browser, "unknown"} {
		if _, err := scope.ResolveCommand("fit"); err == nil {
			t.Errorf("accepted %s fit", scope)
		}
	}
}

func TestHandlerCoverage(t *testing.T) {
	var ids []string
	for _, scope := range []Scope{Editor, Generator, Library, Browser} {
		for _, local := range scope.Commands() {
			ids = append(ids, scope.CommandID(local))
		}
	}
	if err := ValidateHandlers(ids); err != nil {
		t.Fatal(err)
	}
	if err := ValidateHandlers(ids[1:]); err == nil || !strings.Contains(err.Error(), ids[0]) {
		t.Fatalf("missing handler: %v", err)
	}
	if err := ValidateHandlers(append(ids, "tile.editor.extra")); err == nil || !strings.Contains(err.Error(), "tile.editor.extra") {
		t.Fatalf("extra handler: %v", err)
	}
}
