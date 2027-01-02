package editor

import (
	"fmt"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
	mapeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/palettes"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/project"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	soundeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/sound"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/history"
)

func (w *workspace) open(dir string) error {
	// A picked directory can disappear while the discard question is open.
	// Don't let project.Open recreate it and replace the current edits.
	if w.ConfirmingPickedFolder() {
		if _, err := os.Stat(dir); err != nil {
			return err
		}
	}
	open := project.Open
	if w.desktop != nil {
		open = project.Existing
	}
	p, err := open(dir)
	if err != nil {
		return err
	}
	cfg, err := p.ReadConfig()
	if err != nil {
		return err
	}
	tiles, pair, err := cfg.Graphics()
	if err != nil {
		return err
	}
	if cfg.Tiles == nil {
		tiles = tile.NewProject()
	}
	approvedDir, sharedDir := p.CatalogPath(), assetlibrary.DefaultDir
	if w.desktop != nil {
		sharedDir = w.desktop.Catalog(p.Root)
		if w.hub != nil && w.hub.newPractice {
			sharedDir = filepath.Join(filepath.Dir(p.Root), "Course library")
		}
		approvedDir = sharedDir
	}
	if w.libraryDir != "" {
		approvedDir, sharedDir = w.libraryDir, w.libraryDir
	}
	tileView, err := w.tileModule.PrepareEmbedded(tiles, sharedDir, w.Logs.Notifier("TILES"))
	if err != nil {
		return err
	}
	// The current project owns its views until replacement can commit.
	defer func() {
		if w.tiles != tileView {
			tileView.Dispose()
		}
	}()
	rooms, err := mapeditor.PrepareRooms(cfg, tiles, pair)
	if err != nil {
		return err
	}
	effects := sound.NewLibrary()
	if cfg.Sound != nil {
		effects = *cfg.Sound
	}
	soundView, err := soundeditor.NewEmbedded(effects, filepath.Join(p.Root, "build", "sound-batches"), approvedDir, w.Logs.Notifier("SOUND"))
	if err != nil {
		return err
	}
	if err := w.closePlayback(); err != nil {
		return err
	}
	if w.importer != nil {
		w.closeImport()
	}
	w.deactivateEditor()
	if w.tiles != nil {
		w.tiles.Dispose()
	}
	w.project, w.name = p, cfg.Name
	if w.desktop != nil {
		w.name = filepath.Base(p.Root)
	}
	w.tiles, w.sound = tileView, soundView
	w.tiles.OnImportArtwork(w.startImport, func() bool {
		return w.importer != nil && w.importer.hidden
	})
	w.tiles.OnSearchEdit(w.History.RecordSearch)
	w.tiles.OnDraftEdit(w.History.RecordDraft)
	w.tiles.OnOpenPalette(w.openTilePalette)
	w.bindEditors()
	size := w.ContentBounds().Size()
	w.tiles.Layout(size.X, size.Y)
	var library actor.Library
	if cfg.ActorLibrary != nil {
		library = *cfg.ActorLibrary
	}
	w.spriteSource.Reset()
	w.actors = actorview.State{
		Library: library, Part: -1, Snap: true, Fit: true,
		Zoom: actorview.DefaultZoom, AnimationZoom: actorview.DefaultZoom,
	}
	w.spriteTabs, w.entityTabs = actorTabs{}, actorTabs{}
	w.actors.Saved = history.CloneActors(library)
	w.syncSpriteTabs()
	w.syncEntityTabs()
	initialGraphics := w.tiles.Snapshot()
	w.spriteEditor().RefreshSource(initialGraphics)
	w.Map.OpenRooms(rooms, initialGraphics)
	if w.Map.Room.AlternatePalette != nil {
		w.tiles.SetAlternatePalette(*w.Map.Room.AlternatePalette)
	}
	if cfg.Palettes == nil {
		cfg.Palettes = projectassets.NewPalettes(tiles.Palette)
	}
	w.palettes = palettes.Editor{
		Face: w.Face, Modes: shell.PaletteModes, BrowserHeight: shell.PaletteBrowserHeight,
		BrowserActions: shell.PaletteBrowserActions,
		Install:        w.installPalettes, Graphics: w.tiles.Snapshot, RoomPreview: w.palettePreview,
		Sprites: func() []actor.Sprite { return w.actors.Library.Sprites },
		Notify:  w.Logs.Notifier("PALETTES"), Catalog: *cfg.Palettes,
		Library: assetlibrary.Library{Dir: sharedDir},
	}
	w.tiles.SetPalettes(&w.palettes.Catalog)
	for i, pattern := range tiles.Tiles {
		if slices.ContainsFunc(pattern[:], func(c byte) bool { return c != pattern[0] }) {
			w.palettes.Sample = i
			break
		}
	}
	w.tiles.OnTilesChanged(func(change projectassets.TileChange) {
		if change.Palette {
			g := w.tiles.Snapshot()
			p := &w.palettes.Catalog
			p.Assets[p.Index(p.Slots[0])].Colors = g.Palette
		}
	})
	w.tiles.OnTilesChanged(w.Map.TilesChanged)
	w.tiles.OnTilesChanged(w.spriteTilesChanged)
	w.tiles.SetTileRemovalHandler(w.remapRemovedTiles)
	w.History.Reset(cfg.Effects)
	w.sound.SetEffectHandlers(func(old, new string) {
		for asset, name := range w.History.Bindings {
			if name == old {
				w.History.Bindings[asset] = new
			}
		}
	}, w.canRemoveEffect)
	w.playingROM = nil
	w.Tab, w.Dialog = shell.Navigation[0].Tab, shell.NoDialog
	w.activeEditor().Activate()
	w.Logs.Event(slog.LevelInfo, "PROJECT", "Project opened", slog.String("name", w.name))
	openedStatus := w.Logs.Latest
	w.Logs.Event(slog.LevelInfo, "ASSETS", "Assets loaded", slog.Int("tiles", len(tiles.Tiles)),
		slog.Int("sprites", len(library.Sprites)), slog.Int("animations", len(library.Animations)),
		slog.Int("entities", len(library.Entities)), slog.Int("effects", len(effects.Effects)))
	if w.Map.Room.Visual != nil {
		w.Logs.Event(slog.LevelInfo, "MAP", "Map loaded", slog.Int("width", tilemap.Columns),
			slog.Int("height", tilemap.Rows), slog.Int("placements", len(w.Map.Room.Placements)))
	}
	w.Logs.Latest = openedStatus
	w.offerHelp()
	return nil
}

func (w *workspace) save() error {
	w.Map.Room.Placement.Release()
	w.tiles.CommitGesture()
	w.sound.CommitGesture()
	// A sprite drag is a preview until release. Save the committed pose
	// without consuming the checkpoint needed to undo the coming move.
	if w.actors.HitDrag == nil && (w.Tab != shell.SpritesTab || !w.actors.Dragging) {
		w.History.Finish(w.historyKind())
	}
	cfg, err := w.project.ReadConfig()
	if err != nil {
		return err
	}
	tiles := w.tiles.Snapshot()
	var pending *history.Checkpoint
	if w.sound.HasTextFocus() {
		pending = w.History.Checkpoint(history.Sound)
	}
	effects, err := w.sound.Snapshot()
	if pending != nil && pending.Revision != w.sound.EditRevision() {
		w.History.Record(history.Sound, *pending)
	}
	if err != nil {
		return err
	}
	cfg.Palettes = &w.palettes.Catalog
	if err := cfg.SetGraphics(tiles); err != nil {
		return err
	}
	// A minimal project can open with placeholder editors. Preserve omitted
	// assets on a Tiles-only save, including a base-layer placement.
	if cfg.Sound != nil || w.sound.HasUnsavedChanges() || len(w.History.Bindings) > 0 {
		cfg.Sound = &effects
	}
	lib := &w.actors.Library
	if cfg.ActorLibrary != nil || len(lib.Sprites)+len(lib.Entities)+len(lib.Animations) > 0 {
		cfg.ActorLibrary = lib
	}
	if w.Map.Room.Visual != nil {
		if err := w.Map.SaveRooms(&cfg, tiles); err != nil {
			return err
		}
	} else {
		cfg.RoomName = ""
		cfg.Tilemap, cfg.Environment, cfg.Scenery, cfg.Placements = nil, nil, nil, nil
	}
	cfg.Effects = maps.Clone(w.History.Bindings)
	if err := w.project.SaveConfig(cfg); err != nil {
		return err
	}
	if w.tiles.HasUnsavedChanges() {
		for _, set := range tiles.Catalog.Sets {
			if _, ok := tiles.SheetFor(set.ID); !ok || !w.tiles.SheetChanged(set.ID) {
				continue
			}
			if u, err := tiles.SheetUsage(set.ID); err == nil {
				w.Logs.Event(slog.LevelInfo, "TILES", "Saved artwork", slog.String("set", set.Name), slog.Int("cells", u.Cells), slog.Int("unique", u.Unique), slog.Int("reused", u.Cells-u.Unique), slog.Int("flipped", u.Flipped))
			}
		}
	}
	if usage, err := cfg.BackgroundUsage(); err == nil && usage.Slots > cfg.PatternLimit() {
		w.Logs.Warn(fmt.Errorf("Artwork saved. ROM needs %d pattern slots, limit %d", usage.Slots, cfg.PatternLimit()))
	}
	w.tiles.MarkSaved()
	w.actors.Dirty = false
	w.actors.Versions.MarkSaved()
	w.actors.Saved = history.CloneActors(w.actors.Library)
	w.actors.PartialSave = false
	w.History.MarkSaved()
	w.Map.MarkSaved()

	w.sound.MarkSaved()
	w.name = cfg.Name
	return nil
}

func (w *workspace) canRemoveEffect(effect string) bool {
	for _, name := range w.History.Bindings {
		if name == effect {
			return false
		}
	}
	return true
}
