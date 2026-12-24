package groupgrid

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

const (
	PreviewHeight = 76
	Gap           = 8
	SearchHeight  = ui.IconOnlyButtonSize
)

func PreviewBounds(body image.Rectangle, height int) (image.Rectangle, image.Rectangle) {
	body.Max.Y = body.Min.Y + height
	picture, info := body, body
	picture.Max.X = body.Min.X + body.Dx()/2
	info.Min.X = picture.Max.X
	return picture, info
}

type SearchRow struct{ Search, Grid image.Rectangle }

func SearchBounds(body image.Rectangle, y int) SearchRow {
	right := body.Max.X - ui.IconOnlyButtonSize
	return SearchRow{
		Search: image.Rect(body.Min.X, y, right-ui.ToolbarButtonGap, y+SearchHeight),
		Grid:   image.Rect(right, y, body.Max.X, y+SearchHeight),
	}
}

func (b *Browser) DrawGridToggle(screen *ebiten.Image, theme ui.Theme, face *text.GoTextFaceSource, bounds image.Rectangle, hint string) {
	theme.DrawGridFormat(screen, face, bounds, ui.IconOnly, !b.HideGrid, ui.Hovered(screen, bounds))
	ui.Hint(screen, bounds, hint)
}

// Preview describes the displayed group, including Map-only placement overrides.
type Preview struct {
	Name, SetName   string
	Region          image.Rectangle
	Transform       tile.Transform
	Colors          tile.PalettePair
	Artwork         tile.PalettePair
	Compare         bool
	Override, Mixed bool
	Palette         byte
}

// ThumbnailHint describes a group in its original sheet orientation.
func ThumbnailHint(name string, region image.Rectangle) string {
	return name + " · " + (Preview{Region: region}).dimensions()
}

func (p Preview) dimensions() string {
	_, size := tilemap.TransformPoint(image.Point{}, p.Region.Size(), p.Transform)
	if size == image.Pt(1, 1) {
		return "1 × 1 tile"
	}
	label := fmt.Sprintf("%d × %d tiles", size.X, size.Y)
	if p.Mixed {
		label += " · P0 + P1"
	}
	return label
}

func (b *Browser) DrawPreview(screen *ebiten.Image, theme ui.Theme, face *text.GoTextFaceSource, picture, info image.Rectangle, p Preview, dirty bool, source func() Source) {
	ui.FillRect(screen, picture, theme.Control)
	textArea := info.Inset(Gap)
	at := image.Pt(textArea.Min.X, textArea.Min.Y+(textArea.Dy()-60)/2)
	if p.Region.Empty() {
		b.lastPreview = Preview{}
		at.Y = max(info.Min.Y, at.Y)
		ui.DrawButtonLabel(screen, face, "Select a group", at, theme.SecondaryText)
		return
	}
	if b.preview == nil || b.preview.Bounds().Size() != picture.Size() {
		if b.preview != nil {
			b.preview.Dispose()
		}
		b.preview = ebiten.NewImage(picture.Dx(), picture.Dy())
		dirty = true
	}
	if dirty || p != b.lastPreview {
		img := image.NewRGBA(b.preview.Bounds())
		var palette *byte
		if p.Override {
			palette = &p.Palette
		}
		src := source()
		b.differs = p.Compare && src.differs(p.Region, p.Artwork, p.Colors, palette)
		src.Paint(img, img.Bounds().Inset(4), p.Region, tilepreview.Colors(p.Colors), p.Transform, palette)
		b.preview.WritePixels(img.Pix)
		b.lastPreview = p
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(float64(picture.Min.X), float64(picture.Min.Y))
	screen.DrawImage(b.preview, &op)
	dimensions := p.dimensions()
	detail := dimensions
	if p.Compare {
		detail = "Compare colors"
		if b.differs {
			detail = "Colors differ"
		}
		ui.Pointer(screen, picture.Union(info))
	}
	font := &text.GoTextFace{Source: face, Size: ui.ButtonFontSize}
	labels := []string{p.Name, p.SetName, detail}
	// Tiles can reserve the bottom of the info column for pose controls.
	spacing := 21
	if info.Dy() < 54 && !p.Compare {
		labels = []string{p.Name, detail}
		at.Y = info.Min.Y
		spacing = min(spacing, info.Dy()/2)
	} else if info.Dy() < 60 {
		at.Y = info.Min.Y
		spacing = info.Dy() / 3
	}
	for i, label := range labels {
		tint := theme.SecondaryText
		if i == 2 && p.Compare {
			tint = theme.Focus
			if b.differs {
				tint = theme.Caution
			}
		}
		if i == 0 {
			tint = theme.Text
		}
		ui.DrawButtonLabel(screen, face, ui.ShortLabel(font, label, textArea.Dx()), at.Add(image.Pt(0, spacing*i)), tint)
	}
	if p.Compare {
		dimensions += " · Click to compare artwork and game colors"
	}
	ui.Hint(screen, picture.Union(info), p.Name+" · "+p.SetName+" · "+dimensions)
}
