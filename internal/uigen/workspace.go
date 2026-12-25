package main

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

const editorDir = "internal/smsengine/gui/editor"

// Each role is a local file reference, except for the shared actor library
// and inline uses of the common canvas. A manifest cannot include another one.
var workspaceRoles = map[string]string{
	"shell":      "navigation actions dialogs shortcuts",
	"maps":       "view layout toolbar panels.inspector shortcuts canvas",
	"tiles":      "modes toolbar controls dialogs panels.inspector panels.browser shortcuts",
	"sound":      "layout toolbar timeline dialogs panels.inspector panels.browser shortcuts",
	"palettes":   "view",
	"emulator":   "view toolbar shortcuts",
	"logs":       "view shortcuts",
	"sprites":    "library panels.inspector canvas shortcuts",
	"animations": "library panels.inspector canvas shortcuts",
	"entities":   "library panels.inspector canvas shortcuts",
}

type manifest struct {
	Version int
	ID      string
	Canvas  *canvasUse
	Panels  map[string]string
	Files   map[string]string `yaml:",inline"`
}

type modules struct {
	paths    map[string]string
	canvases map[string]canvasUse
	inputs   map[string]bool
}

func loadModules(root string) (*modules, error) {
	m := &modules{map[string]string{}, map[string]canvasUse{}, map[string]bool{}}
	for _, name := range []string{"theme", "canvas"} {
		path := filepath.Join(root, "internal/frontend/ui", name+".yaml")
		m.paths[name] = path
		m.inputs[path] = true
	}
	for _, owner := range slices.Sorted(maps.Keys(workspaceRoles)) {
		path := filepath.Join(root, editorDir, owner, "ui", "workspace.yaml")
		m.inputs[path] = true
		if err := m.load(path, owner); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
	}
	return m, nil
}

func (m *modules) load(path, owner string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var w manifest
	if err := decode(data, &w); err != nil {
		return err
	}
	if w.Version != 1 || w.ID != owner {
		return fmt.Errorf("expected version 1 and id %q", owner)
	}
	roles := strings.Fields(workspaceRoles[owner])
	for key := range w.Files {
		if strings.Contains(key, ".") || !slices.Contains(roles, key) {
			return fmt.Errorf("unexpected workspace role %q", key)
		}
	}
	if w.Panels != nil && len(w.Panels) == 0 {
		return fmt.Errorf("empty panels declaration")
	}
	if w.Files == nil {
		w.Files = map[string]string{}
	}
	for key, ref := range w.Panels {
		if !slices.Contains(roles, "panels."+key) {
			return fmt.Errorf("unexpected panel %q", key)
		}
		w.Files["panels."+key] = ref
	}
	if (w.Canvas != nil) != slices.Contains(roles, "canvas") {
		return fmt.Errorf("incorrect canvas declaration for %s", owner)
	}
	for _, role := range roles {
		if role == "canvas" {
			m.canvases[owner] = *w.Canvas
			continue
		}
		ref := w.Files[role]
		if ref == "" {
			return fmt.Errorf("missing reference for %s", role)
		}
		var file string
		if role == "library" {
			if ref != "@actorview/library.yaml" {
				return fmt.Errorf("unknown shared library %q", ref)
			}
			file = filepath.Join(filepath.Dir(path), "../../actorview/ui/library.yaml")
		} else {
			if filepath.Base(ref) != ref || strings.ContainsAny(ref, "/\\:") || filepath.Ext(ref) != ".yaml" || strings.HasPrefix(ref, "@") {
				return fmt.Errorf("invalid local reference %q for %s", ref, role)
			}
			file = filepath.Join(filepath.Dir(path), ref)
			if m.inputs[file] {
				return fmt.Errorf("duplicate reference %q for %s", ref, role)
			}
		}
		info, err := os.Lstat(file)
		if err != nil {
			return fmt.Errorf("%s: %w", role, err)
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s must reference a regular file: %s", role, file)
		}
		m.paths[owner+"."+role] = file
		m.inputs[file] = true
	}
	return nil
}

// A module contributes only its declared sections. Keep the original YAML
// nodes so the typed compilers can reject unknown fields and preserve order.
type section map[string]yaml.Node

func (m *modules) read(key, fields string) (section, error) {
	path := m.paths[key]
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc section
	if err := decode(data, &doc); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	allowed := strings.Fields(fields)
	for k := range doc {
		if !slices.Contains(allowed, k) {
			return nil, fmt.Errorf("%s: unexpected field %q for %s", path, k, key)
		}
	}
	for _, k := range allowed {
		if _, ok := doc[k]; !ok {
			return nil, fmt.Errorf("%s: missing %q for %s", path, k, key)
		}
	}
	return doc, nil
}

func marshalConfig(value any) ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(value); err != nil {
		return nil, err
	}
	return buf.Bytes(), enc.Close()
}

type part struct{ role, fields string }

func (m *modules) compose(d definition) ([]byte, error) {
	if len(d.parts) == 0 {
		return os.ReadFile(m.paths[d.input])
	}
	if d.kind == "shortcuts" {
		return m.shortcuts(d.parts)
	}
	doc := map[string]any{"version": 1}
	if d.input != "" {
		doc["id"] = d.input
	}
	for _, p := range d.parts {
		fields, err := m.read(p.role, p.fields)
		if err != nil {
			return nil, err
		}
		switch p.role {
		case "sprites.panels.inspector", "animations.panels.inspector", "entities.panels.inspector":
			owner, _, _ := strings.Cut(p.role, ".")
			var canvas yaml.Node
			if err := canvas.Encode(m.canvases[owner]); err != nil {
				return nil, err
			}
			fields["canvas"] = canvas
			doc[owner] = fields
			continue
		case "maps.view":
			doc["canvas"] = m.canvases["maps"]
			doc["type"] = "workspace"
		}

		for k, v := range fields {
			doc[k] = &v
		}
	}
	return marshalConfig(doc)
}

type workspaceShortcuts struct {
	Shortcuts map[string][]string
	Gestures  map[string]string
}

func (m *modules) shortcuts(parts []part) ([]byte, error) {
	all := shortcutConfig{Version: 1, Shortcuts: map[string][]string{}, Gestures: map[string]string{}}
	for _, p := range parts {
		owner, _, _ := strings.Cut(p.role, ".")
		path := m.paths[p.role]
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		var local workspaceShortcuts
		if err := decode(data, &local); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		for id := range local.Shortcuts {
			if shortcutOwner(id) != owner {
				return nil, fmt.Errorf("%s: shortcut %q belongs to %s", path, id, shortcutOwner(id))
			}
		}
		for id := range local.Gestures {
			if shortcutOwner(id) != owner {
				return nil, fmt.Errorf("%s: gesture %q belongs to %s", path, id, shortcutOwner(id))
			}
		}
		maps.Copy(all.Shortcuts, local.Shortcuts)
		maps.Copy(all.Gestures, local.Gestures)
	}
	return marshalConfig(all)
}

func shortcutOwner(id string) string {
	prefix, _, _ := strings.Cut(id, ".")
	switch prefix {
	case "tile", "sprite", "animation", "map", "log":
		return prefix + "s"
	case "entity":
		return "entities"
	case "sound", "emulator":
		return prefix
	default:
		return "shell"
	}
}
