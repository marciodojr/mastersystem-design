package actor

import (
	"bytes"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestAnimationEventsAndBudget(t *testing.T) {
	parts := make([]Part, 9)
	for i := range parts {
		parts[i].X = i * 8
	}
	original := slices.Clone(parts)
	a := Animation{ID: "attack", Name: "Attack", Anchor: "bottom center", Frames: []Frame{{Sprite: "a", Ticks: 5}, {Sprite: "b", Ticks: 12, Y: 3}}, Events: []Event{{Name: "hit", Frame: 2}, {Name: "release", Tick: 16}}}
	lib := Library{Sprites: []Sprite{{ID: "a", Name: "A", Parts: parts[:1]}, {ID: "b", Name: "B", Parts: parts}}, Animations: []Animation{a}}
	tiles := []tile.Tile{{}}
	u := lib.Usage(a, tiles)
	if u.Warnings != 1 || u.FirstWarning != 1 || u.Frames[0].Warn() || u.Frames[1].FirstLine != -5 || u.Frames[1].LastLine != 2 || u.Peak != 9 || u.Patterns != 1 || u.Frames[1].Reused != 1 || !slices.Equal(original, parts) {
		t.Fatal(u)
	}
	data, err := lib.Encode(tiles)
	if err != nil {
		t.Fatal(err)
	}
	lib.Animations[0].Events = nil
	again, _ := lib.Encode(tiles)
	if !bytes.Equal(data, again) {
		t.Fatal("metadata leaked")
	}
	b, _, err := a.Splice([]int{1}, 0, a.Frames[1:])
	if err != nil || b.EventTick(b.Events[0]) != 0 || b.Events[1].Tick != 16 {
		t.Fatal(b, err)
	}
	b.Frames[0].Ticks = 3
	b.ClampEvents()
	if b.Events[1].Tick != 7 || a.Events[1].Tick != 16 {
		t.Fatal(b.Events)
	}
	c, _, err := b.Splice([]int{0}, -1, nil)
	if err != nil || len(c.Events) != 1 || c.Events[0].Tick != 4 {
		t.Fatal(c, err)
	}
}
