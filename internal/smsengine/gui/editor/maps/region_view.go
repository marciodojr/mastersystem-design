package maps

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func (s toolBox) Transform(i int) image.Rectangle {
	return inspectorCell(s.Body, s.Body.Max.Y-28, 28, i, len(Inspector.BrushControls))
}

func (r *Room) AttributeChoices() []string {
	if r.SelectionCount() == 1 {
		return []string{"0", "1"}
	}
	return []string{"0", "1", ""}
}

// With no pending edit, highlight the cell's actual value or Keep for a region.
func (r *Room) AttributeState(attribute MapBrushAttribute) (current int, active string) {
	current = r.selectionAttribute(func(cell *tilemap.Cell) int {
		if attribute == BrushPalette {
			return int(cell.Palette)
		}
		return priorityValue(cell.Priority)
	})
	active = r.Region.Attributes[attribute]
	if active == "" && current >= 0 && r.SelectionCount() == 1 {
		active = []string{"0", "1"}[current]
	}
	return current, active
}

func (s toolBox) Attribute(row, i, choices int) image.Rectangle {
	b := s.Body
	b.Min.X += min(112, b.Dx()*2/5)
	return inspectorCell(b, b.Min.Y+5+row*34, 28, i, choices)
}

func (w *Editor) ClickRegionField(s toolBox, cursor image.Point) bool {
	r := &w.Room
	switch s.ID {
	case "tile_transforms":
		for i, c := range Inspector.BrushControls {
			if cursor.In(s.Transform(i)) {
				if r.Region.geometry {
					if c.Action < len(RoomTransforms) {
						if err := r.Transfer(r.CaptureRegion(), image.Point{}, true, RoomTransforms[c.Action]); err != nil {
							w.Warn(err)
						}
					}
				} else if c.Action == len(RoomTransforms) {
					r.editSelection(func(cell *tilemap.Cell) { cell.Transform = tilemap.Identity })
				} else {
					r.transformSelection(RoomTransforms[c.Action])
				}
				return true
			}
		}
	case "attributes":
		choices := r.AttributeChoices()
		for row, c := range Inspector.BrushAttributes {
			for i, value := range choices {
				if cursor.In(s.Attribute(row, i, len(choices))) {
					if current, _ := r.AttributeState(c.Attribute); current != -2 {
						if len(choices) == 2 && i == current {
							value = ""
						}
						r.Region.Attributes[c.Attribute] = value
					}
					return true
				}
			}
		}
	}
	return false
}

func (w *Editor) drawRegionSection(v *ebiten.Image, s toolBox) {
	r := &w.Room
	state := r.Region
	b := s.Body
	count := r.SelectionCount()
	visual := r.selectionAttribute(func(c *tilemap.Cell) int { return int(c.Palette) }) != -2
	switch s.ID {
	case "region":
		bounds := r.regionBounds()
		if bounds.Empty() {
			w.toolLabel(v, b, 8, "No selection")
			w.toolLabel(v, b, 32, "Click or drag to select a region.")
		} else {
			size := bounds.Size()
			box := image.Rect(0, 4, 72, 52).Add(b.Min)
			ui.FillRect(v, box, theme.Background)
			scale := min(float64(box.Dx())/float64(size.X*tile.Side), float64(box.Dy())/float64(size.Y*tile.Side))
			if r.preview != nil {
				source := r.preview.SubImage(image.Rectangle{Min: bounds.Min.Mul(tile.Side), Max: bounds.Max.Mul(tile.Side)}).(*ebiten.Image)
				DrawScaled(v, source, box.Min, scale)
			}
			label := b
			label.Min.X += 76
			w.toolLabel(v, label, 5, fmt.Sprintf("%d × %d tiles · %d selected", size.X, size.Y, count))
			w.toolLabel(v, label, 27, fmt.Sprintf("%d × %d px", size.X*tile.Side, size.Y*tile.Side))
			w.drawPosition(v, b, bounds.Min)
		}
		for i, c := range s.Controls {
			active := c.ID == "cell" && state.single || c.ID == "rectangle" && !state.single
			w.inspectorButton(v, s.Control(i), c.Label, active, c.ID != "clear" || count > 0)
		}
	case "layers":
		for i, c := range s.Controls {
			active := c.ID == "visual" && !state.NoVisual || c.ID == "environment" && state.Environment || c.ID == "entities" && state.Entities
			w.inspectorButton(v, s.Control(i), c.Label, active, true)
		}
	case "clipboard":
		w.toolButtons(v, s, "", count > 0)
	case "tile_transforms":
		mode := "tiles"
		if state.geometry {
			mode = "geometry"
		}
		w.toolButtons(v, s, mode, true)
		for i, c := range Inspector.BrushControls {
			enabled := visual
			if state.geometry {
				enabled = count > 0 && c.Action < len(RoomTransforms)
			}
			w.transformControl(v, s.Transform(i), c, false, enabled)
		}
	case "attributes":
		choices := r.AttributeChoices()
		var keep string
		for _, c := range s.Controls {
			if c.ID == "keep" {
				keep = c.Label
			}
		}
		for row, c := range Inspector.BrushAttributes {
			current, active := r.AttributeState(c.Attribute)
			label := c.Label
			if current == -1 {
				label += " · mixed"
			} else if current >= 0 {
				label += fmt.Sprintf(" · %d", current)
			}
			box := b
			box.Max.X = s.Attribute(row, 0, len(choices)).Min.X
			w.toolLabel(v, box, 9+row*34, label)
			for i, value := range choices {
				name := keep
				if i < 2 {
					name = c.Choices[i]
				}
				w.inspectorButton(v, s.Attribute(row, i, len(choices)), name, active == value, visual)
			}
		}
		for i, c := range s.Controls {
			if c.ID == "apply" {
				w.inspectorButton(v, s.Control(i), c.Label, false, visual && state.Attributes != [2]string{})
			}
		}
	}
}

// Draw outside edges only, keeping the dashes in screen pixels at every zoom.
func (r *Room) drawSelection(v *ebiten.Image, origin, cell image.Point, hover bool, g tile.Project) {
	if r.Tool != SelectCells {
		return
	}
	size := r.CellSize()
	offset := image.Point{}
	selected := func(p image.Point) bool { return r.Selection[p] && r.included(p) }
	if r.selectionAnchor != nil && r.selectionDropValid {
		offset = r.selectionDelta
	}
	pending := r.Region.Pending && hover
	if pending {
		offset = cell.Sub(r.Region.Clipboard.Bounds.Min)
		selected = func(p image.Point) bool { _, ok := r.Region.Clipboard.cells[p]; return ok }
	}
	if pending || offset != (image.Point{}) {
		data := r.Region.Clipboard
		if !pending {
			data = r.CaptureRegion()
		}
		r.drawRegionGhost(v, g, data, origin.Add(offset.Mul(size)))
	}
	draw := func(p image.Point) {
		if !selected(p) {
			return
		}
		at := origin.Add(p.Add(offset).Mul(size))
		box := image.Rectangle{Min: at, Max: at.Add(image.Pt(size, size))}
		if !box.Overlaps(v.Bounds()) {
			return
		}
		ui.FillRect(v, box, color.NRGBA{82, 199, 247, 75})
		for _, dir := range [...]image.Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			if selected(p.Add(dir)) {
				continue
			}
			a := at
			if dir.X > 0 {
				a.X += size - 1
			}
			if dir.Y > 0 {
				a.Y += size - 1
			}
			step := image.Pt(1, 0)
			if dir.X != 0 {
				step = image.Pt(0, 1)
			}
			for i := 0; i < size; i += 8 {
				start, end := a.Add(step.Mul(i)), a.Add(step.Mul(min(i+5, size)))
				vector.StrokeLine(v, float32(start.X), float32(start.Y), float32(end.X), float32(end.Y), 2, color.RGBA{114, 222, 255, 255}, false)
			}
		}
	}
	if pending {
		for p := range r.Region.Clipboard.cells {
			draw(p)
		}
	} else {
		for p := range r.Selection {
			draw(p)
		}
	}
}

// Use the copied cells directly, even when Cut has removed the originals.
func (r *Room) drawRegionGhost(v *ebiten.Image, g tile.Project, data regionData, origin image.Point) {
	if data.Bounds.Empty() {
		return
	}
	dest := func(p image.Point) image.Point {
		return p.Sub(data.Bounds.Min).Mul(tile.Side)
	}
	pixels := image.NewRGBA(image.Rectangle{Max: data.Bounds.Size().Mul(tile.Side)})
	colors := Colors(r.MapPalettes(g))
	for point, cell := range data.cells {
		at := dest(point)
		if art := cell.artwork; art != nil && art.Tile >= 0 && art.Tile < len(g.Tiles) && art.Palette < 2 {
			tilepreview.Raster(pixels, at, art.Transform.Apply(g.Tiles[art.Tile]), colors[art.Palette], data.scenery)
		}
		if cell.environment != 0 {
			for i := 0; i < tile.Side; i++ {
				pixels.SetRGBA(at.X+i, at.Y+tile.Side-i-1, color.RGBA{255, 80, 72, 255})
			}
		}
	}
	for _, p := range data.placements {
		at := dest(image.Pt(p.Column, p.Row))
		tint := color.RGBA{255, 193, 64, 255}
		if p.Type == tilemap.Spawn {
			tint = color.RGBA{80, 231, 154, 255}
		}
		for i := 2; i < 6; i++ {
			pixels.SetRGBA(at.X+i, at.Y+4, tint)
			pixels.SetRGBA(at.X+4, at.Y+i, tint)
		}
	}
	ghost := r.Region.Ghost
	if ghost == nil || ghost.Bounds() != pixels.Bounds() {
		ghost = ebiten.NewImage(pixels.Bounds().Dx(), pixels.Bounds().Dy())
		r.Region.Ghost = ghost
	}
	ghost.WritePixels(pixels.Pix)
	var op ebiten.DrawImageOptions
	at := origin.Add(data.Bounds.Min.Mul(r.CellSize()))
	op.GeoM.Scale(float64(r.Zoom), float64(r.Zoom))
	op.GeoM.Translate(float64(at.X), float64(at.Y))
	op.ColorScale.ScaleAlpha(.7)
	v.DrawImage(ghost, &op)
}
