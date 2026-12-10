package actor

import (
	"fmt"
	"slices"
)

type Frame struct {
	Sprite string `json:"sprite"`
	Ticks  uint16 `json:"ticks"`
}

type Animation struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Frames []Frame `json:"frames"`
	Loop   bool    `json:"loop,omitempty"`
}

func (animation Animation) Duration() uint32 {
	var total uint32
	for _, frame := range animation.Frames {
		total += uint32(frame.Ticks)
	}
	return total
}

func (animation Animation) FrameAt(ticks uint32) string {
	duration := animation.Duration()
	if duration == 0 {
		return ""
	}
	if animation.Loop {
		ticks %= duration
	} else {
		ticks = min(ticks, duration-1)
	}
	for _, frame := range animation.Frames {
		if ticks < uint32(frame.Ticks) {
			return frame.Sprite
		}
		ticks -= uint32(frame.Ticks)
	}
	return ""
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
		return lib.Sprite(animation.FrameAt(ticks))
	}
	return lib.Sprite(entity.Sprite)
}
