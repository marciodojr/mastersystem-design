package tiles

import (
	"fmt"
	"image"
	"image/color"
	"math/rand/v2"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetgen"
)

type generatorInspector struct {
	expansionStack
	menuID string
	menu   ui.Dropdown
}

type generationLayout struct {
	expansionLayout
	categories, kind, piece, seed, count, views, sample, ground image.Rectangle
}

func (p *generatorPanel) layoutInspector(r image.Rectangle) generationLayout {
	const gap = ui.PanelButtonGap
	const h = ui.PanelButtonHeight
	const control = ui.DropdownTriggerHeight
	g := &p.inspector
	heights := [3]int{h + gap + control, control + gap + h, h + gap + 84}
	if p.role == 0 {
		heights[0] += gap + control
	}
	compact, shrink := -1, 0
	if r.Dy() < 440 {
		compact = 2
	} else if p.role == 0 && p.picked == nil {
		// Preserve the sample ground selector when the preview has to shrink.
		shrink = 84 - 48
	}
	l := generationLayout{expansionLayout: g.layout(r, heights, compact, shrink)}
	a, b, c := l.panels[0].Content, l.panels[1].Content, l.panels[2].Content
	if !a.Empty() {
		l.categories = box(a.Min.X, a.Min.Y, a.Dx(), h)
		l.kind = box(a.Min.X, l.categories.Max.Y+gap, a.Dx(), control)
		if p.role == 0 {
			l.piece = l.kind.Add(image.Pt(0, control+gap))
		}
	}
	if !b.Empty() {
		l.seed = box(b.Min.X, b.Min.Y, b.Dx(), control)
		l.count = box(b.Min.X, l.seed.Max.Y+gap, b.Dx(), h)
	}
	if !c.Empty() {
		l.views = box(c.Min.X, c.Min.Y, c.Dx(), h)
		l.sample = box(c.Min.X, l.views.Max.Y+gap, c.Dx(), c.Max.Y-l.views.Max.Y-gap)
		if p.view == "scene" && (p.role != 0 || p.picked != nil) {
			l.ground = box(c.Max.X-112, l.sample.Min.Y+32, 112, control)
			l.sample.Max.X = l.ground.Min.X - gap
		}
	}
	return l
}

func splitRow(r image.Rectangle, i, n int) image.Rectangle {
	const gap = ui.ButtonMargin
	w := r.Dx() + gap
	return image.Rect(r.Min.X+i*w/n, r.Min.Y, r.Min.X+(i+1)*w/n-gap, r.Max.Y)
}

func fieldBounds(r image.Rectangle) image.Rectangle {
	r.Min.X += 68
	return r
}
func seedBounds(r image.Rectangle) image.Rectangle {
	b := fieldBounds(r)
	b.Max.X -= 2 * (ui.IconOnlyButtonSize + ui.ButtonMargin)
	return b
}

func (p *generatorPanel) options(id string) ([]string, int) {
	switch id {
	case "piece":
		names := make([]string, len(pieceKeys))
		for i, k := range pieceKeys {
			names[i] = tileLabels[k]
		}
		return names, p.piece
	case "ground":
		return terrainMaterials, p.material
	default:
		return assetgen.VisualTypes(visualRoles[p.role]), p.assetType
	}
}

func (e *editor) generatorMenu(clicked bool) {
	p := &e.generation
	g := &p.inspector
	if e.Events.Pressed("cancel") || e.Events.Right.Clicked {
		g.menuID = ""
		return
	}
	if !clicked {
		return
	}
	id := g.menuID
	g.menuID = ""
	options, active := p.options(id)
	choice := g.menu.RowAt(e.cursor, len(options))
	if choice < 0 || choice == active {
		return
	}
	switch id {
	case "piece":
		p.piece = choice
		p.selectVariation(0, false)
	case "ground":
		// Ground only affects scene inspection. Keep the selected stamp and draft.
		ground, err := assetgen.Terrain(terrainMaterials[choice], p.groundSeed, 1)
		if err != nil {
			e.report(err.Error(), true)
			return
		}
		p.material, p.ground = choice, ground[0]
	default:
		e.generateVisual(p.role, choice, p.material, p.seed)
	}
}

func (e *editor) drawGenerationInspector(s *ebiten.Image, l editorLayout) {
	e.generationPanel(s, l, false)
}

func (e *editor) generationPanel(s *ebiten.Image, l editorLayout, click bool) bool {
	p := &e.generation
	g := &p.inspector
	a := p.layoutInspector(l.inspector)
	s, consumed := e.stackInput(s, l.inspector, &g.expansionStack, a.expansionLayout, click)
	if consumed {
		return true
	}
	in := e.cursor.In(l.inspector)
	hit := func(r image.Rectangle) bool { return click && e.cursor.In(a.clip) && e.cursor.In(r) }
	if click && p.typing && !hit(seedBounds(a.seed)) {
		p.blur()
	}
	for i, key := range []string{"gen_tile", "variations", "gen_preview"} {
		panel := a.panels[i]
		if hit(panel.Header) {
			closed := !panel.Body.Empty()
			g.closed[i] = &closed
			next := p.layoutInspector(l.inspector)
			if !closed {
				g.scroll += max(0, next.panels[i].Body.Max.Y-next.clip.Max.Y)
			}
			return true
		}
		if s != nil {
			theme.DrawExpansion(s, e.face, panel, tileLabels[key])
		}
	}
	text := func(r image.Rectangle, label string) {
		if s != nil && r.Overlaps(a.clip) {
			theme.DrawCaption(s, e.face, r, label)
		}
	}
	button := func(r image.Rectangle, label, hint string, on, enabled bool) bool {
		if s != nil && r.Overlaps(a.clip) {
			state := ui.SelectionState(on, e.cursor.In(r))
			if !enabled {
				state = ui.ButtonDisabled
			}
			theme.DrawCenteredButton(s, e.face, r, label, state, 1)
			ui.Hint(s, r, hint)
		}
		return enabled && hit(r)
	}
	dropdown := func(id string, b image.Rectangle, hint string) bool {
		opts, i := p.options(id)
		menu := ui.NewDropdown(b)
		if s != nil && b.Overlaps(a.clip) {
			theme.DrawDropdown(s, e.face, menu, opts[i], g.menuID == id)
			ui.Hint(s, b, hint)
		}
		if !hit(b) {
			return false
		}
		if b.Max.Y+len(opts)*ui.DropdownRowHeight > e.size.Y {
			menu = menu.Above()
		}
		g.menuID, g.menu = id, menu
		return true
	}
	if !a.categories.Empty() {
		for i, key := range []string{"terrain", "props", "pickups", "hazards"} {
			if button(splitRow(a.categories, i, 4), tileLabels[key], "Generate "+tileLabels[key], p.role == i, true) {
				if p.role != i {
					e.generateVisual(i, 0, p.material, p.seed)
				}
				return true
			}
		}
		text(a.kind, tileLabels[[]string{"material", "prop", "pickup", "hazard"}[p.role]])
		if dropdown("kind", fieldBounds(a.kind), "Choose the artwork to generate") {
			return true
		}
		if !a.piece.Empty() {
			text(a.piece, tileLabels["piece"])
			if dropdown("piece", fieldBounds(a.piece), "Choose one terrain tile or all five pieces") {
				return true
			}
		}
	}
	if !a.seed.Empty() {
		text(a.seed, tileLabels["seed"])
		if e.generatorSeed(s, a, click && in) {
			return true
		}
		text(a.count, tileLabels["count"])
		for i, item := range countsOps {
			n := map[string]int{"two": 2, "four": 4, "eight": 8}[item.id]
			if button(splitRow(fieldBounds(a.count), i, 3), item.label, "Show "+item.label+" variations", n == p.count, !p.fixed()) {
				if n != p.count {
					p.count = n
					e.generateVisual(p.role, p.assetType, p.material, p.seed)
				}
				return true
			}
		}
	}
	if !a.views.Empty() {
		for i, id := range []string{"single", "repeat", "scene"} {
			op := generatorOps[generatorOps.index(id)]
			if id == "single" && p.piece == 5 && p.picked == nil {
				op = generatorOps[generatorOps.index("strip")]
			}
			if button(splitRow(a.views, i, 3), op.label, op.hint, p.view == id, true) {
				p.view = id
				return true
			}
		}
		if s != nil && a.sample.Overlaps(a.clip) {
			p.drawSample(s, a.sample)
		}
		if !a.ground.Empty() {
			text(a.ground.Add(image.Pt(0, -30)), tileLabels["ground"])
			if dropdown("ground", a.ground, "Change only the sample ground") {
				return true
			}
		}
	}
	return in
}

func (e *editor) generatorSeed(s *ebiten.Image, a generationLayout, clicked bool) bool {
	p := &e.generation
	field := seedBounds(a.seed)
	if s != nil {
		theme.DrawTextInput(s, e.face, field, p.field, p.seedText, tileLabels["seed"], !p.locked)
		ui.Hint(s, field, "Press Enter to generate from this seed · Escape restores it")
	} else if !p.locked {
		var captured bool
		p.seedText, captured = ui.EditTextInput(e.face, &p.field, e.Events, field, e.cursor, clicked && e.cursor.In(a.clip), p.seedText, 21, func(r rune) bool { return r >= '0' && r <= '9' })
		p.typing = captured
		if captured {
			if e.Events.Pressed("cancel") {
				p.blur()
			} else if e.Events.Pressed("confirm") {
				seed, err := strconv.ParseUint(p.seedText, 10, 64)
				if err != nil {
					p.blur()
					e.report("Enter a seed from 0 through 18446744073709551615.", true)
				} else {
					e.generateVisual(p.role, p.assetType, p.material, seed)
				}
			}
			return true
		}
	}
	for i, item := range seedOps {
		b := box(field.Max.X+ui.ButtonMargin+i*(ui.IconOnlyButtonSize+ui.ButtonMargin), field.Min.Y, ui.IconOnlyButtonSize, ui.IconOnlyButtonSize)
		lock := item.id == "lock"
		enabled := lock || !p.locked && !p.fixed()
		if s != nil {
			state := ui.SelectionState(lock && p.locked, e.cursor.In(b))
			if !enabled {
				state = ui.ButtonDisabled
			}
			theme.DrawToolbarButton(s, e.face, b, ui.IconOnly, item.label, state, func(x, y float32, c color.Color) { drawSeedIcon(s, x, y, c, lock) })
			ui.Hint(s, b, item.hint)
		} else if enabled && clicked && e.cursor.In(b.Intersect(a.clip)) {
			if lock {
				p.locked = !p.locked
			} else {
				seed := rand.Uint64()
				if seed == p.seed {
					seed++
				}
				e.generateVisual(p.role, p.assetType, p.material, seed)
			}
			return true
		}
	}
	return false
}

func drawSeedIcon(s *ebiten.Image, x, y float32, c color.Color, lock bool) {
	if lock {
		vector.StrokeRect(s, x-6, y-1, 12, 9, 1.6, c, true)
		vector.StrokeLine(s, x, y+2, x, y+5, 1.6, c, true)
		vector.StrokeRect(s, x-4, y-8, 8, 7, 1.6, c, true)
		return
	}
	vector.StrokeRect(s, x-8, y-8, 16, 16, 1.6, c, true)
	for _, pt := range []image.Point{{-4, -4}, {4, 4}, {}, {4, -4}, {-4, 4}} {
		vector.FillCircle(s, x+float32(pt.X), y+float32(pt.Y), 1.2, c, true)
	}
}

func (p *generatorPanel) drawSample(s *ebiten.Image, r image.Rectangle) {
	rect(s, r, theme.Control)
	pieces := p.variation(p.selected)
	if p.picked != nil {
		pieces = []assetgen.Piece{*p.picked}
	}
	cols, rows := len(pieces), 1
	if p.view == "repeat" {
		cols, rows = 3, 3
		if len(pieces) == 5 {
			pieces = pieces[3:4]
		}
	}
	if p.view == "scene" {
		cols, rows = len(p.layout[0]), len(p.layout)
	}
	z := max(1, min(r.Dx()/(cols*8), r.Dy()/(rows*8)))
	origin := r.Min.Add(r.Size().Sub(image.Pt(cols, rows).Mul(z * 8)).Div(2))
	project := p.candidates[p.selected]
	if p.role != 0 || p.picked != nil {
		project = p.ground
	}
	for y := range rows {
		for x := range cols {
			at := origin.Add(image.Pt(x, y).Mul(z * 8))
			if p.view == "scene" {
				i := p.layout[y][x]
				if i >= 5 {
					i = 1
				}
				tilepreview.Draw(s, at, z, project.Tiles[i], project.Palette, false)
				if x == 3 && y == 2 && (p.role != 0 || p.picked != nil) {
					tilepreview.Draw(s, at, z, pieces[0].Pixels, pieces[0].Palette, true)
				}
			} else {
				piece := pieces[x%len(pieces)]
				tilepreview.Draw(s, at, z, piece.Pixels, piece.Palette, false)
			}
		}
	}
	ui.Hint(s, r, fmt.Sprintf("Inspect %s · Preview only", p.kind()))
}
