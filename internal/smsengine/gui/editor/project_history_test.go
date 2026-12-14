package editor

import (
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/history"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func TestWorkspaceSavePoints(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	paint := func(pixel int) {
		w.History.Begin(true)
		state := w.tiles.CaptureHistory()
		state.Project.Tiles[0][pixel] ^= 1
		w.tiles.RestoreHistory(state)
		w.History.Finish(true)
	}
	paint(0)
	w.History.Finish(false)
	w.History.Restore(false)
	if w.hasUnsavedChanges() {
		t.Fatal("undo to opened project stayed dirty")
	}
	w.History.Restore(true)
	if !w.hasUnsavedChanges() {
		t.Fatal("redo lost dirty state")
	}
	w.Map.Room.RecordEdit()
	w.Map.Room.Visual[0][0].Priority = true
	paint(1)
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if w.hasUnsavedChanges() {
		t.Fatal("save did not commit pending gesture")
	}
	w.History.Restore(false)
	w.Map.Room.RestoreHistory(false)
	if !w.tiles.HasUnsavedChanges() || !w.Map.Room.Dirty {
		t.Fatal("undo away from save point stayed clean")
	}
	w.Map.Room.RestoreHistory(true)
	w.History.Restore(true)
	if w.hasUnsavedChanges() {
		t.Fatal("redo missed saved position")
	}
	w.History.Restore(false)
	paint(2)
	w.History.Finish(false)
	if !w.hasUnsavedChanges() || w.History.CanRestore(true) {
		t.Fatal("branch kept redo or reused saved position")
	}
	w.History.Restore(false)
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	w.History.Restore(true)
	root := w.project.Root
	w.project.Root = w.project.Manifest
	if err := w.save(); err == nil || !w.hasUnsavedChanges() {
		t.Fatal("failed save moved save point")
	}
	w.project.Root = root
	w.History.Restore(false)
	if w.hasUnsavedChanges() {
		t.Fatal("failed save lost previous save point")
	}
}

func TestProjectTransactionRestoresReferencesAndPositions(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.Map.Room.Visual[0][0].Tile = 3
	if err := w.Map.CreateRoom(); err != nil {
		t.Fatal(err)
	}
	w.Map.Room.Visual[1][1].Tile = 3
	w.Map.SelectRoom(0)
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	before := w.History.Checkpoint(shell.TilesTab)
	w.History.Stacks[shell.SpritesTab].Record(history.Transaction{})
	w.History.Stacks[shell.EntitiesTab].Record(history.Transaction{})
	plan, err := projectassets.PlanRemoval(before.Tiles.Project, []int{2}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.remapRemovedTiles(plan); err != nil {
		t.Fatal(err)
	}
	state := w.tiles.CaptureHistory()
	state.Project = plan.Project
	w.tiles.RestoreHistory(state)
	w.History.Record(shell.TilesTab, *before)
	after := w.History.Checkpoint(shell.TilesTab)
	if !w.actors.Dirty || !w.Map.Room.Dirty || w.Map.Room.Visual[0][0].Tile != 2 {
		t.Fatal("fixture did not remap Map and sprite references")
	}
	if w.History.Stacks[shell.SpritesTab].Len(false) != 0 || w.History.Stacks[shell.EntitiesTab].Len(false) != 0 {
		t.Fatal("obsolete slot references survived removal")
	}
	w.Map.SelectRoom(1)
	if w.Map.Room.Visual[1][1].Tile != 2 || !w.Map.Room.Dirty {
		t.Fatal("inactive room was not remapped")
	}
	calls := 0
	w.tiles.OnTilesChanged(func(projectassets.TileChange) {
		calls++
		want := before
		if calls%2 == 0 {
			want = after
		}
		if !reflect.DeepEqual(w.actors.Library, want.Actors) || !w.History.MatchesRooms(want.Rooms) {
			t.Error("observer saw partial transaction")
		}
	})
	w.History.Restore(false)
	if calls != 1 || w.hasUnsavedChanges() {
		t.Fatal("undo did not restore original project")
	}
	w.actors.Library.Sprites[0].Name += " changed"
	w.History.Restore(true)
	if calls != 1 || !w.History.CanRestore(true) || w.tiles.HasUnsavedChanges() || !reflect.DeepEqual(w.tiles.CaptureHistory(), before.Tiles) {
		t.Fatal("conflict partially committed redo")
	}
	w.actors.Library = history.CloneActors(before.Actors)
	w.History.Restore(true)
	if calls != 2 || !w.actors.Dirty {
		t.Fatal("retry failed")
	}
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	w.History.Restore(false)
	if !w.Map.Room.Dirty || !w.actors.Dirty || !w.tiles.HasUnsavedChanges() {
		t.Fatal("undo forgot saved remap")
	}
	w.History.Restore(true)
	if w.hasUnsavedChanges() {
		t.Fatal("redo did not restore saved project")
	}
}

func TestInvalidHistoryTargetPreservesProject(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	before := w.History.Checkpoint(shell.TilesTab)
	before.Tiles.Project.Tiles[0][0] = 255
	w.History.Record(shell.TilesTab, *before)
	current := w.History.Checkpoint(shell.TilesTab)
	calls := 0
	w.tiles.OnTilesChanged(func(projectassets.TileChange) { calls++ })
	w.History.Restore(false)
	if calls != 0 || w.hasUnsavedChanges() || !w.History.CanRestore(false) || w.History.CanRestore(true) || !reflect.DeepEqual(current, w.History.Checkpoint(shell.TilesTab)) {
		t.Fatal("invalid undo changed data, notifications, dirty state or cursor")
	}
}

func TestSoundWorkspaceTransaction(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectTab(shell.SoundTab)
	before := w.History.CheckpointSoundEdit()
	library, err := w.sound.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if err := library.Effects[0].InsertStepAfter(0, true); err != nil {
		t.Fatal(err)
	}
	w.sound.RestoreHistory(w.sound.CaptureHistory())
	w.History.Record(shell.SoundTab, *before)
	after := w.sound.CaptureHistory()
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	w.History.Bindings["Other"] = "Changed"
	w.History.Restore(false)
	if !reflect.DeepEqual(after, w.sound.CaptureHistory()) || !w.History.CanRestore(false) || w.History.CanRestore(true) || w.sound.HasUnsavedChanges() {
		t.Fatal("binding conflict moved Sound history")
	}
	delete(w.History.Bindings, "Other")
	w.History.Restore(false)
	if !w.sound.HasUnsavedChanges() || !reflect.DeepEqual(before.Sound, w.sound.CaptureHistory()) {
		t.Fatal("undo missed initial steps")
	}
	w.History.Restore(true)
	if w.hasUnsavedChanges() || !reflect.DeepEqual(after, w.sound.CaptureHistory()) {
		t.Fatal("redo missed saved steps")
	}
}

func TestProjectSaveReopensBothEditors(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	artwork := w.tiles.CaptureHistory()
	artwork.Project.Tiles[0][0] ^= 1
	w.tiles.RestoreHistory(artwork)
	w.selectTab(shell.SoundTab)
	effects, err := w.sound.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if err := effects.Effects[0].InsertStepAfter(0, true); err != nil {
		t.Fatal(err)
	}
	steps := w.sound.CaptureHistory()
	w.sound.RestoreHistory(steps)
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if w.hasUnsavedChanges() {
		t.Fatal("save left project edits pending")
	}
	if err := w.open(w.project.Root); err != nil {
		t.Fatal(err)
	}
	if w.hasUnsavedChanges() || !reflect.DeepEqual(w.tiles.CaptureHistory(), artwork) || !reflect.DeepEqual(w.sound.CaptureHistory(), steps) {
		t.Fatal("workspace did not reopen saved artwork and sound together")
	}
}
