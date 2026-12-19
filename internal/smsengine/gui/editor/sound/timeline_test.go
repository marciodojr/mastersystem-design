package sound

import (
	"bytes"
	"image"
	"math"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

func sampleTimeline() *editor {
	e := &editor{project: sound.NewLibrary()}
	e.effect().Steps = []sound.Step{
		{Frames: 3, Updates: []sound.Update{{Channel: 0, Value: 254, Attenuation: 3}, {Channel: 3, Value: 7, Attenuation: 5}}},
		{Frames: 6},
		{Frames: 6, Updates: []sound.Update{{Channel: 0, Value: 124, Attenuation: 15}}},
		{Frames: 10},
	}
	return e
}
func TestTimelineStateAndNavigation(t *testing.T) {
	e := sampleTimeline()
	before, err := e.effect().Project().Encode()
	if err != nil {
		t.Fatal(err)
	}
	ss := e.sequence()
	a := e.axis(e.layout())
	if a.total != 25 || math.Abs(sound.PreviewMilliseconds(a.total)-417.2) > .1 {
		t.Fatal("duration")
	}
	if !ss[0].channels[1].silent() || ss[1].channels[0].written || ss[1].channels[0].silent() || ss[1].channels[0].Value != 254 || !ss[2].channels[0].written || !ss[2].channels[0].silent() || !ss[3].channels[0].silent() || ss[3].channels[3].Value != 7 {
		t.Fatal("lost effective channel state")
	}
	for i, s := range ss {
		if math.Abs(float64(a.x(s.start)-a.area.Min.X)-float64(a.area.Dx()*s.start)/25) > .51 {
			t.Fatal("non-proportional boundary")
		}
		for ch := range 4 {
			e.click(image.Pt(a.x(s.start), a.track(ch).Min.Y))
			if e.selected != i || e.timeline.channel != ch {
				t.Fatalf("step %d channel %d", i, ch)
			}
		}
	}
	e.zoomTimeline("zoom_in")
	a = e.axis(e.layout())
	if a.bar.Thumb.Empty() || a.x(25) != a.area.Max.X {
		t.Fatal("selected end not visible")
	}
	e.click(a.bar.Track.Min)
	if e.timeline.scroll != 0 {
		t.Fatal("scrollbar")
	}
	e.zoomTimeline("fit")
	after, err := e.effect().Project().Encode()
	if err != nil || !bytes.Equal(before, after) || e.dirty {
		t.Fatal("navigation changed PSG output")
	}
}
func TestBoundaryDragHistory(t *testing.T) {
	e := sampleTimeline()
	v := View{e}
	before := v.CaptureHistory()

	a := e.axis(e.layout())
	p := image.Pt(a.x(3), a.area.Min.Y-15)
	e.click(p)
	if e.timeline.drag == nil {
		t.Fatal("no boundary drag")
	}
	for i := 1; i <= 3; i++ {
		e.gesture.Route(true, true, image.Pt(p.X+a.x(i)-a.x(0), p.Y), true)
	}
	e.gesture.Release()
	after := v.CaptureHistory()
	if e.sequence()[1].start != 6 || e.axis(e.layout()).total != 28 {
		t.Fatal("duration or history grouping")
	}
	v.RestoreHistory(before)
	if e.sequence()[1].start != 3 {
		t.Fatal("undo")
	}
	v.RestoreHistory(after)
	if e.sequence()[1].start != 6 {
		t.Fatal("redo")
	}
}
func TestStepCommandsAndNarrowIntervals(t *testing.T) {
	e := sampleTimeline()
	command := func(action string) {
		for i, c := range stepControls {
			if c.action == action {
				e.click(e.layout().stepAction(i).Min)
				return
			}
		}
		t.Fatal(action)
	}
	command("duplicate")
	e.setNumber(numberControl{periodField, 0}, 300)
	if e.effect().Steps[0].Updates[0].Value != 254 {
		t.Fatal("aliased duplicate")
	}
	command("up")
	if e.sequence()[0].channels[0].Value != 300 {
		t.Fatal("move")
	}
	command("remove")
	command("add")
	if e.sequence()[1].channels[0].written || e.sequence()[1].channels[0].Value != 254 {
		t.Fatal("new step should inherit")
	}
	e.setNumber(numberControl{field: framesField}, 65535)
	e.click(e.layout().page(0).Min)
	if e.selected != 0 {
		t.Fatal("short step inaccessible")
	}
	e.setNumber(numberControl{field: framesField}, 1)
	e.click(e.layout().page(1).Min)
	if e.selected != 1 {
		t.Fatal("next step inaccessible")
	}
}

func TestTimelineWheel(t *testing.T) {
	e := sampleTimeline()
	l := e.layout()
	a := e.axis(l)
	p := a.area.Min.Add(a.area.Size().Div(2))
	e.Events.WheelY = 1
	e.Events.Primary = true
	e.updateTimeline(p, l)
	anchor := p.X - a.area.Min.X
	if e.timeline.zoom != 1 || e.timeline.scroll != anchor {
		t.Fatal("zoom anchor", e.timeline.zoom, e.timeline.scroll)
	}
	e.Events.Primary = false
	e.updateTimeline(p, l)
	if e.timeline.scroll != anchor {
		t.Fatal("vertical wheel moved time")
	}
	e.Events.Shift = true
	e.updateTimeline(p, l)
	if e.timeline.scroll != anchor-64 || e.dirty {
		t.Fatal("horizontal wheel", e.timeline.scroll)
	}
}
