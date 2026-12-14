package ebiten

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/playback"
	"github.com/marciodojr/mastersystem-design/internal/vdp"
)

// Draw renders the last complete frame into the supplied surface.
func (game *Playback) Draw(screen *ebiten.Image) {
	screen.Fill(color.Black)
	if game.host.image == nil {
		return
	}
	rect := playback.DisplayRect(screen.Bounds().Dx(), screen.Bounds().Dy())
	options := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
	size := game.host.image.Bounds().Size()
	options.GeoM.Scale(float64(rect.Dx())/float64(size.X), float64(rect.Dy())/float64(size.Y))
	options.GeoM.Translate(float64(rect.Min.X), float64(rect.Min.Y))
	paused := game.Paused() || !ebiten.IsFocused()
	if paused {
		options.ColorScale.Scale(0.4, 0.4, 0.4, 1)
	}
	screen.DrawImage(game.host.image, options)
	if paused {
		drawPauseBadge(screen, rect)
	}
}

func drawPauseBadge(screen *ebiten.Image, rect image.Rectangle) {
	if rect.Dx() < 40 || rect.Dy() < 40 {
		return
	}
	theme := ui.DefaultTheme()
	center := rect.Min.Add(rect.Size().Div(2))
	half := 20
	source, err := ui.DefaultFont()
	if err == nil && rect.Dx() >= 124 {
		half = 62
	}
	badge := image.Rect(-half, -20, half, 20).Add(center)
	ui.FillRect(screen, badge, theme.Background)
	for _, offset := range []int{14, 22} {
		ui.FillRect(screen, image.Rect(offset, 11, offset+4, 29).Add(badge.Min), theme.Focus)
	}
	if half > 20 {
		face := &text.GoTextFace{Source: source, Size: ui.BodyFontSize}
		ui.DrawLabel(screen, face, "Paused", badge.Min.Add(image.Pt(40, 9)), theme.Text)
	}
}

type host struct {
	image *ebiten.Image
	rgba  []byte
}

func (presenter *host) Present(frame vdp.Frame) error {
	if err := playback.ValidateFrame(frame); err != nil {
		return err
	}
	if presenter.image == nil {
		width, height := int(frame.Width), int(frame.Height)
		presenter.image = ebiten.NewImage(width, height)
		presenter.rgba = make([]byte, width*height*4)
	}
	if err := playback.ConvertRGB24ToRGBA(frame, presenter.rgba); err != nil {
		return err
	}
	presenter.image.WritePixels(presenter.rgba)
	return nil
}
