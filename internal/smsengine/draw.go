package smsengine

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var (
	background = color.RGBA{18, 23, 32, 255}
	panel      = color.RGBA{33, 43, 58, 255}
	accent     = color.RGBA{48, 96, 126, 255}
	ink        = color.RGBA{231, 238, 244, 255}
	warning    = color.RGBA{255, 167, 148, 255}
)

func navRect(index int) image.Rectangle {
	x := 12 + index*106
	return image.Rect(x, 12, x+98, 48)
}

func assetRect(index int) image.Rectangle {
	x := 12 + index*222
	return image.Rect(x, 56, x+212, 91)
}

func publishRect() image.Rectangle { return image.Rect(456, 56, 596, 91) }

func (w *workspace) Draw(screen *ebiten.Image) {
	screen.Fill(background)
	for i, label := range navLabels {
		w.button(screen, navRect(i), label, w.tab == tab(i))
	}
	w.button(screen, image.Rect(478, 12, 564, 48), "Build", false)
	w.button(screen, image.Rect(574, 12, 718, 48), "Build & Play", true)
	w.button(screen, image.Rect(728, 12, 830, 48), "Restart", false)
	switch w.tab {
	case tilesTab:
		w.button(screen, assetRect(0), bindingLabel("Tiles", w.binding("tiles", w.tileIndex).Name), false)
		w.button(screen, assetRect(1), bindingLabel("Palette", w.binding("palette", w.paletteIndex).Name), false)
		w.button(screen, publishRect(), "Publish pair", true)
	case soundTab:
		w.button(screen, assetRect(0), bindingLabel("PSG", w.binding("psg", w.soundIndex).Name), false)
		w.button(screen, publishRect(), "Publish effect", true)
	}
	fg := ink
	if w.failed {
		fg = warning
	}
	w.label(screen, w.message, 12, 99, fg)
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
	case projectTab:
		w.drawProject(screen)
	case tilesTab:
		if w.tiles != nil {
			return w.tiles.Draw
		}
		w.label(screen, "Load a tile project from the Project tab.", 24, 152, ink)
	case soundTab:
		if w.sound != nil {
			return w.sound.Draw
		}
		w.label(screen, "Load a sound project from the Project tab.", 24, 152, ink)
	case playTab:
		if w.play != nil {
			return w.play.Draw
		}
		w.label(screen, "Choose Build & Play to boot the project.", 24, 152, ink)
	}
	return nil
}

func (w *workspace) drawProject(screen *ebiten.Image) {
	w.label(screen, "ROM manifest to open or directory for a new project", 24, 132, ink)
	w.textBox(screen, pathBox, w.fields[0], w.field == 0)
	w.button(screen, image.Rect(760, 154, 850, 192), "Open", true)
	w.button(screen, image.Rect(860, 154, 956, 192), "Create", false)
	w.label(screen, "Editable tile project path", 24, 221, ink)
	w.textBox(screen, tileBox, w.fields[1], w.field == 1)
	w.button(screen, image.Rect(760, 242, 880, 280), "Load tiles", false)
	w.label(screen, "Editable sound project path", 24, 304, ink)
	w.textBox(screen, soundBox, w.fields[2], w.field == 2)
	w.button(screen, image.Rect(760, 325, 880, 363), "Load sound", false)
	if w.project.manifest == "" {
		return
	}
	w.label(screen, "Go source files to edit in your code editor", 24, 390, ink)
	for i, source := range w.sources {
		y := 420 + i*22
		if y > 770 {
			w.label(screen, "See project.json for the remaining source paths.", 24, y, ink)
			break
		}
		w.label(screen, source, 32, y, ink)
	}
	w.label(screen, "ROM output   "+w.project.output, 24, 799, ink)
}

func (w *workspace) textBox(screen *ebiten.Image, bounds image.Rectangle, value string, active bool) {
	if active {
		value += "▏"
	}
	runes := []rune(value)
	for len(runes) > 0 {
		size, _ := text.Measure(string(runes), w.face, 0)
		if size < float64(bounds.Dx()-20) {
			break
		}
		runes = runes[1:]
	}
	w.button(screen, bounds, string(runes), active)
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

func bindingLabel(kind, name string) string {
	if name == "" {
		return kind + ": no binding"
	}
	return kind + ": " + name
}
