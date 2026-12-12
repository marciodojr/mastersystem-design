package smsengine

import (
	"errors"
	"maps"
	"reflect"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/soundeditor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileeditor"
)

var errHistoryConflict = errors.New("Undo or Redo would affect changes in another editor")

type editorCheckpoint struct {
	revision uint64
	tiles    tileeditor.HistoryState
	sound    soundeditor.HistoryState
	bindings map[string]string
	actors   actor.Library
	room     roomSnapshot
}

type editorEdit struct {
	before, after editorCheckpoint
}

type editorHistory struct {
	undo, redo []editorEdit
}

func cloneActors(library actor.Library) actor.Library {
	library.Sprites = slices.Clone(library.Sprites)
	for i := range library.Sprites {
		library.Sprites[i].Parts = slices.Clone(library.Sprites[i].Parts)
	}
	library.Animations = slices.Clone(library.Animations)
	for i := range library.Animations {
		library.Animations[i].Frames = slices.Clone(library.Animations[i].Frames)
	}
	library.Entities = slices.Clone(library.Entities)
	for i := range library.Entities {
		if pickup := library.Entities[i].Pickup; pickup != nil {
			copy := *pickup
			library.Entities[i].Pickup = &copy
		}
	}
	return library
}

func (w *workspace) checkpointSoundEdit() *editorCheckpoint {
	if w.sound == nil {
		return nil
	}
	return &editorCheckpoint{revision: w.sound.EditRevision(), sound: w.sound.CaptureHistory(), bindings: maps.Clone(w.effectBindings)}
}

func (w *workspace) editorCheckpoint(tab tab) *editorCheckpoint {
	switch tab {
	case tilesTab:
		if w.tiles != nil {
			return &editorCheckpoint{revision: w.tiles.EditRevision(), tiles: w.tiles.CaptureHistory(), actors: cloneActors(w.actors.library), room: w.room.snapshot()}
		}
	case soundTab:
		return w.checkpointSoundEdit()
	case spritesTab, entitiesTab:
		return &editorCheckpoint{revision: w.actors.editRevision, actors: cloneActors(w.actors.library)}
	}
	return nil
}

func (w *workspace) beginEditorHistory(clicked bool) {
	actorDelete := w.tab == spritesTab && (inpututil.IsKeyJustPressed(ebiten.KeyDelete) ||
		inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight))
	if w.pendingHistory == nil && (clicked || actorDelete || inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter)) {
		w.pendingHistory = w.editorCheckpoint(w.tab)
	}
}

func (w *workspace) finishEditorHistory(pressed bool) {
	if pressed {
		return
	}
	if before := w.pendingHistory; before != nil {
		w.pendingHistory = nil
		var revision uint64
		switch w.tab {
		case tilesTab:
			revision = w.tiles.EditRevision()
		case soundTab:
			revision = w.sound.EditRevision()
		case spritesTab, entitiesTab:
			revision = w.actors.editRevision
		default:
			return
		}
		if before.revision != revision {
			w.recordEditorHistory(w.tab, *before)
			w.pendingHistory = nil
		}
	}
}

func (w *workspace) recordEditorHistory(tab tab, before editorCheckpoint) {
	h := &w.editorHistory[tab]
	after := w.editorCheckpoint(tab)
	if len(h.undo) == roomHistoryLimit {
		h.undo = slices.Delete(h.undo, 0, 1)
	}
	h.undo = append(h.undo, editorEdit{before, *after})
	h.redo = nil
}

func (w *workspace) canRestoreEditorHistory(redo bool) bool {
	if w.hasTextFocus() {
		return false
	}
	h := &w.editorHistory[w.tab]
	if redo {
		return len(h.redo) > 0
	}
	return len(h.undo) > 0
}

func (w *workspace) restoreEditorHistory(redo bool) {
	if !w.canRestoreEditorHistory(redo) {
		return
	}
	h := &w.editorHistory[w.tab]
	from, to := &h.undo, &h.redo
	if redo {
		from, to = to, from
	}
	index := len(*from) - 1
	edit := (*from)[index]
	target, expected := edit.before, edit.after
	if redo {
		target, expected = expected, target
	}
	switch w.tab {
	case tilesTab:
		current, _ := w.tiles.Snapshot()
		structural := !slices.Equal(target.tiles.Project.Catalog.Slots, current.Catalog.Slots)
		if structural {
			if !reflect.DeepEqual(w.room.Layers, expected.room.layers) || !reflect.DeepEqual(w.actors.library, expected.actors) {
				w.warn(errHistoryConflict)
				return
			}
			if !reflect.DeepEqual(target.room.layers, expected.room.layers) {
				snapshot := roomEditor{Layers: target.room.layers}
				w.room.Layers = snapshot.snapshot().layers
				w.room.newRevision()
			}
			if !reflect.DeepEqual(target.actors, expected.actors) {
				w.actors.library = cloneActors(target.actors)
				w.actors.changed()
			}
			w.room.clearHistory()
		}
		w.tiles.RestoreHistory(target.tiles)
		graphics, _ := w.tiles.Snapshot()
		w.room.tileCount = len(graphics.Tiles)
		w.room.selected = min(w.room.selected, w.room.tileCount-1)
		w.actors.pattern = min(w.actors.pattern, w.room.tileCount-1)
		w.actors.page = min(w.actors.page, w.actors.pattern/48)
		w.room.syncPicker(graphics)
		w.room.selectFilteredTile()
		w.room.redraw = true
	case soundTab:
		if !reflect.DeepEqual(w.effectBindings, expected.bindings) {
			w.warn(errHistoryConflict)
			return
		}
		w.sound.RestoreHistory(target.sound)
		w.effectBindings = maps.Clone(target.bindings)
	case spritesTab, entitiesTab:
		if !reflect.DeepEqual(w.actors.library, expected.actors) {
			w.warn(errHistoryConflict)
			return
		}
		for _, placement := range w.room.Placements {
			if _, ok := target.actors.Entity(placement.DefinitionID); placement.DefinitionID != "" && !ok {
				w.warn(errHistoryConflict)
				return
			}
		}
		w.actors.library = cloneActors(target.actors)
		w.actors.sprite, w.actors.animation, w.actors.entity, w.actors.part = 0, 0, 0, -1
		w.actors.listOffset, w.actors.dragging = 0, false
		w.actors.changed()
		w.room.clearHistory()
		w.room.redraw = true
	}
	*to = append(*to, edit)
	*from = slices.Delete(*from, index, index+1)
	w.pendingHistory = nil
}
