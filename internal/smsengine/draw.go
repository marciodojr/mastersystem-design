package smsengine

import (
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

var theme = ui.DefaultTheme()

func (w *workspace) Draw(screen *ebiten.Image) {
	screen.Fill(theme.Background)
	w.drawShell(screen)
	w.drawWorkspaceToolbar(screen)
	defer w.drawWorkspaceHistory(screen)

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
		ui.FillRect(screen, w.secondaryToolbar().Bounds, theme.Panel)
		editor.DrawToolbar(screen, w.secondaryToolbar(), image.Pt(x, y))
		return
	}
	switch w.tab {
	case playTab:
		if w.play != nil {
			body := content
			body.Min.Y = w.secondaryToolbar().Bounds.Max.Y
			w.drawSurface(screen, ui.Surface{Origin: body.Min, Size: body.Size(), Scale: 1}, w.play.Draw)
		} else {
			w.label(screen, "Choose Build & Play to boot the workspace.", 24, w.secondaryToolbar().Bounds.Max.Y+24, theme.Text)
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
		return toolbarHeight + ui.EditorToolbarHeight + 84
	}
	return toolbarHeight + ui.EditorToolbarHeight + 16
}

func (w *workspace) folderRects() (image.Rectangle, image.Rectangle) {
	right := w.size.X - 12
	top := toolbarHeight + ui.EditorToolbarHeight + 12
	return image.Rect(12, top, right-130, top+36), image.Rect(right-120, top, right, top+36)
}

func (w *workspace) drawLog(screen *ebiten.Image) {
	if w.entering {
		folderField, folderSubmit := w.folderRects()
		w.textBox(screen, folderField, w.folder)
		w.button(screen, folderSubmit, "Open folder", true)
		w.label(screen, "Enter to open · Esc to cancel", 16, folderField.Max.Y+6, theme.SecondaryText)
	}
	w.drawLogText(screen)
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
	theme.DrawActionButton(screen, w.face.Source, rect, label, state)
}
