package actor

import (
	"fmt"
	"slices"
)

const MaxFrames = 127
const MaxTicks = 65535

func (a Animation) Start(i int) int {
	n := 0
	for _, f := range a.Frames[:i] {
		n += int(f.Ticks)
	}
	return n
}

func (a Animation) IndexAt(t uint32) int {
	d := a.Duration()
	if d == 0 {
		return -1
	}
	if a.Loop {
		t %= d
	}
	for i, f := range a.Frames {
		if t < uint32(f.Ticks) {
			return i
		}
		t -= uint32(f.Ticks)
	}
	return len(a.Frames) - 1
}

// Splice removes selected indices and inserts before a boundary in the original sequence.
// A negative boundary means delete only. The input slices are never mutated.
func (a Animation) Splice(remove []int, at int, insert []Frame) (Animation, int, error) {
	out := a
	out.Frames = nil
	start := 0
	for i := 0; i <= len(a.Frames); i++ {
		if i == at {
			start = len(out.Frames)
			out.Frames = append(out.Frames, insert...)
		}
		if i < len(a.Frames) && !slices.Contains(remove, i) {
			out.Frames = append(out.Frames, a.Frames[i])
		}
	}
	a.remap(&out, remove, at, start, len(insert))
	if err := out.CheckSequence(); err != nil {
		return a, 0, err
	}
	return out, start, nil
}

func (a Animation) CheckSequence() error {
	if len(a.Frames) < 1 || len(a.Frames) > MaxFrames || a.Duration() > MaxTicks {
		return fmt.Errorf("keep 1–127 frames and at most 65535 ticks")
	}
	for _, f := range a.Frames {
		if f.Ticks == 0 || f.Sprite == "" {
			return fmt.Errorf("each frame needs a sprite and a positive duration")
		}
	}
	return checkEvents(a.Events, len(a.Frames), int(a.Duration()))
}
