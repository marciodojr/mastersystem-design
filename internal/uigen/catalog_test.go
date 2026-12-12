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
	for _, d := range definitions() {
		write(filepath.Join(root, d.input), read(filepath.Join("../..", d.input)))
	}
	if err := generateAll(root, false); err != nil {
		t.Fatal(err)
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

	sound := filepath.Join(root, "internal/romkit/soundeditor/ui/sound.yaml")
	valid := read(sound)
	write(sound, bytes.Replace(valid, []byte("sound.search"), []byte("sound.unknown"), 1))
	extra := filepath.Join(root, "internal/smsengine/ui/panels/unregistered.yml")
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
	bar := filepath.Join(root, "internal/smsengine/ui/emulator-toolbar.yaml")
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
navigation:
  - {id: tiles, label: Tiles, tab: tilesTab}
  - {id: sprites, label: Sprites, tab: spritesTab}
  - {id: entities, label: Entities, tab: entitiesTab}
  - {id: map, label: Map, tab: mapTab}
  - {id: sound, label: Sound, tab: soundTab}
  - {id: emulator, label: Emulator, tab: playTab}
  - {id: log, label: Log, tab: logTab}
actions:
  - {id: save, label: Save, icon: Save, action: project.save, placement: right}
  - {id: open_folder, label: Open folder, icon: Open folder, action: project.open_folder, placement: right}
`

func TestShellRejectsConflictingControls(t *testing.T) {
	if _, err := generateShell([]byte(shellFixture)); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ from, to string }{
		{"id: sprites", "id: tiles"},
		{"tab: spritesTab", "tab: tilesTab"},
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
