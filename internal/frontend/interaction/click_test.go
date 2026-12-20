package interaction

import (
	"image"
	"testing"
	"time"
)

func TestDismissClick(t *testing.T) {
	now := time.Unix(1, 0)
	p := image.Pt(50, 60)
	click := Input{Cursor: p, Left: Button{Clicked: true, Down: true}}
	var d DismissClick
	d.Start(now, p)
	nearby := click
	nearby.Cursor.X += 4
	if d.Filter(now.Add(399*time.Millisecond), nearby).Left.Down {
		t.Fatal("nearby second click escaped")
	}
	held := Input{Cursor: image.Pt(120, 60), Left: Button{Down: true}, Keys: []string{"Z"}}
	if got := d.Filter(now.Add(time.Second), held); got.Left.Down || len(got.Keys) != 1 {
		t.Fatal("drag escaped or keyboard blocked")
	}
	d.Filter(now.Add(time.Second), Input{Cursor: p})
	if !d.Filter(now.Add(time.Second), click).Left.Clicked {
		t.Fatal("next click blocked")
	}
	d.Start(now, p)
	if !d.Filter(now.Add(400*time.Millisecond), click).Left.Clicked {
		t.Fatal("late click blocked")
	}
	d.Start(now, p)
	moved := click
	moved.Cursor.Y += 5
	if !d.Filter(now, moved).Left.Clicked || !d.Filter(now, click).Left.Clicked {
		t.Fatal("moving away should allow immediate input")
	}
}
