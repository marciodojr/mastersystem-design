package editor

import (
	"log/slog"
	"reflect"

	"github.com/marciodojr/mastersystem-design/internal/edit"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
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
	actorDelete := w.Tab == shell.SpritesTab && w.Events.Pressed("sprite.delete_part")
	if clicked || actorDelete || w.Events.Pressed("confirm") {
		return true
	}
	if w.Tab == shell.SpritesTab && w.actors.AnimationMode && len(w.Events.Keys) > 0 {
		for _, key := range []interaction.Shortcut{"animation.left", "animation.right", "animation.up", "animation.down", "animation.remove", "animation.duplicate", "animation.cut", "animation.paste"} {
			if w.Events.Pressed(key) {
				return true
			}
		}
	}
	return false
}

func (w *workspace) historyInputAllowed() bool {
	if w.actors.HitDrag != nil || w.Tab == shell.SpritesTab && w.actors.Dragging {
		return false
	}
	return !w.hasTextFocus() || (w.Tab == shell.TilesTab && w.tiles != nil && w.tiles.SearchFocused())
}

func (w *workspace) canRestore(redo bool) bool {
	return w.historyInputAllowed() && w.History.CanRestore(w.historyKind(), redo)
}

func (w *workspace) restore(redo bool) {
	if !w.canRestore(redo) {
		return
	}
	kind := w.historyKind()
	search := kind == history.Tiles && w.History.NextIsSearch(redo)
	if err := w.History.Restore(kind, redo); err != nil {
		w.Logs.Warn(err)
		return
	}
	if kind == history.Tiles && !search {
		message := "Undid tile edit"
		if redo {
			message = "Redid tile edit"
		}
		w.Logs.Event(slog.LevelInfo, "TILES", message)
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
		c.Palettes = w.palettes.Catalog.Clone()
		c.PaletteIndex = w.palettes.Selected
		c.Tiles = w.tiles.CaptureHistory()
		c.ActiveSheet = w.tiles.ActiveSheet()
		c.GeneratorDraft = w.tiles.GeneratorDraft()
		c.ImportQuery = w.tiles.SheetQuery()
		c.RestoreSheetFocus = w.tiles.RestoresSheetFocus()
		c.Rooms = w.RoomSnapshots()
		fallthrough
	case history.Sprites, history.Entities:
		c.Actors = history.CloneActors(w.actors.Library)
		c.ActorPosition = w.actors.Versions.Position()
		c.Entity = w.actors.Entity
		c.Sprite, c.Part = w.actors.Sprite, w.actors.Part
		c.PartMask = w.actors.PartMask
		c.Animation, c.Frame = w.actors.Animation, w.actors.Frame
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
	w.actors.UpdateDirty()
	w.actors.EditRevision++
}

func (w projectState) PrepareRestore(k history.Kind, target, expected history.Checkpoint) (func(bool), error) {
	switch k {
	case history.Palettes:
		if w.tiles != nil {
			g := w.tiles.Snapshot()
			if err := target.Palettes.ValidateSets(g); err != nil {
				return nil, edit.ErrHistoryConflict
			}
		}
		return func(bool) { w.palettes.Cancel(); w.installPalettes(target.Palettes.Clone(), target.PaletteIndex) }, nil
	case history.Tiles:
		if reflect.DeepEqual(target.Palettes, expected.Palettes) && len(w.palettes.Catalog.Slots) > 0 {
			if err := w.palettes.Catalog.ValidateSets(target.Tiles.Project); err != nil {
				return nil, edit.ErrHistoryConflict
			}
		}
		// Creation consumes the draft. Other asset edits leave it alone.
		generated := len(target.GeneratorDraft) != len(expected.GeneratorDraft)
		if !generated && !target.RestoreSheetFocus && !expected.RestoreSheetFocus {
			target.ActiveSheet = 0
		}
		restore, err := w.tiles.PrepareSheetRestore(target.Tiles, target.ActiveSheet)
		if err != nil {
			return nil, err
		}
		return func(saved bool) {
			if !reflect.DeepEqual(target.Palettes, expected.Palettes) {
				w.installPalettes(target.Palettes.Clone(), target.PaletteIndex)
			}
			if target.ChangesReferences(expected) {
				w.restoreReferences(target, expected)
			}
			restore(saved)
			if generated {
				w.tiles.RestoreGenerator(target.GeneratorDraft)
				w.tiles.RestoreSheetQuery(target.ImportQuery)
			} else if target.ImportedSet != 0 {
				w.tiles.RevealImportedSet(target.ImportedSet)
			} else if expected.ImportedSet != 0 {
				w.tiles.RestoreSheetQuery(target.ImportQuery)
			}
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
			if k == history.Sprites {
				e := &w.actors
				if e.Animation != target.Animation || e.Frame != target.Frame || !reflect.DeepEqual(target.Actors.Animations, expected.Actors.Animations) {
					e.RevealFrame = true
				}
				e.Sprite, e.Part = target.Sprite, target.Part
				w.syncSpriteTabs()
				e.PartMask = target.PartMask
				if e.PartMask != 0 {
					w.spriteEditor().SelectTool(true)
				}
				e.Animation, e.Frame = target.Animation, target.Frame
				e.Track.Selection.Items = nil
				e.Track.UsageID = ""
				e.Track.Event = 0
				e.Track.Drag.Kind = ""
				e.SeekPreview(0)
				for i := range e.Browsers {
					e.Browsers[i].Reveal = true
				}
			} else {
				w.selectEntity(target.Entity)
			}
			w.actors.Dragging = false
			for i := range w.Map.RoomCount() {
				w.Map.RoomAt(i).ClearHistory()
			}
			w.Map.Room.Redraw = true
		}, nil
	}
	return nil, edit.ErrHistoryConflict
}

func (w projectState) restoreReferences(target, expected history.Checkpoint) {
	structural := target.StructuralChange(expected)
	for i, snap := range target.Rooms {
		r := w.Map.RoomAt(i)
		changed := !reflect.DeepEqual(snap.Layers, expected.Rooms[i].Layers)
		if structural || changed {
			r.ClearHistory()
		}
		if changed {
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
	w.actors.Pattern = min(w.actors.Pattern, len(target.Tiles.Project.Tiles)-1)
}
