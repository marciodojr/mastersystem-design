package soundeditor

import (
	"image"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

type soundLayout struct {
	rail, inspector, browser, status image.Rectangle
	panel                            ui.CanvasPanel
}

func (e *editor) dimensions() image.Point {
	if e.size.X == 0 {
		return image.Pt(width, height)
	}
	return e.size
}

func (e *editor) layout() soundLayout {
	bottom := ui.StatusBarHeight
	if e.embedded {
		bottom = 0
	}
	frame := ui.LayoutFrame(e.dimensions(), 0, bottom)
	_, area := ui.LayoutWorkspaceToolbar(frame.Content.Size())
	area.Min.Y += e.toolbarInset
	body := ui.WorkspaceBody(area)
	browser := body
	browser.Min.Y = body.Max.Y - soundBrowserHeight
	if e.mode() == "library" {
		browser = image.Rectangle{}
	} else {
		body.Max.Y = browser.Min.Y - ui.WorkspacePanelGap
	}
	cols := ui.LayoutColumns(body, ui.ToolRailWidth, soundInspectorWidth, ui.WorkspacePanelGap)
	panel := ui.EditorCanvas.WithScrollbars(false).Layout(cols.Center)
	panel.Viewport.Max.Y = min(panel.Viewport.Max.Y, cols.Center.Max.Y-48)
	return soundLayout{cols.Left, cols.Right, browser, frame.Bottom, panel}
}

func (l soundLayout) mode(i int) image.Rectangle { return ui.ToolButtonBounds(l.rail, i) }

func (l soundLayout) page(i int) image.Rectangle {
	x := l.panel.Header.Max.X - 78 + i*42
	y := l.panel.Header.Min.Y + 7
	return image.Rect(x, y, x+36, y+30)
}

func (l soundLayout) stepAction(i int) image.Rectangle {
	return ui.PanelButtonBounds(l.panel.Bounds, l.panel.Bounds.Dy()-40, i, len(stepControls), ui.PanelButtonHeight)
}

func (l soundLayout) name() image.Rectangle {
	return ui.PanelButtonBounds(l.browser, 10, 0, 3, ui.PanelButtonHeight)
}

func (l soundLayout) effectAction(i int) image.Rectangle {
	return ui.PanelButtonBounds(l.browser, 10, i+2, 6, ui.PanelButtonHeight)
}

func (l soundLayout) arrow(i int) image.Rectangle {
	x := l.browser.Min.X + 12 + i*(l.browser.Dx()-56)
	return image.Rect(x, l.browser.Min.Y+50, x+32, l.browser.Max.Y-10)
}

func (l soundLayout) capacity() int { return max(1, (l.browser.Dx()-100)/170) }

func (l soundLayout) card(i int) image.Rectangle {
	r := l.browser
	r.Min.X += 40
	r.Max.X -= 40
	return ui.PanelButtonBounds(r, 50, i, l.capacity(), r.Dy()-60)
}

func (l soundLayout) channelY(i int) int { return l.inspector.Min.Y + 80 + i*((l.inspector.Dy()-80)/4) }

func (l soundLayout) toggle(i int) image.Rectangle {
	x, y := l.inspector.Max.X-12, l.channelY(i)
	return image.Rect(x-92, y, x, y+28)
}

func (l soundLayout) wave() image.Rectangle {
	x, y := l.inspector.Min.X+12, l.channelY(3)+32
	return image.Rect(x, y, x+78, y+28)
}

func (l soundLayout) rate(i int) image.Rectangle {
	r := l.wave()
	w := (l.inspector.Max.X - 12 - r.Max.X) / 4
	return image.Rect(r.Max.X+i*w+3, r.Min.Y, r.Max.X+(i+1)*w, r.Max.Y)
}

func (l soundLayout) number(c numberControl) (image.Point, image.Rectangle, image.Rectangle) {
	y := l.channelY(c.channel) + 32
	switch c.field {
	case framesField:
		y = l.inspector.Min.Y + 40
	case attenuationField:
		y += 32
	}
	x, right := l.inspector.Min.X+12, l.inspector.Max.X-12
	return image.Pt(x, y+4), image.Rect(right-60, y, right, y+27), image.Rect(x+98, y, right-70, y+27)
}

func (e *editor) scrollEffects(delta int) {
	e.firstEffect = max(0, min(e.firstEffect+delta, len(e.project.Effects)-e.layout().capacity()))
}

func (e *editor) revealEffect() {
	e.firstEffect = min(e.selectedEffect, max(e.firstEffect, e.selectedEffect-e.layout().capacity()+1))
	e.scrollEffects(0)
}

func (e *editor) mode() string {
	if !e.generation.open {
		return "editor"
	}
	if e.generation.curation.open {
		return "library"
	}
	return "generator"
}

func (e *editor) switchMode(mode string) {
	if mode == "" || mode == e.mode() {
		return
	}
	e.sliderDrag = nil
	if mode == "editor" {
		e.closeGeneration()
		return
	}
	e.waves.cancelJob()
	e.generation.curation.input.Blur()
	if mode == "library" {
		e.openSoundLibrary()
	} else {
		e.openGeneration()
	}
}
