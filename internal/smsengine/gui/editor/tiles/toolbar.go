package tiles

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

type tileAction struct {
	id, command, icon, label, name string
	separator                      bool
}

func (e *editor) visitTools(toolbar ui.EditorToolbar, open bool, visit func(int, image.Rectangle, bool)) {
	items := tileActions[e.mode()]
	tileToolbar.Visit(toolbar, len(historyOps), 0, e.size.Y, len(items), open, func(i int) bool { return items[i].separator }, visit)
}

func (e *editor) actions(l editorLayout, visit func(tileAction, image.Rectangle, bool)) {
	items := tileActions[e.mode()]
	e.visitTools(l.toolbar, e.overflow, func(i int, r image.Rectangle, menu bool) {
		if i < 0 {
			visit(tileAction{id: "more", icon: "more", name: tileLabels["more_name"], label: tileLabels["more"]}, r, false)
		} else if i >= len(historyOps) {
			visit(items[i-len(historyOps)], r, menu)
		}
	})
}

func (a tileAction) hint() string {
	switch a.id {
	case "minus":
		return interaction.Shortcut("tile.zoom_out").Hint(a.label)
	case "plus":
		return interaction.Shortcut("tile.zoom_in").Hint(a.label)
	}
	return interaction.Shortcut(a.command).Hint(a.label)
}

func (e *editor) drawToolbar(s *ebiten.Image, l editorLayout) {
	e.actions(l, func(a tileAction, r image.Rectangle, menu bool) {
		if a.separator && !menu {
			rect(s, box(r.Min.X-(tileToolbar.Separator+tileToolbar.Gap)/2, r.Min.Y+3, 1, r.Dy()-6), theme.Border)
		}
		selected := a.id == e.tool || a.id == "more" && e.overflow
		switch e.mode() {
		case tileModeEditor:
			selected = selected || a.id == "grid" && !e.gridHidden || a.id == "edges" && !e.edgesHidden
		case tileModeGenerator:
			selected = selected || a.id == e.generation.view || a.id == "grid" && e.generation.grid
		case tileModeLibrary:
			selected = selected || a.id == "list" && e.setLibrary.list || a.id == "sort" && e.setLibrary.reverse
		}
		if menu {
			e.button(s, r, a.hint(), selected)
			return
		}
		state := ui.ButtonDefault
		if selected {
			state = ui.ButtonSelected
		} else if e.cursor.In(r) {
			state = ui.ButtonHovered
		}
		format := tileToolbar.Format
		theme.DrawToolbarButton(s, e.face, r, format, a.name, state, func(x, y float32, tint color.Color) {
			drawToolIcon(s, a.icon, x, y, tint)
		})
		if ui.Hovered(s, r) {
			ui.Hint(s, r, a.hint())
		}
	})
}

var importIcons = map[string]string{
	"selectPixels": "PixelSelection", "selectTiles": "TileSelection", "fillSelection": "FillSelection", "eraseSelection": "EraseSelection",
	"skipBlank": "Sel", "base": "Room", "scenery": "Set", "apply": "Check",
	"full": "Sel", "cancel": "Clear", "useCrop": "Check",
	"pencil": "Pencil", "pick": "Pick", "erase": "Erase", "reset": "Clear",
	"crop": "Crop", "uncrop": "Sel", "lines": "Grid", "origins": "Transparency", "smaller": "-", "fit": "Fit", "larger": "+",
}

// DrawImportTool shares Tiles glyphs across the import and placement toolbars.
func (v *View) DrawImportTool(screen *ebiten.Image, r image.Rectangle, format ui.ButtonFormat, id string, state ui.ButtonState) {
	label := ImportLabel(id)
	if id == "undo" || id == "redo" {
		theme.DrawHistoryButton(screen, v.face, r, format, label, id == "redo", state)
	} else {
		icon := importIcons[id]
		theme.DrawToolbarButton(screen, v.face, r, format, label, state, func(x, y float32, tint color.Color) { drawToolIcon(screen, icon, x, y, tint) })
	}
	if !ui.Hovered(screen, r) {
		return
	}
	switch id {
	case "skipBlank":
		ui.Hint(screen, r, ImportHint(id))
	case "undo", "redo":
		ui.Hint(screen, r, interaction.Shortcut(id).Hint(label))
	case "selectPixels":
		ui.Hint(screen, r, interaction.Shortcut("tile.import.select").Hint(label))
	case "selectTiles":
		ui.Hint(screen, r, interaction.Shortcut("tile.import.select_tiles").Hint(label))
	}
}

func drawToolIcon(s *ebiten.Image, icon string, cx, cy float32, tint color.Color) {
	if transform, ok := tileTransforms[icon]; ok {
		tilepreview.DrawTransformIcon(s, cx, cy, transform, tint)
		return
	}
	x, y := cx-ui.ButtonIconSize/2, cy-ui.ButtonIconSize/2
	stroke := func(a, b, c, d float32) { vector.StrokeLine(s, x+a, y+b, x+c, y+d, 2, tint, true) }
	switch icon {
	case "more":
		for i := range 3 {
			vector.FillCircle(s, x+3+float32(i)*6, y+9, 1.6, tint, true)
		}
	case "+", "-":
		stroke(2, 9, 16, 9)
		if icon == "+" {
			stroke(9, 2, 9, 16)
		}
	case "Fit":
		for _, i := range []float32{0, 18} {
			for _, j := range []float32{0, 18} {
				stroke(i, j, i+(9-i)*.6, j)
				stroke(i, j, i, j+(9-j)*.6)
			}
		}
	case "Transparency":
		vector.StrokeRect(s, x+1, y+1, 16, 16, 1.5, tint, true)
		vector.FillRect(s, x+1, y+1, 8, 8, tint, false)
		vector.FillRect(s, x+9, y+9, 8, 8, tint, false)
	case "Crop":
		stroke(4, 0, 4, 14)
		stroke(4, 14, 18, 14)
		stroke(0, 4, 14, 4)
		stroke(14, 4, 14, 18)
	case "Room":
		stroke(0, 9, 9, 1)
		stroke(9, 1, 18, 9)
		stroke(3, 6, 3, 17)
		stroke(15, 6, 15, 17)
		stroke(3, 17, 15, 17)
	case "Sort":
		stroke(4, 1, 4, 17)
		stroke(0, 13, 4, 17)
		stroke(8, 13, 4, 17)
		for i := range 3 {
			v := float32(i)
			stroke(9, 3+5*v, 18-3*v, 3+5*v)
		}
	case "View":
		for i := range 3 {
			row := float32(3 + 6*i)
			stroke(0, row, 3, row)
			stroke(6, row, 18, row)
		}
	case "Set":
		vector.StrokeRect(s, x, y, 13, 13, 2, tint, true)
		stroke(5, 17, 17, 17)
		stroke(17, 17, 17, 5)
	case "Pencil", "Pick":
		stroke(0, 18, 2, 12)
		stroke(2, 12, 14, 0)
		stroke(14, 0, 18, 4)
		stroke(18, 4, 6, 16)
		stroke(6, 16, 0, 18)
		stroke(10, 4, 14, 8)
		if icon == "Pick" {
			stroke(6, 1, 17, 12)
		}
	case "Erase":
		stroke(0, 12, 11, 1)
		stroke(11, 1, 18, 8)
		stroke(18, 8, 9, 17)
		stroke(5, 17, 18, 17)
		stroke(5, 17, 0, 12)
		stroke(6, 6, 13, 13)
	case "Fill":
		stroke(0, 10, 8, 2)
		stroke(8, 2, 16, 10)
		stroke(16, 10, 8, 18)
		stroke(8, 18, 0, 10)
		stroke(0, 10, 16, 10)
		stroke(1, 0, 9, 8)
		stroke(18, 13, 18, 18)
	case "Line":
		stroke(0, 18, 18, 0)
	case "Check":
		stroke(1, 9, 7, 15)
		stroke(6, 15, 17, 3)
	case "Clear":
		stroke(2, 2, 16, 16)
		stroke(2, 16, 16, 2)
	case "Solid":
		vector.FillRect(s, x, y, 18, 18, tint, false)
	case "FillSelection":
		stroke(8, 1, 16, 9)
		stroke(16, 9, 9, 16)
		stroke(9, 16, 1, 8)
		stroke(1, 8, 8, 1)
		stroke(4, 1, 10, 7)
		stroke(2, 9, 15, 9)
		stroke(5, 11, 13, 11)
		stroke(7, 13, 11, 13)
		vector.FillCircle(s, x+16, y+15, 2, tint, true)
	case "Sel", "PixelSelection", "TileSelection", "EraseSelection":
		if icon == "EraseSelection" {
			stroke(5, 5, 13, 13)
			stroke(5, 13, 13, 5)
		}
		if icon == "PixelSelection" {
			vector.FillRect(s, x+6, y+6, 6, 6, tint, false)
		}
		if icon == "TileSelection" {
			stroke(9, 2, 9, 16)
			stroke(2, 9, 16, 9)
		}
		for i := float32(0); i < 18; i += 7 {
			stroke(i, 0, i+4, 0)
			stroke(i, 18, i+4, 18)
			stroke(0, i, 0, i+4)
			stroke(18, i, 18, i+4)
		}
	case "Shift", "Swap":
		stroke(0, 5, 18, 5)
		stroke(13, 0, 18, 5)
		stroke(18, 5, 13, 10)
		if icon == "Swap" {
			stroke(18, 13, 0, 13)
			stroke(5, 8, 0, 13)
			stroke(0, 13, 5, 18)
		}
	default:
		vector.StrokeRect(s, x, y, 18, 18, 2, tint, true)
		if icon == "Grid" || icon == "Tiles" || icon == "Tiled" {
			step := float32(6)
			if icon == "Tiles" || icon == "Tiled" {
				step = 9
			}
			for i := step; i < 18; i += step {
				stroke(i, 0, i, 18)
				stroke(0, i, 18, i)
			}
		}
	}
}

func (e *editor) toolbarInput(l editorLayout, clicked bool) bool {
	if clicked {
		var hit tileAction
		e.actions(l, func(a tileAction, r image.Rectangle, menu bool) {
			if e.cursor.In(r) {
				hit = a
			}
		})
		if hit.id != "" || e.overflow {
			e.overflow = hit.id == "more" && !e.overflow
			if hit.id != "" && hit.id != "more" {
				e.execute(hit.command, l)
			}
			return true
		}
	}
	if e.overflow {
		if e.Events.Pressed("cancel") {
			e.overflow = false
		}
		return true
	}
	if e.Events.MouseHeld() {
		return false
	}
	return e.toolbarShortcut(l, e.Events.Pressed)
}

func (e *editor) toolbarShortcut(l editorLayout, pressed func(interaction.Shortcut) bool) bool {
	if e.HasTextFocus() || e.confirmDialog.Open || e.overflow {
		return false
	}
	if e.mode() == tileModeEditor {
		for _, op := range browserOps {
			cmd := "tile.browser." + op.id
			if pressed(interaction.Shortcut(cmd)) {
				e.execute(cmd, l)
				return true
			}
		}
	}
	if pressed("tile.zoom_in") {
		e.dispatch("plus", l)
		return true
	}
	if pressed("tile.zoom_out") {
		e.dispatch("minus", l)
		return true
	}
	return e.actionShortcut(l, pressed)
}

func (e *editor) actionShortcut(l editorLayout, pressed func(interaction.Shortcut) bool) bool {
	for _, a := range tileActions[e.mode()] {
		if pressed(interaction.Shortcut(a.command)) && e.commands.Enabled(a.command) {
			e.execute(a.command, l)
			return true
		}
	}
	return false
}
