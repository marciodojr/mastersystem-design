// Package history coordinates undo and redo for edits that span project assets.
package history

import (
	"maps"
	"reflect"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/edit"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
	mapeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/palettes"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	soundeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/sound"
	tileeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/tiles"
)

type Session struct {
	*shell.State
	Map             *mapeditor.Editor
	Actors          *actorview.State
	Palettes        *palettes.Editor
	Tiles           *tileeditor.View
	Sound           *soundeditor.View
	InstallPalettes func(projectassets.Palettes, int)
	HasTextFocus    func() bool
	Warn            func(error)

	Bindings map[string]string
	Stacks   [shell.LogTab + 1]Stack
}

type Checkpoint struct {
	Revision      uint64
	palettes      projectassets.Palettes
	paletteIndex  int
	primaryID     projectassets.PaletteID
	Tiles         tileeditor.HistoryState
	Sound         soundeditor.HistoryState
	bindings      map[string]string
	Actors        actor.Library
	actorPosition uint64
	Rooms         []mapeditor.Snapshot
}

type Transaction struct {
	before, after Checkpoint
}

type Stack = edit.History[Transaction]

func CloneActors(library actor.Library) actor.Library {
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

func (w *Session) CheckpointSoundEdit() *Checkpoint {
	if w.Sound == nil {
		return nil
	}
	return &Checkpoint{Revision: w.Sound.EditRevision(), Sound: w.Sound.CaptureHistory(), bindings: maps.Clone(w.Bindings)}
}

func (w *Session) Checkpoint(tab shell.Tab) *Checkpoint {
	switch tab {
	case shell.PalettesTab:
		return &Checkpoint{Revision: w.Palettes.Revision, palettes: w.Palettes.Catalog.Clone(), paletteIndex: w.Palettes.Selected}
	case shell.TilesTab:
		if w.Tiles != nil {
			var id projectassets.PaletteID
			if len(w.Palettes.Catalog.Slots) > 0 {
				id = w.Palettes.Catalog.Slots[0]
			}
			return &Checkpoint{primaryID: id, Revision: w.Tiles.EditRevision(), Tiles: w.Tiles.CaptureHistory(), actorPosition: w.Actors.Versions.Position(), Actors: CloneActors(w.Actors.Library), Rooms: w.RoomSnapshots()}
		}
	case shell.SoundTab:
		return w.CheckpointSoundEdit()
	case shell.SpritesTab, shell.EntitiesTab:
		return &Checkpoint{Revision: w.Actors.EditRevision, actorPosition: w.Actors.Versions.Position(), Actors: CloneActors(w.Actors.Library)}
	}
	return nil
}

func (w *Session) Begin(clicked bool) {
	actorDelete := w.Tab == shell.SpritesTab && (inpututil.IsKeyJustPressed(ebiten.KeyDelete) ||
		inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight))
	h := &w.Stacks[w.Tab]
	if h.Pending() == nil && (clicked || actorDelete || inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter)) {
		if before := w.Checkpoint(w.Tab); before != nil {
			h.Begin(Transaction{before: *before})
		}
	}
}

func (w *Session) Finish(pressed bool) {
	if pressed {
		return
	}
	h := &w.Stacks[w.Tab]
	if tx := h.Pending(); tx != nil {
		var revision uint64
		switch w.Tab {
		case shell.PalettesTab:
			revision = w.Palettes.Revision
		case shell.TilesTab:
			revision = w.Tiles.EditRevision()
		case shell.SoundTab:
			revision = w.Sound.EditRevision()
		case shell.SpritesTab, shell.EntitiesTab:
			revision = w.Actors.EditRevision
		default:
			return
		}
		changed := tx.before.Revision != revision
		if changed {
			tx.after = *w.Checkpoint(w.Tab)
		}
		h.Finish(changed)
	}
}

func (w *Session) Record(tab shell.Tab, before Checkpoint) {
	w.Stacks[tab].Record(Transaction{before, *w.Checkpoint(tab)})
}

func (w *Session) CanRestore(redo bool) bool {
	return !w.HasTextFocus() && w.Stacks[w.Tab].Len(redo) > 0
}

func (w *Session) Restore(redo bool) {
	if !w.CanRestore(redo) {
		return
	}
	h := &w.Stacks[w.Tab]
	err := h.Move(redo, func(tx Transaction) (Transaction, func(), error) {
		target, expected := tx.before, tx.after
		if redo {
			target, expected = expected, target
		}
		commit, err := w.prepareTransaction(target, expected)
		return tx, commit, err
	})
	if err != nil {
		w.Warn(err)
		return
	}
}

// Slot reassignment invalidates snapshots in both tabs sharing the actor library.
func (w *Session) ClearActorHistory() {
	w.Stacks[shell.SpritesTab].Clear()
	w.Stacks[shell.EntitiesTab].Clear()
}

func (w *Session) restoreActors(target Checkpoint) {
	w.Actors.Library = CloneActors(target.Actors)
	w.Actors.Versions.SetPosition(target.actorPosition)
	w.Actors.Dirty = w.Actors.Versions.Dirty()
	w.Actors.EditRevision++
}

// Check every affected asset before moving the cursor or writing any data.
func (w *Session) prepareTransaction(target, expected Checkpoint) (func(), error) {
	switch w.Tab {
	case shell.PalettesTab:
		// Color-only edits must not rewind a later Map slot assignment.
		if slices.Equal(target.palettes.Slots, expected.palettes.Slots) {
			target.palettes.Slots = w.Palettes.Catalog.Slots
			expected.palettes.Slots = w.Palettes.Catalog.Slots
		}
		if _, err := target.palettes.Resolve(); err != nil || !reflect.DeepEqual(w.Palettes.Catalog, expected.palettes) {
			return nil, edit.ErrHistoryConflict
		}
		return func() { w.Palettes.Cancel(); w.InstallPalettes(target.palettes.Clone(), target.paletteIndex) }, nil
	case shell.TilesTab:
		current, _ := w.Tiles.Snapshot()
		if target.Tiles.Project.Palette == expected.Tiles.Project.Palette {
			target.Tiles.Project.Palette = current.Palette
		} else if current.Palette != expected.Tiles.Project.Palette || expected.primaryID != 0 && w.Palettes.Catalog.Slots[0] != expected.primaryID {
			return nil, edit.ErrHistoryConflict
		}
		restore, err := w.Tiles.PrepareRestore(target.Tiles)
		if err != nil {
			return nil, err
		}
		structural := !slices.Equal(target.Tiles.Project.Catalog.Slots, current.Catalog.Slots)
		if structural && (!w.MatchesRooms(expected.Rooms) || !reflect.DeepEqual(w.Actors.Library, expected.Actors)) {
			return nil, edit.ErrHistoryConflict
		}
		return func() {
			if structural {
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
				w.ClearActorHistory()
				w.Map.Room.TileCount = len(target.Tiles.Project.Tiles)
				w.Map.Room.Selected = min(w.Map.Room.Selected, w.Map.Room.TileCount-1)
				w.Actors.Pattern = min(w.Actors.Pattern, w.Map.Room.TileCount-1)
				w.Actors.Page = min(w.Actors.Page, w.Actors.Pattern/48)
			}
			restore(!w.Stacks[shell.TilesTab].Dirty())
		}, nil
	case shell.SoundTab:
		if err := target.Sound.Validate(); err != nil {
			return nil, err
		}
		if !reflect.DeepEqual(w.Bindings, expected.bindings) {
			return nil, edit.ErrHistoryConflict
		}
		return func() {
			w.Sound.RestoreHistory(target.Sound)
			w.Bindings = maps.Clone(target.bindings)
			if !w.Stacks[shell.SoundTab].Dirty() {
				w.Sound.MarkSaved()
			}
		}, nil
	case shell.SpritesTab, shell.EntitiesTab:
		if !reflect.DeepEqual(w.Actors.Library, expected.Actors) {
			return nil, edit.ErrHistoryConflict
		}
		for i := range w.Map.RoomCount() {
			for _, placement := range w.Map.RoomAt(i).Placements {
				if _, ok := target.Actors.Entity(placement.DefinitionID); placement.DefinitionID != "" && !ok {
					return nil, edit.ErrHistoryConflict
				}
			}
		}
		return func() {
			w.restoreActors(target)
			w.Actors.Sprite, w.Actors.Animation, w.Actors.Entity, w.Actors.Part = 0, 0, 0, -1
			w.Actors.ListOffset, w.Actors.Dragging = 0, false
			for i := range w.Map.RoomCount() {
				w.Map.RoomAt(i).ClearHistory()
			}
			w.Map.Room.Redraw = true
		}, nil
	}
	return nil, edit.ErrHistoryConflict
}

func (w *Session) RoomSnapshots() []mapeditor.Snapshot {
	snapshots := make([]mapeditor.Snapshot, w.Map.RoomCount())
	for i := range snapshots {
		snapshots[i] = w.Map.RoomAt(i).Snapshot()
	}
	return snapshots
}

func (w *Session) MatchesRooms(snapshots []mapeditor.Snapshot) bool {
	if len(snapshots) != w.Map.RoomCount() {
		return false
	}
	for i, s := range snapshots {
		if !reflect.DeepEqual(w.Map.RoomAt(i).Layers, s.Layers) {
			return false
		}
	}
	return true
}

func (w *Session) Reset(bindings map[string]string) {
	w.Stacks = [shell.LogTab + 1]Stack{}
	w.Bindings = maps.Clone(bindings)
}

func (w *Session) MarkSaved() {
	for _, tab := range []shell.Tab{shell.TilesTab, shell.PalettesTab, shell.SoundTab} {
		w.Stacks[tab].MarkSaved()
	}
}
