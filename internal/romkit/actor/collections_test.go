package actor

import (
	"fmt"
	"testing"
)

func TestDirectionalWalk(t *testing.T) {
	var src []Sprite
	for _, d := range []string{"North", "South", "East", "West"} {
		for _, n := range []int{10, 0, 2} {
			name := fmt.Sprintf("Asta Walk %s %d", d, n)
			src = append(src, Sprite{ID: name, Name: name})
		}
	}
	groups := Detect(src, "North South East West")
	if len(groups) != 4 {
		t.Fatal(groups)
	}
	var lib Library
	for _, v := range groups {
		a, err := Presets()[1].Build(Generation{Name: v.Action}, v.Sprites)
		if err != nil || a.Duration() != 32 || v.Set != "Asta" || a.Frames[2].Sprite != "Asta Walk "+v.Direction+" 10" || a.Frames[3] != a.Frames[1] {
			t.Fatal(v, err)
		}
		a.Set = v.Set
		a.ID = v.Direction
		lib.Animations = append(lib.Animations, a)
	}
	lib.Animations[0].Frames[0].Ticks = 4
	if n, err := lib.Sync("Asta", lib.Animations[0]); err != nil || n != 3 {
		t.Fatal(n, err)
	}
	if _, err := Presets()[1].Build(Generation{Name: "Walk"}, src[:2]); err == nil {
		t.Fatal("insufficient poses")
	}
}
