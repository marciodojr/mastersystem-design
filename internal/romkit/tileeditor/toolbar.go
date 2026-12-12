package tileeditor

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

type tileAction struct {
	id, icon, label, key, name string
	separator                  bool
}

func modifier() bool {
	return ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)
}

func mouseHeld() bool {
	return ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight)
}

// StartsEdit tells both history owners when to checkpoint before dispatch.
func StartsEdit() bool {
	return inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) || len(inpututil.AppendJustPressedKeys(nil)) > 0
}

func (e *editor) toolbarConfig() ui.CompactToolbar {
	bar := tileToolbar
	if e.embedded {
		bar.Format = ui.IconOnly
	}
	return bar
}

func (e *editor) visitTools(toolbar ui.EditorToolbar, open bool, visit func(int, image.Rectangle, bool)) {
	trailing := 0
	if !e.embedded {
		trailing = len(projectOps)
	}
	items := tileActions[e.mode()]
	e.toolbarConfig().Visit(toolbar, len(historyOps), trailing, e.size.Y, len(items), open, func(i int) bool { return items[i].separator }, visit)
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
	if a.key != "" {
		return a.label + "  [" + a.key + "]"
	}
	if a.id == "minus" {
		return a.label + "  [-]"
	}
	if a.id == "plus" {
		return a.label + "  [+]"
	}
	return a.label
}

func (e *editor) drawToolbar(s *ebiten.Image, l editorLayout) {
	v := &View{e}
	for i := range 2 {
		label := v.HistoryLabel(i == 1)
		r := v.HistoryButton(i)
		if !e.embedded {
			state := ui.ButtonDefault
			if i == 0 && len(e.history.undo) == 0 || i == 1 && len(e.history.redo) == 0 {
				state = ui.ButtonDisabled
			} else if e.cursor.In(r) {
				state = ui.ButtonHovered
			}
			theme.DrawHistoryButton(s, e.face, r, e.toolbarConfig().Format, label, i == 1, state)
		}
		if e.cursor.In(r) {
			e.tip = label + [...]string{"  [Ctrl+Z]", "  [Ctrl+Y]"}[i]
		}
	}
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
		format := e.toolbarConfig().Format
		theme.DrawToolbarButton(s, e.face, r, format, a.name, state, func(x, y float32, tint color.Color) {
			drawToolIcon(s, a.icon, x, y, tint)
		})
		if e.cursor.In(r) && !menu {
			e.tip = a.hint()
		}
	})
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
	case "Clear":
		stroke(2, 2, 16, 16)
		stroke(2, 16, 16, 2)
	case "Solid":
		vector.FillRect(s, x, y, 18, 18, tint, false)
	case "Sel":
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

func (e *editor) drawTip(s *ebiten.Image) {
	if e.tip == "" || e.overflow || e.browser.menu != "" || e.tileFilter.Open {
		return
	}
	w := min(e.size.X, 18+len(e.tip)*9)
	y := e.cursor.Y + 24
	if y+30 > e.size.Y {
		y = e.cursor.Y - 36
	}
	r := box(min(e.cursor.X, e.size.X-w), y, w, 28)
	rect(s, r, theme.Canvas)
	border(s, r, 1, theme.Border)
	e.caption(s, r.Inset(4), e.tip)
}

func (e *editor) toolbarInput(l editorLayout, clicked bool) bool {
	key := inpututil.IsKeyJustPressed
	if clicked {
		if !e.embedded {
			for i := range 2 {
				if e.cursor.In((&View{e}).HistoryButton(i)) {
					e.undoEdit(i == 1)
					return true
				}
			}
		}
		hit := ""
		e.actions(l, func(a tileAction, r image.Rectangle, menu bool) {
			if e.cursor.In(r) {
				hit = a.id
			}
		})
		if hit != "" || e.overflow {
			e.overflow = hit == "more" && !e.overflow
			if hit != "" && hit != "more" {
				e.dispatch(hit, l)
			}
			return true
		}
	}
	if e.overflow {
		if key(ebiten.KeyEscape) {
			e.overflow = false
		}
		return true
	}
	if e.HasTextFocus() || mouseHeld() {
		return false
	}
	if modifier() {
		if !e.embedded && (key(ebiten.KeyZ) || key(ebiten.KeyY)) {
			e.undoEdit(key(ebiten.KeyY) || ebiten.IsKeyPressed(ebiten.KeyShift))
			return true
		}
		if e.mode() == tileModeEditor {
			for i, k := range []ebiten.Key{ebiten.KeyC, ebiten.KeyV, ebiten.KeyD} {
				if key(k) {
					e.tileOp([]string{"copy", "paste", "duplicate"}[i])
					return true
				}
			}
		}
		return false
	}
	if key(ebiten.KeyEqual) || key(ebiten.KeyNumpadAdd) {
		e.dispatch("plus", l)
		return true
	}
	if key(ebiten.KeyMinus) || key(ebiten.KeyNumpadSubtract) {
		e.dispatch("minus", l)
		return true
	}
	for _, a := range tileActions[e.mode()] {
		if a.key == "" {
			continue
		}
		k := ebiten.KeyDelete
		if a.key != "Delete" {
			k = ebiten.KeyA + ebiten.Key(a.key[0]-'A')
		}
		if key(k) {
			e.dispatch(a.id, l)
			return true
		}
	}
	return false
}

func (e *editor) dispatch(id string, l editorLayout) {
	delta := 0
	if id == "minus" {
		delta = -1
	} else if id == "plus" {
		delta = 1
	}
	switch e.mode() {
	case tileModeLibrary:
		p := &e.setLibrary
		switch id {
		case "sort":
			p.reverse = !p.reverse
		case "list":
			p.list = !p.list
		default:
			p.scale = min(3, max(-1, p.scale+delta))
		}
		p.listStart = 0
	case tileModeGenerator:
		e.generatorAction(id, delta, l)
	default:
		switch id {
		case "grid":
			e.showRoom = false
			e.gridHidden = !e.gridHidden
		case "edges":
			e.showRoom = false
			e.edgesHidden = !e.edgesHidden
		case "swap":
			e.selectedColor, e.secondary = e.secondary, e.selectedColor
		case "minus", "plus", "fit":
			if e.showRoom {
				e.roomZoom = max(1, e.roomPreviewZoom(l.panel.Viewport)+delta)
				if delta == 0 {
					e.roomZoom = 0
					e.previewOffset = image.Point{}
				}
			} else {
				e.zoomAt(l, l.panel.Viewport.Min.Add(l.panel.Viewport.Size().Div(2)), delta)
			}
		case "pencil", "erase", "pick", "fill", "line", "rect", "solid", "select":
			e.tool = id
			e.showRoom = false
		default:
			e.showRoom = false
			e.applyPixels(id)
		}
	}
}
