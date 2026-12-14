package editor

import (
	"reflect"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/edit"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	mapeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/history"
)

func (w *workspace) historyKind() history.Kind {
	switch w.Tab {
	case shell.TilesTab:
		return history.Tiles
	case shell.PalettesTab:
		return history.Palettes
	case shell.SpritesTab:
		return history.Sprites
	case shell.EntitiesTab:
		return history.Entities
	case shell.SoundTab:
		return history.Sound
	default:
		return history.None
	}
}

func (w *workspace) startsEdit(clicked bool) bool {
	actorDelete := w.Tab == shell.SpritesTab && (ui.Shortcut("sprite.delete_part").Pressed() ||
		inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight))
	return clicked || actorDelete || ui.Shortcut("confirm").Pressed()
}

func (w *workspace) canRestore(redo bool) bool {
	return !w.hasTextFocus() && w.History.CanRestore(w.historyKind(), redo)
}

func (w *workspace) restore(redo bool) {
	if !w.canRestore(redo) {
		return
	}
	if err := w.History.Restore(w.historyKind(), redo); err != nil {
		w.Logs.Warn(err)
	}
}

// projectState connects the session to the currently open editors.
type projectState struct{ *workspace }

func (w projectState) Revision(k history.Kind) uint64 {
	switch k {
	case history.Palettes:
		return w.palettes.Revision
	case history.Tiles:
		return w.tiles.EditRevision()
	case history.Sound:
		return w.sound.EditRevision()
	case history.Sprites, history.Entities:
		return w.actors.EditRevision
	}
	return 0
}

func (w projectState) Capture(k history.Kind) *history.Checkpoint {
	var c history.Checkpoint
	switch k {
	case history.Palettes:
		c.Palettes = w.palettes.Catalog.Clone()
		c.PaletteIndex = w.palettes.Selected
	case history.Sound:
		if w.sound == nil {
			return nil
		}
		c.Sound = w.sound.CaptureHistory()
	case history.Tiles:
		if w.tiles == nil {
			return nil
		}
		if len(w.palettes.Catalog.Slots) > 0 {
			c.PrimaryID = w.palettes.Catalog.Slots[0]
		}
		c.Tiles = w.tiles.CaptureHistory()
		c.Rooms = w.RoomSnapshots()
		fallthrough
	case history.Sprites, history.Entities:
		c.Actors = history.CloneActors(w.actors.Library)
		c.ActorPosition = w.actors.Versions.Position()
	default:
		return nil
	}
	c.Revision = w.Revision(k)
	return &c
}

func (w projectState) RoomSnapshots() []history.RoomState {
	rooms := make([]history.RoomState, w.Map.RoomCount())
	for i := range rooms {
		snap := w.Map.RoomAt(i).Snapshot()
		rooms[i] = history.RoomState{Layers: snap.Layers, Revision: snap.Revision}
	}
	return rooms
}

func (w projectState) restoreActors(target history.Checkpoint) {
	w.actors.Library = history.CloneActors(target.Actors)
	w.actors.Versions.SetPosition(target.ActorPosition)
	w.actors.Dirty = w.actors.Versions.Dirty()
	w.actors.EditRevision++
}

func (w projectState) PrepareRestore(k history.Kind, target, expected history.Checkpoint) (func(bool), error) {
	switch k {
	case history.Palettes:
		return func(bool) { w.palettes.Cancel(); w.installPalettes(target.Palettes.Clone(), target.PaletteIndex) }, nil
	case history.Tiles:
		restore, err := w.tiles.PrepareRestore(target.Tiles)
		if err != nil {
			return nil, err
		}
		return func(saved bool) {
			if target.StructuralChange(expected) {
				w.restoreReferences(target, expected)
			}
			restore(saved)
		}, nil
	case history.Sound:
		return func(saved bool) {
			w.sound.RestoreHistory(target.Sound)
			if saved {
				w.sound.MarkSaved()
			}
		}, nil
	case history.Sprites, history.Entities:
		return func(bool) {
			w.restoreActors(target)
			w.actors.Sprite, w.actors.Animation, w.actors.Entity, w.actors.Part = 0, 0, 0, -1
			w.actors.ListOffset, w.actors.Dragging = 0, false
			for i := range w.Map.RoomCount() {
				w.Map.RoomAt(i).ClearHistory()
			}
			w.Map.Room.Redraw = true
		}, nil
	}
	return nil, edit.ErrHistoryConflict
}

func (w projectState) restoreReferences(target, expected history.Checkpoint) {
	for i, snap := range target.Rooms {
		r := w.Map.RoomAt(i)
		r.ClearHistory()
		if !reflect.DeepEqual(snap.Layers, expected.Rooms[i].Layers) {
			snapshot := mapeditor.Room{Layers: snap.Layers}
			r.Layers = snapshot.Snapshot().Layers
			r.History.SetPosition(snap.Revision)
			r.Dirty = r.History.Dirty()
			r.Redraw = true
		}
	}
	if !reflect.DeepEqual(target.Actors, expected.Actors) {
		w.restoreActors(target)
	}
	w.Map.Room.TileCount = len(target.Tiles.Project.Tiles)
	w.Map.Room.Selected = min(w.Map.Room.Selected, w.Map.Room.TileCount-1)
	w.actors.Pattern = min(w.actors.Pattern, w.Map.Room.TileCount-1)
	w.actors.Page = min(w.actors.Page, w.actors.Pattern/48)
}
