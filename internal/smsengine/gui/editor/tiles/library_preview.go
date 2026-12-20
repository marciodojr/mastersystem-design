package tiles

import (
	"fmt"
	"image"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileset"
)

// Keep the sheet at native resolution, including long animation strips.
// Splitting the texture avoids backend size limits without resampling tiles.
type sheetTexture struct {
	at    image.Point
	image *ebiten.Image
}

type sheetComparison struct {
	set      tileset.Set
	mode     int
	textures []sheetTexture
	game     [tile.Colors]byte
	changed  int
}

func (c *sheetComparison) disposeTextures() {
	for _, part := range c.textures {
		part.image.Dispose()
	}
	c.textures = nil
}

func (c *sheetComparison) clear() {
	c.disposeTextures()
	*c = sheetComparison{}
}

func (c *sheetComparison) render(mode int, game [tile.Colors]byte) error {
	if len(c.textures) > 0 && mode == c.mode && c.game == game {
		return nil
	}
	set := c.set
	changed := 0
	if mode != 0 {
		pair, _ := set.Palettes()
		for _, cell := range set.Cells {
			for _, index := range set.Patterns[cell.Pattern] {
				if pair[cell.Palette][index] != game[index] {
					changed++
					break
				}
			}
		}
		set.Palette = game
		set.OtherPalette = &set.Palette
	}
	img, err := set.Preview()
	if err != nil {
		return err
	}
	c.disposeTextures()
	const side = 2048
	for y := 0; y < img.Rect.Dy(); y += side {
		for x := 0; x < img.Rect.Dx(); x += side {
			r := box(x, y, side, side).Intersect(img.Rect)
			c.textures = append(c.textures, sheetTexture{r.Min, ebiten.NewImageFromImage(img.SubImage(r))})
		}
	}
	c.mode, c.game, c.changed = mode, game, changed
	return nil
}

func (p *tileSetLibraryPanel) pixels() image.Point {
	set := &p.comparison.set
	return image.Pt(set.Columns, set.Rows).Mul(tile.Side)
}

func (p *tileSetLibraryPanel) content(panel ui.CanvasPanel) ui.CanvasContent {
	pixels := p.pixels()
	if p.previewZoom == 0 {
		v := panel.Viewport.Size()
		zoom := min(32, v.X/pixels.X, v.Y/pixels.Y)
		size := pixels.Mul(zoom)
		if zoom == 0 {
			size = pixels.Mul(v.X).Div(pixels.X)
			if size.Y > v.Y {
				size = pixels.Mul(v.Y).Div(pixels.Y)
			}
			size.X, size.Y = max(1, size.X), max(1, size.Y)
		}
		return panel.Content(size, image.Point{})
	}
	return panel.Content(pixels.Mul(p.previewZoom), p.previewOffset)
}

func (p *tileSetLibraryPanel) cellAt(panel ui.CanvasPanel, c ui.CanvasContent, cursor image.Point) int {
	if !cursor.In(panel.Viewport.Intersect(c.Bounds)) {
		return -1
	}
	pos := cursor.Sub(c.Bounds.Min)
	pt := image.Pt(pos.X*p.comparison.set.Columns/c.Bounds.Dx(), pos.Y*p.comparison.set.Rows/c.Bounds.Dy())
	i := pt.Y*p.comparison.set.Columns + pt.X
	if i >= len(p.comparison.set.Cells) {
		return -1
	}
	return i
}

func (p *tileSetLibraryPanel) zoomPreview(panel ui.CanvasPanel, cursor image.Point, delta int) {
	if len(p.comparison.set.Cells) == 0 {
		return
	}
	pixels := p.pixels()
	c := p.content(panel)
	if delta < 0 && c.Bounds.Dx() <= pixels.X && (pixels.X > panel.Viewport.Dx() || pixels.Y > panel.Viewport.Dy()) {
		p.previewZoom = 0
		return
	}
	p.zoomAt(panel, c, pixels, cursor, delta)
}

func (e *editor) libraryCanvasInput(panel ui.CanvasPanel, clicked bool) {
	p := &e.setLibrary
	if len(p.comparison.set.Cells) == 0 {
		return
	}
	c := p.content(panel)
	p.previewOffset = c.Offset
	if p.dragCanvas(e, panel, c, clicked) {
		return
	}
	if i := p.cellAt(panel, c, e.cursor); clicked && i >= 0 {
		p.cell = i
		return
	}
	x, y, z := e.Events.CanvasWheelAt(e.cursor, panel.Viewport)
	if z != 0 {
		p.zoomPreview(panel, e.cursor, wheelStep(z))
	} else {
		p.previewOffset = ui.ScrollCanvas(c.Offset, c.Limit, x, y)
	}
}

func (e *editor) libraryHeader(l editorLayout) (string, string) {
	set := &e.setLibrary.comparison.set
	// Fit can shrink below native size. Use the longer axis to minimize rounding.
	size := l.content.Bounds.Size()
	zoom := float64(max(size.X, size.Y)) / float64(max(set.Columns, set.Rows)*tile.Side)
	return e.sheetHeader(l.panel.Header, set.Name, set.Columns, set.Rows, zoom, " · "+groupCount(len(set.Groups)))
}

func (e *editor) drawLibraryPreview(s *ebiten.Image, l editorLayout) {
	p := &e.setLibrary
	comp := &p.comparison
	set := &comp.set
	panel := l.panel
	if len(set.Cells) == 0 {
		title := tileLabels["library_sets"]
		if p.publish {
			title = tileLabels["project_sets"]
		}
		theme.DrawCanvas(s, e.face, panel, title, tileLabels["library_select"])
		return
	}
	title, full := e.libraryHeader(l)
	if ui.Hovered(s, panel.Header) {
		ui.Hint(s, panel.Header, full)
	}
	if err := comp.render(comp.mode, e.mapBank(max(0, comp.mode-1))); err != nil {
		theme.DrawCanvas(s, e.face, panel, title, "Preview unavailable")
		return
	}
	c := l.content
	status := fmt.Sprintf("Tile (%d, %d)", p.cell%set.Columns, p.cell/set.Columns)
	if p.review {
		status = fmt.Sprintf(tileLabels["library_check"], groupCount(len(set.Groups)))
	} else if !p.publish {
		status += "   ·   " + strings.Replace(e.importNotice(p.preview), "Copy changes colors", "Map changes colors", 1)
	}
	view := theme.DrawCanvas(s, e.face, panel, title, status)
	theme.DrawCanvasScrollbars(s, c)
	p.pan.Cursor(s, panel.Viewport)
	size := p.pixels()
	for _, part := range comp.textures {
		var op ebiten.DrawImageOptions
		op.GeoM.Translate(float64(part.at.X), float64(part.at.Y))
		op.GeoM.Scale(float64(c.Bounds.Dx())/float64(size.X), float64(c.Bounds.Dy())/float64(size.Y))
		op.GeoM.Translate(float64(c.Bounds.Min.X), float64(c.Bounds.Min.Y))
		view.DrawImage(part.image, &op)
	}
	p.sheetGuides.draw(view, l, c.Bounds.Min, size)
	cell := func(i int) image.Rectangle {
		x, y := i%set.Columns, i/set.Columns
		return image.Rect(x*c.Bounds.Dx()/set.Columns, y*c.Bounds.Dy()/set.Rows, (x+1)*c.Bounds.Dx()/set.Columns, (y+1)*c.Bounds.Dy()/set.Rows).Add(c.Bounds.Min)
	}
	if c.Bounds.Dx() < set.Columns*2 || c.Bounds.Dy() < set.Rows*2 {
		return
	}
	if len(set.Cells) > 1 {
		border(view, cell(p.cell), 1, theme.Caution)
	}
	if i := p.cellAt(panel, c, e.cursor); i >= 0 && !p.pan.Active() {
		border(view, cell(i), 1, theme.Text)
		ui.Pointer(view, cell(i))
		if !p.publish {
			ui.Hint(view, cell(i), tileLabels["library_inspect"])
		}
	}
}
