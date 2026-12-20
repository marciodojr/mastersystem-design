package shell

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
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

func (w *State) Short(value string, maxWidth int) string {
	return ui.ShortLabel(w.Face, value, maxWidth)
}

func (w *State) Button(screen *ebiten.Image, rect image.Rectangle, label string, highlight bool) {
	theme.DrawButtonState(screen, w.Face.Source, rect, label, ui.SelectionState(highlight, w.DrawCursor(screen).In(rect)))
}

func (w *State) DrawCursor(screen *ebiten.Image) image.Point {
	cursor := w.Events.Cursor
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
