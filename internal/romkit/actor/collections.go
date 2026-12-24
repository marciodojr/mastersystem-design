package actor

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Templates use zero-based source indices, never asset IDs or pixel data.
type Step struct {
	Index int    `json:"spriteIndex"`
	Ticks uint16 `json:"ticks"`
	X     int16  `json:"x,omitempty"`
	Y     int16  `json:"y,omitempty"`
}
type Template struct {
	Name   string  `json:"name"`
	Loop   bool    `json:"loop,omitempty"`
	Steps  []Step  `json:"steps"`
	Events []Event `json:"events,omitempty"`
}
type Event struct {
	Name  string `json:"name"`
	Value string `json:"value,omitempty"`
	Tick  uint16 `json:"tick,omitempty"`
	Frame int    `json:"frame,omitempty"` // one-based frame, or zero for an absolute tick
}

func (a Animation) Clone() Animation {
	a.Frames = slices.Clone(a.Frames)
	a.Events = slices.Clone(a.Events)
	return a
}

func (a Animation) Template(name string) Template {
	t := Template{Name: name, Loop: a.Loop, Events: slices.Clone(a.Events)}
	var ids []string
	for _, f := range a.Frames {
		if !slices.Contains(ids, f.Sprite) {
			ids = append(ids, f.Sprite)
		}
		t.Steps = append(t.Steps, Step{slices.Index(ids, f.Sprite), f.Ticks, f.X, f.Y})
	}
	return t
}

func Presets() []Template {
	makeTemplate := func(name string, loop bool, values ...int) Template {
		t := Template{Name: name, Loop: loop}
		for i := 0; i < len(values); i += 2 {
			t.Steps = append(t.Steps, Step{Index: values[i], Ticks: uint16(values[i+1])})
		}
		return t
	}
	return []Template{
		makeTemplate("Idle", true, 0, 24, 1, 12),
		makeTemplate("Walk", true, 0, 8, 1, 8, 2, 8, 1, 8),
		makeTemplate("Run", true, 0, 4, 1, 4, 2, 4, 1, 4),
		makeTemplate("Jump", false, 0, 5, 1, 14, 2, 6),
		makeTemplate("Attack", false, 0, 9, 1, 4, 2, 12),
		makeTemplate("Take damage", false, 0, 3, 1, 7),
		makeTemplate("Death", false, 0, 6, 1, 8, 2, 20),
		makeTemplate("Environment", true, 0, 12, 1, 8, 2, 12, 1, 8)}
}

func (t Template) Build(g Generation, src []Sprite) (Animation, error) {
	a := Animation{Name: strings.TrimSpace(g.Name), Anchor: g.Anchor, Loop: t.Loop, DefaultTicks: g.Ticks, Events: slices.Clone(t.Events)}
	if a.Name == "" {
		return a, fmt.Errorf("enter a name")
	}
	src = Ordered(src, g.Order)
	for _, s := range t.Steps {
		if s.Index < 0 || s.Index >= len(src) {
			return a, fmt.Errorf("%s needs sprite %d · selected %d", t.Name, s.Index+1, len(src))
		}
		a.Frames = append(a.Frames, Frame{Sprite: src[s.Index].ID, Ticks: s.Ticks, X: s.X, Y: s.Y})
	}
	return a, a.CheckSequence()
}

func (lib Library) CheckCollections() error {
	for i, name := range lib.Sets {
		if strings.TrimSpace(name) == "" || slices.Contains(lib.Sets[:i], name) {
			return fmt.Errorf("invalid or duplicate animation set %q", name)
		}
	}
	for _, a := range lib.Animations {
		if a.Set != "" && !slices.Contains(lib.Sets, a.Set) {
			return fmt.Errorf("animation %q references missing set", a.Name)
		}
	}
	for i, t := range lib.Templates {
		if strings.TrimSpace(t.Name) == "" || slices.ContainsFunc(lib.Templates[:i], func(x Template) bool { return x.Name == t.Name }) {
			return fmt.Errorf("invalid or duplicate template name")
		}
		var total int
		for _, s := range t.Steps {
			if s.Index < 0 || s.Index >= MaxFrames || s.Ticks == 0 {
				return fmt.Errorf("invalid template step")
			}
			total += int(s.Ticks)
		}
		if err := checkEvents(t.Events, len(t.Steps), total); err != nil {
			return err
		}
		if len(t.Steps) == 0 || len(t.Steps) > MaxFrames || total > MaxTicks {
			return fmt.Errorf("invalid template length")
		}
	}
	return nil
}

func (lib Library) CloneCollections() Library {
	lib.Sets = slices.Clone(lib.Sets)
	lib.Templates = slices.Clone(lib.Templates)
	for i, t := range lib.Templates {
		lib.Templates[i].Steps = slices.Clone(t.Steps)
		lib.Templates[i].Events = slices.Clone(t.Events)
	}
	lib.Animations = slices.Clone(lib.Animations)
	for i, a := range lib.Animations {
		lib.Animations[i] = a.Clone()
	}
	return lib
}

func (lib Library) Sync(set string, source Animation) (int, error) {
	if set == "" || source.Set != set {
		return 0, fmt.Errorf("choose an animation in a set first")
	}
	n := 0
	for _, a := range lib.Animations {
		if a.Set != set || a.ID == source.ID || len(a.Frames) != len(source.Frames) {
			continue
		}
		for j, f := range a.Frames {
			if f.Ticks != source.Frames[j].Ticks {
				a.Frames[j].Ticks = source.Frames[j].Ticks
				n++
			}
		}
	}
	for i := range lib.Animations {
		lib.Animations[i].ClampEvents()
	}
	return n, nil
}

type Variant struct {
	Set, Action, Direction string
	Sprites                []Sprite
}

// Detect variants in selected sprites. Separators and direction vocabulary are optional.
func Detect(src []Sprite, directions string) []Variant {
	var groups []Variant
	for _, s := range src {
		fields := strings.FieldsFunc(s.Name, func(r rune) bool { return strings.ContainsRune(" _-./", r) })
		if len(fields) < 2 {
			continue
		}
		if _, err := strconv.ParseUint(fields[len(fields)-1], 10, 32); err != nil {
			continue
		}
		fields = fields[:len(fields)-1]
		dir := ""
		for i, part := range fields {
			if slices.ContainsFunc(strings.Fields(directions), func(v string) bool { return strings.EqualFold(v, part) }) {
				dir = part
				fields = slices.Delete(fields, i, i+1)
				break
			}
		}
		if dir == "" {
			continue
		}
		if len(fields) == 0 {
			fields = []string{"Walk"}
		}
		action := fields[len(fields)-1]
		set := strings.Join(fields[:len(fields)-1], " ")
		index := slices.IndexFunc(groups, func(v Variant) bool { return v.Set == set && v.Action == action && v.Direction == dir })
		if index < 0 {
			index = len(groups)
			groups = append(groups, Variant{Set: set, Action: action, Direction: dir})
		}
		groups[index].Sprites = append(groups[index].Sprites, s)
	}
	for i, v := range groups {
		groups[i].Sprites = Ordered(v.Sprites, "Natural")
	}
	return groups
}
