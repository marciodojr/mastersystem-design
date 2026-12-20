// Package tileui describes Tile Editor capabilities without desktop dependencies.
// Both uigen and the desktop module use these IDs.
package tileui

import (
	"fmt"
	"slices"
)

type Scope string

const (
	Editor    Scope = "editor"
	Generator Scope = "generator"
	Library   Scope = "library"
	Browser   Scope = "browser"
)

type Panel string

const (
	TileCanvas         Panel = "tile_canvas"
	TilePalette        Panel = "tile_palette"
	TileBrowser        Panel = "tile_browser"
	GeneratorCanvas    Panel = "generator_canvas"
	GenerationControls Panel = "generation_controls"
	CandidateBrowser   Panel = "candidate_browser"
	TilesetPreview     Panel = "tileset_preview"
	TilesetLibrary     Panel = "tileset_library"
)

// Panels lists the permitted slots. The bottom browser can be omitted.
type Panels struct{ Canvas, Inspector, Bottom Panel }

func (scope Scope) Panels() Panels {
	switch scope {
	case Editor:
		return Panels{TileCanvas, TilePalette, TileBrowser}
	case Generator:
		return Panels{GeneratorCanvas, GenerationControls, CandidateBrowser}
	case Library:
		return Panels{TilesetPreview, TilesetLibrary, TileBrowser}
	}
	return Panels{}
}

func (scope Scope) ValidatePanels(got Panels) error {
	want := scope.Panels()
	switch {
	case want.Canvas == "":
		return fmt.Errorf("unknown Tile mode %q", scope)
	case got.Canvas != want.Canvas:
		return fmt.Errorf("Tile mode %q requires canvas %q, got %q", scope, want.Canvas, got.Canvas)
	case got.Inspector != want.Inspector:
		return fmt.Errorf("Tile mode %q requires inspector %q, got %q", scope, want.Inspector, got.Inspector)
	case got.Bottom != "" && got.Bottom != want.Bottom:
		return fmt.Errorf("Tile mode %q requires bottom panel %q, got %q", scope, want.Bottom, got.Bottom)
	}
	return nil
}

type Tool struct {
	ID   string
	Drag bool
}

func Tools() []Tool {
	return []Tool{
		{ID: "pencil", Drag: true}, {ID: "erase", Drag: true}, {ID: "pick"},
		{ID: "line", Drag: true}, {ID: "wand"}, {ID: "select", Drag: true}, {ID: "select_tiles", Drag: true},
	}
}

// Commands returns local IDs. Each tool contributes an Editor selection command.
func (scope Scope) Commands() []string {
	switch scope {
	case Editor:
		ids := []string{"fill", "flip_horizontal", "flip_vertical", "rotate_left", "rotate_right", "shift", "clear", "select_all", "minus", "fit", "plus", "grid", "edges", "swap"}
		for _, tool := range Tools() {
			ids = append(ids, tool.ID)
		}
		return ids
	case Generator:
		return []string{"stamp", "erase", "pick", "clear", "create", "minus", "fit", "plus", "grid"}
	case Library:
		return []string{"fit", "grid", "edges", "minus", "plus"}
	case Browser:
		return []string{"cut", "copy", "paste"}
	}
	return nil
}

func (scope Scope) CommandID(local string) string { return "tile." + string(scope) + "." + local }

func (scope Scope) ResolveCommand(local string) (string, error) {
	if !slices.Contains(scope.Commands(), local) {
		return "", fmt.Errorf("unknown Tile command %q in scope %q", local, scope)
	}
	return scope.CommandID(local), nil
}

// ValidateHandlers checks the entire module, including commands hidden by YAML.
// The command registry rejects duplicate handlers before this check.
func ValidateHandlers(ids []string) error {
	expected := map[string]bool{}
	for _, scope := range []Scope{Editor, Generator, Library, Browser} {
		for _, local := range scope.Commands() {
			id := scope.CommandID(local)
			if expected[id] {
				return fmt.Errorf("duplicate Tile command description %q", id)
			}
			expected[id] = true
			if !slices.Contains(ids, id) {
				return fmt.Errorf("missing Tile command handler %q", id)
			}
		}
	}
	for _, id := range ids {
		if !expected[id] {
			return fmt.Errorf("undeclared Tile command handler %q", id)
		}
	}
	return nil
}
