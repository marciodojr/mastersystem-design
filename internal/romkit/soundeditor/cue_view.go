package soundeditor

import (
	"fmt"
	"image"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetgen"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

const batchRows = 5

func (e *editor) activeTimeline() *timelineState {
	if e.generation.open {
		return &e.generation.timeline
	}
	return &e.timeline
}

func (e *editor) stepIndex() int {
	if e.generation.open {
		return e.generation.step
	}
	return e.selected
}

func (e *editor) setStepIndex(i int) {
	if e.generation.open {
		e.generation.step = i
	} else {
		e.selected = i
	}
}

func (e *editor) displayEffect() sound.Effect {
	if e.generation.open {
		return e.currentCue()
	}
	return *e.effect()
}

func (e *editor) displayMask() uint8 {
	if e.generation.open {
		return 0
	}
	return e.monitor.waveMask()
}

// An approved cue belongs to the sidebar, so it has no selected candidate card.
func (e *editor) browserSource() ([]sound.Effect, int, int) {
	g := &e.generation
	if !g.open {
		return e.project.Effects, e.firstEffect, e.selectedEffect
	}
	selected := g.selected
	if g.curation.open {
		return nil, 0, -1
	}
	return g.candidates, g.first, selected
}

func (e *editor) resetCueView() {
	g := &e.generation
	g.timeline = timelineState{}
	g.menu = ""
	g.fields = nil
	g.step = 0
	e.waves.cancelJob()
	e.waves = waveformCache{}
}

func (e *editor) chooseCandidate(i int, play bool) {
	g := &e.generation
	_, _, selected := e.browserSource()
	if i != selected {
		e.stop()
		g.curation.pick = nil
		g.selected = i
		g.timeline = timelineState{}
		g.step = 0
		e.report("Selected "+e.currentCue().Name, false)
	}
	if play {
		e.preview(e.currentCue())
	}
}

func (l soundLayout) cardPlay(i int) image.Rectangle {
	r := l.card(i)
	x, y := r.Max.X-ui.IconOnlyButtonSize-4, r.Min.Y+(r.Dy()-ui.IconOnlyButtonSize)/2
	return image.Rect(x, y, x+ui.IconOnlyButtonSize, y+ui.IconOnlyButtonSize)
}

func (l soundLayout) cueAction(i int) image.Rectangle {
	return ui.PanelButtonBounds(l.inspector, 165+36*(i/2), i%2, 2, ui.PanelButtonHeight)
}

func (l soundLayout) batchRow(i int) image.Rectangle {
	return ui.PanelButtonBounds(l.inspector, 276+i*36, 0, 1, ui.PanelButtonHeight)
}

func (l soundLayout) batchArrow(i int) image.Rectangle {
	return ui.PanelButtonBounds(l.inspector, 238, 4+i, 6, ui.PanelButtonHeight)
}

func (l soundLayout) cueMenu(i int) ui.Dropdown {
	r := ui.PanelButtonBounds(l.inspector, 46+i*38, 0, 1, ui.PanelButtonHeight)
	r.Min.X += 94
	return ui.NewCompactDropdown(r)
}

type cueOptions struct {
	key      string
	names    []string
	selected int
}

func (g *generationPanel) isApproved() bool {
	return g.approved[g.selected]
}

func (g *generationPanel) options() []cueOptions {
	if g.fields != nil {
		return g.fields
	}
	role := cueRoles[g.role]
	group := cueGroupFor(role)
	groups := make([]string, len(cueGroups))
	for i, v := range cueGroups {
		groups[i] = v.name
	}
	roles := cueGroups[group].roles
	fields := []cueOptions{{"group", groups, group}, {"role", roles, slices.Index(roles, role)}}
	if styles := assetgen.CueStyles(role); len(styles) > 0 {
		fields = append(fields, cueOptions{"style", styles, slices.Index(styles, g.style)})
	}
	g.fields = fields
	return fields
}

func (g *generationPanel) list() (string, int, int) {
	return soundLabels["batches"], g.savedPage, len(g.saved)
}

func (e *editor) drawGeneration(screen *ebiten.Image, l soundLayout) {
	g := &e.generation
	e.drawTimeline(screen, l)
	fill(screen, l.inspector, buttonTheme.Panel)
	x, y := l.inspector.Min.X+ui.PanelPadding, l.inspector.Min.Y
	e.label(screen, fmt.Sprintf("%s  %d", soundLabels["seed"], g.seed), x, y+10, ui.HeadingFontSize, buttonTheme.Text)
	for i, c := range candidateControls {
		switch {
		case c.action == "approve" && g.isApproved():
			e.moveButton(screen, l.cueAction(i), soundLabels["approved"], false)
		default:
			e.button(screen, l.cueAction(i), c.label, c.action == "insert")
		}
	}
	title, page, count := g.list()
	e.label(screen, fmt.Sprintf("%s  ·  %d", title, count), x, y+242, ui.CompactFontSize, buttonTheme.Text)
	e.moveButton(screen, l.batchArrow(0), soundLabels["previous"], page > 0)
	e.moveButton(screen, l.batchArrow(1), soundLabels["next"], (page+1)*batchRows < count)
	if count == 0 {
		message := "Save a batch to reopen it here."
		e.label(screen, message, x, y+282, ui.DropdownFontSize, buttonTheme.SecondaryText)
	}
	for i := 0; i < batchRows && page*batchRows+i < count; i++ {
		j := page*batchRows + i
		e.button(screen, l.batchRow(i), g.saved[j], false)
	}
	options := g.options()
	for i, field := range options {
		menu := l.cueMenu(i)
		e.label(screen, soundLabels[field.key], x, menu.Trigger().Min.Y+5, ui.CompactFontSize, buttonTheme.SecondaryText)
		buttonTheme.DrawDropdown(screen, e.face, menu, field.names[field.selected], g.menu == field.key)
	}
	for i, field := range options {
		if field.key == g.menu {
			for j, name := range field.names {
				buttonTheme.DrawDropdownOption(screen, e.face, l.cueMenu(i), j, name, j == field.selected)
			}
		}
	}
	fill(screen, l.browser, buttonTheme.Panel)
	browserTitle := fmt.Sprintf("%s  ·  %d", soundLabels["candidates"], len(g.candidates))
	e.label(screen, browserTitle, l.browser.Min.X+12, l.browser.Min.Y+13, ui.BodyFontSize, buttonTheme.Text)
	e.drawCards(screen, l)
	cue := e.currentCue()
	caption := e.stepTitle()
	if cue.Loop {
		caption += "  ·  " + soundLabels["preview_loop"]
	}
	if g.isApproved() {
		caption += "  ·  " + soundLabels["approved"]
	}
	buttonTheme.DrawCaption(screen, e.face, ui.PanelButtonBounds(l.panel.Bounds, l.panel.Bounds.Dy()-40, 0, 1, 30), caption)
}

func (e *editor) updateGeneration(cursor image.Point, l soundLayout) {
	g := &e.generation
	g.first = min(g.first, max(0, len(g.candidates)-l.capacity()))
	e.updateWaves(l)
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if g.menu != "" {
			g.menu = ""
		} else {
			e.closeGeneration()
		}
		return
	}
	if g.menu == "" {
		if e.updateTimeline(cursor, l) {
			return
		}
		if cursor.In(l.browser) {
			dx, dy := ebiten.Wheel()
			e.scrollCandidates(l, -int(dx+dy))
		}
		e.timelineKeys()
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		e.clickGeneration(cursor, l)
	}
}

func (e *editor) scrollCandidates(l soundLayout, n int) {
	g := &e.generation
	g.first = max(0, min(g.first+n, len(g.candidates)-l.capacity()))
}

func (e *editor) clickGeneration(cursor image.Point, l soundLayout) {
	g := &e.generation
	for i, field := range g.options() {
		menu := l.cueMenu(i)
		if g.menu == field.key {
			g.menu = ""
			if j := menu.RowAt(cursor, len(field.names)); j >= 0 && j != field.selected {
				switch field.key {
				case "group":
					e.selectGenerationRole(cueGroups[j].roles[0])
				case "role":
					e.selectGenerationRole(field.names[j])
				case "style":
					if e.generateStyle(g.role, field.names[j], g.seed) {
						e.refreshSoundLibrary()
					}
				}
			}
			return
		}
		if g.menu == "" && cursor.In(menu.Trigger()) {
			g.menu = field.key
			return
		}
	}
	if cursor.In(l.panel.Bounds) {
		switch {
		case cursor.In(l.page(0)):
			e.selectStep(g.step - 1)
		case cursor.In(l.page(1)):
			e.selectStep(g.step + 1)
		default:
			e.clickTimeline(cursor)
		}
		return
	}
	switch candidateControls.actionAt(cursor, l.cueAction) {
	case "batch":
		if e.generateStyle(g.role, g.style, g.seed+1) {
			e.refreshSoundLibrary()
		}
		return
	case "save_batch":
		e.saveBatch()
		return
	case "approve":
		if !g.isApproved() {
			e.approveCue()
		}
		return
	case "insert":
		e.insertGeneratedEffect()
		return
	}
	_, page, count := g.list()
	for i := range 2 {
		if cursor.In(l.arrow(i)) {
			e.scrollCandidates(l, 2*i-1)
			return
		}
		if cursor.In(l.batchArrow(i)) {
			page = max(0, min(page+2*i-1, (count-1)/batchRows))
			g.savedPage = page
			return
		}
	}
	for i := 0; i < batchRows && page*batchRows+i < count; i++ {
		if cursor.In(l.batchRow(i)) {
			idx := page*batchRows + i
			e.openBatch(g.saved[idx])
			return
		}
	}
	for i := 0; i < l.capacity() && g.first+i < len(g.candidates); i++ {
		if cursor.In(l.card(i)) {
			e.chooseCandidate(g.first+i, cursor.In(l.cardPlay(i)))
			return
		}
	}
}
