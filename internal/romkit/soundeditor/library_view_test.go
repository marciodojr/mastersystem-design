package soundeditor

import (
	"fmt"
	"image"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

func TestPublishImportAcrossProjects(t *testing.T) {
	tabs, actions := libraryTabs, libraryActions
	libraryTabs, libraryActions = slices.Clone(tabs), slices.Clone(actions)
	slices.Reverse(libraryTabs)
	slices.Reverse(libraryActions)
	t.Cleanup(func() { libraryTabs, libraryActions = tabs, actions })
	lib := assetlibrary.Library{Dir: t.TempDir()}
	source := sampleTimeline()
	source.library = lib
	source.effect().Loop = true
	original := (&View{source}).CaptureHistory()
	source.switchMode("library")
	if source.generation.curation.pick != nil || !source.layout().browser.Empty() {
		t.Fatal("empty library exposed candidate")
	}
	source.runToolbarAction("preview")
	source.runToolbarAction("zoom_in")
	click := func(e *editor, id string) {
		t.Helper()
		l := e.layout()
		for i, tab := range libraryTabs {
			if tab.action == id {
				e.clickSoundLibrary(l.libraryTab(i).Min, l)
				return
			}
		}
		for i, action := range e.generation.curation.buttons() {
			if action.action == id {
				e.clickSoundLibrary(l.libraryAction(i).Min, l)
				return
			}
		}
		t.Fatalf("missing %s", id)
	}
	click(source, "publish")
	p := &source.generation.curation
	if p.name != source.effect().Name {
		t.Fatal("default name")
	}
	p.name = "Pickup"
	source.libraryAction("publish")
	if source.failed || source.dirty || !reflect.DeepEqual(original, (&View{source}).CaptureHistory()) {
		t.Fatalf("publication changed local state: %s", source.status)
	}
	source.effect().Steps[0].Updates[0].Value = 123
	p.name = "pickup"
	source.libraryAction("publish")
	if !source.failed {
		t.Fatal("duplicate publication replaced first snapshot")
	}
	dest := &editor{embedded: true, library: lib, project: sound.NewLibrary()}
	dest.effect().Name = "Pickup"
	dest.canRemoveEffect = func(name string) bool { return name != "Pickup" }
	dest.renameEffect = func(string, string) { t.Fatal("changed a project binding") }
	dest.switchMode("library")
	p = &dest.generation.curation
	p.query = "not found"
	dest.filterSounds()
	if p.pick != nil {
		t.Fatal("stale selection")
	}
	p.query = "pICk"
	dest.filterSounds()
	if p.pick == nil || !p.pick.Loop || !sameSteps(p.pick.Steps, original.library.Effects[0].Steps) {
		t.Fatal("snapshot mismatch")
	}
	click(dest, "import")
	if dest.mode() != "editor" || dest.effect().Name != "Pickup 2" || !dest.dirty {
		t.Fatal("local import collision")
	}
	dest.effect().Steps[0].Updates[0].Value = 77
	path := filepath.Join(t.TempDir(), "copy.json")
	if err := dest.project.Save(path); err != nil {
		t.Fatal(err)
	}
	saved, err := sound.LoadLibrary(path)
	if err != nil || saved.Effects[1].Steps[0].Updates[0].Value != 77 {
		t.Fatal("failed to save local changes")
	}
	dest.selectEffect(0)
	dest.removeEffect()
	if !dest.failed || dest.confirmDialog.Open || len(dest.project.Effects) != 2 {
		t.Fatal("referenced sound removal allowed")
	}
	dest.switchMode("library")
	if !sameSteps(dest.currentCue().Steps, original.library.Effects[0].Steps) {
		t.Fatal("import changed library")
	}
}

func TestLibrarySearchAndPages(t *testing.T) {
	e := sampleTimeline()
	e.library.Dir = t.TempDir()
	for i := range libraryRows {
		if err := e.library.PublishSound(fmt.Sprintf("Test %02d", i), *e.effect()); err != nil {
			t.Fatal(err)
		}
	}
	entry := assetlibrary.Entry{Name: "Chime", Role: "Pickup", AssetType: "Rising Tone"}
	if _, err := e.library.ApproveSound(entry, *e.effect()); err != nil {
		t.Fatal(err)
	}
	e.switchMode("library")
	for _, size := range []image.Point{{848, 520}, {1160, 720}, {1920, 1080}} {
		e.Layout(size.X, size.Y)
		l := e.layout()
		if l.libraryRow(libraryRows-1).Overlaps(l.libraryAction(0)) || !l.libraryAction(1).In(l.inspector) {
			t.Fatal("inspector overflow")
		}
	}
	p := &e.generation.curation
	e.pageSounds(1)
	if p.page != 1 {
		t.Fatal("last page")
	}
	p.query = "tone PICK"
	e.filterSounds()
	if p.page != 0 || len(p.matches) != 1 || p.matches[0].Name != "Chime" {
		t.Fatal("role and style search")
	}
	p.input.Focus(p.query)
	if !(&View{e}).HasTextFocus() {
		t.Fatal("missing search focus")
	}
	e.switchMode("editor")
	if (&View{e}).HasTextFocus() {
		t.Fatal("stale search focus")
	}
}
