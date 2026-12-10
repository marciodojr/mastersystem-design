package smsengine

import (
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var (
	background = color.RGBA{18, 23, 32, 255}
	panel      = color.RGBA{33, 43, 58, 255}
	accent     = color.RGBA{48, 96, 126, 255}
	ink        = color.RGBA{231, 238, 244, 255}
	muted      = color.RGBA{163, 182, 201, 255}
	warning    = color.RGBA{255, 167, 148, 255}
)

func navRect(index int) image.Rectangle {
	x := 12 + index*106
	return image.Rect(x, 12, x+98, 48)
}

func (w *workspace) Draw(screen *ebiten.Image) {
	screen.Fill(background)
	for i, label := range navLabels {
		w.button(screen, navRect(i), label, w.tab == tab(i))
	}
	w.button(screen, saveButton, "Save", false)
	w.button(screen, buildButton, "Build", false)
	w.button(screen, playButton, "Build & Play", true)
	w.button(screen, restartButton, "Restart", false)
	w.button(screen, openButton, "Open folder", w.entering)

	vector.FillRect(screen, 0, 56, width, 32, panel, false)
	w.label(screen, w.short(w.name, 260), 12, 61, ink)
	messageColor := muted
	if w.latest.failed {
		messageColor = warning
	}
	w.label(screen, w.short(w.latest.text, width-308), 288, 61, messageColor)

	draw := w.content(screen)
	if draw == nil {
		return
	}
	if w.canvas == nil {
		w.canvas = ebiten.NewImage(width, canvasHeight)
	}
	w.canvas.Fill(background)
	draw(w.canvas)
	options := &ebiten.DrawImageOptions{}
	options.GeoM.Translate(0, toolbarHeight)
	screen.DrawImage(w.canvas, options)
}

func (w *workspace) content(screen *ebiten.Image) func(*ebiten.Image) {
	switch w.tab {
	case tilesTab:
		return w.tiles.Draw
	case soundTab:
		return w.sound.Draw
	case playTab:
		if w.play != nil {
			return w.play.Draw
		}
		w.label(screen, "Choose Build & Play to boot the workspace.", 24, 120, ink)
	case logTab:
		w.drawLog(screen)
	}
	return nil
}

func (w *workspace) logTop() int {
	if w.entering {
		return 174
	}
	return 120
}

func (w *workspace) logVisibleRows() int {
	return (toolbarHeight + canvasHeight - w.logTop() - 24) / logLineHeight
}

func (w *workspace) drawLog(screen *ebiten.Image) {
	if w.entering {
		w.textBox(screen, folderField, w.folder)
		w.button(screen, folderSubmit, "Open folder", true)
		w.label(screen, "Enter to open · Esc to cancel", 16, 146, muted)
	}
	total := len(w.log)
	rows := w.logVisibleRows()
	end := total - min(w.logOffset, max(0, total-rows))
	top := w.logTop()
	for i, entry := range w.log[max(0, end-rows):end] {
		foreground := ink
		if entry.failed {
			foreground = warning
		}
		w.label(screen, entry.text, 22, top+i*logLineHeight, foreground)
	}
	if total > rows {
		w.label(screen, "Scroll with the mouse wheel or Page Up and Page Down", 22, toolbarHeight+canvasHeight-24, muted)
	}
}

func (w *workspace) textBox(screen *ebiten.Image, bounds image.Rectangle, value string) {
	runes := []rune(value + "▏")
	for len(runes) > 1 {
		size, _ := text.Measure(string(runes), w.face, 0)
		if size < float64(bounds.Dx()-20) {
			break
		}
		runes = runes[1:]
	}
	w.button(screen, bounds, string(runes), true)
}

func (w *workspace) short(value string, maxWidth int) string {
	value = strings.SplitN(value, "\n", 2)[0]
	runes := []rune(value)
	count := w.fit(runes, maxWidth)
	if count == len(runes) {
		return value
	}
	return string(runes[:w.fit(runes, maxWidth-24)]) + "…"
}

func (w *workspace) fit(runes []rune, maxWidth int) int {
	if len(runes) < 2 {
		return len(runes)
	}
	low, high := 1, len(runes)
	for low < high {
		middle := (low + high + 1) / 2
		size, _ := text.Measure(string(runes[:middle]), w.face, 0)
		if size <= float64(maxWidth) {
			low = middle
		} else {
			high = middle - 1
		}
	}
	return low
}

func (w *workspace) button(screen *ebiten.Image, rect image.Rectangle, label string, highlight bool) {
	fill := panel
	if highlight {
		fill = accent
	}
	vector.FillRect(screen, float32(rect.Min.X), float32(rect.Min.Y), float32(rect.Dx()), float32(rect.Dy()), fill, false)
	w.label(screen, label, rect.Min.X+10, rect.Min.Y+8, ink)
}

func (w *workspace) label(screen *ebiten.Image, label string, x, y int, foreground color.Color) {
	opts := &text.DrawOptions{}
	opts.GeoM.Translate(float64(x), float64(y))
	opts.ColorScale.ScaleWithColor(foreground)
	text.Draw(screen, label, w.face, opts)
}
