package main

import (
	"bytes"
	"errors"
	"fmt"
	"go/format"
	"slices"
	"strings"
)

func generateTileModes(data []byte) ([]byte, error) {
	var config struct {
		Sections []struct {
			ID, Label string
			Collapsed bool
		}
		Toolbars map[string][]struct {
			ID, Icon, Label, Key, Name string
			Separator, Hidden          bool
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
			ID, Label, Icon, Inspector string
			Canvas                     canvasUse
			Bottom                     *struct {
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
	type component struct{ key, symbol string }
	regions := map[string][3]component{
		"editor":    {{"tile_canvas", "tileCanvas"}, {"tile_palette", "tilePalette"}, {"tile_browser", "tileBrowser"}},
		"generator": {{"room_preview", "generatedRoomPreview"}, {"generation_controls", "generationControls"}, {"candidate_browser", "candidateBrowser"}},
		"library":   {{"tileset_preview", "tilesetPreview"}, {"tileset_library", "tilesetLibrary"}, {"tile_browser", "tileBrowser"}},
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
	fmt.Fprintf(&source, "%spackage tileeditor\n\n", header)
	fmt.Fprint(&source, "import (\n\"github.com/marciodojr/mastersystem-design/internal/frontend/ui\"\n")
	if config.Transforms != nil {
		fmt.Fprint(&source, "\"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap\"\n")
	}
	fmt.Fprint(&source, ")\n\n")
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
		parts := regions[control.ID]
		if control.Inspector != parts[1].key {
			return nil, fmt.Errorf("Tile Editor mode %q requires inspector %q", control.ID, parts[1].key)
		}
		canvas := ""
		if control.ID == "library" {
			if control.Canvas != (canvasUse{Component: parts[0].key}) {
				return nil, errors.New("Library requires the tileset_preview gallery")
			}
		} else {
			expression, err := control.Canvas.expression(parts[0].key)
			if err != nil {
				return nil, fmt.Errorf("Tile Editor mode %q: %w", control.ID, err)
			}
			canvas = "Canvas:" + expression + ","
		}
		bottom, height := "noTileComponent", 0
		if control.Bottom != nil {
			if parts[2].key == "" || control.Bottom.Component != parts[2].key ||
				control.Bottom.Height < 100 || control.Bottom.Height > 160 {
				return nil, fmt.Errorf("Tile Editor mode %q has an unsupported bottom component or height (100–160 pixels)", control.ID)
			}
			bottom, height = parts[2].symbol, control.Bottom.Height
		}
		fmt.Fprintf(&source, "{Mode:%s, Icon:%s, Label:%q, %s Content:%s, Inspector:%s, Bottom:%s, BottomHeight:%d},\n",
			mode, icon, control.Label, canvas, parts[0].symbol, parts[1].symbol, bottom, height)
	}
	fmt.Fprint(&source, "}\n")
	for name := range config.Toolbars {
		if modes[name] == "" {
			return nil, fmt.Errorf("unknown toolbar %q", name)
		}
	}
	fmt.Fprintln(&source, "var tileActions = [3][]tileAction{")
	for _, name := range []string{"editor", "generator", "library"} {
		allowed := map[string]string{"editor": "pencil erase pick fill line rect solid select flip_horizontal flip_vertical rotate_left rotate_right shift clear minus fit plus grid edges swap", "generator": "room single repeat collection minus fit plus grid", "library": "sort list minus plus"}
		fmt.Fprintf(&source, "%s:{", modes[name])
		keys := map[string]string{}
		ids := map[string]bool{}
		for _, a := range config.Toolbars[name] {
			if !slices.Contains(strings.Fields(allowed[name]), a.ID) || ids[a.ID] || !slices.Contains(strings.Fields("Pencil Erase Pick Fill Line Box Solid Sel Grid Tiles Clear Swap Shift flip_horizontal flip_vertical rotate_left rotate_right - Fit + Room Tile Tiled Set Sort View"), a.Icon) || strings.TrimSpace(a.Label) == "" {
				return nil, fmt.Errorf("invalid %s action %q", name, a.ID)
			}
			ids[a.ID] = true
			if a.Key != "" {
				if a.Key != "Delete" && (len(a.Key) != 1 || a.Key < "A" || a.Key > "Z") {
					return nil, fmt.Errorf("invalid %s shortcut %q for %q", name, a.Key, a.ID)
				}
				if !a.Hidden {
					if owner, used := keys[a.Key]; used {
						return nil, fmt.Errorf("%s shortcut %q conflicts between %q and %q", name, a.Key, owner, a.ID)
					}
					keys[a.Key] = a.ID
				}
			}
			if !a.Hidden {
				if a.Name == "" {
					a.Name = a.Label
				}
				fmt.Fprintf(&source, "{%q,%q,%q,%q,%q,%t},", a.ID, a.Icon, a.Label, a.Key, a.Name, a.Separator)
			}
		}
		fmt.Fprintln(&source, "},")
	}
	fmt.Fprintln(&source, "}\nvar tileSections = []tileSection{")
	sections := map[string]bool{}
	for _, section := range config.Sections {
		switch section.ID {
		case "preview", "colors", "palette", "inspector", "master", "info":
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
	actions := map[string]string{
		"flip_horizontal": "FlipHorizontal", "flip_vertical": "FlipVertical",
		"rotate_left": "Rotate270", "rotate_right": "Rotate90",
	}
	if strings.TrimSpace(panel.Label) == "" || len(panel.Controls) == 0 || len(panel.Controls) > len(actions) {
		return nil, errors.New("Tile Editor transform_panel requires a label and one to four controls")
	}
	fmt.Fprintf(&source, "var generatedTileTransforms = tileTransformPanel{Visible:%t, Label:%q, Controls:[]tileTransformControl{\n", panel.Visible, panel.Label)
	for _, control := range panel.Controls {
		action, ok := actions[control.ID]
		if !ok || strings.TrimSpace(control.Label) == "" {
			return nil, fmt.Errorf("invalid or duplicate Tile Editor transform control %q", control.ID)
		}
		delete(actions, control.ID)
		fmt.Fprintf(&source, "{Transform:tilemap.%s, Label:%q},\n", action, control.Label)
	}
	fmt.Fprint(&source, "}}\n")
	return format.Source(source.Bytes())
}
