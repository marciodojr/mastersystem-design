package tiles

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/edit"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileui"
)

// Module describes the Tile capabilities shared by a host's project sessions.
// Factories bind callbacks only when the host constructs a view.
type Module struct {
	tools     map[string]tileui.Tool
	factories []panelFactory
}

type panelFactory = edit.PanelFactory[tileComponent, *editor, tilePanel]

type tilePanel struct {
	draw func(*ebiten.Image, editorLayout)
	// The inspector coordinates input for its mode, including the canvas.
	update  func(editorLayout, bool)
	dispose func()
}

// NewModule registers the built-in panels and tools before a project is opened.
func NewModule() (*Module, error) {
	return registerModule(tileui.Tools(), []panelFactory{
		{ID: tileui.TileCanvas, Create: func(e *editor) tilePanel { return tilePanel{draw: e.drawTileCanvas} }},
		{ID: tileui.TilePalette, Create: func(e *editor) tilePanel { return tilePanel{draw: e.drawTileInspector, update: e.pixelInput} }},
		{ID: tileui.TileBrowser, Create: func(e *editor) tilePanel {
			return tilePanel{draw: e.drawTileList, dispose: e.browser.sheets.dispose}
		}},
		{ID: tileui.GeneratorCanvas, Create: func(e *editor) tilePanel {
			return tilePanel{draw: e.drawGenerationPreview, dispose: func() { e.generation.canvas.dispose(); e.generation.ghost.dispose() }}
		}},
		{ID: tileui.GenerationControls, Create: func(e *editor) tilePanel {
			return tilePanel{draw: e.drawGenerationInspector, update: e.updateGeneration}
		}},
		{ID: tileui.CandidateBrowser, Create: func(e *editor) tilePanel { return tilePanel{draw: e.drawCandidateBrowser} }},
		{ID: tileui.TilesetPreview, Create: func(e *editor) tilePanel {
			return tilePanel{draw: e.drawLibraryPreview, dispose: e.setLibrary.dispose}
		}},
		{ID: tileui.TilesetLibrary, Create: func(e *editor) tilePanel {
			return tilePanel{draw: e.drawLibraryInspector, update: e.updateTileSetLibrary}
		}},
	})
}

func registerModule(tools []tileui.Tool, factories []panelFactory) (*Module, error) {
	m := &Module{tools: make(map[string]tileui.Tool), factories: factories}
	for _, tool := range tools {
		if tool.ID == "" || m.tools[tool.ID].ID != "" {
			return nil, fmt.Errorf("invalid or duplicate Tile tool %q", tool.ID)
		}
		m.tools[tool.ID] = tool
	}
	if _, ok := m.tools["pencil"]; !ok {
		return nil, fmt.Errorf("missing default Tile tool pencil")
	}
	var required []tileComponent
	for _, mode := range generatedTileModes {
		scope := mode.Mode.scope()
		if err := scope.ValidatePanels(tileui.Panels{Canvas: mode.Content, Inspector: mode.Inspector, Bottom: mode.Bottom}); err != nil {
			return nil, err
		}
		slots := scope.Panels()
		required = append(required, slots.Canvas, slots.Inspector, slots.Bottom)
	}
	if err := edit.ValidatePanels(factories, required); err != nil {
		return nil, fmt.Errorf("Tile: %w", err)
	}
	return m, nil
}

func (m *Module) prepare(e *editor) (*View, error) {
	e.module = m
	e.panels = make(map[tileComponent]tilePanel, len(m.factories))
	view := &View{e}
	for _, f := range m.factories {
		panel := f.Create(e)
		e.panels[f.ID] = panel
		if panel.draw == nil {
			view.Dispose()
			return nil, fmt.Errorf("Tile panel %q has no renderer", f.ID)
		}
	}
	for _, mode := range generatedTileModes {
		if e.panels[mode.Inspector].update == nil {
			view.Dispose()
			return nil, fmt.Errorf("missing Tile input handler for %s", mode.Label)
		}
	}
	if err := e.registerCommands(); err != nil {
		view.Dispose()
		return nil, err
	}
	e.changes = projectassets.NewTileChanges(e.project)
	e.changes.Subscribe(e.localTilesChanged)
	// Library opens with an unobstructed preview. Guide choices persist
	// independently of the drawing canvas and the selected library source.
	e.setLibrary.sheetGuides = sheetGuides{gridHidden: true, edgesHidden: true}
	e.selectedColor = 1
	e.tool = "pencil"
	e.tabs.markSaved(e.project)
	e.chooseSet(e.project.Catalog.Sets[0].ID)
	return view, nil
}
