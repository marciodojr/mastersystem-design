package ui

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Expansion uses the Import Artwork layout. Body touches Header, while Content
// leaves equal space above and below the controls and aligns them with the header text.
type Expansion struct {
	Header, Body, Content image.Rectangle
}

func ExpansionHeight(contentHeight int, closed bool) int {
	if closed {
		return PanelHeaderHeight
	}
	return PanelHeaderHeight + 2*PanelPadding + contentHeight
}

func LayoutExpansion(bounds image.Rectangle) Expansion {
	if bounds.Empty() {
		return Expansion{}
	}
	header := bounds
	header.Max.Y = header.Min.Y + PanelHeaderHeight
	p := Expansion{Header: header}
	if bounds.Max.Y > header.Max.Y {
		p.Body = bounds
		p.Body.Min.Y = header.Max.Y
		p.Content = p.Body
		p.Content.Min.Y += PanelPadding
		p.Content.Max.Y -= PanelPadding
		p.Content.Min.X += PanelButtonGap
		p.Content.Max.X -= PanelButtonGap
	}
	return p
}

func (theme Theme) DrawExpansion(screen *ebiten.Image, source *text.GoTextFaceSource, p Expansion, title string) {
	if screen == nil {
		return
	}
	closed := p.Body.Empty()
	if !closed {
		FillRect(screen, p.Body, theme.Background)
	}
	head := p.Header
	if !head.Overlaps(screen.Bounds()) {
		return
	}
	FillRect(screen, head, theme.Control)
	Pointer(screen, head)
	SectionHint(screen, head, title, closed)
	marker := "−  "
	if closed {
		marker = "+  "
	}
	face := &text.GoTextFace{Source: source, Size: BodyFontSize}
	label := ShortLabel(face, marker+title, head.Dx()-2*PanelButtonGap)
	DrawLabel(screen, face, label, head.Min.Add(image.Pt(PanelButtonGap, 4)), theme.Text)
}
