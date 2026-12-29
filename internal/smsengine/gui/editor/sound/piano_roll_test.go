package sound

import (
	"bytes"
	"encoding/json"
	"image"
	"os"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"

	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

func TestPianoRollPickupProject(t *testing.T) {
	data, err := os.ReadFile("../../../../../romkit/examples/gopickup/smsengine.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Sound sound.Library
	}
	if err = json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	e := &editor{project: manifest.Sound}
	before, err := e.effect().Project().Encode()
	if err != nil {
		t.Fatal(err)
	}
	notes := rollNotes(e.sequence())
	want := []rollNote{
		{0, 3, 3, constantPitch, 4, 10},
		{3, 9, 0, 69, 254, 4},
		{9, 15, 0, 73, 202, 5},
		{15, 25, 0, 76, 170, 8},
	}
	if len(notes) != len(want) {
		t.Fatalf("notes: %v", notes)
	}
	for i, n := range notes {
		if n != want[i] {
			t.Fatalf("note %d: %+v want %+v", i, n, want[i])
		}
	}
	e.click(e.layout().rollToggle().Min)
	if !e.pianoRoll {
		t.Fatal("toggle failed")
	}
	a := e.axis(e.layout())
	e.click(e.layout().stepAction(0).Min)
	e.click(e.layout().toggle(0).Min)
	e.click(a.area.Min.Add(a.area.Size().Div(2)))
	after, err := e.effect().Project().Encode()
	if err != nil || !bytes.Equal(before, after) || e.dirty || e.gesture.Active() {
		t.Fatal("roll changed sound")
	}
	e.click(e.layout().rollToggle().Min)
	if e.pianoRoll {
		t.Fatal("switch back failed")
	}
}

func TestPianoRollHoldAndConstant(t *testing.T) {
	e := sampleTimeline()
	e.effect().Steps = []sound.Step{
		{Frames: 3},
		{Frames: 2, Updates: []sound.Update{{Channel: 0, Value: 1, Attenuation: 5}}},
		{Frames: 5, Updates: []sound.Update{{Channel: 1, Value: 333, Attenuation: 6}}},
		{Frames: 4, Updates: []sound.Update{{Channel: 0, Value: 1, Attenuation: 15}}},
		{Frames: 2, Updates: []sound.Update{{Channel: 1, Value: 333, Attenuation: 6}}},
	}
	notes := rollNotes(e.sequence())
	if len(notes) != 3 || notes[0] != (rollNote{3, 10, 0, constantPitch, 1, 5}) || notes[1].start != 5 || notes[1].end != 14 || notes[1].period != 333 || notes[1].midi != 64 || notes[2].start != 14 {
		t.Fatalf("notes: %+v", notes)
	}
}

func TestPianoRollDividesOnlyOverlappingPitch(t *testing.T) {
	notes := []rollNote{
		{start: 0, end: 4, channel: 0, midi: 69},
		{start: 2, end: 3, channel: 1, midi: 69},
		{start: 4, end: 8, channel: 1, midi: 69},
		{start: 4, end: 8, channel: 2, midi: 73},
	}
	masks := rollCollisions(notes)
	if masks[0] == 0 || masks[1] == 0 || masks[2] != 0 || masks[3] != 0 {
		t.Fatalf("unexpected collision masks: %v", masks)
	}
}

func TestPianoRollHeaderFits(t *testing.T) {
	source, err := ui.DefaultFont()
	if err != nil {
		t.Fatal(err)
	}
	e := sampleTimeline()
	for _, size := range []image.Point{{848, 520}, {1160, 720}} {
		w, h := e.Layout(size.X, size.Y)
		scale := ui.FitSurface(image.Rectangle{Max: size}, image.Pt(w, h)).Scale
		l := e.layout()
		button := l.rollToggle()
		if !button.In(l.panel.Header) || button.Overlaps(l.page(0)) {
			t.Fatalf("toggle outside header or covering navigation at %v", size)
		}
		face := &text.GoTextFace{Source: source, Size: ui.ButtonFontSize / scale}
		for _, key := range []string{"piano_roll", "psg_timeline"} {
			if w, _ := text.Measure(soundLabels[key], face, 0); w > float64(button.Dx()) {
				t.Errorf("%q overflows toggle at %v", soundLabels[key], size)
			}
		}
	}
}

func TestPianoRollCandidateNavigation(t *testing.T) {
	e := sampleTimeline()
	e.batchDir = t.TempDir()
	e.selectStep(2)
	e.switchMode("generator")
	l := e.layout()
	e.clickGeneration(l.rollToggle().Min, l)
	e.clickGeneration(l.page(1).Min, l)
	if !e.pianoRoll || e.selected != 2 || e.stepIndex() != 1 || !strings.HasPrefix(e.stepTitle(), "Step 2 ") || e.dirty {
		t.Fatalf("candidate should show its own second step, got %s", e.stepTitle())
	}
	e.insertGeneratedEffect()
	if e.mode() != "editor" || e.pianoRoll || !e.dirty {
		t.Fatal("the inserted candidate should open for editing")
	}
}
