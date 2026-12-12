package soundeditor

import (
	"image"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

func TestSoundConfiguredActions(t *testing.T) {
	for _, group := range []*soundControls{&editorTools, &historyTools, &projectTools, &stepControls, &effectControls, &candidateControls} {
		original := *group
		*group = slices.Clone(original)
		slices.Reverse(*group)
		t.Cleanup(func() { *group = original })
	}
	for _, embedded := range []bool{false, true} {
		e := editor{embedded: embedded, project: sound.NewLibrary(), batchDir: t.TempDir()}
		e.library.Dir = t.TempDir()
		toolbar, _ := ui.LayoutEditorToolbar(image.Pt(width, height))
		if embedded {
			toolbar, _ = ui.LayoutWorkspaceToolbar(image.Pt(width, height))
		}
		click := func(id string) {
			t.Helper()
			actions := e.toolbarActions()
			for i, c := range actions {
				if c.action == id {
					e.ClickToolbar(e.toolbarButton(toolbar, i, len(actions)).Min, toolbar)
					return
				}
			}
			t.Fatalf("missing action %s", id)
		}
		if embedded && len(e.toolbarActions()) != len(editorTools) {
			t.Fatal("workspace exposes standalone project controls")
		}
		for i, c := range stepControls {
			if c.action == "add" {
				e.click(e.layout().stepAction(i).Min)
			}
		}
		if len(e.effect().Steps) != 2 || !e.dirty {
			t.Fatal("reordered add step failed")
		}
		for i, c := range effectControls {
			if c.action == "add" {
				e.click(e.layout().effectAction(i).Min)
			}
		}
		if len(e.project.Effects) != 2 {
			t.Fatal("reordered add effect failed")
		}
		e.switchMode("generator")
		if !e.generation.open || len(e.toolbarActions()) != len(generatorTools) {
			t.Fatal("generator did not open")
		}
		click("back")
		if e.generation.open || !e.dirty || len(e.project.Effects) != 2 {
			t.Fatal("edits lost on return")
		}
		if !embedded {
			click("reopen")
			if !e.confirmDialog.Open || e.confirmDialog.Message != reopenPrompt.Message || !e.dirty {
				t.Fatal("reopen bypassed confirmation")
			}
		}
	}
}

func TestSoundCloseRequiresExplicitConfirmation(t *testing.T) {
	e := editor{dirty: true, project: sound.NewLibrary()}
	e.requestReopen()
	if e.RequestClose() || e.RequestClose() || !e.closeDialog || e.confirmDialog.Message != closePrompt.Message {
		t.Fatal("close must supersede reopen and wait for confirmation")
	}
}

func TestSoundWorkspaceLayout(t *testing.T) {
	for _, embedded := range []bool{false, true} {
		e := editor{embedded: embedded, project: sound.NewLibrary(), batchDir: t.TempDir()}
		for _, size := range []image.Point{{848, 520}, {1160, 720}, {1920, 1080}} {
			w, h := e.Layout(size.X, size.Y)
			l := e.layout()
			if embedded {
				surface := ui.FitSurface(image.Rectangle{Max: size}, image.Pt(w, h))
				if surface.Local(image.Pt(0, ui.EditorToolbarHeight)).Y > l.rail.Min.Y {
					t.Fatal("toolbar obscures rail")
				}
			}
			if l.panel.Viewport.Overlaps(l.stepAction(0)) || !l.rate(3).In(l.inspector) || !l.card(l.capacity()-1).In(l.browser) {
				t.Fatalf("overflow at %v", size)
			}
			for ch := range 4 {
				_, field, slider := l.number(numberControl{attenuationField, ch})
				if !field.In(l.inspector) || slider.Overlaps(field) || field.Overlaps(l.toggle(ch)) {
					t.Fatal("inspector overlap")
				}
			}
		}
		l := e.layout()
		for i := 0; i < l.capacity()+2; i++ {
			e.addEffect()
			e.nameEdit = nil
		}
		if e.firstEffect == 0 {
			t.Fatal("new effect outside browser")
		}
		e.click(l.arrow(0).Min)
		e.click(l.card(0).Min)
		if e.selectedEffect != e.firstEffect {
			t.Fatal("scrolled selection mismatch")
		}
		e.editStep(l.toggle(3).Min)
		e.editStep(l.rate(3).Min)
		step := &e.effect().Steps[0]
		if step.Updates[updateIndex(step, 3)].Value != 7 {
			t.Fatal("noise clock selection failed")
		}
		e.runToolbarAction("loop")
		e.switchMode("generator")
		e.generation.selected = 3
		e.switchMode("library")
		if e.mode() != "library" {
			t.Fatal("missing library")
		}
		e.switchMode("editor")
		if !e.effect().Loop || e.generation.selected != 3 || e.mode() != "editor" {
			t.Fatal("mode change lost edits")
		}
	}
}
