package editor

import (
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func TestWorkspaceOrder(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	want := []string{"Palettes", "Tiles", "Sprites", "Entities", "Maps", "Sounds", "Emulator", "Logs"}
	if len(shell.Navigation) != len(want) {
		t.Fatalf("got %d workspace buttons, want %d", len(shell.Navigation), len(want))
	}
	for i, tab := range []shell.Tab{shell.PalettesTab, shell.TilesTab, shell.SpritesTab, shell.EntitiesTab, shell.MapTab, shell.SoundTab, shell.PlayTab, shell.LogTab} {
		if shell.Navigation[i].Label != want[i] || !w.click(shell.NavRect(w.Size.X, i).Min) || w.Tab != tab {
			t.Fatalf("workspace %d: got %s on tab %v, want %s on tab %v", i+1, shell.Navigation[i].Label, w.Tab, want[i], tab)
		}
	}
}

func TestEditorNavigation(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	for _, item := range shell.Navigation {
		w.selectTab(item.Tab)
		if w.activeEditor() == nil || w.Tab != item.Tab {
			t.Fatalf("missing editor for %s", item.Label)
		}
		if w.tiles.Active() != (item.Tab == shell.TilesTab) {
			t.Fatalf("incorrect tile focus on %s", item.Label)
		}
	}
	w.selectTab(shell.PalettesTab)
	w.palettes.Search.Focus("test")
	w.palettes.Resizing = true
	w.selectTab(shell.SpritesTab)
	if w.hasTextFocus() || w.palettes.Resizing {
		t.Fatal("Palettes retained input")
	}
	w.actors.AnimationMode = true
	if w.actorView().Kind != actorview.Animation {
		t.Fatal("wrong animation inspector")
	}
	w.actors.Field = "animation name"
	w.actors.Dragging = true
	w.selectTab(shell.EntitiesTab)
	if w.actorView().Kind != actorview.Entity || w.actors.Dragging || w.hasTextFocus() {
		t.Fatal("shared actor state retained input")
	}
	w.actors.GraphicPicker.Open = true
	w.selectTab(shell.MapTab)
	if w.actors.GraphicPicker.Open || !w.Map.Room.RevealPicker {
		t.Fatal("picker focus did not transfer")
	}
	w.Map.Rooms.Browser.Field.Focus("forest")
	w.Map.Room.SearchField.Focus("wall")
	w.selectTab(shell.LogTab)
	if w.Map.Rooms.Browser.Field.Focused() || w.Map.Room.SearchField.Focused() {
		t.Fatal("Map retained input")
	}
	w.Logs.LogFilterOpen = true
	if err := w.open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if w.Tab != shell.PalettesTab || w.tiles.Active() || w.Logs.LogFilterOpen {
		t.Fatal("replacement inherited previous editor state")
	}
}
