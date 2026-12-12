package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type definition struct {
	kind, input, output string
	compile             func([]byte) ([]byte, error)
}

// All paths are relative to the repository root. The CLI, go generate and
// repository checks share this inventory.
func definitions() []definition {
	// Compile the theme first so toolbar fit checks use the dimensions
	// from this generation pass, even when the checked-in Go is stale.
	var theme themeYAML
	return []definition{
		{"theme", "internal/frontend/ui/theme.yaml", "internal/frontend/ui/theme_gen.go", theme.generate},
		{"canvas", "internal/frontend/ui/canvas.yaml", "internal/frontend/ui/canvas_gen.go", generateCanvas},
		{"toolbar", "internal/smsengine/ui/emulator-toolbar.yaml", "internal/smsengine/ui_config_gen.go", theme.generateToolbar},
		{"map-toolbar", "internal/smsengine/ui/toolbars/map.yaml", "internal/smsengine/map_toolbar_config_gen.go", generateMapToolbar},
		{"shell", "internal/smsengine/ui/shell.yaml", "internal/smsengine/shell_config_gen.go", generateShell},
		{"workspace", "internal/smsengine/ui/workspaces/map.yaml", "internal/smsengine/workspace_config_gen.go", generateWorkspace},
		{"actors", "internal/smsengine/ui/workspaces/actors.yaml", "internal/smsengine/actors_config_gen.go", generateActors},
		{"session", "internal/smsengine/ui/workspaces/session.yaml", "internal/smsengine/session_config_gen.go", generateSession},
		{"panel", "internal/smsengine/ui/panels/map-inspector.yaml", "internal/smsengine/panel_config_gen.go", generatePanel},
		{"layout", "internal/smsengine/ui/layouts/map-body.yaml", "internal/smsengine/layout_config_gen.go", generateLayout},
		{"tile-modes", "internal/romkit/tileeditor/ui/modes.yaml", "internal/romkit/tileeditor/modes_gen.go", generateTileModes},
		{"tile-controls", "internal/romkit/tileeditor/ui/controls.yaml", "internal/romkit/tileeditor/controls_gen.go", generateTileControls},
		{"sound", "internal/romkit/soundeditor/ui/sound.yaml", "internal/romkit/soundeditor/sound_gen.go", generateSound},
	}
}

func generateAll(root string, check bool) error {
	catalog := definitions()
	inputs := make(map[string]bool)
	outputs := make(map[string][]byte)
	var problems []error
	for _, d := range catalog {
		input := filepath.Join(root, d.input)
		output := filepath.Join(root, d.output)
		if inputs[input] || outputs[output] != nil {
			return fmt.Errorf("duplicate UI mapping for %s -> %s", input, output)
		}
		inputs[input] = true
		data, err := d.read(input)
		if err != nil {
			problems = append(problems, err)
			continue
		}
		outputs[output] = data
	}
	// A new YAML file must not silently escape validation.
	for _, dir := range []string{"internal/frontend/ui", "internal/smsengine/ui", "internal/romkit/tileeditor/ui", "internal/romkit/soundeditor/ui"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			switch strings.ToLower(filepath.Ext(path)) {
			case ".yaml", ".yml":
				if !entry.IsDir() && !inputs[path] {
					problems = append(problems, fmt.Errorf("%s: unregistered UI definition", path))
				}
			}
			return nil
		})
		if err != nil {
			problems = append(problems, err)
		}
	}
	// No output is touched until every definition has compiled successfully.
	if err := errors.Join(problems...); err != nil {
		return err
	}
	for _, d := range catalog {
		path := filepath.Join(root, d.output)
		if err := update(path, outputs[path], check); err != nil {
			problems = append(problems, err)
		}
	}
	return errors.Join(problems...)
}

// Single-file generation supports temporary variants for visual probes.
func generateOne(kind, input, output string, check bool) error {
	for _, d := range definitions() {
		if d.kind == kind {
			data, err := d.read(input)
			if err != nil {
				return err
			}
			return update(output, data, check)
		}
	}
	return fmt.Errorf("unknown configuration kind %q", kind)
}

func (d definition) read(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	source, err := d.compile(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return source, nil
}

func update(path string, source []byte, check bool) error {
	current, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err == nil && bytes.Equal(source, current) {
		return nil
	}
	if check {
		return fmt.Errorf("%s is missing or out of date. Run go run ./internal/uigen -all", path)
	}
	return os.WriteFile(path, source, 0644)
}
