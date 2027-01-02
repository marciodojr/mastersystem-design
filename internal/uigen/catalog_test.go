package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestGenerateAllPreflightsBeforeWriting(t *testing.T) {
	root := t.TempDir()
	write := func(path string, data []byte) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	read := func(path string) []byte {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	copyUI(t, root)
	if err := generateAll(root, false); err != nil {
		t.Fatal(err)
	}
	// Force a second generation from scratch, including every Tile output.
	outputs := make(map[string][]byte)
	for _, d := range definitions() {
		path := filepath.Join(root, d.output)
		outputs[path] = read(path)
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	if err := generateAll(root, false); err != nil {
		t.Fatal(err)
	}
	checkOutputs := func() {
		t.Helper()
		for path, want := range outputs {
			if !bytes.Equal(read(path), want) {
				t.Fatalf("unexpected change to %s", path)
			}
		}
	}
	checkOutputs()
	tileDir := filepath.Join(root, "internal/smsengine/gui/editor/tiles")
	modes := read(filepath.Join(tileDir, "modes_gen.go"))
	for _, id := range []string{"tile.editor.fit", "tile.generator.fit", "tile_palette", "candidate_browser", "tileset_library"} {
		if !bytes.Contains(modes, []byte(id)) {
			t.Errorf("missing generated target %q", id)
		}
	}
	theme := filepath.Join(root, "internal/frontend/ui/theme.yaml")
	output := filepath.Join(root, "internal/frontend/ui/theme_gen.go")
	original := read(output)
	var config map[string]any
	if err := yaml.Unmarshal(read(theme), &config); err != nil {
		t.Fatal(err)
	}
	fonts := config["typography"].(map[string]any)
	fonts["button"] = fonts["button"].(int)%4096 + 1
	changed, err := yaml.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	write(theme, changed)
	if err := generateAll(root, true); err == nil || !strings.Contains(err.Error(), output) {
		t.Fatalf("expected stale theme, got %v", err)
	}
	if !bytes.Equal(original, read(output)) {
		t.Fatal("check rewrote the stale theme")
	}

	// Leave the theme stale so a write before Tile validation would be visible.
	for _, tc := range []struct{ file, before, after, id string }{
		{"toolbar", "id: pencil,", "id: absent,", "absent"},
		{"toolbar", "id: pencil,", "id: tile_palette,", "tile_palette"},
		{"toolbar", "id: pencil,", "id: sort,", "sort"},
		{"toolbar", "id: pencil,", "id: erase,", "erase"},
		{"toolbar", "id: pencil,", "id: pencil, key: E,", "key"},
		{"modes", "inspector: tile_palette", "inspector: fit", "fit"},
		{"modes", "component: tile_browser", "component: candidate_browser", "candidate_browser"},
		{"controls", "id: undo,", "id: pencil,", "pencil"},
	} {
		path := filepath.Join(tileDir, "ui", tc.file+".yaml")
		valid := read(path)
		write(path, bytes.Replace(valid, []byte(tc.before), []byte(tc.after), 1))
		if err := generateAll(root, false); err == nil || !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), tc.id) {
			t.Fatalf("expected %s and %q for %q, got %v", path, tc.id, tc.after, err)
		}
		checkOutputs()
		write(path, valid)
	}

	sound := filepath.Join(root, "internal/smsengine/gui/editor/sound/ui/browser.yaml")
	valid := read(sound)
	write(sound, bytes.Replace(valid, []byte("sound.search"), []byte("sound.unknown"), 1))
	extra := filepath.Join(root, "internal/smsengine/gui/editor/maps/ui/panels/unregistered.yml")
	write(extra, []byte("version: 1"))
	if err := generateAll(root, false); err == nil || !strings.Contains(err.Error(), sound) || !strings.Contains(err.Error(), extra) {
		t.Fatalf("expected both file diagnostics, got %v", err)
	}
	if !bytes.Equal(original, read(output)) {
		t.Fatal("invalid configuration partially updated the theme")
	}
	if err := os.Remove(extra); err != nil {
		t.Fatal(err)
	}
	write(sound, valid)
	if err := generateAll(root, false); err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(original, read(output)) {
		t.Fatal("corrected configuration left old theme in place")
	}
	if err := generateAll(root, true); err != nil {
		t.Fatal(err)
	}

	// The rail fits the standard theme but must account for changes in
	// status bar height from the same (as yet uncommitted) generation pass.
	bar := filepath.Join(root, "internal/smsengine/gui/editor/emulator/ui/toolbar.yaml")
	write(bar, bytes.Replace(read(bar), []byte("orientation: horizontal"), []byte("orientation: vertical"), 1))
	if err := generateAll(root, false); err != nil {
		t.Fatal(err)
	}
	dims := config["dimensions"].(map[string]any)
	dims["status_bar_height"] = 400
	tall, err := yaml.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	write(theme, tall)
	if err := generateAll(root, false); err == nil || !strings.Contains(err.Error(), "vertical Emulator toolbar") {
		t.Fatalf("expected toolbar size conflict with new theme, got %v", err)
	}

}

const shellFixture = `version: 1
palette_editor:
  browser_height: 108
  preview: {tile: Default tile, sprite: Default sprite}
  browser_actions:
    - {action: New, icon: New, label: New palette}
    - {action: Rename, icon: Pencil, label: Rename palette}
    - {action: Delete, icon: Delete, label: Delete palette}
  modes:
    - {id: editor, label: Editor}
    - {id: library, label: Library}
navigation:
  - id: tiles
    label: Tiles
    tab: tilesTab
    tasks: &tasks
      - &task
        title: Draw
        gif: draw.gif
        topic: draw-a-tile
        icon: Tiles
        steps:
          - {frame: 0, text: Start}
          - {frame: 2, text: Draw}
          - {frame: 4, text: Save}
      - *task
      - *task
  - {id: palettes, label: Palettes, tab: palettesTab, tasks: *tasks}
  - {id: sprites, label: Sprites, tab: spritesTab, tasks: *tasks}
  - {id: entities, label: Entities, tab: entitiesTab, tasks: *tasks}
  - {id: map, label: Map, tab: mapTab, tasks: *tasks}
  - {id: sound, label: Sound, tab: soundTab, tasks: *tasks}
  - {id: emulator, label: Emulator, tab: playTab, tasks: *tasks}
  - {id: log, label: Log, tab: logTab, tasks: *tasks}
actions:
  - {id: save, label: Save, icon: Save, action: project.save, placement: right}
  - {id: open_folder, label: Open folder, icon: Open folder, action: project.open_folder, placement: right}
`

func TestShellRejectsConflictingControls(t *testing.T) {
	if _, err := generateShell([]byte(shellFixture)); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ from, to string }{
		{"id: library, label: Library", "id: editor, label: Library"},
		{"browser_height: 108", "browser_height: 0"},
		{"tile: Default tile", "tile: ''"},
		{"sprite: Default sprite", "sprite: ''"},
		{"action: Rename, icon: Pencil", "action: New, icon: New"},
		{"icon: Pencil", "icon: Delete"},
		{"label: New palette", "label: ''"},
		{"id: sprites", "id: tiles"},
		{"id: sprites", "id: ../sprites"},
		{"tab: spritesTab", "tab: tilesTab"},
		{"gif: draw.gif", "gif: ../draw.gif"},
		{"topic: draw-a-tile", "topic: ../draw"},
		{"icon: Tiles", "icon: Unknown"},
		{"frame: 0", "frame: 1"},
		{"frame: 2, ", ""},
		{"frame: 4", "frame: 2"},
		{"text: Start", "text: ''"},
		{"- {frame: 4, text: Save}", ""},
		{"title: Draw", "title: ''"},
		{"tasks: *tasks", "tasks: []"},
		{"tasks: *tasks", "tasks: [*task, *task, *task, *task, *task]"},
		{"id: open_folder", "id: save"},
		{"action: project.open_folder", "action: project.save"},
		{"icon: Save", "icon: Unknown"},
	} {
		modified := strings.Replace(shellFixture, tc.from, tc.to, 1)
		if _, err := generateShell([]byte(modified)); err == nil {
			t.Errorf("accepted %s replacing %s", tc.to, tc.from)
		}
	}
}
