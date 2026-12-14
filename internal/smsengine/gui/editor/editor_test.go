package editor

import (
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
)

func TestEditorNavigation(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	for _, item := range generatedNavigation {
		w.selectTab(item.Tab)
		if w.activeEditor() == nil || w.tab != item.Tab {
			t.Fatalf("missing editor for %s", item.Label)
		}
		if w.tiles.Active() != (item.Tab == tilesTab) {
			t.Fatalf("incorrect tile focus on %s", item.Label)
		}
	}
	w.selectTab(palettesTab)
	w.palettes.Search.Focus("test")
	w.palettes.Resizing = true
	w.selectTab(spritesTab)
	if w.hasTextFocus() || w.palettes.Resizing {
		t.Fatal("Palettes retained input")
	}
	w.actors.AnimationMode = true
	if w.actorView().Kind != actorview.Animation {
		t.Fatal("wrong animation inspector")
	}
	w.actors.Field = "animation name"
	w.actors.Dragging = true
	w.selectTab(entitiesTab)
	if w.actorView().Kind != actorview.Entity || w.actors.Dragging || w.hasTextFocus() {
		t.Fatal("shared actor state retained input")
	}
	w.actors.GraphicPicker.Open = true
	w.selectTab(mapTab)
	if w.actors.GraphicPicker.Open || !w.room.revealPicker {
		t.Fatal("picker focus did not transfer")
	}
	w.rooms.open = true
	w.room.searchField.Focus("wall")
	w.selectTab(logTab)
	if w.rooms.open || w.room.searchField.Focused() {
		t.Fatal("Map retained input")
	}
	w.logFilterOpen = true
	if err := w.open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if w.tab != tilesTab || !w.tiles.Active() || w.logFilterOpen {
		t.Fatal("replacement inherited previous editor state")
	}
}
