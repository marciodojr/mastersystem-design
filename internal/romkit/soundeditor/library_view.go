package soundeditor

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

const libraryRows = 9

func (l soundLayout) libraryTab(i int) image.Rectangle {
	return ui.PanelButtonBounds(l.inspector, 12, i, 2, ui.PanelButtonHeight)
}

func (l soundLayout) libraryInput() image.Rectangle {
	return ui.PanelButtonBounds(l.inspector, 84, 0, 1, 34)
}

func (l soundLayout) libraryArrow(i int) image.Rectangle {
	return ui.PanelButtonBounds(l.inspector, 130, 4+i, 6, ui.PanelButtonHeight)
}

func (l soundLayout) libraryRow(i int) image.Rectangle {
	return ui.PanelButtonBounds(l.inspector, 171+i*36, 0, 1, ui.PanelButtonHeight)
}

func (l soundLayout) libraryAction(i int) image.Rectangle {
	return ui.PanelButtonBounds(l.inspector, l.inspector.Dy()-44, i, 2, ui.PanelButtonHeight)
}

func (e *editor) libraryCount() int {
	p := &e.generation.curation
	if p.publish {
		return len(e.project.Effects)
	}
	return len(p.matches)
}

func (p *soundCuration) buttons() soundControls {
	var buttons soundControls
	for _, b := range libraryActions {
		if b.action == "preview" || b.action == "publish" && p.publish || b.action == "import" && !p.publish {
			buttons = append(buttons, b)
		}
	}
	return buttons
}

func (e *editor) drawSoundLibrary(screen *ebiten.Image, l soundLayout) {
	p := &e.generation.curation
	fill(screen, l.inspector, buttonTheme.Panel)
	for i, tab := range libraryTabs {
		e.button(screen, l.libraryTab(i), tab.label, p.publish == (tab.action == "publish"))
	}
	value, placeholder, title := p.query, searchPlaceholder, soundLabels["search"]
	source := soundLabels["shared"]
	if p.publish {
		value, placeholder, title = p.name, publicationPlaceholder, soundLabels["publication"]
		source = soundLabels["local"]
	}
	x, y := l.inspector.Min.X+ui.PanelPadding, l.inspector.Min.Y
	e.label(screen, title, x, y+55, ui.BodyFontSize, buttonTheme.Text)
	buttonTheme.DrawTextInput(screen, e.face, l.libraryInput(), p.input, value, placeholder, true)
	count := e.libraryCount()
	listTitle := fmt.Sprintf("%s  ·  %d", source, count)
	if count > libraryRows {
		listTitle = fmt.Sprintf("%d–%d of %d", p.page*libraryRows+1, min(count, (p.page+1)*libraryRows), count)
	}
	e.label(screen, listTitle, x, y+135, ui.CompactFontSize, buttonTheme.SecondaryText)
	e.moveButton(screen, l.libraryArrow(0), soundLabels["previous"], p.page > 0)
	e.moveButton(screen, l.libraryArrow(1), soundLabels["next"], (p.page+1)*libraryRows < count)
	for i := 0; i < libraryRows && p.page*libraryRows+i < count; i++ {
		idx := p.page*libraryRows + i
		var name string
		if p.publish {
			name = e.project.Effects[idx].Name
		} else {
			name = p.matches[idx].Name
		}
		e.button(screen, l.libraryRow(i), name, idx == p.index)
	}
	for i, b := range p.buttons() {
		if p.pick == nil {
			e.moveButton(screen, l.libraryAction(i), b.label, false)
			continue
		}
		if b.action == "preview" && e.playing() {
			b.label = soundLabels["stop"]
		}
		e.button(screen, l.libraryAction(i), b.label, b.action != "preview" || e.playing())
	}
	if p.pick == nil {
		message := "No matching sounds"
		if count != 0 {
			message = "Unable to load this sound"
		} else if len(p.entries) == 0 {
			message = "No shared sounds yet. Choose Publish to share a local effect."
		}
		buttonTheme.DrawCanvas(screen, e.face, l.panel, message, "")
		return
	}
	e.drawTimeline(screen, l)
	info := "Local effect  ·  Publishing creates an independent copy"
	if !p.publish {
		entry := p.matches[p.index]
		info = "Published sound"
		if entry.Kind == "sound" {
			info = "Approved  ·  " + entry.Role
			if style := libraryStyle(entry); style != "" {
				info += "  ·  " + style
			}
		}
	}
	if p.pick.Loop {
		info += "  ·  " + soundLabels["preview_loop"]
	}
	buttonTheme.DrawCaption(screen, e.face, ui.PanelButtonBounds(l.panel.Bounds, l.panel.Bounds.Dy()-40, 0, 1, 30), info)
}

func (e *editor) updateSoundLibrary(cursor image.Point, l soundLayout) {
	p := &e.generation.curation
	clicked := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	value, limit := &p.query, 96
	if p.publish {
		value, limit = &p.name, 24
	}
	next, captured := p.input.Update(l.libraryInput(), cursor, clicked, *value, limit, nil)
	if next != *value {
		*value = next
		if !p.publish {
			e.filterSounds()
		}
	}
	if p.pick != nil {
		e.updateWaves(l)
	}
	if captured {
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		e.closeGeneration()
		return
	}
	if cursor.In(l.inspector) {
		_, dy := ebiten.Wheel()
		if dy != 0 {
			e.pageSounds(-int(dy))
		}
	}
	if p.pick != nil {
		if e.updateTimeline(cursor, l) {
			return
		}
		e.timelineKeys()
	}
	if clicked {
		e.clickSoundLibrary(cursor, l)
	}
}

func (e *editor) pageSounds(n int) {
	p := &e.generation.curation
	p.page = max(0, min(p.page+n, (e.libraryCount()-1)/libraryRows))
}

func (e *editor) clickSoundLibrary(cursor image.Point, l soundLayout) {
	p := &e.generation.curation
	switch libraryTabs.actionAt(cursor, l.libraryTab) {
	case "browse":
		e.loadSounds()
		return
	case "publish":
		e.startPublishing()
		return
	}
	for i := range 2 {
		if cursor.In(l.libraryArrow(i)) {
			e.pageSounds(2*i - 1)
			return
		}
	}
	for i := 0; i < libraryRows && p.page*libraryRows+i < e.libraryCount(); i++ {
		if cursor.In(l.libraryRow(i)) {
			e.selectLibrarySound(p.page*libraryRows + i)
			return
		}
	}
	if p.pick == nil {
		return
	}
	switch {
	case cursor.In(l.page(0)):
		e.selectStep(e.stepIndex() - 1)
	case cursor.In(l.page(1)):
		e.selectStep(e.stepIndex() + 1)
	case cursor.In(l.panel.Bounds):
		e.clickTimeline(cursor)
	default:
		e.libraryAction(p.buttons().actionAt(cursor, l.libraryAction))
	}
}
