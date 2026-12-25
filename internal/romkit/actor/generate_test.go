package actor

import (
	"reflect"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestAnimationAssembly(t *testing.T) {
	s := []Sprite{{ID: "10", Name: "South 10"}, {ID: "2", Name: "South 2"}, {ID: "0", Name: "South 0"}}
	g := Generation{Name: "Walk", Pattern: "Ping-pong", Order: "Natural", Loop: true, Ticks: 8}
	if _, err := g.Build(nil); err == nil {
		t.Fatal("empty")
	}
	for i := 1; i <= 3; i++ {
		a, err := g.Build(s[:i])
		if err != nil || len(a.Frames) != max(i, 2*i-2) {
			t.Fatal(i, a, err)
		}
		if i == 3 && (!a.Loop || a.Duration() != 32 || a.FrameAt(32) != "0" || a.FrameAt(15) != "2" || a.FrameAt(16) != "10" || a.FrameAt(24) != "2") {
			t.Fatal(a)
		}
	}
}

func TestAnimationAlignment(t *testing.T) {
	s := Sprite{ID: "s", Name: "S", OriginX: 4, Parts: []Part{{Tile: 0, X: 4, Y: 2}}}
	a := Animation{ID: "a", Name: "A", Anchor: "bottom center", Frames: []Frame{{Sprite: "s", Ticks: 8, X: 2}, {Sprite: "s", Ticks: 9, X: 2}}}
	lib := Library{Sprites: []Sprite{s}, Animations: []Animation{a}}
	poses, err := lib.alignedRecords()
	if err != nil || len(poses.Sprites) != 2 || poses.Sprites[1].Parts[0] != (Part{X: -2, Y: -8}) || !slices.Equal(s.Parts, []Part{{X: 4, Y: 2}}) || !reflect.DeepEqual(a.Frames[0].Sprite, "s") {
		t.Fatal(poses, err)
	}
	data, err := lib.Encode([]tile.Tile{{}})
	if err != nil || ValidateEncoding(data) != nil {
		t.Fatal(err, data)
	}
	lib.Animations[0].Frames[0].X = 250
	if _, err := lib.Encode([]tile.Tile{{}}); err == nil {
		t.Fatal("overflow")
	}
}
