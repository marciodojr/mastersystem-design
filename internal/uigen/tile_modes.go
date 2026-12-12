package main

import (
	"bytes"
	"errors"
	"fmt"
	"go/format"
	"strings"
)

func generateTileModes(data []byte) ([]byte, error) {
	var config struct {
		Version     int
		ID          string
		DefaultMode string `yaml:"default_mode"`
		Transforms  *struct {
			Visible  bool
			Label    string
			Controls []struct{ ID, Label string }
		} `yaml:"transform_panel"`
		Modes []struct {
			ID, Label, Icon, Canvas, Inspector string
			Bottom                             *struct {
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
		"library":   {{"tileset_preview", "tilesetPreview"}, {"tileset_library", "tilesetLibrary"}, {}},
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
	if config.Transforms != nil {
		fmt.Fprint(&source, "import \"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap\"\n\n")
	}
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
		if control.Canvas != parts[0].key || control.Inspector != parts[1].key {
			return nil, fmt.Errorf("Tile Editor mode %q requires canvas %q and inspector %q", control.ID, parts[0].key, parts[1].key)
		}
		bottom, height := "noTileComponent", 0
		if control.Bottom != nil {
			if parts[2].key == "" || control.Bottom.Component != parts[2].key ||
				control.Bottom.Height < 100 || control.Bottom.Height > 160 {
				return nil, fmt.Errorf("Tile Editor mode %q has an unsupported bottom component or height (100–160 pixels)", control.ID)
			}
			bottom, height = parts[2].symbol, control.Bottom.Height
		}
		fmt.Fprintf(&source, "{Mode:%s, Icon:%s, Label:%q, Canvas:%s, Inspector:%s, Bottom:%s, BottomHeight:%d},\n",
			mode, icon, control.Label, parts[0].symbol, parts[1].symbol, bottom, height)
	}
	fmt.Fprint(&source, "}\n")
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
