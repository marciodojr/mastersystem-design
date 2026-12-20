package tiles

import (
	"fmt"
	"image"
	"image/color"
	"maps"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/edit"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetgen"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func (p *generatorPanel) fitPreview() {
	p.previewZoom = 0
	p.previewOffset = image.Point{}
}

func (p *generatorPanel) content(panel ui.CanvasPanel) ui.CanvasContent {
	if p.previewZoom == 0 {
		bounds := p.draft.Bounds()
		if bounds.Empty() {
			bounds = image.Rect(11, 9, 21, 15)
		}
		v := panel.Viewport.Size()
		p.previewZoom = max(1, min(12, (v.X-16)/(8*bounds.Dx()), (v.Y-16)/(8*bounds.Dy())))
		p.previewOffset = bounds.Min.Add(bounds.Max).Mul(4 * p.previewZoom).Sub(v.Div(2))
	}
	c := panel.Content(draftGrid.Size().Mul(8*p.previewZoom), p.previewOffset)
	p.previewOffset = c.Offset
	return c
}

func (p *generatorPanel) zoomPreview(panel ui.CanvasPanel, cursor image.Point, delta int) {
	c := p.content(panel)
	p.zoomAt(panel, c, draftGrid.Size().Mul(8), cursor, delta)
	p.content(panel)
}

func (p *generatorPanel) cell(c ui.CanvasContent, cursor image.Point) image.Point {
	size := p.stamp().size
	return edit.StampOrigin(cursor.Sub(c.Bounds.Min), 8*p.previewZoom, size, draftGrid.Size()).Add(size.Div(2))
}

func (e *editor) draftInput(panel ui.CanvasPanel, clicked bool) {
	p := &e.generation
	c := p.content(panel)
	inside := e.cursor.In(c.Bounds.Intersect(panel.Viewport))
	held := e.Events.Left.Down
	if p.stroke.Active() {
		if e.Events.Pressed("cancel") {
			p.stroke.Cancel()
			return
		}
		if inside {
			p.stroke.Route(true, true, p.cell(c, e.cursor), true)
		}
		if !held {
			p.stroke.Release()
		}
		return
	}
	if p.dragCanvas(e, panel, c, clicked) {
		return
	}
	if clicked && inside {
		e.startStamp(p.cell(c, e.cursor))
		return
	}
	x, y, z := e.Events.CanvasWheelAt(e.cursor, panel.Viewport)
	if z != 0 {
		p.zoomPreview(panel, e.cursor, wheelStep(z))
	} else {
		p.previewOffset = ui.ScrollCanvas(c.Offset, c.Limit, x, y)
	}
}

// Native-resolution surfaces keep the cost of zoom and hover independent
// of the number of pixels in the enlarged sheet.
type draftPicture struct {
	img   *ebiten.Image
	cells assetgen.Draft
}

func (cache *draftPicture) dispose() {
	if cache.img != nil {
		cache.img.Deallocate()
	}
	*cache = draftPicture{}
}
func (cache *draftPicture) draw(view *ebiten.Image, cells assetgen.Draft, pos image.Point, z int, alpha float32) {
	bounds := cells.Bounds()
	if bounds.Empty() {
		return
	}
	if !maps.Equal(cells, cache.cells) {
		bitmap := image.NewRGBA(image.Rectangle{Max: bounds.Size().Mul(tile.Side)})
		for at, piece := range cells {
			palette := tilepreview.Colors(tile.PalettePair{piece.Palette})
			tilepreview.Raster(bitmap, at.Sub(bounds.Min).Mul(tile.Side), piece.Pixels, palette[0], false)
		}
		if cache.img == nil || cache.img.Bounds() != bitmap.Bounds() {
			cache.dispose()
			cache.img = ebiten.NewImageFromImage(bitmap)
		} else {
			cache.img.WritePixels(bitmap.Pix)
		}
		cache.cells = maps.Clone(cells)
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(float64(z), float64(z))
	op.GeoM.Translate(float64(pos.X), float64(pos.Y))
	op.ColorScale.ScaleAlpha(alpha)
	view.DrawImage(cache.img, &op)
}

func (e *editor) drawGenerationPreview(s *ebiten.Image, l editorLayout) {
	p := &e.generation
	panel := l.panel
	c := p.content(panel)
	z := p.previewZoom
	cell := 8 * z
	bounds := p.draft.Bounds()
	dims := tileLabels["gen_empty"]
	if !bounds.Empty() {
		dims = generatedSize(bounds.Dx(), bounds.Dy())
	}
	title := e.project.NextSheetName() + "    " + dims
	stamp := p.stamp()
	name := p.kind()
	if p.role == 0 {
		name += " " + tileLabels[pieceKeys[p.piece]]
	}
	if !p.fixed() && (stamp.size.X == 1 || p.piece == 5 && stamp.size.Y == 1) {
		name += fmt.Sprintf(" %d", p.selected+1)
	}
	status := fmt.Sprintf("%s · %s · %d × %d", tileLabels["stamp"], name, stamp.size.X, stamp.size.Y)
	if p.picked != nil {
		status = "Stamp · Picked tile"
	}
	if p.tool != "stamp" {
		status = map[string]string{"erase": "Eraser · Clear a tile", "pick": "Pick a tile to stamp"}[p.tool]
	}
	if p.conflict != nil {
		status = tileLabels["gen_conflict"]
	}
	hover := e.cursor.In(panel.Viewport.Intersect(c.Bounds)) && !p.pan.Active() && !p.stroke.Active() && p.inspector.menuID == ""
	center := p.cell(c, e.cursor)
	target := stamp.bounds(center)
	valid := target.In(draftGrid)
	if hover && !valid {
		status = "Move the entire stamp inside the canvas"
		ui.CursorTarget(s, panel.Viewport, ebiten.CursorShapeNotAllowed)
	}
	view := theme.DrawCanvas(s, e.face, panel, title, fmt.Sprintf("%s · %d×", status, z))
	e.label(s, tileLabels["draft"], panel.Header.Max.X-46, panel.Header.Min.Y+10, ui.DropdownFontSize, theme.Caution)
	theme.DrawCanvasScrollbars(s, c)
	p.pan.Cursor(s, panel.Viewport)
	rect(view, c.Bounds, theme.Control)
	frame := func(b image.Rectangle) image.Rectangle {
		return image.Rectangle{Min: b.Min.Mul(cell), Max: b.Max.Mul(cell)}.Add(c.Bounds.Min)
	}
	if !bounds.Empty() {
		rect(view, frame(bounds), tilepreview.Color(assetgen.Background))
		p.canvas.draw(view, p.draft, frame(bounds).Min, z, 1)
	}
	if p.grid {
		tilepreview.Grid(view, c.Bounds.Min, cell, 32, 24, true, color.NRGBA{R: 13, G: 18, B: 25, A: 105})
	}
	if !bounds.Empty() {
		border(view, frame(bounds), 1, theme.Caution)
		if p.conflict != nil {
			pt := p.conflict.Cell
			border(view, frame(image.Rectangle{Min: pt, Max: pt.Add(image.Pt(1, 1))}), 2, theme.Warning)
		}
	}
	if hover {
		tint := theme.Focus
		if !valid {
			tint = theme.Warning
		} else if p.tool == "stamp" {
			ghost := make(assetgen.Draft)
			stamp.place(ghost, stamp.size.Div(2))
			p.ghost.draw(view, ghost, frame(target).Min, z, .75)
		}
		border(view, frame(target), 2, tint)
	}
}
