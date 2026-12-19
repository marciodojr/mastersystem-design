package editor

import (
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/project"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/history"
)

func (w *workspace) sheetConfig(next tile.Project, layout [][]int) (project.Config, error) {
	cfg, err := w.project.ReadConfig()
	if err != nil {
		return cfg, err
	}
	palettes := w.palettes.Catalog.Clone()
	cfg.Palettes = &palettes
	cfg.ActorLibrary = &w.actors.Library
	cfg.TileLayout = layout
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
	_, layout := w.tiles.Snapshot()
	cfg, err := w.sheetConfig(g, layout)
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
	old, layout := w.tiles.Snapshot()
	if len(old.Tiles) == len(g.Tiles) {
		return nil
	}
	commit, err := w.tiles.PrepareRestore(history.TileState{Project: g, Layout: layout, Selected: w.tiles.SelectedTile()})
	if err != nil {
		return err
	}
	before := w.History.Checkpoint(history.Tiles)
	commit(false)
	w.History.Record(history.Tiles, *before)
	return nil
}

func (w *workspace) keepAdapted(next tile.Project, set tile.SetID) error {
	_, layout := w.tiles.Snapshot()
	commit, err := w.tiles.PrepareRestore(history.TileState{Project: next, Layout: layout, Selected: w.tiles.SelectedTile()})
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
