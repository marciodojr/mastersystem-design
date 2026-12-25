package actor

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

type Generation struct {
	Name, Pattern, Order, Anchor string
	Loop                         bool
	Ticks                        uint16
}

var Patterns = []string{"Sequential", "Reverse", "Ping-pong", "Repeat twice"}
var Orders = []string{"Selection", "Name", "Natural", "Reverse", "Manual"}

// Compare digit runs without converting unbounded asset names to integers.
func natural(a, b string) int {
	digit := func(c byte) bool { return c >= '0' && c <= '9' }
	for len(a) > 0 && len(b) > 0 {
		if digit(a[0]) && digit(b[0]) {
			i, j := 1, 1
			for i < len(a) && digit(a[i]) {
				i++
			}
			for j < len(b) && digit(b[j]) {
				j++
			}
			x, y := strings.TrimLeft(a[:i], "0"), strings.TrimLeft(b[:j], "0")
			if len(x) != len(y) {
				return cmp.Compare(len(x), len(y))
			}
			if x != y {
				return strings.Compare(x, y)
			}
			a, b = a[i:], b[j:]
		} else {
			if a[0] != b[0] {
				return cmp.Compare(a[0], b[0])
			}
			a, b = a[1:], b[1:]
		}
	}
	return cmp.Compare(len(a), len(b))
}

func Ordered(src []Sprite, order string) []Sprite {
	s := slices.Clone(src)
	switch order {
	case "Name", "Natural":
		slices.SortStableFunc(s, func(x, y Sprite) int {
			a, b := strings.ToLower(x.Name), strings.ToLower(y.Name)
			if order == "Natural" {
				return natural(a, b)
			}
			return strings.Compare(a, b)
		})
	case "Reverse":
		slices.Reverse(s)
	}
	return s
}

func (g Generation) Build(src []Sprite) (Animation, error) {
	a := Animation{Name: strings.TrimSpace(g.Name), Loop: g.Loop, Anchor: g.Anchor, DefaultTicks: g.Ticks}
	if a.Name == "" {
		return a, fmt.Errorf("enter an animation name")
	}
	if len(src) == 0 {
		return a, fmt.Errorf("select sprites first")
	}
	if !slices.Contains(Anchors, g.Anchor) || g.Ticks == 0 {
		return a, fmt.Errorf("check anchor and duration")
	}
	for _, s := range Ordered(src, g.Order) {
		a.Frames = append(a.Frames, Frame{Sprite: s.ID, Ticks: g.Ticks})
	}
	switch g.Pattern {
	case "Reverse":
		slices.Reverse(a.Frames)
	case "Ping-pong":
		for i := len(src) - 2; i > 0; i-- {
			a.Frames = append(a.Frames, a.Frames[i])
		}
	case "Repeat twice":
		a.Frames = append(a.Frames, a.Frames...)
	case "Sequential", "":
	default:
		return a, fmt.Errorf("unknown sequence %q", g.Pattern)
	}
	return a, a.CheckSequence()
}
