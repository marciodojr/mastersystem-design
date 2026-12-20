package editor

import (
	"reflect"

	"github.com/marciodojr/mastersystem-design/internal/edit"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/project"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/history"
)

func (w *workspace) sheetConfig(next tile.Project) (project.Config, error) {
	cfg, err := w.project.ReadConfig()
	if err != nil {
		return cfg, err
	}
	palettes := w.palettes.Catalog.Clone()
	cfg.Palettes = &palettes
	cfg.ActorLibrary = &w.actors.Library
	if err := cfg.SetGraphics(next); err != nil {
		return cfg, err
	}
	if w.Map.Room.Visual != nil {
		if err := w.Map.SaveRooms(&cfg, next); err != nil {
			return cfg, err
		}
	}
	return cfg, nil
}

func (w *workspace) commitMapBrush(g tile.Project) error {
	cfg, err := w.sheetConfig(g)
	if err != nil {
		return err
	}
	if err := cfg.ValidateWorkspace(); err != nil {
		return err
	}
	if err := w.installPlacementPatterns(g); err != nil {
		return err
	}
	if status := w.Map.Room.BrushStatus(); status != "" {
		w.Logs.Notifier("MAP")(status, false)
	}
	return nil
}

func (w *workspace) installPlacementPatterns(g tile.Project) error {
	old := w.tiles.Snapshot()
	if len(old.Tiles) == len(g.Tiles) {
		return nil
	}
	pending := w.Map.Room.History.Pending()
	if pending == nil {
		return edit.ErrHistoryConflict
	}
	before := old.Clone()
	after := g.Clone()
	commit, err := w.preparePlacementPatterns(after)
	if err != nil {
		return err
	}
	pending.PrepareAllocation = func(redo bool) (func(), error) {
		target, expected := before, after
		if redo {
			target, expected = after, before
		}
		current := w.tiles.Snapshot()
		target.Palette, expected.Palette = current.Palette, current.Palette
		if !reflect.DeepEqual(current, expected) {
			return nil, edit.ErrHistoryConflict
		}
		if !redo {
			for i := range w.Map.RoomCount() {
				if i == w.Map.Rooms.Active {
					continue
				}
				if _, err := w.Map.RoomAt(i).Layers.WithTileIDs(target); err != nil {
					return nil, edit.ErrHistoryConflict
				}
			}
			if err := w.actors.Library.Validate(len(target.Tiles)); err != nil {
				return nil, edit.ErrHistoryConflict
			}
		}
		return w.preparePlacementPatterns(target)
	}
	commit()
	return nil
}

// Placement dirties the room. Preserve the independent Tiles edit state.
func (w *workspace) preparePlacementPatterns(g tile.Project) (func(), error) {
	state := w.tiles.CaptureHistory()
	state.Project = g
	commit, err := w.tiles.PrepareRestore(state)
	if err != nil {
		return nil, err
	}
	saved := !w.tiles.HasProjectEdits()
	return func() { commit(saved) }, nil
}

func (w *workspace) keepAdapted(next tile.Project, set tile.SetID) error {
	commit, err := w.tiles.PrepareRestore(history.TileState{Project: next, Selected: w.tiles.SelectedTile()})
	if err != nil {
		return err
	}
	before := w.History.Checkpoint(history.Tiles)
	before.ImportQuery = w.tiles.SheetQuery()
	commit(false)
	w.selectTab(shell.TilesTab)
	w.tiles.RevealImportedSet(set)
	w.History.RecordImport(*before, set)
	return nil
}
