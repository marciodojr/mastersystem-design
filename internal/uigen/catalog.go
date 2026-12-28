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
	kind, input, output string // input is a module role or the ID of a composed definition
	parts               []part
	compile             func([]byte) ([]byte, error)
}

// Module roles resolve through each editor's workspace.yaml. The output paths
// are relative to the repository root. The CLI and go generate share this inventory.
func definitions() []definition {
	// Compile the theme first so toolbar fit checks use the dimensions
	// from this generation pass, even when the checked-in Go is stale.
	var theme themeYAML
	return []definition{
		{"theme", "theme", "internal/frontend/ui/theme_gen.go", nil, theme.generate},
		{"canvas", "canvas", "internal/frontend/ui/canvas_gen.go", nil, generateCanvas},
		{"toolbar", "emulator.toolbar", "internal/smsengine/gui/editor/shell/ui_config_gen.go", nil, theme.generateToolbar},
		{"map-toolbar", "maps.toolbar", "internal/smsengine/gui/editor/maps/map_toolbar_config_gen.go", nil, generateMapToolbar},
		{"shortcuts", "", "internal/frontend/interaction/shortcuts_gen.go", []part{
			{"shell.shortcuts", ""},
			{"maps.shortcuts", ""},
			{"tiles.shortcuts", ""},
			{"sound.shortcuts", ""},
			{"emulator.shortcuts", ""},
			{"logs.shortcuts", ""},
			{"entities.shortcuts", ""},
			{"sprites.shortcuts", ""},
			{"animations.shortcuts", ""},
		}, generateShortcuts},
		{"shell", "", "internal/smsengine/gui/editor/shell/shell_config_gen.go", []part{
			{"shell.navigation", "navigation"},
			{"shell.actions", "actions"},
			{"palettes.view", "palette_editor"},
		}, generateShell},
		{"workspace", "map_workspace", "internal/smsengine/gui/editor/maps/workspace_config_gen.go", []part{
			{"maps.view", "grid_color default_zoom tile_picker_zoom empty_map tool_rail regions"},
		}, generateWorkspace},
		{"actors", "actor_workspaces", "internal/smsengine/gui/editor/actorview/actors_config_gen.go", []part{
			{"sprites.library", "library"},
			{"sprites.panels.inspector", "title status inspector sections search empty_library no_matches mode_hint group_search controls"},
			{"animations.panels.inspector", "tools eventfields collection generator title status inspector sections search empty_library no_matches mode_hint controls"},
			{"entities.panels.inspector", "tools title status inspector sections search empty_library no_matches mode_hint group_search controls"},
		}, generateActors},
		{"session", "session_views", "internal/smsengine/gui/editor/shell/session_config_gen.go", []part{
			{"emulator.view", "emulator"},
			{"logs.view", "log"},
			{"shell.dialogs", "dialogs"},
		}, generateSession},
		{"panel", "maps.panels.inspector", "internal/smsengine/gui/editor/maps/panel_config_gen.go", nil, generatePanel},
		{"layout", "maps.layout", "internal/smsengine/gui/editor/maps/layout_config_gen.go", nil, generateLayout},
		{"tile-modes", "tile_editor_modes", "internal/smsengine/gui/editor/tiles/modes_gen.go", []part{
			{"tiles.modes", "default_mode modes"},
			{"tiles.panels.inspector", "transform_panel sections"},
			{"tiles.toolbar", "toolbars"},
		}, generateTileModes},
		{"tile-controls", "tile_controls", "internal/smsengine/gui/editor/tiles/controls_gen.go", []part{
			{"tiles.controls", "toolbar groups labels"},
			{"tiles.panels.browser", "browser"},
			{"tiles.dialogs", "dialogs"},
		}, generateTileControls},
		{"sound", "sound_editor", "internal/smsengine/gui/editor/sound/sound_gen.go", []part{
			{"sound.layout", "inspector_width browser_height modes"},
			{"sound.toolbar", "editor generator"},
			{"sound.panels.browser", "library candidates"},
			{"sound.panels.inspector", "effects labels"},
			{"sound.timeline", "steps"},
			{"sound.dialogs", "dialogs"},
		}, generateSound},
	}
}

func generateAll(root string, check bool) error {
	catalog := definitions()
	m, err := loadModules(root)
	if err != nil {
		return err
	}
	outputs := make(map[string][]byte)
	var problems []error
	for _, d := range catalog {
		path := filepath.Join(root, d.output)
		if outputs[path] != nil {
			return fmt.Errorf("duplicate UI output %s", path)
		}
		data, err := m.compose(d)
		if err == nil {
			data, err = d.compile(data)
		}
		if err != nil {
			inputs := []string{m.paths[d.input]}
			if len(d.parts) > 0 {
				inputs = nil
				for _, p := range d.parts {
					inputs = append(inputs, m.paths[p.role])
				}
			}
			problems = append(problems, fmt.Errorf("%s (%s): %w", d.kind, strings.Join(inputs, ", "), err))
			continue
		}
		outputs[path] = data
	}
	for _, dir := range []string{"internal/frontend/ui", editorDir} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			switch strings.ToLower(filepath.Ext(path)) {
			case ".yaml", ".yml":
				if !entry.IsDir() && !m.inputs[path] {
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
			if len(d.parts) > 0 {
				return fmt.Errorf("%s uses workspace modules, run uigen -all", kind)
			}
			data, err := os.ReadFile(input)
			if err == nil {
				data, err = d.compile(data)
			}
			if err != nil {
				return err
			}
			return update(output, data, check)
		}
	}
	return fmt.Errorf("unknown configuration kind %q", kind)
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
