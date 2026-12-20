package interaction

import (
	"image"
	"time"
)

func withinDoubleClick(elapsed time.Duration, delta image.Point) bool {
	return elapsed >= 0 && elapsed < 400*time.Millisecond && delta.X*delta.X+delta.Y*delta.Y <= 16
}

// DismissClick prevents the second half of a double-click from reaching
// a control exposed by the first click. Only the left button is filtered.
type DismissClick struct {
	at        time.Time
	point     image.Point
	consuming bool
}

func (d *DismissClick) Start(now time.Time, point image.Point) {
	*d = DismissClick{at: now, point: point}
}

func (d *DismissClick) Filter(now time.Time, in Input) Input {
	if d.consuming {
		d.consuming = in.Left.Down
		in.Left = Button{}
	} else if !d.at.IsZero() {
		if !withinDoubleClick(now.Sub(d.at), in.Cursor.Sub(d.point)) || in.Right.Clicked || in.Middle.Clicked || len(in.Keys) > 0 {
			*d = DismissClick{}
		} else if in.Left.Clicked {
			*d = DismissClick{consuming: in.Left.Down}
			in.Left = Button{}
		}
	}
	return in
}
