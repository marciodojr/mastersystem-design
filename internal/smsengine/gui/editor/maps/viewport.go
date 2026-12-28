package maps

import (
	"image"
	"math"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

type Viewport struct {
	Fit    bool
	Pan    ui.CanvasPan
	Scroll ui.CanvasScroll
	Panel  ui.CanvasPanel
	Zoom   int
	Offset image.Point
}

func (view Viewport) CellSize() int { return view.Zoom * tile.Side }

func (view Viewport) ContentSize() image.Point {
	return image.Pt(tilemap.Columns, tilemap.Rows).Mul(view.CellSize())
}

func (view Viewport) Content() ui.CanvasContent {
	return view.Panel.Content(view.ContentSize(), view.Offset)
}

func (view Viewport) ContentOrigin() image.Point { return view.Content().Bounds.Min }

func (view *Viewport) SetPanel(panel ui.CanvasPanel) {
	if view.Panel != panel {
		view.Panel = panel
		if view.Fit {
			view.Zoom = max(1, min(ui.ZoomSteps, panel.Viewport.Dx()/(tilemap.Columns*tile.Side), panel.Viewport.Dy()/(tilemap.Rows*tile.Side)))
			view.Offset = image.Point{}
		}
		view.Pan = ui.CanvasPan{}
		view.Scroll = ui.CanvasScroll{}
		view.SetOffset(view.Offset)
	}
}

func (view Viewport) ScrollLimit() image.Point { return view.Content().Limit }

func (view *Viewport) SetOffset(offset image.Point) {
	view.Offset = view.Panel.Content(view.ContentSize(), offset).Offset
}

func (view *Viewport) SetZoom(zoom int) {
	view.Fit = false
	if view.Zoom == zoom {
		return
	}
	offset := view.Offset.Mul(zoom).Div(max(1, view.Zoom))
	view.Zoom = zoom
	view.SetOffset(offset)
}

// Navigate applies identical wheel gestures to Map and sheet placement.
func (view *Viewport) Navigate(in interaction.Input, cursor image.Point) {
	x, y, zoom := in.CanvasWheelAt(cursor, view.Panel.Viewport)
	view.ZoomByWheel(cursor, zoom)
	view.ScrollBy(x, y)
}

func (view *Viewport) ZoomByWheel(cursor image.Point, delta float64) {
	if delta == 0 || !cursor.In(view.Panel.Viewport) {
		return
	}
	zoom := ui.ZoomByWheel(view.Zoom, delta)
	if zoom == view.Zoom {
		return
	}
	position := cursor.Sub(view.ContentOrigin()).Mul(zoom).Div(view.Zoom)
	view.Zoom = zoom
	view.Offset = image.Point{}
	view.SetOffset(view.ContentOrigin().Add(position).Sub(cursor))
}

func (view *Viewport) ScrollBy(x, y float64) {
	if x == 0 && y == 0 {
		return
	}
	step := float64(view.CellSize())
	delta := image.Pt(int(math.Round(-x*step)), int(math.Round(-y*step)))
	view.SetOffset(view.Offset.Add(delta))
}

func (view Viewport) CellAt(cursor image.Point) (image.Point, bool) {
	if view.Zoom == 0 || !cursor.In(view.Panel.Viewport) {
		return image.Point{}, false
	}
	position := cursor.Sub(view.ContentOrigin())
	if !position.In(image.Rectangle{Max: view.ContentSize()}) {
		return image.Point{}, false
	}
	return position.Div(view.CellSize()), true
}

func (view *Viewport) UpdateViewport(cursor image.Point, clicked, pressed bool) bool {
	return view.Scroll.Update(view.Content().Bars, &view.Offset, cursor, clicked, pressed)
}
