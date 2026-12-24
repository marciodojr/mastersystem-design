package actor

import (
	"fmt"
	"slices"
	"strings"
)

func (a Animation) EventTick(v Event) int {
	if v.Frame > 0 && v.Frame <= len(a.Frames) {
		return a.Start(v.Frame - 1)
	}
	return int(v.Tick)
}

func checkEvents(events []Event, count, duration int) error {
	for i, v := range events {
		if strings.TrimSpace(v.Name) == "" || v.Frame < 0 || v.Frame > count || v.Frame != 0 && v.Tick != 0 || int(v.Tick) >= duration {
			return fmt.Errorf("event %d needs a name and a valid tick or frame", i+1)
		}
	}
	return nil
}

// Absolute markers keep their tick until the end is shortened past them.
func (a *Animation) ClampEvents() {
	if len(a.Events) == 0 {
		return
	}
	a.Events = slices.Clone(a.Events)
	end := a.Duration()
	for i, v := range a.Events {
		if v.Frame == 0 && end > 0 && uint32(v.Tick) >= end {
			a.Events[i].Tick = uint16(end - 1)
		}
	}
}

func (a Animation) FrameEvents(items []int) []Event {
	var events []Event
	for _, v := range a.Events {
		if v.Frame != 0 {
			if j := slices.Index(items, v.Frame-1); j >= 0 {
				v.Frame = j + 1
				events = append(events, v)
			}
		}
	}
	return events
}

func (a *Animation) InsertEvents(at int, events []Event) {
	if len(events) == 0 {
		return
	}
	start := a.Start(at)
	for _, v := range events {
		if v.Frame > 0 {
			v.Frame += at
		} else {
			v.Tick += uint16(start)
		}
		a.Events = append(a.Events, v)
	}
}

func (a Animation) remap(out *Animation, remove []int, at, start, count int) {
	if len(a.Events) == 0 {
		return
	}
	out.Events = nil
	for _, v := range a.Events {
		if v.Frame > 0 {
			old := v.Frame - 1
			if i := slices.Index(remove, old); i >= 0 {
				if i >= count {
					continue
				}
				v.Frame = start + i + 1
			} else {
				for _, n := range remove {
					if n < old {
						v.Frame--
					}
				}
				if at >= 0 && at <= old {
					v.Frame += count
				}
			}
		}
		out.Events = append(out.Events, v)
	}
	out.ClampEvents()
}
