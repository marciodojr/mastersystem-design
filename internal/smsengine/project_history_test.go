package smsengine

import (
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
)

func TestWorkspaceSavePoints(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	paint := func(pixel int) {
		w.beginEditorHistory(true)
		state := w.tiles.CaptureHistory()
		state.Project.Tiles[0][pixel] ^= 1
		w.tiles.RestoreHistory(state)
		w.finishEditorHistory(true)
	}
	paint(0)
	w.finishEditorHistory(false)
	w.restoreEditorHistory(false)
	if w.hasUnsavedChanges() {
		t.Fatal("undo to opened project stayed dirty")
	}
	w.restoreEditorHistory(true)
	if !w.hasUnsavedChanges() {
		t.Fatal("redo lost dirty state")
	}
	w.room.recordEdit()
	w.room.Visual[0][0].Priority = true
	paint(1)
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if w.hasUnsavedChanges() {
		t.Fatal("save did not commit pending gesture")
	}
	w.restoreEditorHistory(false)
	w.room.restoreHistory(false)
	if !w.tiles.HasUnsavedChanges() || !w.room.dirty {
		t.Fatal("undo away from save point stayed clean")
	}
	w.room.restoreHistory(true)
	w.restoreEditorHistory(true)
	if w.hasUnsavedChanges() {
		t.Fatal("redo missed saved position")
	}
	w.restoreEditorHistory(false)
	paint(2)
	w.finishEditorHistory(false)
	if !w.hasUnsavedChanges() || w.canRestoreEditorHistory(true) {
		t.Fatal("branch kept redo or reused saved position")
	}
	w.restoreEditorHistory(false)
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	w.restoreEditorHistory(true)
	root := w.project.root
	w.project.root = w.project.manifest
	if err := w.save(); err == nil || !w.hasUnsavedChanges() {
		t.Fatal("failed save moved save point")
	}
	w.project.root = root
	w.restoreEditorHistory(false)
	if w.hasUnsavedChanges() {
		t.Fatal("failed save lost previous save point")
	}
}

func TestProjectTransactionRestoresReferencesAndPositions(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.room.Visual[0][0].Tile = 3
	if err := w.createRoom(); err != nil {
		t.Fatal(err)
	}
	w.room.Visual[1][1].Tile = 3
	w.selectRoom(0)
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	before := w.editorCheckpoint(tilesTab)
	w.editorHistory[spritesTab].Record(projectTransaction{})
	w.editorHistory[entitiesTab].Record(projectTransaction{})
	plan, err := projectassets.PlanRemoval(before.tiles.Project, []int{2}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.remapRemovedTiles(plan); err != nil {
		t.Fatal(err)
	}
	state := w.tiles.CaptureHistory()
	state.Project = plan.Project
	w.tiles.RestoreHistory(state)
	w.recordEditorHistory(tilesTab, *before)
	after := w.editorCheckpoint(tilesTab)
	if !w.actors.dirty || !w.room.dirty || w.room.Visual[0][0].Tile != 2 {
		t.Fatal("fixture did not remap Map and sprite references")
	}
	if w.editorHistory[spritesTab].Len(false) != 0 || w.editorHistory[entitiesTab].Len(false) != 0 {
		t.Fatal("obsolete slot references survived removal")
	}
	w.selectRoom(1)
	if w.room.Visual[1][1].Tile != 2 || !w.room.dirty {
		t.Fatal("inactive room was not remapped")
	}
	calls := 0
	w.tiles.OnTilesChanged(func(projectassets.TileChange) {
		calls++
		want := before
		if calls%2 == 0 {
			want = after
		}
		if !reflect.DeepEqual(w.actors.library, want.actors) || !w.matchesRooms(want.rooms) {
			t.Error("observer saw partial transaction")
		}
	})
	w.restoreEditorHistory(false)
	if calls != 1 || w.hasUnsavedChanges() {
		t.Fatal("undo did not restore original project")
	}
	w.actors.library.Sprites[0].Name += " changed"
	w.restoreEditorHistory(true)
	if calls != 1 || !w.canRestoreEditorHistory(true) || w.tiles.HasUnsavedChanges() || !reflect.DeepEqual(w.tiles.CaptureHistory(), before.tiles) {
		t.Fatal("conflict partially committed redo")
	}
	w.actors.library = cloneActors(before.actors)
	w.restoreEditorHistory(true)
	if calls != 2 || !w.actors.dirty {
		t.Fatal("retry failed")
	}
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	w.restoreEditorHistory(false)
	if !w.room.dirty || !w.actors.dirty || !w.tiles.HasUnsavedChanges() {
		t.Fatal("undo forgot saved remap")
	}
	w.restoreEditorHistory(true)
	if w.hasUnsavedChanges() {
		t.Fatal("redo did not restore saved project")
	}
}

func TestInvalidHistoryTargetPreservesProject(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	before := w.editorCheckpoint(tilesTab)
	before.tiles.Project.Tiles[0][0] = 255
	w.recordEditorHistory(tilesTab, *before)
	current := w.editorCheckpoint(tilesTab)
	calls := 0
	w.tiles.OnTilesChanged(func(projectassets.TileChange) { calls++ })
	w.restoreEditorHistory(false)
	if calls != 0 || w.hasUnsavedChanges() || !w.canRestoreEditorHistory(false) || w.canRestoreEditorHistory(true) || !reflect.DeepEqual(current, w.editorCheckpoint(tilesTab)) {
		t.Fatal("invalid undo changed data, notifications, dirty state or cursor")
	}
}

func TestSoundWorkspaceTransaction(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.selectTab(soundTab)
	before := w.checkpointSoundEdit()
	library, err := w.sound.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if err := library.Effects[0].InsertStepAfter(0, true); err != nil {
		t.Fatal(err)
	}
	w.sound.RestoreHistory(w.sound.CaptureHistory())
	w.recordEditorHistory(soundTab, *before)
	after := w.sound.CaptureHistory()
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	w.effectBindings["Other"] = "Changed"
	w.restoreEditorHistory(false)
	if !reflect.DeepEqual(after, w.sound.CaptureHistory()) || !w.canRestoreEditorHistory(false) || w.canRestoreEditorHistory(true) || w.sound.HasUnsavedChanges() {
		t.Fatal("binding conflict moved Sound history")
	}
	delete(w.effectBindings, "Other")
	w.restoreEditorHistory(false)
	if !w.sound.HasUnsavedChanges() || !reflect.DeepEqual(before.sound, w.sound.CaptureHistory()) {
		t.Fatal("undo missed initial steps")
	}
	w.restoreEditorHistory(true)
	if w.hasUnsavedChanges() || !reflect.DeepEqual(after, w.sound.CaptureHistory()) {
		t.Fatal("redo missed saved steps")
	}
}

func TestProjectSaveReopensBothEditors(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	artwork := w.tiles.CaptureHistory()
	artwork.Project.Tiles[0][0] ^= 1
	w.tiles.RestoreHistory(artwork)
	w.selectTab(soundTab)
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
	if err := w.open(w.project.root); err != nil {
		t.Fatal(err)
	}
	if w.hasUnsavedChanges() || !reflect.DeepEqual(w.tiles.CaptureHistory(), artwork) || !reflect.DeepEqual(w.sound.CaptureHistory(), steps) {
		t.Fatal("workspace did not reopen saved artwork and sound together")
	}
}
