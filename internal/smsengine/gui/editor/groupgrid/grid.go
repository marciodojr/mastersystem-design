// Package groupgrid provides the group picture browser shared by Map, Tiles and Sprites.
// The host supplies names, artwork, selection and the text field's history.
package groupgrid

import (
	"image"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

type Browser struct {
	preview            *ebiten.Image
	lastPreview        Preview
	differs            bool
	PickerRow          int
	HideGrid, Dragging bool
	grab               int
	wheelRows          float64
	pictures           *ebiten.Image
	key                [4]int
	colors             tile.PalettePair
}

type Layout struct {
	Panel, Bounds       image.Rectangle
	Cell, Columns, Rows int
}

const (
	DefaultZoom    = 3
	scrollbarWidth = 12
	MinHeight      = 24 * ui.GroupGridRows
)

// PreferredHeight gives two thirds of the spare horizontal space to the
// pictures. Reserve the scrollbar before measuring, round to whole pixels
// and keep cells square. Short inspectors clip rows, not individual cells.
func PreferredHeight(width, height int) int {
	usable := max(1, width-scrollbarWidth)
	base := min(usable/ui.GroupGridColumns, max(height, MinHeight)/ui.GroupGridRows)
	spare := usable - base*ui.GroupGridColumns
	cell := base + (2*spare+3*ui.GroupGridColumns/2)/(3*ui.GroupGridColumns)
	return max(1, cell) * ui.GroupGridRows
}

// New fits the configured grid before applying the user's zoom. Keep the same
// viewport when zooming so the controls below the grid do not move.
func New(panel image.Rectangle, zoom int) Layout {
	width := max(1, panel.Dx()-scrollbarWidth)
	base := max(1, min(width/ui.GroupGridColumns, panel.Dy()/ui.GroupGridRows))
	panel.Max.Y = panel.Min.Y + base*ui.GroupGridRows
	cell := max(1, min(base*ui.GroupGridColumns, panel.Dy(), base*zoom/DefaultZoom))
	cols, rows := max(1, base*ui.GroupGridColumns/cell), max(1, panel.Dy()/cell)
	origin := panel.Min.Add(image.Pt((width-cols*cell)/2, 0))
	return Layout{panel, image.Rectangle{Min: origin, Max: origin.Add(image.Pt(cols, rows).Mul(cell))}, cell, cols, rows}
}

// ClipRows keeps the configured thumbnail size and columns, but scrolls by
// the rows visible inside the inspector. Keep one row for a partial picture.
func (g Layout) ClipRows(clip image.Rectangle) Layout {
	visible := g.Panel.Intersect(clip)
	if visible.Empty() || g.Cell == 0 || visible == g.Panel {
		return g
	}
	g.Panel = visible
	g.Rows = max(1, min(g.Rows, visible.Dy()/g.Cell))
	g.Bounds.Min.Y = visible.Min.Y
	g.Bounds.Max.Y = visible.Min.Y + g.Rows*g.Cell
	return g
}

func Filter(dst []int, query string, count int, name func(int) string) []int {
	q := strings.ToLower(strings.TrimSpace(query))
	dst = dst[:0]
	for i := range count {
		if q == "" || strings.Contains(strings.ToLower(name(i)), q) {
			dst = append(dst, i)
		}
	}
	return dst
}

func (g Layout) Limit(count int) int {
	if g.Columns == 0 {
		return 0
	}
	return max(0, (count+g.Columns-1)/g.Columns-g.Rows)
}

func (g Layout) Window(row, count int) (int, int) {
	start := min(max(0, row*g.Columns), count)
	return start, min(start+g.Columns*g.Rows, count)
}

func (g Layout) Picture(i int) image.Rectangle {
	at := image.Pt(i%g.Columns, i/g.Columns).Mul(g.Cell)
	return image.Rectangle{Min: at, Max: at.Add(image.Pt(g.Cell, g.Cell))}
}

func (g Layout) Index(cursor image.Point, row int) int {
	cell := cursor.Sub(g.Bounds.Min).Div(g.Cell)
	return (row+min(max(0, cell.Y), g.Rows-1))*g.Columns + min(max(0, cell.X), g.Columns-1)
}

// ResetScroll starts a new filtered list without carrying the previous wheel gesture.
func (s *Browser) ResetScroll() {
	s.PickerRow = 0
	s.wheelRows = 0
}

func (s *Browser) Clamp(g Layout, count int) {
	limit := g.Limit(count)
	s.PickerRow = min(max(0, s.PickerRow), limit)
	if (s.PickerRow == 0 && s.wheelRows < 0) || (s.PickerRow == limit && s.wheelRows > 0) {
		s.wheelRows = 0
	}
}

// Wheel preserves the picture under the pointer when the host reflows its panel.
// Let the containing inspector scroll if all pictures already fit.
func (s *Browser) Wheel(in interaction.Input, cursor image.Point, clip image.Rectangle, g Layout, count, zoom int, resize func(int) Layout) bool {
	_, scroll, delta := in.CanvasWheelAt(cursor, g.Panel.Intersect(clip))
	if delta == 0 {
		if g.Limit(count) == 0 {
			s.wheelRows = 0
			return false
		}
		if scroll == 0 {
			return false
		}
		s.wheelRows -= scroll
		rows := int(s.wheelRows)
		s.wheelRows -= float64(rows)
		s.PickerRow += rows
		s.Clamp(g, count)
		return true
	}
	s.wheelRows = 0
	nextZoom := ui.ZoomByWheel(zoom, delta)
	if nextZoom != zoom && g.Columns > 0 {
		slot := min(max(0, count-1), g.Index(cursor, s.PickerRow))
		next := resize(nextZoom)
		if next.Columns > 0 {
			s.PickerRow = slot/next.Columns - next.Index(cursor, 0)/next.Columns
			s.Clamp(next, count)
		}
	}
	return true
}

func (s *Browser) Scrollbar(g Layout, count int) ui.Scrollbar {
	track := image.Rect(g.Panel.Max.X-10, g.Bounds.Min.Y, g.Panel.Max.X, min(g.Bounds.Max.Y, g.Panel.Max.Y))
	return ui.LayoutScrollbarWithMinThumb(track, true, g.Rows, g.Limit(count), s.PickerRow, min(24, max(8, track.Dy()/3)))
}

func (s *Browser) Drag(cursor image.Point, clicked, pressed bool, bar ui.Scrollbar) bool {
	if !pressed || bar.Thumb.Empty() {
		s.Dragging = false
	}
	if clicked && !bar.Thumb.Empty() && cursor.In(bar.Track) {
		s.wheelRows = 0
		s.Dragging = true
		s.grab = bar.Grab(cursor)
	}
	if !s.Dragging {
		return false
	}
	s.PickerRow = bar.OffsetAt(cursor, s.grab)
	return true
}

// Items indexes the host's groups in filtered display order. Dirty invalidates
// artwork when pixels or group membership change without a layout change.
type Items struct {
	Slots    []int
	Selected int
	Hint     func(int) string
	Colors   tile.PalettePair
	Dirty    bool
	Picture  func(int) (Source, image.Rectangle)
}

func (s *Browser) Dispose() {
	if s.preview != nil {
		s.preview.Dispose()
		s.preview = nil
	}
	if s.pictures != nil {
		s.pictures.Dispose()
		s.pictures = nil
	}
}

func (s *Browser) Draw(screen *ebiten.Image, theme ui.Theme, g Layout, items Items) {
	if g.Bounds.Empty() {
		return
	}
	ui.FillRect(screen, g.Panel, theme.Panel)
	slots := items.Slots
	start, end := g.Window(s.PickerRow, len(slots))
	key := [4]int{start, end, g.Columns, g.Rows}
	if s.pictures == nil || s.pictures.Bounds().Size() != g.Bounds.Size() {
		if s.pictures != nil {
			s.pictures.Dispose()
		}
		s.pictures = ebiten.NewImage(g.Bounds.Dx(), g.Bounds.Dy())
		items.Dirty = true
	}
	if items.Dirty || s.key != key || s.colors != items.Colors {
		img := image.NewRGBA(s.pictures.Bounds())
		colors := tilepreview.Colors(items.Colors)
		for i, index := range slots[start:end] {
			source, region := items.Picture(index)
			source.Paint(img, g.Picture(i).Inset(3), region, colors, tile.Identity, nil)
		}
		s.pictures.WritePixels(img.Pix)
		s.key, s.colors = key, items.Colors
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(float64(g.Bounds.Min.X), float64(g.Bounds.Min.Y))
	screen.DrawImage(s.pictures, &op)
	for i, index := range slots[start:end] {
		b := g.Picture(i).Add(g.Bounds.Min)
		if !b.Overlaps(screen.Bounds()) {
			continue
		}
		ui.Pointer(screen, b)
		if ui.Hovered(screen, b) {
			ui.Hint(screen, b, items.Hint(index))
		}
		tint, width := theme.Border, float32(1)
		if index == items.Selected {
			tint, width = theme.Focus, 2
		} else if s.HideGrid {
			continue
		}
		vector.StrokeRect(screen, float32(b.Min.X)+1, float32(b.Min.Y)+1, float32(b.Dx()-2), float32(b.Dy()-2), width, tint, false)
	}
	theme.DrawScrollbar(screen, s.Scrollbar(g, len(slots)))
}
