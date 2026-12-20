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
		cursor.hintAbove = 0
	}
}

// PlaceHintAbove keeps a hovered field’s hint clear of the panel containing
// its validation message. Store a relative offset for embedded surfaces.
func PlaceHintAbove(screen *ebiten.Image, field, panel image.Rectangle) {
	if Hovered(screen, field) {
		cursor.hintAbove = cursor.point.Y - panel.Min.Y + 8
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
	cursor.hintAbove = 0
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
	lines, width := hintLines(face, label, screen.Bounds().Dx()-2*ButtonPadding)
	height := PanelButtonHeight + (len(lines)-1)*buttonLineHeight
	r := hintBounds(screen.Bounds(), cursor.point, width+2*ButtonPadding, height, toolbar)
	if cursor.hintAbove > 0 {
		if y := cursor.point.Y - cursor.hintAbove - r.Dy(); y >= screen.Bounds().Min.Y {
			r = r.Add(image.Pt(0, y-r.Min.Y))
		}
	}
	FillRect(screen, r, theme.Canvas)
	vector.StrokeRect(screen, float32(r.Min.X)+.5, float32(r.Min.Y)+.5, float32(r.Dx()-1), float32(r.Dy()-1), 1, theme.Border, false)
	clipped := screen.SubImage(r.Inset(2)).(*ebiten.Image)
	pos := r.Min.Add(image.Pt(ButtonPadding, (r.Dy()-len(lines)*buttonLineHeight)/2))
	for _, line := range lines {
		DrawButtonLabel(clipped, source, line, pos, theme.Text)
		pos.Y += buttonLineHeight
	}
}

// Long identifiers can exceed the entire window even without a space.
func hintLines(face *text.GoTextFace, label string, limit int) ([]string, int) {
	width, _ := text.Measure(label, face, 0)
	if width <= float64(limit) {
		return []string{label}, int(width)
	}
	remaining := []rune(label)
	var lines []string
	for len(remaining) > 0 {
		n := fitLabel(face, remaining, limit)
		if n < len(remaining) {
			// Prefer a word boundary, unless the next word needs a line of its own.
			for i := n; i > n/2; i-- {
				if remaining[i-1] == ' ' {
					n = i
					break
				}
			}
		}
		lines = append(lines, string(remaining[:n]))
		remaining = remaining[n:]
	}
	return lines, limit
}

func hintBounds(window image.Rectangle, point image.Point, width, height int, toolbar EditorToolbar) image.Rectangle {
	width = min(window.Dx(), width)
	height = min(window.Dy(), height)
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
