package main

import (
	"bytes"
	"errors"
	"fmt"
	"go/format"
	"slices"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tileui"
)

func generateTileModes(data []byte) ([]byte, error) {
	var config struct {
		Sections []struct {
			ID, Label string
			Collapsed bool
		}
		Toolbars map[string][]struct {
			ID, Icon, Label, Name string
			Separator, Hidden     bool
		}
		Version     int
		ID          string
		DefaultMode string `yaml:"default_mode"`
		Transforms  *struct {
			Visible  bool
			Label    string
			Controls []struct{ ID, Label string }
		} `yaml:"transform_panel"`
		Modes []struct {
			ID, Label, Icon, Inspector, Hint string
			Canvas                           canvasUse
			Bottom                           *struct {
				Component string
				Height    int
			}
		}
	}
	if err := decode(data, &config); err != nil {
		return nil, err
	}
	modes := map[string]string{
		"editor": "tileModeEditor", "generator": "tileModeGenerator", "library": "tileModeLibrary",
	}
	if config.Version != 1 || config.ID != "tile_editor_modes" {
		return nil, errors.New("Tile Editor modes require version 1 and ID tile_editor_modes")
	}
	defaultMode, ok := modes[config.DefaultMode]
	if !ok {
		return nil, fmt.Errorf("unknown Tile Editor default_mode %q", config.DefaultMode)
	}
	if len(config.Modes) != len(modes) {
		return nil, errors.New("Tile Editor requires Editor, Generator, and Library mode definitions")
	}
	var source bytes.Buffer
	fmt.Fprintf(&source, "%spackage tiles\n\n", header)
	fmt.Fprintln(&source, `import "github.com/marciodojr/mastersystem-design/internal/frontend/ui"`)
	fmt.Fprintf(&source, "const generatedDefaultTileMode = %s\n\nvar generatedTileModes = [...]tileModeControl{\n", defaultMode)
	seen := make(map[string]bool, len(modes))
	for _, control := range config.Modes {
		mode, known := modes[control.ID]
		if !known || seen[control.ID] || strings.TrimSpace(control.Label) == "" {
			return nil, fmt.Errorf("Tile Editor mode %q requires a known, unique ID and a label", control.ID)
		}
		icon, known := modes[control.Icon]
		if !known {
			return nil, fmt.Errorf("Tile Editor mode %q has unknown icon %q", control.ID, control.Icon)
		}
		seen[control.ID] = true
		scope := tileui.Scope(control.ID)
		content := control.Canvas.Content
		if scope == tileui.Library {
			content = control.Canvas.Component
		}
		parts := tileui.Panels{Canvas: tileui.Panel(content), Inspector: tileui.Panel(control.Inspector)}
		height := 0
		if control.Bottom != nil {
			parts.Bottom = tileui.Panel(control.Bottom.Component)
			height = control.Bottom.Height
			if parts.Bottom == "" || height < 100 || height > 160 {
				return nil, fmt.Errorf("Tile Editor mode %q has an unsupported bottom component or height (100–160 pixels) for %q", scope, parts.Bottom)
			}
		}
		if err := scope.ValidatePanels(parts); err != nil {
			return nil, err
		}
		canvas := ""
		if scope == tileui.Library {
			if control.Canvas != (canvasUse{Component: content}) {
				return nil, fmt.Errorf("Library gallery %q cannot use canvas content %q or scrollbars", content, control.Canvas.Content)
			}
		} else {
			expression, err := control.Canvas.expression(content)
			if err != nil {
				return nil, fmt.Errorf("Tile Editor mode %q component %q: %w", scope, control.Canvas.Component, err)
			}
			canvas = "Canvas:" + expression + ","
		}
		fmt.Fprintf(&source, "{Mode:%s, Icon:%s, Label:%q, Hint:%q, %s Content:%q, Inspector:%q, Bottom:%q, BottomHeight:%d},\n",
			mode, icon, control.Label, control.Hint, canvas, parts.Canvas, parts.Inspector, parts.Bottom, height)
	}
	fmt.Fprint(&source, "}\n")
	for name := range config.Toolbars {
		if modes[name] == "" {
			return nil, fmt.Errorf("unknown toolbar %q", name)
		}
	}
	fmt.Fprintln(&source, "var tileActions = [3][]tileAction{")
	for _, name := range []string{"editor", "generator", "library"} {
		fmt.Fprintf(&source, "%s:{", modes[name])

		ids := map[string]bool{}
		for _, a := range config.Toolbars[name] {
			command, err := tileui.Scope(name).ResolveCommand(a.ID)
			if err != nil {
				return nil, err
			}
			if ids[a.ID] || !slices.Contains(strings.Fields("Pencil Erase Pick FillSelection Line Wand Sel PixelSelection TileSelection Grid Tiles Clear Swap Shift flip_horizontal flip_vertical rotate_left rotate_right - Fit + Room Tile Tiled Set Sort View"), a.Icon) || strings.TrimSpace(a.Label) == "" {
				return nil, fmt.Errorf("invalid %s action %q", name, a.ID)
			}
			ids[a.ID] = true
			if !a.Hidden {
				if a.Name == "" {
					a.Name = a.Label
				}
				fmt.Fprintf(&source, "{%q,%q,%q,%q,%q,%t},", a.ID, command, a.Icon, a.Label, a.Name, a.Separator)
			}
		}
		fmt.Fprintln(&source, "},")
	}
	fmt.Fprintln(&source, "}\nvar tileSections = [...]tileSection{")
	sections := map[string]bool{}
	for _, section := range config.Sections {
		switch section.ID {
		case "colors", "tile_colors", "selection", "groups", "preview":
		default:
			return nil, fmt.Errorf("unknown tile section %q", section.ID)
		}
		if sections[section.ID] || section.Label == "" {
			return nil, fmt.Errorf("invalid tile section %q", section.ID)
		}
		sections[section.ID] = true
		fmt.Fprintf(&source, "{%q,%q,%t},", section.ID, section.Label, section.Collapsed)
	}
	fmt.Fprintln(&source, "}")
	panel := config.Transforms
	if panel == nil {
		fmt.Fprintln(&source, "var generatedTileTransforms = tileTransformPanel{}")
		return format.Source(source.Bytes())
	}
	actions := map[string]bool{"flip_horizontal": true, "flip_vertical": true, "rotate_left": true, "rotate_right": true}
	if strings.TrimSpace(panel.Label) == "" || len(panel.Controls) == 0 || len(panel.Controls) > len(actions) {
		return nil, errors.New("Tile Editor transform_panel requires a label and one to four controls")
	}
	fmt.Fprintf(&source, "var generatedTileTransforms = tileTransformPanel{Visible:%t, Label:%q, Controls:[]tileAction{\n", panel.Visible, panel.Label)
	for _, control := range panel.Controls {
		if !actions[control.ID] || strings.TrimSpace(control.Label) == "" {
			return nil, fmt.Errorf("invalid or duplicate Tile Editor transform control %q", control.ID)
		}
		delete(actions, control.ID)
		label := control.Label
		for _, tool := range config.Toolbars["editor"] {
			if tool.ID == control.ID {
				label = tool.Label
				break
			}
		}
		command, err := tileui.Editor.ResolveCommand(control.ID)
		if err != nil {
			return nil, err
		}
		fmt.Fprintf(&source, "{id:%q, command:%q, icon:%q, label:%q},\n", control.ID, command, control.ID, label)
	}
	fmt.Fprint(&source, "}}\n")
	return format.Source(source.Bytes())
}
