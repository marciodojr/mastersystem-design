package smsengine

import (
	"image"
	"image/color"
	"math"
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
	widths := [...]int{42, 48, 51, 46, 37, 34}
	x := 8
	for i := 0; i < index; i++ {
		x += widths[i] + 2
	}
	return image.Rect(x, 8, x+widths[index], 42)
}

func actionRects(width int) [6]image.Rectangle {
	var bounds [6]image.Rectangle
	x := (width - 208) / 2
	for _, item := range [...]struct{ index, width int }{{1, 53}, {5, 44}, {2, 100}} {
		bounds[item.index] = image.Rect(x, 8, x+item.width, 42)
		x += item.width + 6
	}
	x = width - 12
	for _, item := range [...]struct{ index, width int }{{4, 92}, {3, 68}, {0, 48}} {
		bounds[item.index] = image.Rect(x-item.width, 8, x, 42)
		x -= item.width + 6
	}
	return bounds
}

func (w *workspace) contentBounds() image.Rectangle {
	return image.Rect(0, toolbarHeight, w.size.X, max(toolbarHeight+1, w.size.Y-statusHeight))
}

type editorSurface struct {
	origin, size image.Point
	scale        float64
}

func (surface editorSurface) local(point image.Point) image.Point {
	point = point.Sub(surface.origin)
	return image.Pt(int(math.Floor(float64(point.X)/surface.scale)), int(math.Floor(float64(point.Y)/surface.scale)))
}

func (w *workspace) editorSurface() editorSurface {
	var width, height int
	if w.tab == tilesTab {
		width, height = w.tiles.Layout(0, 0)
	} else {
		width, height = w.sound.Layout(0, 0)
	}
	content := w.contentBounds()
	scale := min(float64(content.Dx())/float64(width), float64(content.Dy())/float64(height), 1)
	origin := content.Min.Add(image.Pt((content.Dx()-int(float64(width)*scale))/2, 0))
	return editorSurface{origin, image.Pt(width, height), scale}
}

func (w *workspace) Draw(screen *ebiten.Image) {
	screen.Fill(background)
	vector.FillRect(screen, 0, 0, float32(w.size.X), toolbarHeight, panel, false)
	for i, label := range navLabels {
		w.toolbarButton(screen, navRect(i), label, w.tab == navTabs[i])
	}
	for i, bounds := range actionRects(w.size.X) {
		label := [...]string{"Save", "Build", "Build & Play", "Restart", "Open folder", "Play"}[i]
		w.toolbarButton(screen, bounds, label, i == 2 || i == 4 && w.entering || i == 5 && w.tab == playTab)
	}

	statusY := w.size.Y - statusHeight
	vector.FillRect(screen, 0, float32(statusY), float32(w.size.X), statusHeight, panel, false)
	w.label(screen, w.short(w.name, 220), 12, statusY+5, ink)
	w.label(screen, w.short(w.latest.text, w.size.X-256), 244, statusY+5, workspaceLevelColor(w.latest.level))

	draw := w.content(screen)
	if draw == nil {
		return
	}
	content := w.contentBounds()
	surface := editorSurface{content.Min, content.Size(), 1}
	if w.tab == tilesTab || w.tab == soundTab {
		surface = w.editorSurface()
	}
	if w.canvas == nil || w.canvas.Bounds().Size() != surface.size {
		if w.canvas != nil {
			w.canvas.Dispose()
		}
		w.canvas = ebiten.NewImage(surface.size.X, surface.size.Y)
	}
	w.canvas.Fill(background)
	draw(w.canvas)
	drawScaled(screen, w.canvas, surface.origin, surface.scale)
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
		w.label(screen, "Choose Build & Play to boot the workspace.", 24, toolbarHeight+24, ink)
	case logTab:
		w.drawLog(screen)
	case spritesTab, entitiesTab:
		return w.drawActors
	case mapTab:
		return w.drawRoom
	}
	return nil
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
		w.label(screen, "Enter to open · Esc to cancel", 16, folderField.Max.Y+6, muted)
	}
	total := len(w.log)
	rows := w.logVisibleRows()
	end := total - min(w.logOffset, max(0, total-rows))
	top := w.logTop()
	for i, entry := range w.log[max(0, end-rows):end] {
		w.drawLogLine(screen, entry, float64(top+i*logLineHeight))
	}
	if total > rows {
		w.label(screen, "Scroll with the mouse wheel or Page Up and Page Down", 22, w.contentBounds().Max.Y-24, muted)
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
		draw("   "+entry.text, ink)
		return
	}
	const timestampEnd, levelEnd = 13, 18
	draw(entry.text[:timestampEnd], muted)
	draw(entry.text[timestampEnd:levelEnd], workspaceLevelColor(entry.level))
	draw(entry.text[levelEnd:], ink)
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

func (w *workspace) toolbarButton(screen *ebiten.Image, rect image.Rectangle, label string, active bool) {
	fill := panel
	if active {
		fill = accent
	}
	fillRoomRect(screen, rect, fill)
	center := (rect.Min.X + rect.Max.X) / 2
	face := *w.face
	face.Size = 12
	width, _ := text.Measure(label, &face, 0)
	options := &text.DrawOptions{}
	options.GeoM.Translate(float64(center)-width/2, float64(rect.Min.Y+19))
	options.ColorScale.ScaleWithColor(ink)
	text.Draw(screen, label, &face, options)
	drawToolbarIcon(screen, label, float32(center)-9, float32(rect.Min.Y)+1)
}

func drawToolbarIcon(screen *ebiten.Image, label string, x, y float32) {
	line := func(x1, y1, x2, y2 float32) {
		vector.StrokeLine(screen, x+x1*1.5, y+y1*1.5, x+x2*1.5, y+y2*1.5, 1.6, ink, true)
	}
	box := func(left, top, width, height float32) {
		vector.StrokeRect(screen, x+left*1.5, y+top*1.5, width*1.5, height*1.5, 1.6, ink, true)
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
		vector.StrokeCircle(screen, x+9, y+4.5, 3, 1.6, ink, true)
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
		vector.StrokeCircle(screen, x+9, y+9, 6, 1.6, ink, true)
		line(1, 1, 1, 5)
		line(1, 5, 5, 5)
	case "Open folder":
		box(1, 4, 10, 7)
		line(1, 4, 1, 2)
		line(1, 2, 5, 2)
		line(5, 2, 7, 4)
	}
}
