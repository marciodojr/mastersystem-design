package smsengine

import (
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func TestWorkspacePreviewSubscriptions(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	for range 2 {
		v := w.tiles
		graphics, _ := v.Snapshot()
		// Both sprite patterns and the scenery use project-local catalog IDs.
		const slot = 3
		w.room.Scenery[0][0] = &tilemap.Cell{Tile: slot}
		for _, i := range []int{slot, 1} {
			w.actors.spritePattern(graphics, i, w.spritePalette(graphics))
		}
		id, other := graphics.Catalog.Slots[slot].ID, graphics.Catalog.Slots[1].ID
		calls := 0
		v.OnTilesChanged(func(c projectassets.TileChange) { calls++ })
		w.room.redraw, w.room.pickerInvalid = false, false
		state := v.CaptureHistory()
		state.Project.Tiles[slot][0] ^= 1
		v.RestoreHistory(state)
		if calls != 1 || !w.room.redraw || !w.room.pickerInvalid {
			t.Fatal("committed edit did not invalidate Map and picker once")
		}
		if _, ok := w.actors.patterns[id]; ok {
			t.Fatal("stale sprite pattern")
		}
		if _, ok := w.actors.patterns[other]; !ok {
			t.Fatal("unrelated sprite pattern evicted")
		}
		w.room.redraw, w.room.pickerInvalid = false, false
		w.selectTab(mapTab)
		w.selectTab(tilesTab)
		if w.room.redraw || w.room.pickerInvalid {
			t.Fatal("navigation repeated invalidation")
		}

		// The unused slot is outside this filtered picker and the room.
		w.room.pickerSlots = []int{0, 1, 3}
		state.Project.Tiles[2][0] ^= 1
		v.RestoreHistory(state)
		if calls != 2 || w.room.redraw || w.room.pickerInvalid || len(w.actors.patterns) != 1 {
			t.Fatal("unrelated artwork refreshed a preview")
		}
		if err := w.open(w.project.root); err != nil {
			t.Fatal(err)
		}
		w.room.redraw, w.room.pickerInvalid = false, false
		v.RestoreHistory(state)
		if calls != 2 || w.room.redraw || w.room.pickerInvalid {
			t.Fatal("old subscription survived replacement")
		}
	}
}

func TestHistoryDeliversAfterSuccessfulRestoration(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	calls := 0
	w.tiles.OnTilesChanged(func(projectassets.TileChange) { calls++ })
	before := w.editorCheckpoint(tilesTab)
	edit := w.tiles.CaptureHistory()
	edit.Project.SwapTiles(1, 2)
	w.tiles.RestoreHistory(edit)
	w.recordEditorHistory(tilesTab, *before)
	w.room.Visual[0][0].Priority = true
	w.restoreEditorHistory(false)
	if calls != 1 {
		t.Fatal("conflicted undo published a change")
	}
	w.room.Visual[0][0].Priority = false
	w.restoreEditorHistory(false)
	w.restoreEditorHistory(true)
	if calls != 3 {
		t.Fatalf("apply, undo and redo produced %d changes", calls)
	}
}

func TestPreviewPaletteAndGameplayDependencies(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	state := w.tiles.CaptureHistory()
	// The player marker is a sprite part, absent from the background layers.
	const player = 3
	w.room.selected = 0
	w.room.redraw = false
	state.Project.Tiles[player][1] ^= 1
	w.tiles.RestoreHistory(state)
	if !w.room.redraw {
		t.Fatal("gameplay preview missed a placed sprite change")
	}

	for _, alternate := range []bool{true, false} {
		if !alternate {
			w.room.alternatePalette = nil
		}
		w.actors.spritePattern(state.Project, player, w.spritePalette(state.Project))
		w.room.redraw = false
		state.Project.Palette[1] ^= 1
		w.tiles.RestoreHistory(state)
		if !w.room.redraw || (len(w.actors.patterns) > 0) != alternate {
			t.Fatalf("primary palette invalidation with alternate=%v", alternate)
		}
	}
}
