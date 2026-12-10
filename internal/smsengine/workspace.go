// Package smsengine hosts the integrated ROM development workspace.
package smsengine

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"log/slog"
	"os"
	"path/filepath"
	"time"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/frontend"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
	"github.com/marciodojr/mastersystem-design/internal/romkit/soundeditor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileeditor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
)

const (
	initialWidth  = 1160
	initialHeight = 820
	minWidth      = 780
	minHeight     = 620
	toolbarHeight = 50
	statusHeight  = 30
	logLineHeight = 22
	logLimit      = 2000
)

type tab int

const (
	tilesTab tab = iota
	spritesTab
	entitiesTab
	soundTab
	mapTab
	playTab
	logTab
)

var navTabs = [...]tab{tilesTab, spritesTab, entitiesTab, soundTab, mapTab, logTab}
var navLabels = [...]string{"Tiles", "Sprites", "Entities", "Sound", "Map", "Log"}

type effectRename struct{ old, new string }

type workspace struct {
	project       project
	name          string
	face          *text.GoTextFace
	logFace       *text.GoTextFace
	tab           tab
	tiles         *tileeditor.View
	sound         *soundeditor.View
	play          *frontend.Playback
	playingROM    []byte
	canvas        *ebiten.Image
	effectRenames []effectRename
	room          roomEditor
	actors        actorEditor
	size          image.Point

	latest    logLine
	log       []logLine
	logOffset int
	folder    string
	entering  bool
}

// Run opens or initializes a ROM workspace in the given directory.
func Run(dir string) error {
	w, err := newWorkspace()
	if err != nil {
		return err
	}
	if err := w.open(dir); err != nil {
		return err
	}
	ebiten.SetWindowTitle("SMS Engine — Workspace")
	ebiten.SetWindowSize(initialWidth, initialHeight)
	ebiten.SetWindowSizeLimits(minWidth, minHeight, -1, -1)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowClosingHandled(true)
	ebiten.SetTPS(60)
	ebiten.SetRunnableOnUnfocused(false)
	err = ebiten.RunGame(w)
	w.stopSound()
	return w.finish(err)
}

func newWorkspace() (*workspace, error) {
	face, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		return nil, err
	}
	mono, err := text.NewGoTextFaceSource(bytes.NewReader(gomono.TTF))
	if err != nil {
		return nil, err
	}
	return &workspace{
		face:    &text.GoTextFace{Source: face, Size: 16},
		logFace: &text.GoTextFace{Source: mono, Size: 14},
		size:    image.Pt(initialWidth, initialHeight),
	}, nil
}

func (w *workspace) Layout(width, height int) (int, int) {
	w.size = image.Pt(max(1, width), max(1, height))
	w.room.setBounds(w.mapLayout().viewport)
	return w.size.X, w.size.Y
}

func (w *workspace) Update() error {
	if ebiten.IsWindowBeingClosed() {
		if w.canDiscard() {
			return ebiten.Termination
		}
		return nil
	}
	if (ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)) && inpututil.IsKeyJustPressed(ebiten.KeyS) {
		w.reportSave()
		return nil
	}
	x, y := ebiten.CursorPosition()
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && w.click(image.Pt(x, y)) {
		return nil
	}
	switch w.tab {
	case tilesTab:
		point := w.editorSurface().local(image.Pt(x, y))
		return w.tiles.UpdateAt(point.X, point.Y)
	case soundTab:
		point := w.editorSurface().local(image.Pt(x, y))
		return w.sound.UpdateAt(point.X, point.Y)
	case spritesTab, entitiesTab:
		w.updateActors(image.Pt(x, y-toolbarHeight))
	case playTab:
		if w.play != nil {
			return w.play.Update(true)
		}
	case logTab:
		w.updateLog()
	case mapTab:
		if w.room.updateHistoryShortcut() {
			return nil
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			w.room.menu = noRoomMenu
			w.room.cancelSelectionMove()
		}
		cursor := image.Pt(x, y-toolbarHeight)
		if w.room.Visual != nil {
			wheelX, wheelY := ebiten.Wheel()
			switch {
			case cursor.In(w.room.bounds):
				if ebiten.IsKeyPressed(ebiten.KeyShift) {
					w.room.scrollBy(wheelX+wheelY, 0)
				} else {
					w.room.zoomByWheel(cursor, wheelY)
					w.room.scrollBy(wheelX, 0)
				}
			case w.room.tool.layer() == 0 && cursor.In(w.mapLayout().pickerPanel):
				w.room.scrollPicker(w.room.pickerRow-int(wheelY), min(w.room.tileCount, tilemap.PatternLimit))
			}
		}
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
			w.room.rightClick(cursor)
		}
		w.updateRoom(cursor,
			inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
			ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft))
	}
	return nil
}

func (w *workspace) click(point image.Point) bool {
	for i := range navLabels {
		if point.In(navRect(i)) {
			w.selectTab(navTabs[i])
			return true
		}
	}
	buttons := actionRects(w.size.X)
	_, folderSubmit := w.folderRects()
	switch {
	case point.In(buttons[0]):
		w.reportSave()
	case point.In(buttons[1]):
		_ = w.build(false)
	case point.In(buttons[2]):
		_ = w.build(true)
	case point.In(buttons[3]):
		if err := w.restart(); err != nil {
			w.event(slog.LevelError, "EMU", "Restart failed", slog.String("error", err.Error()))
		}
	case point.In(buttons[5]):
		_ = w.playBuiltROM(false)
	case point.In(buttons[4]):
		w.selectTab(logTab)
		w.folder = w.project.root
		w.entering = true
	case w.tab == logTab && w.entering && point.In(folderSubmit):
		w.submitFolder()
	default:
		return point.Y < toolbarHeight || point.Y >= w.size.Y-statusHeight
	}
	return true
}

func (w *workspace) updateLog() {
	if w.entering {
		switch {
		case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
			w.entering = false
		case inpututil.IsKeyJustPressed(ebiten.KeyEnter):
			w.submitFolder()
		default:
			if (ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)) && inpututil.IsKeyJustPressed(ebiten.KeyA) {
				w.folder = ""
			}
			if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) && w.folder != "" {
				_, size := utf8.DecodeLastRuneInString(w.folder)
				w.folder = w.folder[:len(w.folder)-size]
			}
			w.folder += string(ebiten.AppendInputChars(nil))
		}
	}
	_, wheel := ebiten.Wheel()
	w.logOffset += int(wheel * 3)
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyPageUp):
		w.logOffset += w.logVisibleRows()
	case inpututil.IsKeyJustPressed(ebiten.KeyPageDown):
		w.logOffset -= w.logVisibleRows()
	case inpututil.IsKeyJustPressed(ebiten.KeyHome):
		w.logOffset = len(w.log)
	case inpututil.IsKeyJustPressed(ebiten.KeyEnd):
		w.logOffset = 0
	}
	w.logOffset = min(max(w.logOffset, 0), max(0, len(w.log)-w.logVisibleRows()))
}

func (w *workspace) submitFolder() {
	if !w.canDiscard() {
		return
	}
	if err := w.open(w.folder); err != nil {
		w.event(slog.LevelError, "PROJECT", "Project open failed", slog.String("error", err.Error()))
	}
}

func (w *workspace) canDiscard() bool {
	tilesOK := w.tiles == nil || w.tiles.RequestClose()
	soundOK := w.sound == nil || w.sound.RequestClose()
	mapOK := !w.room.dirty || w.room.confirmDiscard
	actorsOK := !w.actors.dirty || w.actors.confirmDiscard
	w.actors.confirmDiscard = w.actors.dirty
	w.room.confirmDiscard = w.room.dirty
	if !tilesOK || !soundOK || !mapOK || !actorsOK {
		w.event(slog.LevelWarn, "PROJECT", "Unsaved changes. Save or repeat the action to discard")
		return false
	}
	return true
}

func (w *workspace) open(dir string) error {
	p, err := openWorkspace(dir)
	if err != nil {
		return err
	}
	cfg, err := p.readConfig()
	if err != nil {
		return err
	}
	tiles := tile.NewProject()
	if cfg.Tiles != nil {
		tiles = *cfg.Tiles
	}
	alternate, err := tilemap.Palette1(tiles.Palette, cfg.TilemapPalette)
	if err != nil {
		return err
	}
	tileView, err := tileeditor.NewEmbedded(tiles, cfg.TileLayout, catalogPath(p), w.editorNotifier("TILES"))
	if err != nil {
		return err
	}
	effects := sound.NewLibrary()
	if cfg.Sound != nil {
		effects = *cfg.Sound
	}
	soundView, err := soundeditor.NewEmbedded(effects, filepath.Join(p.root, "build", "sound-batches"), catalogPath(p), w.editorNotifier("SOUND"))
	if err != nil {
		return err
	}
	w.stopSound()
	if err := w.finish(nil); err != nil {
		return err
	}
	w.project, w.name = p, cfg.Name
	w.tiles, w.sound = tileView, soundView
	library := actor.Defaults(len(tiles.Tiles))
	if cfg.ActorLibrary != nil {
		library = *cfg.ActorLibrary
	}
	w.actors = actorEditor{library: library, zoom: 4, part: -1, snap: true}
	w.room = roomEditor{overlays: [8]bool{artOverlay: true, normalArtwork: true, highArtwork: true}, tileCount: len(tiles.Tiles), roomViewport: roomViewport{zoom: defaultRoomZoom}}
	w.room.setBounds(w.mapLayout().viewport)
	if cfg.TilemapPalette != nil {
		w.room.alternatePalette = &alternate
	}
	if cfg.Tilemap != nil {
		w.room.Layers, err = tilemap.LoadLayers(*cfg.Tilemap, cfg.Scenery, cfg.Environment, cfg.Entities, cfg.Placements)
		for index, placement := range w.room.Placements {
			if placement.DefinitionID != "" {
				continue
			}
			id := "default-gem"
			if placement.Type == tilemap.Spawn {
				id = "default-player"
			}
			if _, ok := library.Entity(id); ok {
				w.room.Placements[index].DefinitionID = id
			}
		}
		if err != nil {
			return err
		}
	}
	w.tiles.SetTileChangeHandlers(func(from, to int) bool {
		if !w.room.swap(from, to) {
			return false
		}
		w.actors.swap(from, to)
		return true
	}, func() int {
		if w.room.Visual != nil {
			return tilemap.PatternLimit
		}
		return tile.MaxTiles
	})
	w.effectRenames = nil
	w.sound.SetEffectHandlers(func(old, new string) {
		w.effectRenames = append(w.effectRenames, effectRename{old, new})
	}, w.canRemoveEffect)
	w.playingROM = nil
	w.tab, w.entering = tilesTab, false
	w.event(slog.LevelInfo, "PROJECT", "Project opened", slog.String("name", w.name))
	openedStatus := w.latest
	w.event(slog.LevelInfo, "ASSETS", "Assets loaded", slog.Int("tiles", len(tiles.Tiles)),
		slog.Int("sprites", len(library.Sprites)), slog.Int("animations", len(library.Animations)),
		slog.Int("entities", len(library.Entities)), slog.Int("effects", len(effects.Effects)))
	if w.room.Visual != nil {
		w.event(slog.LevelInfo, "MAP", "Map loaded", slog.Int("width", tilemap.Columns),
			slog.Int("height", tilemap.Rows), slog.Int("placements", len(w.room.Placements)))
	}
	w.latest = openedStatus
	return nil
}

func catalogPath(p project) string {
	local := filepath.Join(p.root, "asset-library")
	if info, err := os.Stat(local); err == nil && info.IsDir() {
		return local
	}
	return assetlibrary.DefaultDir
}

func (w *workspace) save() error {
	cfg, err := w.project.readConfig()
	if err != nil {
		return err
	}
	tiles, layout := w.tiles.Snapshot()
	effects, err := w.sound.Snapshot()
	if err != nil {
		return err
	}
	cfg.Tiles, cfg.TileLayout, cfg.Sound = &tiles, layout, &effects
	cfg.ActorLibrary = &w.actors.library
	if w.room.Visual != nil {
		cfg.Tilemap = &w.room.Visual
		cfg.Environment, cfg.Scenery, cfg.Placements = w.room.Environment, w.room.Scenery, w.room.Placements
		cfg.Entities = nil
	} else {
		cfg.Tilemap, cfg.Environment, cfg.Scenery, cfg.Placements, cfg.Entities = nil, nil, nil, nil, nil
	}
	w.applyEffectRenames(cfg.Effects)
	if err := w.project.saveConfig(cfg); err != nil {
		return err
	}
	w.effectRenames = nil
	w.tiles.MarkSaved()
	w.actors.dirty, w.actors.confirmDiscard = false, false
	w.room.history.saved = w.room.history.current
	w.room.history.strokeRecorded = false
	w.room.dirty, w.room.confirmDiscard = false, false
	w.sound.MarkSaved()
	w.name = cfg.Name
	return nil
}

func (w *workspace) applyEffectRenames(effects map[string]string) {
	for _, change := range w.effectRenames {
		for asset, name := range effects {
			if name == change.old {
				effects[asset] = change.new
			}
		}
	}
}

func (w *workspace) canRemoveEffect(effect string) bool {
	cfg, err := w.project.readConfig()
	if err != nil {
		w.event(slog.LevelError, "PROJECT", "Effect bindings could not be read", slog.String("error", err.Error()))
		return false
	}
	w.applyEffectRenames(cfg.Effects)
	for _, name := range cfg.Effects {
		if name == effect {
			return false
		}
	}
	return true
}

func (w *workspace) selectTab(next tab) {
	if w.tab == next {
		return
	}
	w.entering = false
	w.stopSound()
	if w.tab == playTab && w.play != nil {
		if err := w.play.Update(false); err != nil {
			w.event(slog.LevelError, "EMU", "Playback could not pause", slog.String("error", err.Error()))
		}
	}
	if next == mapTab {
		graphics, _ := w.tiles.Snapshot()
		if count := len(graphics.Tiles); count != w.room.tileCount {
			selected := min(w.tiles.SelectedTile(), tilemap.PatternLimit-1)
			w.room.selected = selected
			w.room.revealPickerTile(min(count, tilemap.PatternLimit))
			w.room.transform = tilemap.Identity
			w.room.tileCount = count
		}
		w.room.redraw = true
	}
	w.room.drag = noRoomDrag
	w.room.pickerDrag = false
	w.room.menu = noRoomMenu
	w.room.cancelSelectionMove()
	w.room.history.strokeRecorded = false
	w.actors.listOffset = 0
	w.actors.field = ""
	w.room.solidStroke = false
	w.tab = next
}

func (w *workspace) stopSound() {
	if w.sound != nil {
		w.sound.StopPreview()
	}
}

func (w *workspace) finish(err error) error {
	if w.play == nil {
		return err
	}
	closeErr := w.play.Close()
	w.play = nil
	return errors.Join(err, closeErr)
}

func (w *workspace) reportSave() {
	if err := w.save(); err != nil {
		w.event(slog.LevelError, "PROJECT", "Project save failed", slog.String("error", err.Error()))
		return
	}
	w.event(slog.LevelInfo, "PROJECT", "Project saved", slog.String("name", w.name))
}

func (w *workspace) build(play bool) error {
	start := time.Now()
	w.event(slog.LevelInfo, "BUILD", "ROM compilation started")
	usage, err := w.project.build()
	duration := slog.Duration("duration", time.Since(start).Round(time.Millisecond))
	if err != nil {
		w.event(slog.LevelError, "BUILD", "ROM compilation failed", slog.String("error", err.Error()), duration)
		return err
	}
	w.event(slog.LevelDebug, "BUILD", "Cartridge payload measured",
		slog.Int("code_bytes", usage.CodeBytes), slog.Int("asset_bytes", usage.AssetBytes),
		slog.Int("free_bytes", usage.RemainingBytes()), slog.Int("capacity_bytes", usage.CapacityBytes))
	w.event(slog.LevelInfo, "BUILD", "ROM generated",
		slog.Int("size", rombuild.CartridgeSize), duration, slog.Int("free_bytes", usage.RemainingBytes()))
	if !play {
		return nil
	}
	return w.playBuiltROM(true)
}

func (w *workspace) playBuiltROM(reset bool) error {
	rom, err := os.ReadFile(w.project.output)
	switch {
	case !reset && w.play != nil && (errors.Is(err, os.ErrNotExist) || err == nil && bytes.Equal(rom, w.playingROM)):
		w.selectTab(playTab)
		return nil
	case errors.Is(err, os.ErrNotExist):
		err = fmt.Errorf("build a ROM first: %w", err)
	case err == nil:
		err = w.startPlayback(rom, "Emulator started")
	}
	if err != nil {
		w.event(slog.LevelError, "EMU", "Playback could not start", slog.String("error", err.Error()))
	}
	return err
}

func (w *workspace) restart() error {
	if len(w.playingROM) == 0 {
		return fmt.Errorf("build and play a ROM first")
	}
	return w.startPlayback(w.playingROM, "Emulator restarted")
}

func (w *workspace) startPlayback(rom []byte, message string) error {
	config := emulator.DefaultConfig()
	machine, err := emulator.NewROMMachine(config, rom)
	if err != nil {
		return err
	}
	w.stopSound()
	if err := w.finish(nil); err != nil {
		return err
	}
	w.play = frontend.NewPlayback(machine)
	w.playingROM = rom
	w.selectTab(playTab)
	region := "unknown"
	if config.Profile.Region == emulator.RegionNTSC {
		region = "NTSC"
	}
	w.event(slog.LevelInfo, "EMU", message, slog.String("region", region))
	return nil
}
