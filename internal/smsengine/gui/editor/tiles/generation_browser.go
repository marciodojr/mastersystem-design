package tiles

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

func (l editorLayout) createButton() image.Rectangle {
	r := l.toolbar.Bounds
	return box(r.Max.X-ui.PanelPadding-132, r.Min.Y+(r.Dy()-ui.IconOnlyButtonSize)/2, 132, ui.IconOnlyButtonSize)
}
func (l editorLayout) allButton() image.Rectangle {
	return box(l.browser.Max.X-100, l.browser.Min.Y+6, 88, 24)
}

func (e *editor) drawGeneratorActions(s *ebiten.Image, l editorLayout) {
	p := &e.generation
	op := generatorOps[generatorOps.index("create")]
	b := l.createButton()
	state := ui.SelectionState(true, e.cursor.In(b))
	hint := op.hint
	if !e.commands.Enabled("tile.generator.create") {
		state = ui.ButtonDisabled
		hint = tileLabels["gen_place"]
	}
	theme.DrawCenteredButton(s, e.face, b, op.label, state, 1)
	ui.Hint(s, b, hint)
	g := &p.inspector
	if g.menuID != "" {
		options, current := p.options(g.menuID)
		for i, label := range options {
			theme.DrawDropdownOption(s, e.face, g.menu, i, label, i == current)
		}
		menu := g.menu.Trigger().Union(g.menu.Row(len(options) - 1))
		ui.PlaceHintAbove(s, menu, menu)
	}
}

func (e *editor) drawCandidateBrowser(s *ebiten.Image, l editorLayout) {
	if l.browser.Empty() {
		return
	}
	p := &e.generation
	help := tileLabels["gen_strip"]
	if p.piece == 5 {
		help = tileLabels["gen_stack"]
	}
	help = fmt.Sprintf(help, interaction.Gesture("tile.toggle_selection").Label())
	if p.fixed() {
		help = tileLabels["gen_fixed"]
	}
	name := p.kind()
	if p.role == 0 {
		name += " · " + tileLabels[pieceKeys[p.piece]]
	} else {
		name += " · " + tileLabels["variations"]
	}
	e.caption(s, box(l.browser.Min.X+12, l.browser.Min.Y+6, l.browser.Dx()-120, 24), name+"     "+help)
	all := l.allButton()
	op := generatorOps[generatorOps.index("all")]
	state := ui.SelectionState(false, e.cursor.In(all))
	if p.fixed() {
		state = ui.ButtonDisabled
	}
	theme.DrawCenteredButton(s, e.face, all, op.label, state, 1)
	ui.Hint(s, all, op.hint)
	for i := range p.visible() {
		r := l.candidate(i, p.visible())
		fill := theme.Control
		if e.cursor.In(r) {
			fill = theme.Hover
		}
		rect(s, r, fill)
		ui.Pointer(s, r)
		ui.Hint(s, r, fmt.Sprintf("Stamp %s %d · %s", name, i+1, help))
		if p.picked == nil && p.chosen[i] {
			tint := theme.Focus
			if i == p.selected {
				tint = theme.Caution
			}
			border(s, r, 2, tint)
		}
		pieces := p.variation(i)
		art := r.Inset(5)
		if len(pieces) > 1 && r.Dx() < 110 {
			art.Min.Y += 16 // Put the number above compact strips.
		} else {
			art.Min.X += 16
		}
		z := max(1, min(art.Dx()/(len(pieces)*8), art.Dy()/8))
		at := art.Min.Add(art.Size().Sub(image.Pt(len(pieces)*8, 8).Mul(z)).Div(2))
		for j, t := range pieces {
			tilepreview.Draw(s, at.Add(image.Pt(j*8*z, 0)), z, t.Pixels, t.Palette, false)
		}
		e.caption(s, box(r.Min.X+6, r.Min.Y+3, 20, 20), fmt.Sprint(i+1))
	}
}

func (e *editor) updateGeneration(l editorLayout, clicked bool) {
	p := &e.generation
	if p.stroke.Active() || p.pan.Active() || p.previewScroll.Dragging() {
		e.draftInput(l.panel, clicked)
		return
	}
	if p.inspector.menuID != "" {
		e.generatorMenu(clicked)
		return
	}
	if !p.typing && e.Events.Pressed("cancel") {
		e.selectMode(tileModeEditor)
		return
	}
	if e.generationPanel(nil, l, clicked) {
		return
	}
	if clicked && e.cursor.In(l.createButton()) {
		e.dispatch("create", l)
		return
	}
	if clicked && e.cursor.In(l.browser) {
		if e.cursor.In(l.allButton()) && !p.fixed() {
			p.selectVariation(0, false)
			for i := range p.visible() {
				p.chosen[i] = true
			}
			return
		}
		for i := range p.visible() {
			if e.cursor.In(l.candidate(i, p.visible())) {
				p.selectVariation(i, e.Events.Held("tile.toggle_selection"))
				return
			}
		}
	}
	e.draftInput(l.panel, clicked)
}
