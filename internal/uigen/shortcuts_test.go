package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestShortcutGeneration(t *testing.T) {
	// Keep the fixture independent of the user's preferred shortcuts.
	bindings := map[string]string{"project.save": "Ctrl+S", "undo": "Ctrl+Z", "redo": "Ctrl+Shift+Z, Ctrl+Y", "tile.editor.pencil": "B", "tile.editor.erase": "E", "tile.browser.copy": "Ctrl+C", "map.copy": "Ctrl+C", "tile.editor.fit": "F", "tile.generator.fit": "F", "sound.fit": "F"}
	var fixture strings.Builder
	fixture.WriteString("version: 1\nshortcuts:\n")
	for _, id := range slices.Sorted(maps.Keys(shortcutScopes())) {
		fmt.Fprintf(&fixture, "  %s: [%s]\n", id, bindings[id])
	}
	fixture.WriteString(`gestures:
  canvas.pan: Space
  canvas.zoom: Ctrl
  canvas.horizontal_scroll: Shift
  sprite.toggle_selection: Ctrl
  tile.toggle_selection: Ctrl
  tile.range_selection: Shift
  map.add_selection: Shift
  map.scroll_inspector: Shift
`)
	config := fixture.String()
	remap := strings.NewReplacer("project.save: [Ctrl+S]", "project.save: [Ctrl+K]", "tile.editor.pencil: [B]", "tile.editor.pencil: [P]", "redo: [Ctrl+Shift+Z, Ctrl+Y]", "redo: [Ctrl+Shift+R, Ctrl+J]", "canvas.pan: Space", "canvas.pan: Alt").Replace(config)
	source, err := generateShortcuts([]byte(remap))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`key: "K", ctrl: true, shift: false, label: "Ctrl+K"`, `key: "R", ctrl: true, shift: true, label: "Ctrl+Shift+R"`, `label: "Ctrl+J"`, `label: "P"`, `"Alt"`} {
		if !strings.Contains(string(source), want) {
			t.Errorf("missing %s", want)
		}
	}
	for _, tc := range []struct{ before, after, problem string }{
		{"Ctrl+S", "Ctrl+Z", "conflicts"},
		{"Ctrl+S", "Ctrl+Shift+Z", "conflicts"},
		{"Ctrl+S", "Ctrl+C", "conflicts"},
		{"Ctrl+S", "Ctrl+O, Ctrl+O", "conflicts"},
		{"Ctrl+S", "Ctrl+o", "invalid shortcut"},
		{"Ctrl+S", "Shift+Ctrl+Z", "invalid shortcut"},
		{"Ctrl+S", "Ctrl+NotAKey", "invalid shortcut"},
		{"tile.editor.pencil: [B]", "tile.editor.pencil: [E]", "conflicts"},
		{"tile.editor.pencil: [B]", "tile.editor.broken: [B]", "unknown shortcut"},
		{"tile.editor.pencil: [B]", "", "missing shortcut"},
		{"canvas.pan: Space", "canvas.pan: F", "invalid gesture"},
		{"canvas.horizontal_scroll: Shift", "canvas.horizontal_scroll: Ctrl", "conflicts"},
	} {
		input := strings.Replace(config, tc.before, tc.after, 1)
		if _, err := generateShortcuts([]byte(input)); err == nil || !strings.Contains(err.Error(), tc.problem) {
			t.Errorf("%q -> %q: %v", tc.before, tc.after, err)
		}
	}
}

func TestShellRejectsInlineShortcut(t *testing.T) {
	input := strings.Replace(shellFixture, "action: project.save", "action: project.save, shortcut: Ctrl+S", 1)
	if _, err := generateShell([]byte(input)); err == nil || !strings.Contains(err.Error(), "shortcut") {
		t.Fatalf("inline shortcut: %v", err)
	}
}
