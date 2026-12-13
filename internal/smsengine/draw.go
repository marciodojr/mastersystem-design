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
	// Let active playback paint its pause badge once before sleeping.
	ebiten.SetRunnableOnUnfocused(w.tab == playTab && w.play != nil && w.dialog == noDialog && ebiten.IsFocused())
	defer ui.TrackCursor(image.Pt(ebiten.CursorPosition()))()
	screen.Fill(theme.Background)
	w.drawShell(screen)
	w.drawWorkspaceToolbar(screen)
	defer w.drawDialog(screen)
	defer w.drawToolbarHint(screen)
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
	case palettesTab:
		w.palettePanel(screen, w.drawCursor(screen), false)
	case playTab:
		body := w.playbackBounds()
		if w.play != nil && !body.Empty() {
			w.drawSurface(screen, ui.Surface{Origin: body.Min, Size: body.Size(), Scale: 1}, w.play.Draw)
		} else {
			w.label(screen, playbackMessage, body.Min.X+playbackMessageInset, body.Min.Y+playbackMessageInset, theme.Text)
		}
	case logTab:
		w.drawLogText(screen)
		w.drawLogFilter(screen)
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
	defer ui.CursorSurface(surface)()
	draw(w.canvas)
	drawScaled(screen, w.canvas, surface.Origin, surface.Scale)
}

func (w *workspace) playbackBounds() image.Rectangle {
	body := w.contentBounds()
	toolbar := w.secondaryToolbar()
	if toolbar.Orientation == ui.ToolbarVertical {
		body.Min.X = toolbar.Bounds.Max.X
	} else {
		body.Min.Y = toolbar.Bounds.Max.Y
	}
	return body.Inset(playbackPadding)
}

func (w *workspace) logTop() int {
	return toolbarHeight + ui.EditorToolbarHeight + ui.WorkspaceStatusGap
}

func (w *workspace) textBox(screen *ebiten.Image, bounds image.Rectangle, value string) {
	ui.CursorTarget(screen, bounds, ebiten.CursorShapeText)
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
	theme.DrawButtonState(screen, w.face.Source, rect, label, workspaceButtonState(highlight, w.drawCursor(screen).In(rect)))
}

func workspaceButtonState(selected, hovered bool) ui.ButtonState {
	if selected {
		return ui.ButtonSelected
	}
	if hovered {
		return ui.ButtonHovered
	}
	return ui.ButtonDefault
}

func (w *workspace) drawCursor(screen *ebiten.Image) image.Point {
	x, y := ebiten.CursorPosition()
	cursor := image.Pt(x, y)
	content := w.contentBounds()
	if screen.Bounds().Size() == content.Size() {
		return cursor.Sub(content.Min)
	}
	return cursor
}

func (w *workspace) label(screen *ebiten.Image, label string, x, y int, foreground color.Color) {
	ui.DrawLabel(screen, w.face, label, image.Pt(x, y), foreground)
}

func (w *workspace) toolbarButton(screen *ebiten.Image, rect image.Rectangle, label string, active bool) {
	state := workspaceButtonState(active, w.drawCursor(screen).In(rect))
	theme.DrawActionButton(screen, w.face.Source, rect, label, state)
}

func (w *workspace) toolbarButtonWithIcon(screen *ebiten.Image, rect image.Rectangle, label, icon string, active bool) {
	state := workspaceButtonState(active, w.drawCursor(screen).In(rect))
	theme.DrawActionButtonWithIcon(screen, w.face.Source, rect, label, icon, state)
}
