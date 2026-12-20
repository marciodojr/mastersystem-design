package ui

import "image"

// Scrollbar describes the geometry of a scroll track and its thumb.
type Scrollbar struct {
	Track, Thumb image.Rectangle
	limit        int
	vertical     bool
}

func (bar Scrollbar) along(point image.Point) int {
	if bar.vertical {
		return point.Y
	}
	return point.X
}

// LayoutScrollbar computes a thumb for the visible extent and scroll range.
func LayoutScrollbar(track image.Rectangle, vertical bool, visible, limit, offset int) Scrollbar {
	return LayoutScrollbarWithMinThumb(track, vertical, visible, limit, offset, 24)
}

// LayoutScrollbarWithMinThumb lets short tracks leave room for dragging.
func LayoutScrollbarWithMinThumb(track image.Rectangle, vertical bool, visible, limit, offset, minThumb int) Scrollbar {
	minThumb = max(1, minThumb)
	bar := Scrollbar{Track: track, vertical: vertical, limit: limit}
	if bar.limit <= 0 || bar.along(track.Size()) <= minThumb {
		bar.limit = 0
		return bar
	}
	length := bar.along(track.Size())
	thumbLength := max(minThumb, length*visible/(visible+bar.limit))
	start := min(max(0, offset), limit) * (length - thumbLength) / bar.limit
	bar.Thumb = track
	if vertical {
		bar.Thumb.Min.Y += start
		bar.Thumb.Max.Y = bar.Thumb.Min.Y + thumbLength
	} else {
		bar.Thumb.Min.X += start
		bar.Thumb.Max.X = bar.Thumb.Min.X + thumbLength
	}
	return bar
}

// Grab returns the pointer offset within the thumb, centering clicks on the track.
func (bar Scrollbar) Grab(cursor image.Point) int {
	if cursor.In(bar.Thumb) {
		return bar.along(cursor.Sub(bar.Thumb.Min))
	}
	return bar.along(bar.Thumb.Size()) / 2
}

// OffsetAt maps a dragged thumb to a position within the scroll range.
func (bar Scrollbar) OffsetAt(cursor image.Point, grab int) int {
	if bar.Thumb.Empty() {
		return 0
	}
	travel := bar.along(bar.Track.Size().Sub(bar.Thumb.Size()))
	if travel <= 0 {
		return 0
	}
	position := min(max(bar.along(cursor.Sub(bar.Track.Min))-grab, 0), travel)
	return (position*bar.limit + travel/2) / travel
}
