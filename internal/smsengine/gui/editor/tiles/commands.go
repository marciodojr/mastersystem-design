package tiles

import (
	"errors"
	"image"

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
	ready := func() bool { return focused() && !e.gesture.Active() }
	add := func(mode tileMode, id string, run func(*editorLayout)) {
		definitions = append(definitions, tileCommand{
			ID:      mode.commandID(id),
			Enabled: func() bool { return e.mode() == mode && ready() },
			Run:     func(l *editorLayout) error { run(l); return nil },
		})
	}
	for id := range e.module.tools {
		definitions = append(definitions, tileCommand{
			ID:      tileModeEditor.commandID(id),
			Enabled: func() bool { return e.mode() == tileModeEditor && focused() && !e.HasTextFocus() },
			Run: func(*editorLayout) error {
				if e.tool != id {
					e.cancelStroke()
				}
				pixelTool := id == "select" || id == "wand"
				if (pixelTool && e.art.step == 8) || (id == "select_tiles" && e.art.step == 1) {
					e.art.selection = image.Rectangle{}
					e.art.mask = nil
					e.art.step = 0
				}
				if pixelTool || id == "select_tiles" {
					e.tileSelection = id == "select_tiles"
				}
				e.tool = id
				e.showRoom = false
				return nil
			},
		})
	}
	canvasReady := func() bool {
		return e.mode() == tileModeEditor && ready() && !e.HasTextFocus() && !e.showRoom
	}
	definitions = append(definitions, tileCommand{
		ID:      tileModeEditor.commandID("select_all"),
		Enabled: canvasReady,
		Run: func(*editorLayout) error {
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
		add(tileModeEditor, id, func(*editorLayout) { e.showRoom = false; e.applyPixels(id) })
	}
	// Only the sheet canvas owns clipboard operations.
	for _, id := range tileui.Browser.Commands() {
		definitions = append(definitions, tileCommand{
			ID: tileui.Browser.CommandID(id),
			Enabled: func() bool {
				if e.mode() != tileModeEditor || !ready() || e.HasTextFocus() {
					return false
				}
				if e.showRoom {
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
	addOverlay := func(id string, available func(editorLayout) bool, hidden *bool) {
		definitions = append(definitions, tileCommand{
			ID:      tileModeEditor.commandID(id),
			Enabled: func() bool { return e.mode() == tileModeEditor && ready() && available(e.layout()) },
			Run: func(*editorLayout) error {
				e.showRoom = false
				*hidden = !*hidden
				return nil
			},
		})
	}
	addOverlay("grid", editorLayout.pixelGridAvailable, &e.gridHidden)
	addOverlay("edges", editorLayout.tileBoundariesAvailable, &e.edgesHidden)
	add(tileModeEditor, "swap", func(*editorLayout) {
		e.selectedColor, e.secondary = e.secondary, e.selectedColor
		e.colors.bank, e.colors.secondaryBank = e.colors.secondaryBank, e.colors.bank
	})

	for _, id := range []string{"room", "single", "repeat", "collection"} {
		add(tileModeGenerator, id, func(*editorLayout) {
			e.generation.view = id
			e.generation.fitPreview()
		})
	}
	add(tileModeGenerator, "grid", func(*editorLayout) { e.generation.grid = !e.generation.grid })
	add(tileModeGenerator, "fit", func(*editorLayout) { e.generation.fitPreview() })
	add(tileModeEditor, "fit", func(l *editorLayout) { e.zoomCanvas(*l, 0) })
	for _, zoom := range []struct {
		id    string
		delta int
	}{{"minus", -1}, {"plus", 1}} {
		add(tileModeEditor, zoom.id, func(l *editorLayout) { e.zoomCanvas(*l, zoom.delta) })
		add(tileModeGenerator, zoom.id, func(l *editorLayout) { e.generation.zoomPreview(l.panel.Viewport, zoom.delta) })
		add(tileModeLibrary, zoom.id, func(*editorLayout) {
			p := &e.setLibrary
			p.scale = min(3, max(-1, p.scale+zoom.delta))
			p.listStart = 0
		})
	}
	add(tileModeLibrary, "sort", func(*editorLayout) {
		e.setLibrary.reverse = !e.setLibrary.reverse
		e.setLibrary.listStart = 0
	})
	add(tileModeLibrary, "list", func(*editorLayout) {
		e.setLibrary.list = !e.setLibrary.list
		e.setLibrary.listStart = 0
	})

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
	if !e.showRoom {
		viewport := l.panel.Viewport
		anchor := viewport.Min.Add(viewport.Size().Div(2))
		if e.cursor.In(viewport) {
			anchor = e.cursor
		}
		e.zoomAt(l, anchor, delta)
	} else if delta == 0 {
		e.roomZoom = 0
		e.previewOffset = image.Point{}
	} else {
		e.roomZoom = max(1, e.roomPreviewZoom(l.panel.Viewport)+delta)
	}
}

func (e *editor) dispatch(id string, l editorLayout) {
	e.execute(e.mode().commandID(id), l)
}

func (e *editor) execute(id string, l editorLayout) {
	if err := e.commands.Execute(id, &l); err != nil && !errors.Is(err, command.ErrDisabled) {
		e.report(err.Error(), true)
	}
}
