package maps

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/command"
	"github.com/marciodojr/mastersystem-design/internal/edit"
	"github.com/marciodojr/mastersystem-design/internal/romkit/mapui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// Panel receives the layout computed from the current project and window.
type Panel func(*ebiten.Image, Layout, tile.Project)
type Module struct {
	Panels   map[string]Panel
	Commands command.Registry[struct{}]
}

type Tool struct {
	Action string
	Select func()
}

type Actions struct {
	Focused, Placing, HasArtwork            func() bool
	CanRestore                              func(redo bool) bool
	Restore                                 func(redo bool)
	ToggleGrid                              func()
	ToggleSelection, ToggleInspect, SaveMap func()
	NameMap                                 func(string)
	CanSave, CanChange                      func() bool
	Tools                                   []Tool
	Toolbar                                 []string
}

// newModule validates every panel and command before installing the Map view.
func newModule(host *Editor, factories []mapPanelFactory, required []string, actions Actions) (Module, error) {
	if err := edit.ValidatePanels(factories, required); err != nil {
		return Module{}, fmt.Errorf("Map: %w", err)
	}
	m := Module{Panels: make(map[string]Panel)}
	for _, f := range factories {
		panel := f.Create(host)
		if panel == nil {
			return Module{}, fmt.Errorf("missing Map renderer %q", f.ID)
		}
		m.Panels[f.ID] = panel
	}
	definition := func(id string, available func() bool, run func()) command.Definition[struct{}] {
		return command.Definition[struct{}]{ID: id, Enabled: func() bool { return actions.Focused() && !actions.Placing() && available() }, Run: func(struct{}) error { run(); return nil }}
	}
	definitions := []command.Definition[struct{}]{
		definition(mapui.Undo, func() bool { return actions.CanRestore(false) }, func() { actions.Restore(false) }),
		definition(mapui.Redo, func() bool { return actions.CanRestore(true) }, func() { actions.Restore(true) }),
		definition(mapui.Grid, actions.HasArtwork, actions.ToggleGrid),
		definition(mapui.Selection, actions.CanChange, actions.ToggleSelection),
		definition(mapui.Inspect, actions.CanChange, actions.ToggleInspect),
		definition(mapui.Save, actions.CanSave, actions.SaveMap),
		definition(mapui.New, func() bool { return !actions.HasArtwork() || actions.CanChange() }, func() { actions.NameMap(mapui.New) }),
		definition(mapui.Duplicate, actions.CanChange, func() { actions.NameMap(mapui.Duplicate) }),
		definition(mapui.Rename, actions.CanChange, func() { actions.NameMap(mapui.Rename) }),
	}
	// Changing tools is allowed during a gesture so it can cancel that gesture.
	for _, tool := range actions.Tools {
		definitions = append(definitions, command.Definition[struct{}]{ID: tool.Action, Enabled: func() bool { return actions.Focused() && actions.HasArtwork() }, Run: func(struct{}) error { tool.Select(); return nil }})
	}
	commands, err := command.New(definitions...)
	if err != nil {
		return Module{}, err
	}
	for _, id := range actions.Toolbar {
		if !commands.Has(id) {
			return Module{}, fmt.Errorf("missing Map command %q", id)
		}
	}
	m.Commands = commands
	return m, nil
}
