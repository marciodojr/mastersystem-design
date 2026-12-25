package interaction

import "image"

// Timeline maps half-open tick intervals to a horizontally scrolling track.
// The owner supplies the boundaries, so this works for unequal block lengths.
type Timeline struct {
	Track         image.Rectangle
	Scale, Scroll int
	Stops         []int
}

func (t Timeline) X(tick int) int { return t.Track.Min.X + tick*t.Scale - t.Scroll }
func (t Timeline) Tick(x int) int { return min(t.End()-1, max(0, (x-t.Track.Min.X+t.Scroll)/t.Scale)) }
func (t Timeline) End() int       { return t.Stops[len(t.Stops)-1] }
func (t Timeline) Limit() int     { return max(0, t.End()*t.Scale-t.Track.Dx()+12) }
func (t Timeline) Block(i int) image.Rectangle {
	return image.Rect(t.X(t.Stops[i]), t.Track.Min.Y, t.X(t.Stops[i+1]), t.Track.Max.Y)
}
func (t Timeline) Hit(x int) int {
	for i, v := range t.Stops[1:] {
		if x < t.X(v) {
			return i
		}
	}
	return len(t.Stops) - 1
}
func (t Timeline) Insert(x int) int {
	i := t.Hit(x)
	if i+1 < len(t.Stops) && x >= t.X(t.Stops[i])+t.Block(i).Dx()/2 {
		i++
	}
	return i
}

// Drop reserves each block's edges for insertion and its center for replacement.
// Even at the smallest scales a boundary stays available for insertion.
func (t Timeline) Drop(x int) (index int, replace bool) {
	i := t.Hit(x)
	if i+1 == len(t.Stops) {
		return i, false
	}
	b := t.Block(i)
	edge := min(20, max(1, b.Dx()/4))
	switch {
	case x < b.Min.X+edge:
		return i, false
	case x >= b.Max.X-edge:
		return i + 1, false
	default:
		return i, true
	}
}

func (t Timeline) Reveal(i int) int {
	b := t.Block(i)
	return min(t.Limit(), max(0, t.Scroll+min(b.Min.X-t.Track.Min.X, max(0, b.Max.X-t.Track.Max.X))))
}

// Selection retains click order. A range starts at the last explicit pick.
type Selection struct {
	Items  []int
	Anchor int
}

func (s *Selection) Pick(i int, toggle, extend bool) {
	if extend {
		s.Items = nil
		for j := min(i, s.Anchor); j <= max(i, s.Anchor); j++ {
			s.Items = append(s.Items, j)
		}
		return
	}
	s.Anchor = i
	if toggle {
		for j, n := range s.Items {
			if n == i {
				s.Items = append(s.Items[:j], s.Items[j+1:]...)
				return
			}
		}
	} else {
		s.Items = s.Items[:0]
	}
	s.Items = append(s.Items, i)
}

type TrackDrag struct {
	Kind          string
	Start         image.Point
	Index, Target int
	Delta         image.Point
	Moved         bool
}

func (d *TrackDrag) Move(p image.Point) {
	d.Delta = p.Sub(d.Start)
	d.Moved = d.Moved || d.Delta.X*d.Delta.X+d.Delta.Y*d.Delta.Y >= 16
}
