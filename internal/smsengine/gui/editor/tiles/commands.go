package tiles

import (
	"errors"

	"github.com/marciodojr/mastersystem-design/internal/command"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileui"
)

// Local IDs can name different operations in different YAML toolbars.
func (mode tileMode) commandID(local string) string {
	return mode.scope().CommandID(local)
}

type tileCommand = command.Definition[*editorLayout]

func (e *editor) selectAllStep() int {
	if e.tool == "select_tiles" || e.tileSelection || e.art.step == tile.Side {
		return tile.Side
	}
	return 1
}

func (e *editor) registerCommands() error {
	var definitions []tileCommand
	focused := func() bool {
		return e.state == active && !e.changes.Delivering() && !e.confirmDialog.Open && e.setName == nil && e.removal == nil && !e.docks[e.mode()].resizing
	}
	ready := func() bool { return focused() && !e.gesture.Active() && !e.generation.stroke.Active() }
	add := func(mode tileMode, id string, run func(*editorLayout)) {
		definitions = append(definitions, tileCommand{
			ID: mode.commandID(id),
			Enabled: func() bool {
				return e.mode() == mode && ready() && (mode != tileModeLibrary || len(e.setLibrary.comparison.set.Cells) > 0)
			},
			Run: func(l *editorLayout) error { run(l); return nil },
		})
	}
	for id := range e.module.tools {
		definitions = append(definitions, tileCommand{
			ID:      tileModeEditor.commandID(id),
			Enabled: func() bool { return e.mode() == tileModeEditor && focused() && !e.HasTextFocus() },
			Run: func(*editorLayout) error {
				// Cancelling a drag restores its prior selection. Clear it afterwards
				// so the newly activated tool starts with the whole sheet available.
				e.cancelStroke()
				if e.tool != id || (id != "select" && id != "select_tiles") {
					e.art.clearSelection()
				}
				e.tileSelection = id == "select_tiles"
				e.tool = id
				return nil
			},
		})
	}
	canvasReady := func() bool {
		return e.mode() == tileModeEditor && ready() && !e.HasTextFocus()
	}
	definitions = append(definitions, tileCommand{
		ID:      tileModeEditor.commandID("select_all"),
		Enabled: canvasReady,
		Run: func(*editorLayout) error {
			e.endGroupZoom()
			e.art.selectionSource = selectionSource{wholeSet: true}
			e.art.selection = e.region().bounds()
			e.art.mask = nil
			e.art.step = e.selectAllStep()
			return nil
		},
	})
	for _, id := range []string{"fill", "clear"} {
		definitions = append(definitions, tileCommand{
			ID:      tileModeEditor.commandID(id),
			Enabled: func() bool { return canvasReady() && !e.art.selection.Empty() },
			Run:     func(*editorLayout) error { e.applyPixels(id); return nil },
		})
	}
	for _, id := range []string{"flip_horizontal", "flip_vertical", "rotate_left", "rotate_right", "shift"} {
		add(tileModeEditor, id, func(*editorLayout) { e.applyPixels(id) })
	}
	// Only the sheet canvas owns clipboard operations.
	for _, id := range tileui.Browser.Commands() {
		definitions = append(definitions, tileCommand{
			ID: tileui.Browser.CommandID(id),
			Enabled: func() bool {
				if e.mode() != tileModeEditor || !ready() || e.HasTextFocus() {
					return false
				}
				if id == "paste" {
					return !e.art.selection.Empty() && len(e.clip.data) > 0
				}
				return !e.art.selection.Empty()
			},
			Run: func(*editorLayout) error { e.applyPixels(id); return nil },
		})
	}
	addOverlay := func(mode tileMode, id string, available func(editorLayout) bool, hidden *bool) {
		definitions = append(definitions, tileCommand{
			ID:      mode.commandID(id),
			Enabled: func() bool { return e.mode() == mode && ready() && available(e.layout()) },
			Run: func(*editorLayout) error {
				*hidden = !*hidden
				return nil
			},
		})
	}
	addGuides := func(mode tileMode, guides *sheetGuides) {
		addOverlay(mode, "grid", editorLayout.pixelGridAvailable, &guides.gridHidden)
		addOverlay(mode, "edges", editorLayout.tileBoundariesAvailable, &guides.edgesHidden)
	}
	addGuides(tileModeEditor, &e.sheetGuides)
	addGuides(tileModeLibrary, &e.setLibrary.sheetGuides)
	add(tileModeEditor, "swap", func(*editorLayout) {
		e.selectedColor, e.secondary = e.secondary, e.selectedColor
		e.colors.bank, e.colors.secondaryBank = e.colors.secondaryBank, e.colors.bank
	})

	for _, id := range []string{"stamp", "erase", "pick"} {
		add(tileModeGenerator, id, func(*editorLayout) { e.generation.tool = id })
	}
	for _, id := range []string{"clear", "create"} {
		definitions = append(definitions, tileCommand{
			ID:      tileModeGenerator.commandID(id),
			Enabled: func() bool { return e.mode() == tileModeGenerator && ready() && len(e.generation.draft) > 0 },
			Run: func(*editorLayout) error {
				if id == "create" {
					e.createGenerated()
				} else {
					before := e.generation.draft
					e.generation.draft = nil
					e.generation.fitPreview()
					e.commitDraft(before)
				}
				return nil
			},
		})
	}
	add(tileModeGenerator, "grid", func(*editorLayout) { e.generation.grid = !e.generation.grid })
	add(tileModeGenerator, "fit", func(*editorLayout) { e.generation.fitPreview() })
	add(tileModeLibrary, "fit", func(*editorLayout) { e.setLibrary.previewNavigation = previewNavigation{} })
	add(tileModeEditor, "fit", func(l *editorLayout) { e.zoomCanvas(*l, 0) })
	for _, zoom := range []struct {
		id    string
		delta int
	}{{"minus", -1}, {"plus", 1}} {
		add(tileModeEditor, zoom.id, func(l *editorLayout) { e.zoomCanvas(*l, zoom.delta) })
		add(tileModeGenerator, zoom.id, func(l *editorLayout) { e.generation.zoomPreview(l.panel, e.cursor, zoom.delta) })
		add(tileModeLibrary, zoom.id, func(l *editorLayout) { e.setLibrary.zoomPreview(l.panel, e.cursor, zoom.delta) })
	}
	registry, err := command.New(definitions...)
	if err != nil {
		return err
	}
	ids := make([]string, len(definitions))
	for i, d := range definitions {
		ids[i] = d.ID
	}
	if err := tileui.ValidateHandlers(ids); err != nil {
		return err
	}
	e.commands = registry
	return nil
}

func (e *editor) zoomCanvas(l editorLayout, delta int) {
	viewport := l.panel.Viewport
	anchor := viewport.Min.Add(viewport.Size().Div(2))
	if e.cursor.In(viewport) {
		anchor = e.cursor
	}
	e.zoomAt(l, anchor, delta)
}

func (e *editor) dispatch(id string, l editorLayout) {
	e.execute(e.mode().commandID(id), l)
}

func (e *editor) execute(id string, l editorLayout) {
	if err := e.commands.Execute(id, &l); err != nil && !errors.Is(err, command.ErrDisabled) {
		e.report(err.Error(), true)
	}
}
