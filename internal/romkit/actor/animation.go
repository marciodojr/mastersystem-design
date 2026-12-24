package actor

import (
	"fmt"
	"slices"
)

type Frame struct {
	X      int16  `json:"x,omitempty"`
	Y      int16  `json:"y,omitempty"`
	Sprite string `json:"sprite"`
	Ticks  uint16 `json:"ticks"`
}

type Animation struct {
	Set          string  `json:"set,omitempty"`
	Direction    string  `json:"direction,omitempty"`
	Events       []Event `json:"events,omitempty"`
	Anchor       string  `json:"anchor,omitempty"`
	AnchorX      int16   `json:"anchorX,omitempty"`
	AnchorY      int16   `json:"anchorY,omitempty"`
	DefaultTicks uint16  `json:"defaultTicks,omitempty"`
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Frames       []Frame `json:"frames"`
	Loop         bool    `json:"loop,omitempty"`
}

func (animation Animation) Duration() uint32 {
	var total uint32
	for _, frame := range animation.Frames {
		total += uint32(frame.Ticks)
	}
	return total
}

func (animation Animation) FrameAt(ticks uint32) string {
	i := animation.IndexAt(ticks)
	if i < 0 {
		return ""
	}
	return animation.Frames[i].Sprite
}

func (lib Library) Animation(id string) (Animation, bool) {
	index := slices.IndexFunc(lib.Animations, func(animation Animation) bool { return animation.ID == id })
	if index < 0 {
		return Animation{}, false
	}
	return lib.Animations[index], true
}

func (lib *Library) RemoveAnimation(id string) error {
	for _, entity := range lib.Entities {
		if entity.Animation == id {
			return fmt.Errorf("animation %q is used by entity %q", id, entity.ID)
		}
	}
	lib.Animations = slices.DeleteFunc(lib.Animations, func(animation Animation) bool { return animation.ID == id })
	return nil
}

func (lib Library) Graphic(entity Definition, ticks uint32) (Sprite, bool) {
	if animation, ok := lib.Animation(entity.Animation); ok {
		i := animation.IndexAt(ticks)
		if i < 0 {
			return Sprite{}, false
		}
		f := animation.Frames[i]
		s, ok := lib.Sprite(f.Sprite)
		return animation.Aligned(s, f), ok
	}
	return lib.Sprite(entity.Sprite)
}
