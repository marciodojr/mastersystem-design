package ui

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// TabStrip keeps the visible range. The editor owns the documents and their views.
type TabStrip struct {
	First  int
	Reveal bool
	width  int
}

type DocumentTabs struct {
	Count, Active         int
	ScrollHint, CloseHint string
	Label                 func(int) (name string, dirty bool)
	Select, Close         func(int)
}

func tabBox(x, y, width, height int) image.Rectangle {
	return image.Rect(x, y, x+width, y+height)
}

// LayoutDocumentTabs reclaims the row when only one document is open.
func LayoutDocumentTabs(center *image.Rectangle, count int) image.Rectangle {
	if count < 2 {
		return image.Rectangle{}
	}
	bar := tabBox(center.Min.X, center.Min.Y, center.Dx(), 34)
	center.Min.Y = bar.Max.Y
	return bar
}

// Show uses the same geometry for input (nil screen) and drawing.
func (t *TabStrip) Show(screen *ebiten.Image, theme Theme, face *text.GoTextFaceSource, bar image.Rectangle, cursor image.Point, clicked bool, wheel float64, tabs DocumentTabs) bool {
	if bar.Empty() || tabs.Count < 2 {
		return false
	}
	// A narrower window can hide the active tab even when the active ID
	// did not change. Keep manual scrolling independent between resizes.
	if t.width != bar.Dx() {
		t.Reveal = true
		t.width = bar.Dx()
	}
	over := cursor.In(bar)
	count := min(tabs.Count, max(1, bar.Dx()/136))
	if count < tabs.Count {
		count = max(1, (bar.Dx()-60)/136)
		bar.Max.X -= 60
		if screen == nil && over {
			if wheel > 0 {
				t.First--
			} else if wheel < 0 {
				t.First++
			}
		}
		for i, arrow := range []string{"‹", "›"} {
			r := tabBox(bar.Max.X+i*30, bar.Min.Y, 28, bar.Dy()-2)
			if screen != nil {
				theme.DrawCenteredButton(screen, face, r, arrow, SelectionState(false, cursor.In(r)), 1)
				Pointer(screen, r)
				Hint(screen, r, tabs.ScrollHint)
			} else if clicked && cursor.In(r) {
				t.First += 2*i - 1
			}
		}
	}
	if t.Reveal {
		i := tabs.Active
		t.First = max(i-count+1, min(i, t.First))
		t.Reveal = false
	}
	t.First = max(0, min(t.First, tabs.Count-count))
	width := min(148, bar.Dx()/count)
	for j := range count {
		index := t.First + j
		r := tabBox(bar.Min.X+j*width, bar.Min.Y, width-2, bar.Dy()-2)
		closeBox := tabBox(r.Max.X-27, r.Min.Y, 27, r.Dy())
		hover := cursor.In(r)
		if screen == nil {
			if clicked && hover {
				if cursor.In(closeBox) {
					tabs.Close(index)
				} else if index != tabs.Active {
					tabs.Select(index)
				}
				return true
			}
			continue
		}
		name, dirty := tabs.Label(index)
		fill := theme.Control
		if index == tabs.Active {
			fill = theme.Accent
		} else if hover {
			fill = theme.Hover
		}
		FillRect(screen, r, fill)
		if index == tabs.Active {
			FillRect(screen, tabBox(r.Min.X, r.Min.Y, r.Dx(), 2), theme.Focus)
		}
		theme.DrawCaption(screen, face, tabBox(r.Min.X+8, r.Min.Y, r.Dx()-35, r.Dy()), name)
		hint := name
		center := closeBox.Min.Add(closeBox.Size().Div(2))
		x, y := float32(center.X), float32(center.Y)
		const radius = 6
		if hover {
			// Inset the diagonals so their stroke fits the dot's diameter.
			const arm = radius - 0.75
			vector.StrokeLine(screen, x-arm, y-arm, x+arm, y+arm, 2, theme.Text, true)
			vector.StrokeLine(screen, x-arm, y+arm, x+arm, y-arm, 2, theme.Text, true)
			if cursor.In(closeBox) {
				hint = tabs.CloseHint + " " + name
			}
		} else if dirty {
			vector.FillCircle(screen, x, y, radius, theme.Text, true)
		}
		Pointer(screen, r)
		Hint(screen, r, hint)
	}
	return over
}
