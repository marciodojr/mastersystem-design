package editor

import (
	"errors"
	"maps"
	"reflect"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/edit"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	soundeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/sound"
	tileeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/tiles"
)

var errHistoryConflict = errors.New("Undo or Redo would affect changes in another editor")

type editorCheckpoint struct {
	revision      uint64
	palettes      projectassets.Palettes
	paletteIndex  int
	primaryID     projectassets.PaletteID
	tiles         tileeditor.HistoryState
	sound         soundeditor.HistoryState
	bindings      map[string]string
	actors        actor.Library
	actorPosition uint64
	rooms         []roomSnapshot
}

type projectTransaction struct {
	before, after editorCheckpoint
}

type editorHistory = edit.History[projectTransaction]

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
	case palettesTab:
		return &editorCheckpoint{revision: w.palettes.Revision, palettes: w.palettes.Catalog.Clone(), paletteIndex: w.palettes.Selected}
	case tilesTab:
		if w.tiles != nil {
			var id projectassets.PaletteID
			if len(w.palettes.Catalog.Slots) > 0 {
				id = w.palettes.Catalog.Slots[0]
			}
			return &editorCheckpoint{primaryID: id, revision: w.tiles.EditRevision(), tiles: w.tiles.CaptureHistory(), actorPosition: w.actors.Versions.Position(), actors: cloneActors(w.actors.Library), rooms: w.roomSnapshots()}
		}
	case soundTab:
		return w.checkpointSoundEdit()
	case spritesTab, entitiesTab:
		return &editorCheckpoint{revision: w.actors.EditRevision, actorPosition: w.actors.Versions.Position(), actors: cloneActors(w.actors.Library)}
	}
	return nil
}

func (w *workspace) beginEditorHistory(clicked bool) {
	actorDelete := w.tab == spritesTab && (inpututil.IsKeyJustPressed(ebiten.KeyDelete) ||
		inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight))
	h := &w.editorHistory[w.tab]
	if h.Pending() == nil && (clicked || actorDelete || inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter)) {
		if before := w.editorCheckpoint(w.tab); before != nil {
			h.Begin(projectTransaction{before: *before})
		}
	}
}

func (w *workspace) finishEditorHistory(pressed bool) {
	if pressed {
		return
	}
	h := &w.editorHistory[w.tab]
	if tx := h.Pending(); tx != nil {
		var revision uint64
		switch w.tab {
		case palettesTab:
			revision = w.palettes.Revision
		case tilesTab:
			revision = w.tiles.EditRevision()
		case soundTab:
			revision = w.sound.EditRevision()
		case spritesTab, entitiesTab:
			revision = w.actors.EditRevision
		default:
			return
		}
		changed := tx.before.revision != revision
		if changed {
			tx.after = *w.editorCheckpoint(w.tab)
		}
		h.Finish(changed)
	}
}

func (w *workspace) recordEditorHistory(tab tab, before editorCheckpoint) {
	w.editorHistory[tab].Record(projectTransaction{before, *w.editorCheckpoint(tab)})
}

func (w *workspace) canRestoreEditorHistory(redo bool) bool {
	return !w.hasTextFocus() && w.editorHistory[w.tab].Len(redo) > 0
}

func (w *workspace) restoreEditorHistory(redo bool) {
	if !w.canRestoreEditorHistory(redo) {
		return
	}
	h := &w.editorHistory[w.tab]
	err := h.Move(redo, func(tx projectTransaction) (projectTransaction, func(), error) {
		target, expected := tx.before, tx.after
		if redo {
			target, expected = expected, target
		}
		commit, err := w.prepareTransaction(target, expected)
		return tx, commit, err
	})
	if err != nil {
		w.warn(err)
		return
	}
}

// Slot reassignment invalidates snapshots in both tabs sharing the actor library.
func (w *workspace) clearActorHistory() {
	w.editorHistory[spritesTab].Clear()
	w.editorHistory[entitiesTab].Clear()
}

func (w *workspace) restoreActors(target editorCheckpoint) {
	w.actors.Library = cloneActors(target.actors)
	w.actors.Versions.SetPosition(target.actorPosition)
	w.actors.Dirty = w.actors.Versions.Dirty()
	w.actors.EditRevision++
}

// Check every affected asset before moving the cursor or writing any data.
func (w *workspace) prepareTransaction(target, expected editorCheckpoint) (func(), error) {
	switch w.tab {
	case palettesTab:
		// Color-only edits must not rewind a later Map slot assignment.
		if slices.Equal(target.palettes.Slots, expected.palettes.Slots) {
			target.palettes.Slots = w.palettes.Catalog.Slots
			expected.palettes.Slots = w.palettes.Catalog.Slots
		}
		if _, err := target.palettes.Resolve(); err != nil || !reflect.DeepEqual(w.palettes.Catalog, expected.palettes) {
			return nil, errHistoryConflict
		}
		return func() { w.palettes.Cancel(); w.installPalettes(target.palettes.Clone(), target.paletteIndex) }, nil
	case tilesTab:
		current, _ := w.tiles.Snapshot()
		if target.tiles.Project.Palette == expected.tiles.Project.Palette {
			target.tiles.Project.Palette = current.Palette
		} else if current.Palette != expected.tiles.Project.Palette || expected.primaryID != 0 && w.palettes.Catalog.Slots[0] != expected.primaryID {
			return nil, errHistoryConflict
		}
		restore, err := w.tiles.PrepareRestore(target.tiles)
		if err != nil {
			return nil, err
		}
		structural := !slices.Equal(target.tiles.Project.Catalog.Slots, current.Catalog.Slots)
		if structural && (!w.matchesRooms(expected.rooms) || !reflect.DeepEqual(w.actors.Library, expected.actors)) {
			return nil, errHistoryConflict
		}
		return func() {
			if structural {
				for i, snap := range target.rooms {
					r := w.roomAt(i)
					r.clearHistory()
					if !reflect.DeepEqual(snap.layers, expected.rooms[i].layers) {
						snapshot := roomEditor{Layers: snap.layers}
						r.Layers = snapshot.snapshot().layers
						r.history.SetPosition(snap.revision)
						r.dirty = r.history.Dirty()
						r.redraw = true
					}
				}
				if !reflect.DeepEqual(target.actors, expected.actors) {
					w.restoreActors(target)
				}
				w.clearActorHistory()
				w.room.tileCount = len(target.tiles.Project.Tiles)
				w.room.selected = min(w.room.selected, w.room.tileCount-1)
				w.actors.Pattern = min(w.actors.Pattern, w.room.tileCount-1)
				w.actors.Page = min(w.actors.Page, w.actors.Pattern/48)
			}
			restore(!w.editorHistory[tilesTab].Dirty())
		}, nil
	case soundTab:
		if err := target.sound.Validate(); err != nil {
			return nil, err
		}
		if !reflect.DeepEqual(w.effectBindings, expected.bindings) {
			return nil, errHistoryConflict
		}
		return func() {
			w.sound.RestoreHistory(target.sound)
			w.effectBindings = maps.Clone(target.bindings)
			if !w.editorHistory[soundTab].Dirty() {
				w.sound.MarkSaved()
			}
		}, nil
	case spritesTab, entitiesTab:
		if !reflect.DeepEqual(w.actors.Library, expected.actors) {
			return nil, errHistoryConflict
		}
		for i := range w.roomCount() {
			for _, placement := range w.roomAt(i).Placements {
				if _, ok := target.actors.Entity(placement.DefinitionID); placement.DefinitionID != "" && !ok {
					return nil, errHistoryConflict
				}
			}
		}
		return func() {
			w.restoreActors(target)
			w.actors.Sprite, w.actors.Animation, w.actors.Entity, w.actors.Part = 0, 0, 0, -1
			w.actors.ListOffset, w.actors.Dragging = 0, false
			for i := range w.roomCount() {
				w.roomAt(i).clearHistory()
			}
			w.room.redraw = true
		}, nil
	}
	return nil, errHistoryConflict
}

func (w *workspace) roomSnapshots() []roomSnapshot {
	snapshots := make([]roomSnapshot, w.roomCount())
	for i := range snapshots {
		snapshots[i] = w.roomAt(i).snapshot()
	}
	return snapshots
}
func (w *workspace) matchesRooms(snapshots []roomSnapshot) bool {
	if len(snapshots) != w.roomCount() {
		return false
	}
	for i, s := range snapshots {
		if !reflect.DeepEqual(w.roomAt(i).Layers, s.layers) {
			return false
		}
	}
	return true
}
