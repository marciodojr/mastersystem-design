package editor

import (
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/history"
)

func TestWorkspacePreviewSubscriptions(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	for range 2 {
		v := w.tiles
		graphics, _ := v.Snapshot()
		// Both sprite patterns and the scenery use project-local catalog IDs.
		const slot = 3
		w.Map.Room.Scenery[0][0] = &tilemap.Cell{Tile: slot}
		for _, i := range []int{slot, 1} {
			w.actors.SpritePattern(graphics, i, w.spritePalette(graphics))
		}
		id, other := graphics.Catalog.Slots[slot].ID, graphics.Catalog.Slots[1].ID
		calls := 0
		v.OnTilesChanged(func(c projectassets.TileChange) { calls++ })
		w.Map.Room.Redraw, w.Map.Room.PickerInvalid = false, false
		state := v.CaptureHistory()
		state.Project.Tiles[slot][0] ^= 1
		v.RestoreHistory(state)
		if calls != 1 || !w.Map.Room.Redraw || !w.Map.Room.PickerInvalid {
			t.Fatal("committed edit did not invalidate Map and picker once")
		}
		if _, ok := w.actors.Patterns[id]; ok {
			t.Fatal("stale sprite pattern")
		}
		if _, ok := w.actors.Patterns[other]; !ok {
			t.Fatal("unrelated sprite pattern evicted")
		}
		w.Map.Room.Redraw, w.Map.Room.PickerInvalid = false, false
		w.selectTab(shell.MapTab)
		w.selectTab(shell.TilesTab)
		if w.Map.Room.Redraw || w.Map.Room.PickerInvalid {
			t.Fatal("navigation repeated invalidation")
		}

		// The unused slot is outside this filtered picker and the room.
		w.Map.Room.PickerSlots = []int{0, 1, 3}
		state.Project.Tiles[2][0] ^= 1
		v.RestoreHistory(state)
		if calls != 2 || w.Map.Room.Redraw || w.Map.Room.PickerInvalid || len(w.actors.Patterns) != 1 {
			t.Fatal("unrelated artwork refreshed a preview")
		}
		if err := w.open(w.project.Root); err != nil {
			t.Fatal(err)
		}
		w.Map.Room.Redraw, w.Map.Room.PickerInvalid = false, false
		v.RestoreHistory(state)
		if calls != 2 || w.Map.Room.Redraw || w.Map.Room.PickerInvalid {
			t.Fatal("old subscription survived replacement")
		}
	}
}

func TestHistoryDeliversAfterSuccessfulRestoration(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	calls := 0
	w.tiles.OnTilesChanged(func(projectassets.TileChange) { calls++ })
	before := w.History.Checkpoint(history.Tiles)
	edit := w.tiles.CaptureHistory()
	edit.Project.SwapTiles(1, 2)
	w.tiles.RestoreHistory(edit)
	w.History.Record(history.Tiles, *before)
	w.Map.Room.Visual[0][0].Priority = true
	w.restore(false)
	if calls != 1 {
		t.Fatal("conflicted undo published a change")
	}
	w.Map.Room.Visual[0][0].Priority = false
	w.restore(false)
	w.restore(true)
	if calls != 3 {
		t.Fatalf("apply, undo and redo produced %d changes", calls)
	}
}

func TestPreviewPaletteAndGameplayDependencies(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	state := w.tiles.CaptureHistory()
	// The player marker is a sprite part, absent from the background layers.
	const player = 3
	w.Map.Room.Selected = 0
	w.Map.Room.Redraw = false
	state.Project.Tiles[player][1] ^= 1
	w.tiles.RestoreHistory(state)
	if !w.Map.Room.Redraw {
		t.Fatal("gameplay preview missed a placed sprite change")
	}

	for _, alternate := range []bool{true, false} {
		if !alternate {
			w.Map.Room.AlternatePalette = nil
		}
		w.actors.SpritePattern(state.Project, player, w.spritePalette(state.Project))
		w.Map.Room.Redraw = false
		state.Project.Palette[1] ^= 1
		w.tiles.RestoreHistory(state)
		if !w.Map.Room.Redraw || (len(w.actors.Patterns) > 0) != alternate {
			t.Fatalf("primary palette invalidation with alternate=%v", alternate)
		}
	}
}
