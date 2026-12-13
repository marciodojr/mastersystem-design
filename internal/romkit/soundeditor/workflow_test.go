package soundeditor

import (
	"context"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

func TestEditSaveAndReopenToneAndNoise(t *testing.T) {
	e := &editor{project: sound.NewLibrary()}
	step := func(action string) {
		t.Helper()
		for i, control := range stepControls {
			if control.action == action {
				e.click(e.layout().stepAction(i).Min)
				return
			}
		}
		t.Fatal(action)
	}
	e.nameEdit = new(string)
	*e.nameEdit = "Rise"
	if !e.commitName() {
		t.Fatal(e.status)
	}
	e.setNumber(numberControl{field: framesField}, 6)
	for _, period := range []int{202, 170} {
		step("duplicate")
		e.setNumber(numberControl{periodField, 0}, period)
	}
	e.addEffect()
	*e.nameEdit = "Burst"
	if !e.commitName() {
		t.Fatal(e.status)
	}
	e.click(e.layout().toggle(0).Min)
	e.click(e.layout().toggle(3).Min)
	e.click(e.layout().rate(1).Min)
	e.setNumber(numberControl{field: framesField}, 4)
	step("add")
	step("add")
	e.click(e.layout().toggle(3).Min)
	e.setNumber(numberControl{attenuationField, 3}, 12)

	want := []sound.Effect{
		{Name: "Rise", Steps: []sound.Step{
			{Frames: 6, Updates: []sound.Update{{Channel: 0, Value: 254, Attenuation: 4}}},
			{Frames: 6, Updates: []sound.Update{{Channel: 0, Value: 202, Attenuation: 4}}},
			{Frames: 6, Updates: []sound.Update{{Channel: 0, Value: 170, Attenuation: 4}}},
		}},
		{Name: "Burst", Steps: []sound.Step{
			{Frames: 4, Updates: []sound.Update{{Channel: 3, Value: 5, Attenuation: 4}}},
			{Frames: 4},
			{Frames: 4, Updates: []sound.Update{{Channel: 3, Value: 5, Attenuation: 12}}},
		}},
	}
	v := &View{e}
	project, err := v.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	reopened, err := NewEmbedded(project, t.TempDir(), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	v.MarkSaved()
	if v.HasUnsavedChanges() {
		t.Fatal("saved project stayed dirty")
	}
	e.setNumber(numberControl{attenuationField, 3}, 15)
	if !reflect.DeepEqual(reopened.project.Effects, want) {
		t.Fatal("reopened effects changed")
	}
	e = reopened.editor
	// Both effects are short enough for one waveform bin per PCM sample.
	for _, effect := range e.project.Effects {
		wave := renderWave(context.Background(), effect.Steps, 0)
		var levels []int
		var frame uint64
		for _, step := range effect.Steps {
			start := sound.PreviewSamples(frame)
			frame += uint64(step.Frames)
			end := sound.PreviewSamples(frame)
			if end > uint64(len(wave)) {
				t.Fatalf("%s preview truncated at %d samples", effect.Name, len(wave))
			}
			level := 0
			for _, p := range wave[start:end] {
				level = max(level, -int(p.low), int(p.high))
			}
			if level == 0 {
				t.Fatalf("%s silent at frame %d", effect.Name, frame)
			}
			levels = append(levels, level)
		}
		if effect.Name == "Burst" && (levels[0] != levels[1] || levels[2] >= levels[1]) {
			t.Fatalf("expected held then attenuated noise, got peaks %v", levels)
		}
	}
}
