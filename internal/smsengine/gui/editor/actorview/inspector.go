package actorview

import (
	"fmt"
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

const spriteDetailsHeight = 46 + tilepreview.PaletteGridHeight

// SpriteSourceSpace is the remaining content height with both panels open.
func SpriteSourceSpace(height int) int {
	return height - 2*ui.PanelPadding - ui.PanelButtonGap - ui.ExpansionHeight(0, false) -
		ui.ExpansionHeight(spriteDetailsHeight, false)
}

// Explicit choices survive resizing; untouched panels follow the available height.
type Inspector struct {
	closed         [4]*bool
	explorerClosed bool
	scroll         float64 // Keep fractional wheel input until layout rounds to pixels.
	Drag           ui.CanvasScroll
}

func (p *Inspector) Layout(l *Layout, sourceHeight int, frames int) {
	clip := l.Right.Inset(ui.PanelPadding)
	compact := l.Right.Dy() < 500
	if compact {
		clip.Min.Y -= 6
		clip.Max.Y += 6
	}
	heights := []int{sourceHeight, spriteDetailsHeight}
	if l.View.Kind == Animation {
		heights = []int{102, 102, 150 + tilepreview.PaletteGridHeight}
		if frames == 0 {
			heights = nil
		}
		if frames > 0 && l.Right.Dy() < 300 {
			heights[1] = 74
		}
	}
	total := -ui.PanelButtonGap
	explorerHeight := 0
	if l.View.Kind == Animation {
		explorerHeight = ui.ExpansionHeight(animationRowsTop+animationRowStride*max(1, len(l.Rows)), p.explorerClosed)
		total += explorerHeight + ui.PanelButtonGap
	}
	for i, h := range heights {
		closed := i == 1 && l.View.Kind == Sprite && (compact || sourceHeight > SpriteSourceSpace(l.Right.Dy()))
		if l.View.Kind == Animation {
			closed = i == 2 && l.Right.Dy() < 350 || i == 0 && l.Right.Dy() < 300
		}
		if p.closed[i] != nil {
			closed = *p.closed[i]
		}
		heights[i] = ui.ExpansionHeight(h, closed)
		total += heights[i] + ui.PanelButtonGap
	}
	p.arrange(l, clip, heights, total, explorerHeight, ui.PanelButtonGap)
}

func (p *Inspector) arrange(l *Layout, clip image.Rectangle, heights []int, total, explorerHeight, gap int) {
	limit := max(0, total-clip.Dy())
	p.scroll = min(max(0, p.scroll), float64(limit))
	offset := int(math.Round(p.scroll))
	if limit > 0 {
		clip.Max.X -= 6
		l.Bar = ui.LayoutScrollbar(image.Rect(clip.Max.X+2, clip.Min.Y, clip.Max.X+10, clip.Max.Y), true, clip.Dy(), limit, offset)
	} else {
		l.Bar = ui.Scrollbar{}
		p.Drag = ui.CanvasScroll{}
	}
	l.Clip = clip
	y := clip.Min.Y - offset
	if explorerHeight > 0 {
		l.Explorer = ui.LayoutExpansion(image.Rect(clip.Min.X, y, clip.Max.X, y+explorerHeight))
		y += explorerHeight + ui.PanelButtonGap
	}
	for i, h := range heights {
		if h == 0 {
			continue
		}
		l.Panels[i] = ui.LayoutExpansion(image.Rect(clip.Min.X, y, clip.Max.X, y+h))
		y += h + gap
	}
}

func (p *Inspector) Handle(l Layout, in interaction.Input, cursor image.Point) bool {
	pt := image.Pt(0, int(math.Round(p.scroll)))
	if p.Drag.Update([2]ui.Scrollbar{{}, l.Bar}, &pt, cursor, in.Left.Clicked, in.Left.Down) {
		p.scroll = float64(pt.Y)
		return true
	}
	if _, wheel, _ := in.CanvasWheelAt(cursor, l.Right); wheel != 0 {
		p.scroll -= 38 * wheel
		return true
	}
	if in.Left.Clicked && cursor.In(l.Clip) {
		if cursor.In(l.Explorer.Header) {
			p.explorerClosed = !p.explorerClosed
			p.ResetScroll()
			return true
		}
		for i, panel := range l.Panels[:len(l.View.Sections)] {
			if cursor.In(panel.Header) {
				closed := !panel.Body.Empty()
				p.closed[i] = &closed
				if !closed {
					p.scroll = math.Round(p.scroll) + float64(panel.Header.Min.Y-l.Clip.Min.Y)
				}
				return true
			}
		}
	}
	return false
}

// InspectorScreen uses the same clip for headers, controls, hints and input.
func (w Host) InspectorScreen(s *ebiten.Image, l Layout, summary [3]string) *ebiten.Image {
	theme.DrawScrollbar(s, l.Bar)
	clip := s.SubImage(l.Clip).(*ebiten.Image)
	if !l.Explorer.Header.Empty() {
		theme.DrawExpansion(clip, w.Face.Source, l.Explorer, l.View.Title)
	}
	for i, p := range l.Panels[:len(l.View.Sections)] {
		title := l.View.Sections[i]
		if p.Body.Empty() && summary[i] != "" {
			title += " · " + summary[i]
		}
		theme.DrawExpansion(clip, w.Face.Source, p, title)
	}
	return clip
}

func (w Host) DrawControl(s *ebiten.Image, r image.Rectangle, label, hint string, active, enabled bool) {
	if r.Empty() || !r.Overlaps(s.Bounds()) {
		return
	}
	state := ui.SelectionState(active, ui.Hovered(s, r))
	if !enabled {
		state = ui.ButtonDisabled
	}
	theme.DrawButtonState(s, w.Face.Source, r, label, state)
	ui.Hint(s, r, hint)
}

func (p *Inspector) Reveal(l Layout, r image.Rectangle) {
	if r.Empty() {
		return
	}
	if r.Min.Y < l.Clip.Min.Y {
		p.scroll = math.Round(p.scroll) + float64(r.Min.Y-l.Clip.Min.Y)
	}
	if r.Max.Y > l.Clip.Max.Y {
		p.scroll = math.Round(p.scroll) + float64(r.Max.Y-l.Clip.Max.Y)
	}
}

func (p *Inspector) ShowAnimations() {
	p.explorerClosed = false
	p.ResetScroll()
}

func (p *Inspector) ResetScroll() { p.scroll = 0 }

// Count keeps the same singular/plural wording on the canvas, cards and inspector.
func Count(n int, unit string) string {
	if n != 1 {
		unit += "s"
	}
	return fmt.Sprintf("%d %s", n, unit)
}
