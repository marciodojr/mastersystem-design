package smsengine

import (
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

var theme = ui.DefaultTheme()

func (w *workspace) Draw(screen *ebiten.Image) {
	screen.Fill(theme.Background)
	w.drawShell(screen)

	content := w.contentBounds()
	surface := ui.Surface{Origin: content.Min, Size: content.Size(), Scale: 1}
	if w.tab == tilesTab && w.tiles != nil {
		w.drawSurface(screen, surface, w.tiles.Draw)
		return
	}
	if editor := w.embeddedEditor(); editor != nil {
		surface := fitEditor(content, editor)
		w.drawSurface(screen, surface, func(canvas *ebiten.Image) {
			editor.DrawAtScale(canvas, surface.Scale)
		})
		x, y := ebiten.CursorPosition()
		editor.DrawToolbar(screen, w.secondaryToolbar(), image.Pt(x, y))
		return
	}
	switch w.tab {
	case playTab:
		if w.play != nil {
			w.drawSurface(screen, surface, w.play.Draw)
		} else {
			w.label(screen, "Choose Build & Play to boot the workspace.", 24, content.Min.Y+24, theme.Text)
		}
	case logTab:
		w.drawLog(screen)
	case spritesTab, entitiesTab:
		w.drawSurface(screen, surface, w.drawActors)
	case mapTab:
		w.drawSurface(screen, surface, w.drawRoom)
	}
}

func (w *workspace) drawSurface(screen *ebiten.Image, surface ui.Surface, draw func(*ebiten.Image)) {
	if w.canvas == nil || w.canvas.Bounds().Size() != surface.Size {
		if w.canvas != nil {
			w.canvas.Dispose()
		}
		w.canvas = ebiten.NewImage(surface.Size.X, surface.Size.Y)
	}
	w.canvas.Fill(theme.Background)
	draw(w.canvas)
	drawScaled(screen, w.canvas, surface.Origin, surface.Scale)
}

func (w *workspace) logTop() int {
	if w.entering {
		return toolbarHeight + 84
	}
	return toolbarHeight + 16
}

func (w *workspace) logVisibleRows() int {
	return max(0, (w.contentBounds().Max.Y-w.logTop()-24)/logLineHeight)
}

func (w *workspace) folderRects() (image.Rectangle, image.Rectangle) {
	right := w.size.X - 12
	top := toolbarHeight + 12
	return image.Rect(12, top, right-130, top+36), image.Rect(right-120, top, right, top+36)
}

func (w *workspace) drawLog(screen *ebiten.Image) {
	if w.entering {
		folderField, folderSubmit := w.folderRects()
		w.textBox(screen, folderField, w.folder)
		w.button(screen, folderSubmit, "Open folder", true)
		w.label(screen, "Enter to open · Esc to cancel", 16, folderField.Max.Y+6, theme.SecondaryText)
	}
	total := len(w.log)
	rows := w.logVisibleRows()
	end := total - min(w.logOffset, max(0, total-rows))
	top := w.logTop()
	for i, entry := range w.log[max(0, end-rows):end] {
		w.drawLogLine(screen, entry, float64(top+i*logLineHeight))
	}
	if total > rows {
		w.label(screen, "Scroll with the mouse wheel or Page Up and Page Down", 22, w.contentBounds().Max.Y-24, theme.SecondaryText)
	}
}

func (w *workspace) drawLogLine(screen *ebiten.Image, entry logLine, y float64) {
	x := float64(22)
	draw := func(value string, tint color.Color) {
		options := &text.DrawOptions{}
		options.GeoM.Translate(x, y)
		options.ColorScale.ScaleWithColor(tint)
		text.Draw(screen, value, w.logFace, options)
		width, _ := text.Measure(value, w.logFace, 0)
		x += width
	}
	if entry.continuation {
		draw("   "+entry.text, theme.Text)
		return
	}
	const timestampEnd, levelEnd = 13, 18
	draw(entry.text[:timestampEnd], theme.SecondaryText)
	draw(entry.text[timestampEnd:levelEnd], workspaceLevelColor(entry.level))
	draw(entry.text[levelEnd:], theme.Text)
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
	ui.FillRect(screen, bounds, theme.Accent)
	w.label(screen, string(runes), bounds.Min.X+10, bounds.Min.Y+8, theme.Text)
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
	theme.DrawButton(screen, w.face.Source, rect, label, highlight)
}

func (w *workspace) label(screen *ebiten.Image, label string, x, y int, foreground color.Color) {
	ui.DrawLabel(screen, w.face, label, image.Pt(x, y), foreground)
}

func (w *workspace) toolbarButton(screen *ebiten.Image, rect image.Rectangle, label string, active bool) {
	state := ui.ButtonDefault
	if active {
		state = ui.ButtonSelected
	}
	theme.DrawIconButton(screen, w.face.Source, rect, label, state,
		func(x, y float32, tint color.Color) {
			drawToolbarIcon(screen, label, x-ui.ButtonIconSize/2, y-ui.ButtonIconSize/2, tint)
		})
}

func drawToolbarIcon(screen *ebiten.Image, label string, x, y float32, tint color.Color) {
	const scale = ui.ButtonIconSize / 12.0
	line := func(x1, y1, x2, y2 float32) {
		vector.StrokeLine(screen, x+x1*scale, y+y1*scale, x+x2*scale, y+y2*scale, ui.ButtonIconStroke, tint, true)
	}
	box := func(left, top, width, height float32) {
		vector.StrokeRect(screen, x+left*scale, y+top*scale, width*scale, height*scale, ui.ButtonIconStroke, tint, true)
	}
	switch label {
	case "Tiles":
		box(1, 1, 10, 10)
		line(6, 1, 6, 11)
		line(1, 6, 11, 6)
	case "Sprites":
		box(1, 4, 7, 7)
		line(4, 1, 11, 1)
		line(11, 1, 11, 8)
	case "Entities":
		vector.StrokeCircle(screen, x+9, y+4.5, 3, ui.ButtonIconStroke, tint, true)
		line(2, 11, 3, 7)
		line(3, 7, 9, 7)
		line(9, 7, 10, 11)
	case "Sound":
		line(1, 6, 3, 6)
		line(3, 6, 4, 2)
		line(4, 2, 7, 10)
		line(7, 10, 9, 5)
		line(9, 5, 11, 5)
	case "Map":
		line(1, 2, 5, 0)
		line(5, 0, 8, 2)
		line(8, 2, 11, 1)
		line(11, 1, 11, 9)
		line(11, 9, 8, 11)
		line(8, 11, 5, 9)
		line(5, 9, 1, 11)
		line(1, 11, 1, 2)
		line(5, 0, 5, 9)
		line(8, 2, 8, 11)
	case "Log":
		box(1, 1, 10, 10)
		for _, row := range []float32{4, 6, 8} {
			line(3, row, 9, row)
		}
	case "Save":
		box(1, 1, 10, 10)
		box(4, 1, 4, 3)
		box(3, 7, 6, 4)
	case "Build":
		line(2, 10, 8, 4)
		line(5, 1, 9, 1)
		line(9, 1, 11, 3)
		line(11, 3, 8, 6)
	case "Build & Play", "Play":
		line(3, 1, 10, 6)
		line(10, 6, 3, 11)
		line(3, 11, 3, 1)
		if label == "Build & Play" {
			line(1, 2, 1, 10)
		}
	case "Restart":
		vector.StrokeCircle(screen, x+9, y+9, 6, ui.ButtonIconStroke, tint, true)
		line(1, 1, 1, 5)
		line(1, 5, 5, 5)
	case "Open folder":
		box(1, 4, 10, 7)
		line(1, 4, 1, 2)
		line(1, 2, 5, 2)
		line(5, 2, 7, 4)
	}
}
