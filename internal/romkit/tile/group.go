package tile

import (
	"fmt"
	"image"
	"strings"
)

func (g SheetGroup) Bounds() image.Rectangle {
	return image.Rect(g.X, g.Y, g.X+g.Width, g.Y+g.Height)
}

// WithGroups validates the complete batch before replacing a sheet's metadata.
func (p Project) WithGroups(id SetID, groups []SheetGroup) (Project, error) {
	next := p.Clone()
	s, ok := next.SheetFor(id)
	if !ok {
		return Project{}, fmt.Errorf("unknown sheet")
	}
	if err := ValidateGroups(groups, s.Columns, s.Rows, s.Padding); err != nil {
		return Project{}, err
	}
	s.Groups = append([]SheetGroup(nil), groups...)
	next.replaceSheet(s)
	return next, next.Validate()
}

// FrameGrid returns the columns and rows of complete frames without building groups.
func (s Sheet) FrameGrid(region image.Rectangle, frame image.Point) (image.Point, bool) {
	if region.Empty() || !region.In(image.Rect(0, 0, s.Columns, s.Rows)) || frame.X <= 0 || frame.Y <= 0 || region.Dx()%frame.X != 0 || region.Dy()%frame.Y != 0 ||
		(region.Max.Y == s.Rows && region.Max.X > s.Columns-s.Padding) {
		return image.Point{}, false
	}
	return image.Pt(region.Dx()/frame.X, region.Dy()/frame.Y), true
}

// GroupFrames returns a row-major preview. A single frame keeps the exact name.
func (s Sheet) GroupFrames(region image.Rectangle, frame image.Point, prefix string) ([]SheetGroup, error) {
	prefix = strings.TrimSpace(prefix)
	if prefix == "" {
		return nil, fmt.Errorf("enter a group name")
	}
	grid, ok := s.FrameGrid(region, frame)
	if !ok {
		return nil, fmt.Errorf("frames must divide the selected rectangle exactly and exclude padding")
	}
	var last uint64
	for _, g := range s.Groups {
		last = max(last, g.ID)
	}
	var batch []SheetGroup
	for row := range grid.Y {
		for col := range grid.X {
			x, y := region.Min.X+col*frame.X, region.Min.Y+row*frame.Y
			last++
			name := prefix
			if frame != region.Size() {
				name = fmt.Sprintf("%s %d", prefix, len(batch)+1)
			}
			batch = append(batch, SheetGroup{ID: last, Name: name, X: x, Y: y, Width: frame.X, Height: frame.Y})
		}
	}
	return batch, ValidateGroups(append(s.Groups[:len(s.Groups):len(s.Groups)], batch...), s.Columns, s.Rows, s.Padding)
}

// FrameSheet retains overlapping cell identities, including blanks. New margins
// use stored patterns and never consume numeric game slots.
func (p Project) FrameSheet(id SetID, r image.Rectangle, bank byte) (Project, error) {
	next := p.Clone()
	s, ok := next.SheetFor(id)
	if !ok || r.Empty() || !ValidSheetSize(r.Dx(), r.Dy()) || bank > 1 || !r.Overlaps(image.Rect(0, 0, s.Columns, s.Rows)) {
		return Project{}, fmt.Errorf("choose up to %d cells overlapping this sheet", MaxSheetCells)
	}
	for i, g := range s.Groups {
		if !g.Bounds().In(r) {
			return Project{}, fmt.Errorf("bounds must contain group %q", g.Name)
		}
		s.Groups[i].X -= r.Min.X
		s.Groups[i].Y -= r.Min.Y
	}
	cells := make([]SheetCell, r.Dx()*r.Dy())
	for i := range cells {
		pt := r.Min.Add(image.Pt(i%r.Dx(), i/r.Dx()))
		j := pt.Y*s.Columns + pt.X
		if pt.In(image.Rect(0, 0, s.Columns, s.Rows)) && j < len(s.Cells) {
			cells[i] = s.Cells[j]
			continue
		}
		c, err := next.addCell(&s, Tile{}, bank)
		if err != nil {
			return Project{}, err
		}
		cells[i] = c
	}
	s.Columns, s.Rows, s.Padding, s.Cells = r.Dx(), r.Dy(), 0, cells
	next.replaceSheet(s)
	return next, next.Validate()
}

// NonblankCells keeps whole source cells that contain at least one nonzero ink.
// A nil source mask means every cell in the rectangle was selected.
func (p Project) NonblankCells(id SetID, region image.Rectangle, mask map[image.Point]bool) (map[image.Point]bool, error) {
	pixels, err := p.SheetPixels(id)
	if err != nil {
		return nil, err
	}
	s, _ := p.SheetFor(id)
	keep := map[image.Point]bool{}
	for i, pattern := range pixels {
		at := image.Pt(i%s.Columns, i/s.Columns)
		if at.In(region) && (mask == nil || mask[at]) && pattern != (Tile{}) {
			keep[at] = true
		}
	}
	return keep, nil
}
