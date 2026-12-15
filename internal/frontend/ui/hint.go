package ui

import (
	"image"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Hovered follows the current surface transform and the control's drawing clip.
func Hovered(screen *ebiten.Image, bounds image.Rectangle) bool {
	return cursor != nil && !cursor.captured && screen != nil && cursor.point.In(bounds) && cursor.point.In(screen.Bounds())
}

// Hint lets a control replace its default description in paint order.
func Hint(screen *ebiten.Image, bounds image.Rectangle, description string) {
	if Hovered(screen, bounds) && description != "" {
		cursor.hint = description
	}
}

// SectionHint describes the next action for a collapsible header.
func SectionHint(screen *ebiten.Image, bounds image.Rectangle, title string, collapsed bool) {
	if collapsed {
		Hint(screen, bounds, "Expand "+title)
	} else {
		Hint(screen, bounds, "Collapse "+title)
	}
}

func buttonHint(screen *ebiten.Image, bounds image.Rectangle, label string, iconOnly bool, state ButtonState) {
	if !Hovered(screen, bounds) {
		return
	}
	cursor.disabled = state == ButtonDisabled
	cursor.hint = label
	if !iconOnly {
		switch label {
		case ">", "›":
			cursor.hint = "Go to the next item"
		case "<", "‹":
			cursor.hint = "Go to the previous item"
		default:
			cursor.hint = "Select " + label
		}
	}
}

// DrawHint paints once in window coordinates after embedded editors and dialogs.
func (theme Theme) DrawHint(screen *ebiten.Image, source *text.GoTextFaceSource, toolbar EditorToolbar) {
	if cursor == nil || cursor.captured || cursor.hint == "" {
		return
	}
	label, _, _ := strings.Cut(cursor.hint, "\n")
	if cursor.disabled {
		label += " · Unavailable"
	}
	face := &text.GoTextFace{Source: source, Size: ButtonFontSize}
	width, _ := text.Measure(label, face, 0)
	r := hintBounds(screen.Bounds(), cursor.point, int(width)+2*ButtonPadding, toolbar)
	FillRect(screen, r, theme.Canvas)
	vector.StrokeRect(screen, float32(r.Min.X)+.5, float32(r.Min.Y)+.5, float32(r.Dx()-1), float32(r.Dy()-1), 1, theme.Border, false)
	DrawButtonLabel(screen.SubImage(r.Inset(2)).(*ebiten.Image), source, label, r.Min.Add(image.Pt(ButtonPadding, (r.Dy()-buttonLineHeight)/2)), theme.Text)
}

func hintBounds(window image.Rectangle, point image.Point, width int, toolbar EditorToolbar) image.Rectangle {
	width = min(window.Dx(), width)
	height := min(window.Dy(), PanelButtonHeight)
	x, y := point.X+12, point.Y+22
	switch {
	case point.In(toolbar.Bounds) && toolbar.Orientation == ToolbarVertical:
		x, y = toolbar.Bounds.Max.X, point.Y-height/2
	case point.In(toolbar.Bounds):
		x, y = point.X-width/2, toolbar.Bounds.Max.Y
	case y+height > window.Max.Y:
		y = point.Y - height - 8
	}
	x = max(window.Min.X, min(x, window.Max.X-width))
	y = max(window.Min.Y, min(y, window.Max.Y-height))
	return image.Rect(x, y, x+width, y+height)
}
