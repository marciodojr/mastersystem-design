package tiles

import (
	"image"
	"image/color"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

type tileAction struct {
	id, command, icon, label, name string
	separator                      bool
}

func (e *editor) visitTools(width int, visit func(int, image.Rectangle, bool)) int {
	items := tileActions[e.mode()]
	pinned := len(historyOps)
	return tileToolbar.Rows(width, pinned+len(items), func(i int) bool { return i >= pinned && items[i-pinned].separator }, visit)
}

func (e *editor) actions(l editorLayout, visit func(tileAction, image.Rectangle)) {
	items := tileActions[e.mode()]
	e.visitTools(l.toolbar.Bounds.Dx(), func(i int, r image.Rectangle, sep bool) {
		if i >= len(historyOps) {
			a := items[i-len(historyOps)]
			a.separator = sep
			visit(a, r.Add(l.toolbar.Bounds.Min))
		}
	})
}

// Both toolbars describe the same gesture but bind their own shortcut.
func selectionHint(id string, command interaction.Shortcut) string {
	for _, a := range tileActions[tileModeEditor] {
		if a.id == id {
			label := strings.ReplaceAll(a.label, "{toggle}", interaction.Gesture("tile.toggle_selection").Label())
			return command.Hint(label)
		}
	}
	return command.Hint(id)
}

func (a tileAction) hint() string {
	switch a.id {
	case "edges":
		a.label = strings.ReplaceAll(a.label, "{zoom}", strconv.Itoa(tileBoundaryMinZoom))
	case "grid":
		a.label = strings.ReplaceAll(a.label, "{zoom}", strconv.Itoa(pixelGridMinZoom))
	}
	switch a.id {
	case "select", "select_tiles":
		return selectionHint(a.id, interaction.Shortcut(a.command))
	case "minus":
		return interaction.Shortcut("tile.zoom_out").Hint(a.label)
	case "plus":
		return interaction.Shortcut("tile.zoom_in").Hint(a.label)
	}
	return interaction.Shortcut(a.command).Hint(a.label)
}

func (a artwork) fillHint() string {
	if a.selection.Empty() {
		return tileLabels["fill_select"]
	}
	count := len(a.mask)
	if a.mask == nil {
		size := a.selection.Size().Div(max(1, a.step))
		count = size.X * size.Y
	}
	var target string
	switch {
	case a.step == tile.Side:
		target = tileCountLabel(count)
	case count == 1:
		target = tileLabels["one_pixel"]
	default:
		target = strings.ReplaceAll(tileLabels["many_pixels"], "{count}", strconv.Itoa(count))
	}
	return strings.ReplaceAll(tileLabels["fill_count"], "{target}", target)
}

func (e *editor) toolbarHint(a tileAction, l editorLayout) string {
	if e.mode() == tileModeLibrary && len(e.setLibrary.comparison.set.Cells) == 0 {
		title, _, _ := strings.Cut(a.label, " · ")
		return title + " · " + tileLabels["library_select"]
	}
	if a.command == tileModeEditor.commandID("line") {
		a.label = strings.ReplaceAll(a.label, "{size}", strconv.Itoa(max(1, e.brushSize)))
	}
	if a.command == tileModeEditor.commandID("pick") && !e.art.selection.Empty() {
		a.label = tileLabels["pick_selection"]
	}
	if a.command == tileModeEditor.commandID("fill") {
		if e.Events.Shift && !e.art.selection.Empty() {
			// G is the solid-fill shortcut, not the outline gesture.
			return tileLabels["fill_outline"]
		}
		a.label = e.art.fillHint()
	}
	switch a.command {
	case tileModeEditor.commandID("rotate_left"), tileModeEditor.commandID("rotate_right"):
		switch {
		case !e.region().canRotate():
			a.label = tileLabels[a.id+"_gap"]
		case !e.art.selection.Empty():
			a.label = tileLabels[a.id+"_selection"]
		default:
			a.label = tileLabels[a.id+"_sheet"]
		}
	case tileModeEditor.commandID("flip_horizontal"), tileModeEditor.commandID("flip_vertical"), tileModeEditor.commandID("shift"):
		switch {
		case e.art.mask != nil:
			a.label = tileLabels[a.id+"_gap"]
		case !e.art.selection.Empty():
			a.label = tileLabels[a.id+"_selection"]
		case e.sheet != nil:
			a.label = tileLabels[a.id+"_sheet"]
		}
	}
	if a.command == tileModeEditor.commandID("fit") && e.sheet != nil {
		size, view := e.region().bounds().Size(), l.panel.Viewport.Size()
		if size.X > view.X || size.Y > view.Y {
			a.label = strings.ReplaceAll(tileLabels["fit_pan"], "{pan}", interaction.Gesture("canvas.pan").Label())
		}
	}
	return a.hint()
}

func (e *editor) drawToolbar(s *ebiten.Image, l editorLayout) {
	e.actions(l, func(a tileAction, r image.Rectangle) {
		if a.separator {
			rect(s, box(r.Min.X-(tileToolbar.Separator+tileToolbar.Gap)/2, r.Min.Y+3, 1, r.Dy()-6), theme.Border)
		}
		selected := a.id == e.tool
		switch e.mode() {
		case tileModeEditor, tileModeLibrary:
			guides := e.sheetGuides
			if e.mode() == tileModeLibrary {
				guides = e.setLibrary.sheetGuides
			}
			selected = selected || a.id == "grid" && !guides.gridHidden || a.id == "edges" && !guides.edgesHidden
		case tileModeGenerator:
			selected = a.id == e.generation.tool || a.id == "grid" && e.generation.grid
		}
		state := ui.ButtonDefault
		if (e.mode() != tileModeEditor || a.id == "grid" || a.id == "edges" || a.id == "fill") && !e.commands.Enabled(a.command) {
			state = ui.ButtonDisabled
		} else if selected {
			state = ui.ButtonSelected
		} else if e.cursor.In(r) {
			state = ui.ButtonHovered
		}
		if a.icon == "Delete" {
			theme.DrawActionFormat(s, e.face, r, ui.IconOnly, a.name, a.icon, state)
			ui.Hint(s, r, e.toolbarHint(a, l))
			return
		}
		format := tileToolbar.Format
		theme.DrawToolbarButton(s, e.face, r, format, a.name, state, func(x, y float32, tint color.Color) {
			drawToolIcon(s, a.icon, x, y, tint)
		})
		if ui.Hovered(s, r) {
			ui.Hint(s, r, e.toolbarHint(a, l))
		}
	})
}

var importIcons = map[string]string{
	"line": "Line", "wand": "Wand", "selectPixels": "PixelSelection", "selectTiles": "TileSelection", "fillSelection": "FillSelection",
	"base": "Room", "scenery": "Set", "apply": "Check",
	"full": "Sel", "cancel": "Clear", "useCrop": "Check",
	"pencil": "Pencil", "pick": "Pick", "erase": "Erase", "reset": "Clear",
	"crop": "Crop", "uncrop": "Sel", "lines": "Grid", "origins": "Transparency", "smaller": "-", "fit": "Fit", "larger": "+",
}

// DrawImportTool renders the import toolbar using Tiles glyphs.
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
	case "undo", "redo":
		ui.Hint(screen, r, interaction.Shortcut(id).Hint(label))
	case "line", "wand", "erase":
		ui.Hint(screen, r, interaction.Shortcut("tile.import."+id).Hint(label))
	case "fillSelection":
		ui.Hint(screen, r, interaction.Shortcut("tile.import.fill").Hint(label))
	case "selectPixels":
		ui.Hint(screen, r, selectionHint("select", "tile.import.select"))
	case "selectTiles":
		ui.Hint(screen, r, selectionHint("select_tiles", "tile.import.select_tiles"))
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
	case "Line":
		stroke(0, 18, 18, 0)
	case "Stamp":
		stroke(2, 17, 16, 17)
		vector.StrokeRect(s, x+2, y+11, 14, 3, 1.7, tint, true)
		vector.StrokeCircle(s, x+9, y+4, 3, 1.7, tint, true)
		stroke(8, 7, 6, 11)
		stroke(10, 7, 12, 11)
	case "Check":
		stroke(1, 9, 7, 15)
		stroke(6, 15, 17, 3)
	case "Clear":
		stroke(2, 2, 16, 16)
		stroke(2, 16, 16, 2)
	case "Wand":
		stroke(1, 17, 12, 6)
		stroke(10, 0, 10, 4)
		stroke(8, 2, 12, 2)
		stroke(16, 6, 16, 12)
		stroke(13, 9, 18, 9)
		stroke(4, 5, 4, 9)
		stroke(2, 7, 6, 7)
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
	case "Sel", "PixelSelection", "TileSelection":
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
		e.actions(l, func(a tileAction, r image.Rectangle) {
			if e.cursor.In(r) {
				hit = a
			}
		})
		if hit.id != "" {
			e.execute(hit.command, l)
			return true
		}
	}
	if e.Events.MouseHeld() {
		return false
	}
	return e.toolbarShortcut(l, e.Events.Pressed)
}

func (e *editor) toolbarShortcut(l editorLayout, pressed func(interaction.Shortcut) bool) bool {
	if e.HasTextFocus() || e.confirmDialog.Open {
		return false
	}
	if e.mode() == tileModeEditor {
		if pressed("confirm") && e.commands.Enabled("tile.editor.fill") {
			e.execute("tile.editor.fill", l)
			return true
		}
		for _, cmd := range []string{"tile.editor.swap", "tile.editor.select_all", "tile.editor.clear"} {
			if pressed(interaction.Shortcut(cmd)) && e.commands.Enabled(cmd) {
				e.execute(cmd, l)
				return true
			}
		}
		for _, op := range browserOps {
			cmd := "tile.browser." + op.id
			if pressed(interaction.Shortcut(cmd)) {
				if !e.gesture.Active() {
					switch {
					case op.id == "copy" && e.art.selection.Empty():
						e.report(tileLabels["copy_select"], false)
						return true
					case op.id == "paste" && len(e.clip.data) == 0:
						e.report(tileLabels["paste_empty"], false)
						return true
					case op.id == "paste" && e.art.selection.Empty():
						e.report(tileLabels["paste_select"], false)
						return true
					}
				}
				e.execute(cmd, l)
				return true
			}
		}
	}
	if e.mode() == tileModeGenerator && pressed("tile.generator.create") {
		e.dispatch("create", l)
		return true
	}
	// Let the shared card browser handle zoom around the hovered card.
	if e.mode() == tileModeLibrary && e.cursor.In(l.browser) && (pressed("tile.zoom_in") || pressed("tile.zoom_out")) {
		return false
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
