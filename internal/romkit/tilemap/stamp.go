package tilemap

import (
	"fmt"
	"image"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// Stamp captures one complete brush at press time. Missing cells are transparent
// to the operation, but the whole footprint must fit in the destination.
type Stamp struct {
	Size  image.Point
	Cells []StampCell
}
type StampCell struct {
	Offset image.Point
	Cell   Cell
}

// TransformPoint uses the same orientation as tile.Transform.Apply, including
// swapping the axes of a non-square brush for quarter turns.
func TransformPoint(at, size image.Point, t tile.Transform) (image.Point, image.Point) {
	x, y := at.X, at.Y
	right, bottom := size.X-1-x, size.Y-1-y
	swapped := image.Pt(size.Y, size.X)
	switch t {
	case tile.FlipHorizontal:
		return image.Pt(right, y), size
	case tile.FlipVertical:
		return image.Pt(x, bottom), size
	case tile.Rotate180:
		return image.Pt(right, bottom), size
	case tile.Rotate90:
		return image.Pt(bottom, x), swapped
	case tile.Rotate270:
		return image.Pt(y, right), swapped
	case tile.FlipDiagonal:
		return image.Pt(y, x), swapped
	case tile.FlipAntidiagonal:
		return image.Pt(bottom, right), swapped
	}
	return at, size
}

// SheetStamp resolves only the cells being painted. Any newly allocated
// patterns belong to the returned draft until the stroke is committed.
func SheetStamp(p tile.Project, id tile.SetID, region image.Rectangle, orientation tile.Transform, palette *byte, priority, skip bool) (Stamp, tile.Project, error) {
	var stamp Stamp
	s, ok := p.SheetFor(id)
	if !ok || region.Empty() || !region.In(image.Rect(0, 0, s.Columns, s.Rows)) {
		return stamp, p, fmt.Errorf("select a group on the current sheet")
	}
	_, stamp.Size = TransformPoint(image.Point{}, region.Size(), orientation)
	if stamp.Size.X > Columns || stamp.Size.Y > Rows {
		return stamp, p, fmt.Errorf("group exceeds the 32 × 24 room")
	}
	var mask map[image.Point]bool
	if skip {
		var err error
		mask, err = p.NonblankCells(id, region, nil)
		if err != nil {
			return stamp, p, err
		}
	}
	var positions []int
	for y := region.Min.Y; y < region.Max.Y; y++ {
		for x := region.Min.X; x < region.Max.X; x++ {
			i := y*s.Columns + x
			pt := image.Pt(x, y)
			if i >= len(s.Cells) || skip && !mask[pt] {
				continue
			}
			c := s.Cells[i]
			offset, _ := TransformPoint(pt.Sub(region.Min), region.Size(), orientation)
			cell := Cell{Transform: c.Transform.Then(orientation), Palette: c.Palette, Priority: priority}
			if palette != nil {
				cell.Palette = *palette
			}
			stamp.Cells = append(stamp.Cells, StampCell{offset, cell})
			positions = append(positions, i)
		}
	}
	draft, err := p.PlacementDraft(id, positions)
	if err != nil {
		return Stamp{}, p, err
	}
	p = draft
	s, _ = p.SheetFor(id)
	slots := make(map[tile.TileID]int, len(p.Tiles))
	for i, c := range p.Catalog.Slots {
		slots[c.ID] = i
	}
	for i, pos := range positions {
		c := s.Cells[pos]
		slot, ok := slots[c.TileID]
		if !ok || slot >= PatternLimit && !p.Catalog.Slots[slot].SheetOnly {
			return Stamp{}, p, fmt.Errorf("group needs more background pattern slots")
		}
		stamp.Cells[i].Cell.Tile = slot
	}
	return stamp, p, nil
}

func (s Stamp) Fits(at image.Point) bool {
	return at.X >= 0 && at.Y >= 0 && at.X <= Columns-s.Size.X && at.Y <= Rows-s.Size.Y
}

// Paint calls beforeChange just before the first actual write at this anchor.
func (s Stamp) Paint(l Layers, at image.Point, scenery bool, beforeChange func()) bool {
	if !s.Fits(at) {
		return false
	}
	changed := false
	for _, entry := range s.Cells {
		pt := at.Add(entry.Offset)
		old := &l.Visual[pt.Y][pt.X]
		if scenery {
			old = l.Scenery[pt.Y][pt.X]
		}
		if old != nil && *old == entry.Cell {
			continue
		}
		if !changed {
			beforeChange()
			changed = true
		}
		if scenery {
			c := entry.Cell
			l.Scenery[pt.Y][pt.X] = &c
		} else {
			*old = entry.Cell
		}
	}
	return changed
}

// Match recognizes a complete stamp from any of its painted cells.
// A skipped cell cannot identify the group, even if it lies inside its bounds.
func (s Stamp) Match(l Layers, at image.Point, palette byte) (tile.Transform, bool, bool) {
	if !at.In(image.Rect(0, 0, Columns, Rows)) || l.Visual == nil {
		return tile.Identity, false, false
	}
	picked := l.Visual[at.Y][at.X]
	for _, anchor := range s.Cells {
		if anchor.Cell.Tile != picked.Tile || anchor.Cell.Priority != picked.Priority {
			continue
		}
		for _, t := range orientations {
			if anchor.Cell.Transform.Then(t) != picked.Transform {
				continue
			}
			offset, size := TransformPoint(anchor.Offset, s.Size, t)
			origin := at.Sub(offset)
			if !(Stamp{Size: size}).Fits(origin) {
				continue
			}
			if override, ok := s.matchesAt(l, origin, t, palette); ok {
				return t, override, true
			}
		}
	}
	return tile.Identity, false, false
}

func (s Stamp) matchesAt(l Layers, origin image.Point, t tile.Transform, palette byte) (bool, bool) {
	original, uniform := true, true
	for _, part := range s.Cells {
		off, _ := TransformPoint(part.Offset, s.Size, t)
		cell := l.Visual[origin.Y+off.Y][origin.X+off.X]
		if cell.Tile != part.Cell.Tile || cell.Priority != part.Cell.Priority || cell.Transform != part.Cell.Transform.Then(t) {
			return false, false
		}
		original = original && cell.Palette == part.Cell.Palette
		uniform = uniform && cell.Palette == palette
	}
	return !original, original || uniform
}
