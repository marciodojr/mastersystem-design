package shell

import (
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

func (w *State) PlaybackBounds() image.Rectangle {
	body := w.ContentBounds()
	toolbar := w.SecondaryToolbar()
	if toolbar.Orientation == ui.ToolbarVertical {
		body.Min.X = toolbar.Bounds.Max.X
	} else {
		body.Min.Y = toolbar.Bounds.Max.Y
	}
	return body.Inset(PlaybackPadding)
}

func (w *State) LogTop() int {
	return ToolbarHeight + ui.EditorToolbarHeight + ui.WorkspaceStatusGap
}

func (w *State) TextBox(screen *ebiten.Image, bounds image.Rectangle, value string) {
	ui.CursorTarget(screen, bounds, ebiten.CursorShapeText)
	runes := []rune(value + "▏")
	for len(runes) > 1 {
		size, _ := text.Measure(string(runes), w.Face, 0)
		if size < float64(bounds.Dx()-20) {
			break
		}
		runes = runes[1:]
	}
	ui.FillRect(screen, bounds, theme.Accent)
	w.Label(screen, string(runes), bounds.Min.X+10, bounds.Min.Y+8, theme.Text)
}

func (w *State) Short(value string, maxWidth int) string {
	value = strings.SplitN(value, "\n", 2)[0]
	runes := []rune(value)
	count := w.fit(runes, maxWidth)
	if count == len(runes) {
		return value
	}
	return string(runes[:w.fit(runes, maxWidth-24)]) + "…"
}

func (w *State) fit(runes []rune, maxWidth int) int {
	if len(runes) < 2 {
		return len(runes)
	}
	low, high := 1, len(runes)
	for low < high {
		middle := (low + high + 1) / 2
		size, _ := text.Measure(string(runes[:middle]), w.Face, 0)
		if size <= float64(maxWidth) {
			low = middle
		} else {
			high = middle - 1
		}
	}
	return low
}

func (w *State) Button(screen *ebiten.Image, rect image.Rectangle, label string, highlight bool) {
	theme.DrawButtonState(screen, w.Face.Source, rect, label, ui.SelectionState(highlight, w.DrawCursor(screen).In(rect)))
}

func (w *State) DrawCursor(screen *ebiten.Image) image.Point {
	x, y := ebiten.CursorPosition()
	cursor := image.Pt(x, y)
	content := w.ContentBounds()
	if screen.Bounds().Size() == content.Size() {
		return cursor.Sub(content.Min)
	}
	return cursor
}

func (w *State) Label(screen *ebiten.Image, label string, x, y int, foreground color.Color) {
	ui.DrawLabel(screen, w.Face, label, image.Pt(x, y), foreground)
}

func (w *State) toolbarButton(screen *ebiten.Image, rect image.Rectangle, label string, active bool) {
	state := ui.SelectionState(active, w.DrawCursor(screen).In(rect))
	theme.DrawActionButton(screen, w.Face.Source, rect, label, state)
}

func (w *State) toolbarButtonWithIcon(screen *ebiten.Image, rect image.Rectangle, label, icon string, active bool) {
	state := ui.SelectionState(active, w.DrawCursor(screen).In(rect))
	theme.DrawActionButtonWithIcon(screen, w.Face.Source, rect, label, icon, state)
}
