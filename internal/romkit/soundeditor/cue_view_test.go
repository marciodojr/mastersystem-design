package soundeditor

import (
	"image"
	"reflect"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

func TestCandidateViewIsolation(t *testing.T) {
	original := candidateControls
	candidateControls = slices.Clone(original)
	slices.Reverse(candidateControls)
	t.Cleanup(func() { candidateControls = original })
	for _, embedded := range []bool{false, true} {
		e := sampleTimeline()
		e.embedded = embedded
		e.library.Dir = t.TempDir()
		e.batchDir = t.TempDir()
		e.selectStep(3)
		e.zoomTimeline("zoom_in")
		e.monitor.muted = 4
		view := View{e}
		before := view.CaptureHistory()
		e.switchMode("generator")
		g := &e.generation
		l := e.layout()
		click := func(p image.Point) { e.clickGeneration(p, l) }
		action := func(id string) {
			t.Helper()
			for i, item := range candidateControls {
				if item.action == id {
					click(l.cueAction(i).Min)
					return
				}
			}
			t.Fatalf("missing %s", id)
		}
		if e.displayMask() != 0 || e.stepIndex() != 0 || e.activeTimeline().zoom != 0 {
			t.Fatal("generator inherited local controls")
		}
		menu := l.cueMenu(2)
		click(menu.Trigger().Min)
		click(menu.Row(1).Min)
		if g.style != "Double Reject" || g.seed != 42 {
			t.Fatalf("style: %s, seed %d", g.style, g.seed)
		}
		action("save_batch")
		if e.failed || len(g.saved) != 1 {
			t.Fatal(e.status)
		}
		action("batch")
		if g.seed != 43 {
			t.Fatal("seed did not advance")
		}
		click(l.batchRow(0).Min)
		if g.seed != 42 || g.style != "Double Reject" {
			t.Fatal("saved settings lost")
		}
		e.scrollCandidates(l, 100)
		click(l.card(l.capacity() - 1).Min)
		if g.selected != generationCount-1 {
			t.Fatalf("scrolled to %d", g.selected)
		}
		cue := e.currentCue()
		axis := e.axis(l)
		click(image.Pt(axis.x(int(cue.Steps[0].Frames)), axis.area.Min.Y-10))
		if g.timeline.drag != nil || e.timeline.drag != nil {
			t.Fatal("read-only drag")
		}
		action("approve")
		if !g.isApproved() {
			t.Fatal(e.status)
		}
		g.candidates[g.selected].Name = "Renamed"
		e.refreshSoundLibrary()
		if !g.isApproved() {
			t.Fatal("approval tied to label")
		}
		e.switchMode("library")
		if len(g.curation.entries) != 1 {
			t.Fatal("missing approved cue")
		}
		e.clickSoundLibrary(e.layout().libraryRow(0).Min, e.layout())
		if g.curation.pick == nil || e.currentCue().Name != cue.Name {
			t.Fatal("wrong approved cue")
		}
		e.updateWaves(l)
		if e.waves.selected != -1 || !sameSteps(e.waves.job.steps, cue.Steps) {
			t.Fatal("library waveform uses candidate")
		}
		e.closeGeneration()
		if !reflect.DeepEqual(view.CaptureHistory(), before) || e.dirty || e.timeline.zoom != 1 || e.monitor.muted != 4 {
			t.Fatal("generator changed local state")
		}
		e.switchMode("generator")
		action("insert")
		if g.open || !e.dirty || e.effect().Name != "Renamed" || len(e.project.Effects) != 2 || !sameSteps(e.effect().Steps, cue.Steps) {
			t.Fatal("insert failed")
		}
	}
}

func TestGeneratorGeometryAndOptions(t *testing.T) {
	e := editor{project: sound.NewLibrary()}
	e.openGeneration()
	for _, size := range []image.Point{{848, 520}, {1160, 720}, {1920, 1080}} {
		e.Layout(size.X, size.Y)
		l := e.layout()
		if !l.batchRow(batchRows-1).In(l.inspector) || l.cueAction(3).Overlaps(l.batchArrow(0)) {
			t.Fatal("inspector overflow")
		}
		for i := range l.capacity() {
			if !l.cardPlay(i).In(l.card(i)) {
				t.Fatal("card play target overflow")
			}
		}
	}
	for i, role := range cueRoles {
		if !e.generateCues(i, 42) {
			t.Fatal(e.status)
		}
		for _, field := range e.generation.options() {
			if field.selected < 0 || field.selected >= len(field.names) {
				t.Fatalf("invalid %s option for %s", field.key, role)
			}
		}
		for j := range e.generation.candidates {
			e.chooseCandidate(j, false)
			frames := 0
			for _, s := range e.currentCue().Steps {
				frames += int(s.Frames)
			}
			if frames != e.axis(e.layout()).total {
				t.Fatalf("stale preview for %s %d", role, j)
			}
		}
	}
}
