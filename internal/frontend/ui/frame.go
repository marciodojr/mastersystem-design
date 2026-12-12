package ui

import "image"

// Frame divides a window into optional top and bottom bars and a content region.
type Frame struct {
	Top, Content, Bottom image.Rectangle
}

// LayoutFrame fits the bars to the available height, leaving at least one
// content row in a nonempty window.
func LayoutFrame(size image.Point, topHeight, bottomHeight int) Frame {
	top := min(max(0, topHeight), max(0, size.Y-1))
	bottom := min(max(0, bottomHeight), max(0, size.Y-top-1))
	contentEnd := size.Y - bottom
	return Frame{
		Top:     image.Rect(0, 0, size.X, top),
		Content: image.Rect(0, top, size.X, contentEnd),
		Bottom:  image.Rect(0, contentEnd, size.X, size.Y),
	}
}

// Columns divides content into a flexible center with optional side panels.
type Columns struct {
	Left, Center, Right image.Rectangle
}

// LayoutColumns places side panels inside bounds. A zero width omits the
// corresponding panel and its gap.
func LayoutColumns(bounds image.Rectangle, leftWidth, rightWidth, gap int) Columns {
	gap = max(0, gap)
	leftWidth = min(max(0, leftWidth), bounds.Dx())
	rightWidth = min(max(0, rightWidth), bounds.Dx()-leftWidth)
	left := image.Rect(bounds.Min.X, bounds.Min.Y, bounds.Min.X+leftWidth, bounds.Max.Y)
	right := image.Rect(bounds.Max.X-rightWidth, bounds.Min.Y, bounds.Max.X, bounds.Max.Y)
	start, end := left.Max.X, right.Min.X
	if leftWidth > 0 {
		start = min(start+gap, end)
	}
	if rightWidth > 0 {
		end = max(start, end-gap)
	}
	return Columns{Left: left, Center: image.Rect(start, bounds.Min.Y, end, bounds.Max.Y), Right: right}
}

// WorkspaceRegions composes optional side and bottom panels around a required center.
type WorkspaceRegions struct{ Left, Center, Right, Bottom image.Rectangle }

// Orientation selects the axis used by stack and split layouts.
type Orientation uint8

const (
	Horizontal Orientation = iota
	Vertical
)

// RegionSize describes a fixed or flexible stack child. Flexible children
// share remaining space, bounded by Minimum and Maximum. If the parent cannot
// fit the requested minima, children shrink to keep every region in bounds.
type RegionSize struct {
	Fixed, Minimum, Maximum int
	Flexible                bool
}

// LayoutStack divides bounds among ordered children along one axis.
func LayoutStack(bounds image.Rectangle, orientation Orientation, gap int, sizes []RegionSize) []image.Rectangle {
	regions := make([]image.Rectangle, len(sizes))
	if len(sizes) == 0 {
		return regions
	}
	gap = max(0, gap)
	length := bounds.Dx()
	if orientation == Vertical {
		length = bounds.Dy()
	}
	length = max(0, length)
	gapTotal := min(length, gap*(len(sizes)-1))
	available := length - gapTotal
	allocated := make([]int, len(sizes))
	flexible := make([]bool, len(sizes))
	for i, size := range sizes {
		minimum := max(0, size.Minimum)
		maximum := size.Maximum
		if maximum <= 0 {
			maximum = available
		}
		maximum = max(minimum, maximum)
		flexible[i] = size.Flexible
		if size.Flexible {
			allocated[i] = minimum
		} else {
			allocated[i] = min(maximum, max(minimum, size.Fixed))
		}
	}
	used := 0
	for _, amount := range allocated {
		used += amount
	}
	for i := len(allocated) - 1; used > available && i >= 0; i-- {
		minimum := max(0, sizes[i].Minimum)
		reduction := min(allocated[i]-minimum, used-available)
		allocated[i] -= reduction
		used -= reduction
	}
	for i := range allocated {
		if used <= available {
			break
		}
		reduction := min(allocated[i], used-available)
		allocated[i] -= reduction
		used -= reduction
	}
	for used < available {
		candidates := 0
		for i := range allocated {
			maximum := sizes[i].Maximum
			if maximum <= 0 {
				maximum = available
			}
			if flexible[i] && allocated[i] < maximum {
				candidates++
			}
		}
		if candidates == 0 {
			break
		}
		share := max(1, (available-used)/candidates)
		for i := range allocated {
			if !flexible[i] {
				continue
			}
			maximum := sizes[i].Maximum
			if maximum <= 0 {
				maximum = available
			}
			growth := min(maximum-allocated[i], min(share, available-used))
			allocated[i] += growth
			used += growth
		}
	}
	position := bounds.Min
	for i, width := range allocated {
		if orientation == Vertical {
			regions[i] = image.Rect(bounds.Min.X, position.Y, bounds.Max.X, position.Y+width)
			position.Y += width + gap
		} else {
			regions[i] = image.Rect(position.X, bounds.Min.Y, position.X+width, bounds.Max.Y)
			position.X += width + gap
		}
	}
	return regions
}

// LayoutSplit places a fixed first pane beside or above a flexible second pane.
func LayoutSplit(bounds image.Rectangle, orientation Orientation, firstSize, firstMinimum, secondMinimum, gap int) (image.Rectangle, image.Rectangle) {
	regions := LayoutStack(bounds, orientation, gap, []RegionSize{
		{Fixed: firstSize, Minimum: firstMinimum},
		{Flexible: true, Minimum: secondMinimum},
	})
	return regions[0], regions[1]
}

// LayoutGrid divides bounds into row-major cells with flexible equal sizing.
func LayoutGrid(bounds image.Rectangle, columns, rows, gap int) []image.Rectangle {
	if columns <= 0 || rows <= 0 {
		return nil
	}
	gap = max(0, gap)
	width := max(0, bounds.Dx()-min(bounds.Dx(), gap*(columns-1)))
	height := max(0, bounds.Dy()-min(bounds.Dy(), gap*(rows-1)))
	baseWidth, extraWidth := width/columns, width%columns
	baseHeight, extraHeight := height/rows, height%rows
	cells := make([]image.Rectangle, columns*rows)
	y := bounds.Min.Y
	for row := range rows {
		cellHeight := baseHeight
		if row < extraHeight {
			cellHeight++
		}
		x := bounds.Min.X
		for column := range columns {
			cellWidth := baseWidth
			if column < extraWidth {
				cellWidth++
			}
			cells[row*columns+column] = image.Rect(x, y, x+cellWidth, y+cellHeight)
			x += cellWidth + gap
		}
		y += cellHeight + gap
	}
	return cells
}

// LayoutWorkspaceRegions applies existing frame and column rules to a workspace body.
func LayoutWorkspaceRegions(bounds image.Rectangle, leftWidth, rightWidth, bottomHeight, gap int) WorkspaceRegions {
	frame := LayoutFrame(bounds.Size(), 0, bottomHeight)
	body := frame.Content.Add(bounds.Min)
	columns := LayoutColumns(body, leftWidth, rightWidth, gap)
	return WorkspaceRegions{Left: columns.Left, Center: columns.Center, Right: columns.Right, Bottom: frame.Bottom.Add(bounds.Min)}
}
