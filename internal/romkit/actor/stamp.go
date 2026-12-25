package actor

import (
	"fmt"
	"image"
	"slices"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// GroupParts resolves a named sheet rectangle into ordinary sprite references.
// The bottom-left cell stays at (0,0) even when the margins are transparent.
// Never allocate artwork or treat a sheet position as a hardware slot.
func GroupParts(p tile.Project, set tile.SetID, id uint64) ([]Part, error) {
	sheet, ok := p.SheetFor(set)
	if !ok {
		return nil, fmt.Errorf("tile set is no longer available")
	}
	var group tile.SheetGroup
	for _, g := range sheet.Groups {
		if g.ID == id {
			group = g
			break
		}
	}
	if group.ID == 0 {
		return nil, fmt.Errorf("select a tile group")
	}
	pixels, err := p.SheetPixels(set)
	if err != nil {
		return nil, err
	}
	slots := make(map[tile.TileID]int)
	for i, slot := range p.Catalog.Slots {
		if slot.Set == set {
			slots[slot.ID] = i
		}
	}
	low := spriteBank(p.Tiles)
	var parts []Part
	for y := range group.Height {
		for x := range group.Width {
			i := (group.Y+y)*sheet.Columns + group.X + x
			pattern := pixels[i]
			if pattern == (tile.Tile{}) {
				continue
			}
			// Keep the original reference when it already renders in this orientation.
			slot, exists := slots[sheet.Cells[i].TileID]
			match, usable := low[pattern]
			if !usable {
				return nil, fmt.Errorf("%s: cell %d,%d needs matching artwork in sprite slots 0–255", group.Name, x+1, y+1)
			}
			if !exists || p.Tiles[slot] != pattern {
				slot = int(match)
			}
			parts = append(parts, Part{Tile: slot, X: x * tile.Side, Y: (y - group.Height + 1) * tile.Side})
			if len(parts) > 64 {
				return nil, fmt.Errorf("%s exceeds 64 sprite parts", group.Name)
			}
		}
	}
	if len(parts) == 0 {
		return nil, fmt.Errorf("%s has no visible tiles", group.Name)
	}
	return parts, nil
}

// CanvasRadius bounds new artwork, not stored data. Old sprites can have
// nonzero origins and valid top-left offsets through +127.
const CanvasRadius = 128

func (s Sprite) Offset(p Part) image.Point {
	return image.Pt(p.X-s.OriginX, p.Y-s.OriginY)
}

// Rebased returns an independent pose in game-relative coordinates. Never
// rewrite saved poses merely because they have been opened or previewed.
func (s Sprite) Rebased() Sprite {
	s.Parts = slices.Clone(s.Parts)
	for i, p := range s.Parts {
		at := s.Offset(p)
		s.Parts[i].X, s.Parts[i].Y = at.X, at.Y
	}
	s.OriginX, s.OriginY = 0, 0
	return s
}

func checkFootprint(p Part) error {
	if p.X < -CanvasRadius || p.Y < -CanvasRadius || p.X > CanvasRadius-tile.Side || p.Y > CanvasRadius-tile.Side {
		return fmt.Errorf("outside canvas: the entire 8 × 8 part must fit")
	}
	return nil
}

// Move shifts one part, or the entire pose for index -1. Leave unmoved
// legacy overhangs alone so they can be brought inside one at a time.
func (s Sprite) Move(index int, delta image.Point) (Sprite, error) {
	if index < -1 || index >= len(s.Parts) {
		return s, fmt.Errorf("select a sprite part")
	}
	mask := ^uint64(0)
	if index >= 0 {
		mask = 1 << index
	}
	return s.MoveParts(mask, delta)
}

// MoveParts translates the indicated part indices as one edit. Validate
// every moved footprint on the copy before returning the new pose.
func (s Sprite) MoveParts(mask uint64, delta image.Point) (Sprite, error) {
	if delta == (image.Point{}) || mask == 0 {
		return s, nil
	}
	next := s.Rebased()
	for i := range next.Parts {
		if mask&(1<<i) == 0 {
			continue
		}
		p := &next.Parts[i]
		p.X += delta.X
		p.Y += delta.Y
		if err := checkFootprint(*p); err != nil {
			return s, err
		}
	}
	return next, nil
}

// AddPart paints one cell with a project pattern.
func (s Sprite) AddPart(slot int, at image.Point) (Sprite, error) {
	next, _, err := s.Place([]Part{{Tile: slot}}, at)
	return next, err
}

// Stamp paints the occupied cells in a group.
func (s Sprite) Stamp(parts []Part, at image.Point) (Sprite, error) {
	next, _, err := s.Place(parts, at)
	return next, err
}

// Place returns the complete pose and a mask of the painted indices. A matched
// cell keeps its draw order. When parts are stacked, target the same last
// part as canvas hit testing. Partial overlaps stay independent. Empty group
// cells are absent from parts.
func (s Sprite) Place(parts []Part, at image.Point) (Sprite, uint64, error) {
	if len(parts) == 0 || len(parts) > 64 {
		return s, 0, fmt.Errorf("a sprite needs 1–64 parts")
	}
	next := s.Rebased()
	var mask uint64
	for _, part := range parts {
		part.X += at.X
		part.Y += at.Y
		if err := checkFootprint(part); err != nil {
			return s, 0, err
		}
		match := -1
		for i := len(next.Parts) - 1; i >= 0; i-- {
			p := next.Parts[i]
			if p.X == part.X && p.Y == part.Y {
				match = i
				break
			}
		}
		if match < 0 {
			match = len(next.Parts)
			if match >= 64 {
				return s, 0, fmt.Errorf("a sprite needs 1–64 parts")
			}
			next.Parts = append(next.Parts, part)
		} else {
			next.Parts[match].Tile = part.Tile
		}
		mask |= 1 << match
	}
	return next, mask, nil
}

// PeakParts counts 8-pixel objects, not distinct patterns or opaque pixels.
func PeakParts(parts []Part) int {
	var peak int
	for _, row := range parts {
		n := 0
		for _, p := range parts {
			if p.Y <= row.Y && row.Y < p.Y+tile.Side {
				n++
			}
		}
		peak = max(n, peak)
	}
	return peak
}
