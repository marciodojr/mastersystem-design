package soundeditor

import (
	"bytes"
	"errors"
	"image"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/command"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

func TestSoundAssemblyRejectsMissingBindings(t *testing.T) {
	for _, group := range []*soundControls{&soundModes, &stepControls, &libraryActions, &candidateControls} {
		original := (*group)[0]
		(*group)[0].action = "missing"
		_, err := newView(&editor{})
		(*group)[0] = original
		if err == nil {
			t.Fatalf("accepted missing binding in %s", original.action)
		}
	}
}

func TestStepCommandHistory(t *testing.T) {
	v, err := NewEmbedded(sound.NewLibrary(), t.TempDir(), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	other, err := NewEmbedded(sound.NewLibrary(), t.TempDir(), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range soundModes {
		panel := v.module.panels[mode.action]
		if panel.update == nil || panel.draw == nil {
			t.Fatalf("incomplete panel %s", mode.action)
		}
	}
	for _, id := range []string{"save", "reopen", "export", "undo", "redo"} {
		if v.module.commands.Has(commandID("tool", id)) {
			t.Fatalf("workspace owns %s", id)
		}
	}
	if v.enabled("step", "remove") {
		t.Fatal("incorrect owner or unavailable step")
	}
	encoded := func() []byte {
		t.Helper()
		data, err := v.effect().Project().Encode()
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	original := encoded()
	before := v.CaptureHistory()
	run := func(id string) {
		t.Helper()
		if err := v.module.commands.Execute(id, struct{}{}); err != nil {
			t.Fatal(err)
		}
	}
	run("sound.step.duplicate")
	duplicated := encoded()
	if bytes.Equal(original, duplicated) || !v.dirty || v.selected != 1 || len(other.effect().Steps) != 1 {
		t.Fatal("step was lost or crossed sessions")
	}
	after := v.CaptureHistory()
	v.RestoreHistory(before)
	if !bytes.Equal(encoded(), original) {
		t.Fatal("restoration changed original PSG")
	}
	v.RestoreHistory(after)
	if !bytes.Equal(encoded(), duplicated) {
		t.Fatal("restoration lost duplicate")
	}
	v.MarkSaved()
	run("sound.mode.generator")
	if err := v.module.commands.Execute("sound.step.duplicate", struct{}{}); !errors.Is(err, command.ErrDisabled) {
		t.Fatal("mutated preview", err)
	}
	run("sound.mode.library")
	if v.enabled("tool", "preview") || other.mode() != "editor" || v.dirty {
		t.Fatal("empty library or independent session state")
	}
}

func TestSoundCaptureAndPreviewNavigation(t *testing.T) {
	v, err := newView(sampleTimeline())
	if err != nil {
		t.Fatal(err)
	}
	defer v.Deactivate()
	v.selected = 1
	v.runToolbarAction("from")
	if v.monitor.pending == nil {
		t.Fatal("preview preparation never started")
	}
	v.execute("mode", "generator")
	if v.playing() || v.monitor.cancel != nil || v.monitor.mix != nil {
		t.Fatal("preview survived panel switch")
	}
	v.execute("mode", "editor")
	v.runToolbarAction("from")
	if !v.playing() {
		t.Fatal("preview did not restart")
	}
	v.Deactivate()
	if v.playing() {
		t.Fatal("preview survived navigation")
	}
	before := v.CaptureHistory()
	_, _, slider := v.layout().number(numberControl{field: framesField})
	v.clickNumber(slider.Min)
	v.gesture.Route(true, true, image.Pt(slider.Max.X+50, 0), true)
	if !v.gesture.Active() || !v.dirty || v.enabled("step", "duplicate") || v.effect().Steps[1].Frames != 65535 {
		t.Fatal("slider did not capture input")
	}
	v.Deactivate()
	if v.dirty || v.gesture.Active() || !reflect.DeepEqual(before, v.CaptureHistory()) {
		t.Fatal("canceled adjustment changed history or data")
	}
}

func TestEmbeddedSoundViewsOwnTheirSteps(t *testing.T) {
	source := sound.NewLibrary()
	open := func() *View {
		v, err := NewEmbedded(source, t.TempDir(), t.TempDir(), nil)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	a, b := open(), open()
	a.setNumber(numberControl{field: framesField}, 12)
	a.setNumber(numberControl{field: periodField}, 123)
	if reflect.DeepEqual(a.project, b.project) || !reflect.DeepEqual(b.project, sound.NewLibrary()) || !reflect.DeepEqual(source, b.project) {
		t.Fatal("views share steps or channel updates")
	}
}
