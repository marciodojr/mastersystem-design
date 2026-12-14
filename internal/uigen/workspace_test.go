package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func compilerInput(kind string) ([]byte, error) {
	m, err := loadModules("../..")
	if err != nil {
		return nil, err
	}
	for _, d := range definitions() {
		if d.kind == kind {
			return m.compose(d)
		}
	}
	return nil, fmt.Errorf("unknown kind %s", kind)
}

func copyUI(t *testing.T, root string) {
	t.Helper()
	m, err := loadModules("../..")
	if err != nil {
		t.Fatal(err)
	}
	// Some generated packages own no YAML inputs.
	for _, def := range definitions() {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, def.output)), 0755); err != nil {
			t.Fatal(err)
		}
	}
	for path := range m.inputs {
		rel, err := filepath.Rel("../..", path)
		if err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(root, rel)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Dir(out), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(out, data, 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestWorkspaceReferences(t *testing.T) {
	root := t.TempDir()
	copyUI(t, root)
	if err := generateAll(root, false); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ file, from, to, want string }{
		{"maps/ui/workspace", "id: maps", "id: logs", "expected version"},
		{"maps/ui/workspace", "layout: layout.yaml", "layout: missing.yaml", "missing.yaml"},
		{"maps/ui/workspace", "layout: layout.yaml", "layout: ../../logs/ui/view.yaml", "invalid local"},
		{"maps/ui/workspace", "layout: layout.yaml", "layout: workspace.yaml", "duplicate"},
		{"maps/ui/workspace", "layout: layout.yaml", "layout: toolbar.yaml", "duplicate"},
		{"maps/ui/workspace", "  inspector:", "  unknown:", "unexpected panel"},
		{"maps/ui/workspace", "layout: layout.yaml", "layout_wrong: layout.yaml", "unexpected workspace"},
		{"maps/ui/workspace", "content: map_canvas", "content: tile_canvas", "map_canvas"},
		{"sprites/ui/workspace", "@actorview/library.yaml", "@unknown/library.yaml", "unknown shared"},
		{"entities/ui/inspector", "title: Entities", "title: Entities\nunknown: value", "unexpected field"},
		{"tiles/ui/shortcuts", "tile.editor.pencil:", "map.copy:", "belongs to maps"},
		{"maps/ui/workspace", "layout: layout.yaml", "", "missing reference"},
		{"tiles/ui/workspace", "version: 1", "version: 2", "expected version"},
	} {
		t.Run(tc.file+"/"+tc.want, func(t *testing.T) {
			path := filepath.Join(root, editorDir, tc.file+".yaml")
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			edited := bytes.Replace(data, []byte(tc.from), []byte(tc.to), 1)
			if bytes.Equal(edited, data) {
				t.Fatal("fixture does not match")
			}
			if err := os.WriteFile(path, edited, 0644); err != nil {
				t.Fatal(err)
			}
			defer os.WriteFile(path, data, 0644)
			if err := generateAll(root, true); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
		})
	}
}

func TestManifestSelectsModule(t *testing.T) {
	root := t.TempDir()
	copyUI(t, root)
	base := filepath.Join(root, editorDir, "sound/ui")
	manifest := filepath.Join(base, "workspace.yaml")
	data, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifest, bytes.Replace(data, []byte("toolbar.yaml"), []byte("tools.yaml"), 1), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(base, "toolbar.yaml"), filepath.Join(base, "tools.yaml")); err != nil {
		t.Fatal(err)
	}
	if err := generateAll(root, false); err != nil {
		t.Fatal(err)
	}
}

// Changing a global shortcut must still account for every active editor.
func TestCrossModuleShortcutConflict(t *testing.T) {
	root := t.TempDir()
	copyUI(t, root)
	for owner, action := range map[string]string{"shell": "project.save", "maps": "map.copy"} {
		path := filepath.Join(root, editorDir, owner, "ui", "shortcuts.yaml")
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var config workspaceShortcuts
		if err := decode(data, &config); err != nil {
			t.Fatal(err)
		}
		config.Shortcuts[action] = []string{"Ctrl+Shift+F12"}
		changed, err := marshalConfig(config)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, changed, 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := generateAll(root, false); err == nil || !strings.Contains(err.Error(), "conflicts") {
		t.Fatalf("cross-module conflict: %v", err)
	}
}
