package soundeditor

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

var trackColors = [4]color.RGBA{buttonTheme.Tone1, buttonTheme.Tone2, buttonTheme.Tone3, buttonTheme.Noise}
var trackNames = [4]string{"Tone 1", "Tone 2", "Tone 3", "Noise"}

type timelineState struct {
	steps                 []segment
	channel, zoom, scroll int
	drag                  *boundaryDrag
	scrolling             bool
	grab                  int
}
type boundaryDrag struct {
	x, frames      int
	pixelsPerFrame float64
}
type channelState struct {
	sound.Update
	written, known bool
}

func (c channelState) silent() bool { return !c.known || c.Attenuation == 15 }

func (c channelState) value() string {
	if c.Channel != 3 {
		return fmt.Sprintf("P %d", c.Value)
	}
	mode := soundLabels["periodic"]
	if c.Value&4 != 0 {
		mode = soundLabels["white"]
	}
	return mode + " " + [4]string{"16", "32", "64", "Tone 3"}[c.Value&3]
}

func (c channelState) description() string {
	if !c.known {
		return "Silent · No prior update"
	}
	return fmt.Sprintf("%s  ·  Attenuation %d", c.value(), c.Attenuation)
}

type segment struct {
	start, end int
	channels   [4]channelState
}

// Each step shares one interval. An omitted write inherits the previous register values.
func (e *editor) sequence() []segment {
	t := e.activeTimeline()
	if t.steps != nil {
		return t.steps
	}
	var s segment
	effect := e.displayEffect()
	steps := make([]segment, len(effect.Steps))
	for i, step := range effect.Steps {
		s.start = s.end
		s.end += int(step.Frames)
		for j := range s.channels {
			s.channels[j].written = false
		}
		for _, u := range step.Updates {
			s.channels[u.Channel] = channelState{u, true, true}
		}
		steps[i] = s
	}
	t.steps = steps
	return steps
}

func (e *editor) stepTitle() string {
	s := e.sequence()[e.stepIndex()]
	return fmt.Sprintf("Step %d   ·   %d fr   ·   %.1f ms", e.selected+1, s.start, sound.PreviewMilliseconds(s.end-s.start))
}

type timeAxis struct {
	area                  image.Rectangle
	total, extent, offset int
	bar                   ui.Scrollbar
}

func (e *editor) axis(l soundLayout) timeAxis {
	steps := e.sequence()
	total := steps[len(steps)-1].end
	area := l.panel.Viewport
	area.Min.X += 80
	area.Min.Y += 128
	area.Max.Y -= 34
	extent := area.Dx() << e.activeTimeline().zoom
	if d := e.activeTimeline().drag; d != nil {
		extent = max(1, int(math.Round(float64(total)*d.pixelsPerFrame)))
	}
	limit := max(0, extent-area.Dx())
	offset := min(limit, max(0, e.activeTimeline().scroll))
	track := image.Rect(area.Min.X, area.Max.Y+6, area.Max.X, area.Max.Y+16)
	return timeAxis{area, total, extent, offset, ui.LayoutScrollbar(track, false, area.Dx(), limit, offset)}
}

func (a timeAxis) x(frame int) int {
	return a.area.Min.X - a.offset + int(math.Round(float64(frame)*float64(a.extent)/float64(a.total)))
}

func (a timeAxis) track(i int) image.Rectangle {
	r := a.area
	return image.Rect(r.Min.X, r.Min.Y+r.Dy()*i/4, r.Max.X, r.Min.Y+r.Dy()*(i+1)/4)
}

func (e *editor) selectStep(i int) {
	ss := e.sequence()
	e.setStepIndex(max(0, min(i, len(ss)-1)))
	a := e.axis(e.layout())
	s := ss[e.stepIndex()]
	x, y := a.x(s.start), a.x(s.end)
	if x < a.area.Min.X || y > a.area.Max.X {
		e.activeTimeline().scroll = max(0, min(a.extent-a.area.Dx(), a.offset+x-a.area.Min.X-max(0, (a.area.Dx()-(y-x))/2)))
	}
}

func (e *editor) zoomTimeline(action string) {
	t := e.activeTimeline()
	switch action {
	case "zoom_in":
		t.zoom = min(16, t.zoom+1)
	case "zoom_out":
		t.zoom = max(0, t.zoom-1)
	case "fit":
		t.zoom = 0
	}
	a := e.axis(e.layout())
	s := e.sequence()[e.stepIndex()]
	t.scroll = max(0, min(a.extent-a.area.Dx(), a.offset+a.x(s.start)-a.area.Min.X-max(0, (a.area.Dx()-a.x(s.end)+a.x(s.start))/2)))
}

func (e *editor) clickTimeline(p image.Point) bool {
	a := e.axis(e.layout())
	t := e.activeTimeline()
	for ch := range 4 {
		if !e.generation.open && (p.In(a.mixButton(ch, false)) || p.In(a.mixButton(ch, true))) {
			t.channel = ch
			e.monitor.toggle(ch, p.In(a.mixButton(ch, true)))
			return true
		}
		if p.Y >= a.track(ch).Min.Y && p.Y < a.track(ch).Max.Y && p.X >= a.area.Min.X-80 && p.X < a.area.Min.X {
			t.channel = ch
			return true
		}
	}
	if !a.bar.Thumb.Empty() && p.In(a.bar.Track) {
		t.scrolling = true
		t.grab = a.bar.Grab(p)
		t.scroll = a.bar.OffsetAt(p, t.grab)
		return true
	}
	region := a.area
	region.Min.Y -= 29
	if !p.In(region) {
		return false
	}
	for ch := range 4 {
		if p.In(a.track(ch)) {
			t.channel = ch
		}
	}
	ss := e.sequence()
	i := sort.Search(len(ss), func(i int) bool { return a.x(ss[i].end) > p.X })
	if i >= len(ss) {
		return true
	}
	// Keep the entire track selectable even for very narrow steps. Resize at the numbered strip.
	if !e.generation.open && p.Y < a.area.Min.Y {
		for _, j := range []int{i - 1, i} {
			if j >= 0 && absDistance(a.x(ss[j].end)-p.X) <= 5 {
				e.selected = j
				t.drag = &boundaryDrag{p.X, ss[j].end - ss[j].start, float64(a.extent) / float64(a.total)}
				return true
			}
		}
	}
	e.setStepIndex(i)
	return true
}

func absDistance(x int) int { return max(x, -x) }

func (e *editor) dragBoundary(x int) {
	d := e.activeTimeline().drag
	frames := d.frames + int(math.Round(float64(x-d.x)/d.pixelsPerFrame))
	e.setNumber(numberControl{field: framesField}, max(1, min(65535, frames)))
}

func (e *editor) updateTimeline(p image.Point, l soundLayout) bool {
	t := e.activeTimeline()
	if t.drag != nil || t.scrolling {
		if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
			t.scrolling = false
			if t.drag != nil {
				t.drag = nil
				e.selectStep(e.selected)
			}
		} else if t.drag != nil {
			e.dragBoundary(p.X)
		} else {
			t.scroll = e.axis(l).bar.OffsetAt(p, t.grab)
		}
		return true
	}
	if p.In(l.panel.Viewport) {
		dx, dy := ebiten.Wheel()
		if dx != 0 || dy != 0 {
			a := e.axis(l)
			t.scroll = max(0, min(a.extent-a.area.Dx(), a.offset-int((dx+dy)*64)))
		}
	}
	return false
}

func (e *editor) timelineKeys() {
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyLeft):
		e.selectStep(e.stepIndex() - 1)
	case inpututil.IsKeyJustPressed(ebiten.KeyRight):
		e.selectStep(e.stepIndex() + 1)
	case inpututil.IsKeyJustPressed(ebiten.KeyEqual) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadAdd):
		e.zoomTimeline("zoom_in")
	case inpututil.IsKeyJustPressed(ebiten.KeyMinus) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadSubtract):
		e.zoomTimeline("zoom_out")
	case inpututil.IsKeyJustPressed(ebiten.KeyF):
		e.zoomTimeline("fit")
	case inpututil.IsKeyJustPressed(ebiten.KeySpace):
		e.runToolbarAction("preview")
	}
}
