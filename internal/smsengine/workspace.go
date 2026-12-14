// Package smsengine hosts the integrated ROM development workspace.
package smsengine

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/frontend"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
	"github.com/marciodojr/mastersystem-design/internal/romkit/soundeditor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileeditor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

const (
	initialWidth  = 1160
	initialHeight = 820
	minWidth      = 848
	minHeight     = 620
	toolbarHeight = ui.ApplicationToolbarHeight
	statusHeight  = ui.StatusBarHeight

	logLimit = 2000
)

type tab int

const (
	tilesTab tab = iota
	palettesTab
	spritesTab
	entitiesTab
	soundTab
	mapTab
	playTab
	logTab
)

type workspace struct {
	folderField    ui.TextInput
	libraryDir     string
	project        project
	name           string
	face           *text.GoTextFace
	logFace        *text.GoTextFace
	tab            tab
	tileModule     *tileeditor.Module
	mapModule      mapModule
	tiles          *tileeditor.View
	sound          *soundeditor.View
	play           *frontend.Playback
	playingROM     []byte
	canvas         *ebiten.Image
	effectBindings map[string]string
	editorHistory  [logTab + 1]editorHistory
	palettes       paletteEditor
	room           roomEditor
	rooms          roomList
	actors         actorEditor
	size           image.Point

	latest                       logLine
	log                          []logLine
	logOffset                    int
	logFilter                    logSelection
	logFilterOpen                bool
	logRevision, logRowsRevision uint64
	logRowWidth                  int
	logRows                      []logRow
	logAnchor, logCaret          logPosition
	logDragging                  bool
	logScrollDragging            bool
	logScrollGrab                int
	clipboard                    logClipboard
	queuedBuild                  buildRequest
	buildStatusDrawn             bool
	folder, folderError          string
	dialog                       workspaceDialog
	pointerClaimed               bool
	panelStates                  map[string]*ui.PanelState
	visibilityPreferencePath     string
}

// Run opens or initializes a ROM workspace in the given directory.
func Run(dir, libraryDir string) error {
	w, err := newWorkspace()
	if err != nil {
		return err
	}
	w.libraryDir = libraryDir
	w.loadVisibilityPreference()
	defer w.clipboard.close()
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
	return w.finish(ebiten.RunGame(w))
}

func newWorkspace() (*workspace, error) {
	face, err := ui.DefaultFont()
	if err != nil {
		return nil, err
	}
	logFace, err := ui.LogFont()
	if err != nil {
		return nil, err
	}
	tiles, err := tileeditor.NewModule()
	if err != nil {
		return nil, err
	}
	w := &workspace{
		tileModule: tiles,
		face:       &text.GoTextFace{Source: face, Size: ui.BodyFontSize},
		logFace:    logFace,
		logFilter:  defaultLogFilter,
		size:       image.Pt(initialWidth, initialHeight),
	}
	w.mapModule, err = newMapModule(w)
	if err != nil {
		return nil, err
	}
	return w, nil
}

func (w *workspace) Layout(width, height int) (int, int) {
	w.size = image.Pt(max(1, width), max(1, height))
	w.room.setPanel(w.mapLayout().canvas)
	if w.tiles != nil {
		size := w.contentBounds().Size()
		w.tiles.Layout(size.X, size.Y)
	}
	return w.size.X, w.size.Y
}

func (w *workspace) Update() error {
	if ebiten.IsWindowBeingClosed() && w.dialog != closeDialog {
		w.queuedBuild, w.buildStatusDrawn = noBuild, false
		if !w.hasUnsavedChanges() {
			return ebiten.Termination
		}
		w.showDialog(closeDialog)
		return nil
	}
	// The final frame on focus loss must not dispatch editor input.
	if !ebiten.IsFocused() {
		if w.tab == playTab && w.play != nil {
			return w.play.Update(false)
		}
		return nil
	}
	if w.dialog != noDialog {
		x, y := ebiten.CursorPosition()
		w.pointerClaimed = ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
		return w.updateDialog(image.Pt(x, y), inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft))
	}
	if w.queuedBuild != noBuild {
		w.runQueuedBuild()
		return nil
	}
	if !w.hasTextFocus() && (ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)) {
		for _, action := range generatedActions {
			if action.Shortcut != 0 && inpututil.IsKeyJustPressed(ebiten.KeyA+ebiten.Key(action.Shortcut-'A')) {
				w.runShellAction(action)
				return nil
			}
		}
	}
	x, y := ebiten.CursorPosition()
	cursor := image.Pt(x, y)
	clicked := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	pressed := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	if w.tab == tilesTab {
		pressed = pressed || ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight)
	}
	if !w.hasTextFocus() && !pressed && w.tab != mapTab &&
		(ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)) {
		if inpututil.IsKeyJustPressed(ebiten.KeyZ) {
			w.restoreEditorHistory(ebiten.IsKeyPressed(ebiten.KeyShift))
			return nil
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyY) {
			w.restoreEditorHistory(true)
			return nil
		}
	}
	if clicked && w.tab != mapTab {
		for _, redo := range []bool{false, true} {
			if cursor.In(w.historyBounds(redo)) {
				w.restoreEditorHistory(redo)
				w.pointerClaimed = true
				return nil
			}
		}
	}
	if !pressed {
		w.pointerClaimed = false
	}
	if clicked && w.click(cursor) {
		w.pointerClaimed = true
		return nil
	}
	if w.tab == tilesTab {
		clicked = clicked || tileeditor.StartsEdit()
	}
	w.beginEditorHistory(clicked)
	defer w.finishEditorHistory(pressed)
	content := w.contentBounds()
	if w.tab == tilesTab && w.tiles != nil {
		point := cursor.Sub(content.Min)
		if w.pointerClaimed {
			point = image.Pt(-1, -1)
		}
		return w.tiles.UpdateAt(point.X, point.Y)
	}
	if editor := w.embeddedEditor(); editor != nil {
		point := fitEditor(content, editor).Local(cursor)
		toolbar := w.secondaryToolbar()
		if cursor.In(toolbar.Bounds) && clicked {
			editor.ClickToolbar(cursor, toolbar)
			return nil
		}
		return editor.UpdateAt(point.X, point.Y)
	}
	switch w.tab {
	case palettesTab:
		w.palettePanel(nil, cursor, clicked)
	case spritesTab, entitiesTab:
		w.updateActors(cursor.Sub(content.Min))
	case playTab:
		if w.play != nil {
			return w.play.Update(true)
		}
	case logTab:
		if w.updateLogFilter(cursor, clicked) {
			w.pointerClaimed = pressed
			break
		}
		w.updateLogText()
	case mapTab:
		w.updateMap(cursor.Sub(content.Min), clicked, pressed)
	}
	return nil
}

func (w *workspace) updateMap(cursor image.Point, clicked, pressed bool) {
	if w.tab != mapTab || w.dialog != noDialog {
		return
	}
	if !w.room.placement.Active() && (w.roomMenu(nil, cursor, clicked) || w.mapPaletteMenus(nil, cursor, clicked)) {
		return
	}
	if w.room.placement.Active() && inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		w.room.placement.Cancel()
		return
	}
	if w.routePlacement(cursor, clicked, pressed) {
		return
	}
	layout := w.mapLayout()
	if w.room.Visual != nil && !w.room.pickerFilter.Open && (w.updateToolInputs(cursor, clicked, layout) || w.updatePickerSearch(cursor, clicked, layout)) {
		if clicked {
			w.pointerClaimed = true
		}
		if cursor.In(layout.pickerPanel.Intersect(layout.clip)) {
			w.updatePickerWheel(cursor, layout)
		}
		return
	}
	if w.room.tool == selectCells && w.regionShortcut() {
		return
	}
	if w.updateHistoryShortcut() {
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {

		w.room.pickerFilter.Open = false
		w.room.cancelSelectionMove()
		w.room.env.dragging = false
		w.room.entities.mode = ""
		w.room.moveEntity = false
	}
	if w.room.tool.layer() == 2 {
		switch {
		case inpututil.IsKeyJustPressed(ebiten.KeyM):
			w.room.entities.mode = ""
			w.room.moveEntity = w.room.selectedEntity != "" && !w.room.moveEntity
		case inpututil.IsKeyJustPressed(ebiten.KeyDelete), inpututil.IsKeyJustPressed(ebiten.KeyBackspace):
			w.room.removeSelectedEntity()
		}
	}
	_, wheelY := ebiten.Wheel()
	if w.room.pickerFilter.Open {
		graphics, _ := w.tiles.Snapshot()
		w.room.pickerFilter.ScrollMenu(layout.filterMenu(), cursor, graphics, wheelY)
		if clicked {
			w.pointerClaimed = true
			w.updateRoom(cursor, true, false)
		}
		return
	}
	if w.room.Visual != nil {
		if delta, captured := w.room.pan.Update(layout.canvas.Viewport, cursor); captured {
			w.room.setOffset(w.room.offset.Sub(delta))
			w.pointerClaimed = pressed
			return
		}
	}
	if w.updateMapInspector(cursor, clicked, pressed, wheelY, layout) {
		w.pointerClaimed = pressed
		return
	}
	if w.room.Visual != nil {
		switch {
		case cursor.In(w.room.panel.Viewport):
			x, y, zoom := ui.CanvasWheel()
			w.room.zoomByWheel(cursor, zoom)
			w.room.scrollBy(x, y)
		case cursor.In(layout.pickerPanel.Intersect(layout.clip)):
			w.updatePickerWheel(cursor, layout)
		case cursor.In(layout.sidebar) && (w.room.tool.layer() != 2 || !cursor.In(layout.entityBrowser()) || len(w.entityChoices()) <= layout.entityRows() || ebiten.IsKeyPressed(ebiten.KeyShift)):
			offset := &w.room.inspectorScroll[w.room.tool.layer()]
			*offset = min(max(0, *offset-int(wheelY*32)), layout.scrollLimit)
		}
		if !pressed && cursor.In(layout.pickerPanel) {
			if inpututil.IsKeyJustPressed(ebiten.KeyLeft) {
				w.stepBrush(-1, layout)
			}
			if inpututil.IsKeyJustPressed(ebiten.KeyRight) {
				w.stepBrush(1, layout)
			}
		}
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		graphics, _ := w.tiles.Snapshot()
		w.room.rightClick(cursor, graphics)
	}
	if clicked && cursor.In(layout.sidebar) {
		w.pointerClaimed = true
	}
	w.updateRoom(cursor, clicked, pressed && (!w.pointerClaimed || clicked || w.room.pickerDrag))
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
	tiles, pair, err := cfg.Graphics()
	if err != nil {
		return err
	}
	if cfg.Tiles == nil {
		tiles = tile.NewProject()
	}
	approvedDir, sharedDir := catalogPath(p), assetlibrary.DefaultDir
	if w.libraryDir != "" {
		approvedDir, sharedDir = w.libraryDir, w.libraryDir
	}
	tileView, err := w.tileModule.PrepareEmbedded(tiles, cfg.TileLayout, sharedDir, w.editorNotifier("TILES"))
	if err != nil {
		return err
	}
	// The current project owns its views until replacement can commit.
	defer func() {
		if w.tiles != tileView {
			tileView.Dispose()
		}
	}()
	layers, err := cfg.RoomLayers()
	if err != nil {
		return err
	}
	rooms := roomList{entries: []mapRoom{{id: cfg.RoomID}}}
	for _, extra := range cfg.Rooms {
		l, err := tilemap.LoadLayers(extra.Tilemap, extra.Scenery, extra.Environment, nil, extra.Placements)
		if err == nil {
			err = l.ResolveTileIDs(tiles)
		}
		if err != nil {
			return fmt.Errorf("room %q: %w", extra.ID, err)
		}
		rooms.entries = append(rooms.entries, mapRoom{id: extra.ID, stored: roomEditor{Layers: l}})
	}
	effects := sound.NewLibrary()
	if cfg.Sound != nil {
		effects = *cfg.Sound
	}
	soundView, err := soundeditor.NewEmbedded(effects, filepath.Join(p.root, "build", "sound-batches"), approvedDir, w.editorNotifier("SOUND"))
	if err != nil {
		return err
	}
	w.stopSound()
	if err := w.closePlayback(); err != nil {
		return err
	}
	if w.tiles != nil {
		w.tiles.Dispose()
	}
	w.room.placement.Cancel()
	w.rooms = rooms
	w.project, w.name = p, cfg.Name
	w.tiles, w.sound = tileView, soundView
	size := w.contentBounds().Size()
	w.tiles.Layout(size.X, size.Y)
	library := actor.Defaults(len(tiles.Tiles))
	if cfg.ActorLibrary != nil {
		library = *cfg.ActorLibrary
	}
	w.actors = actorEditor{library: library, zoom: 4, part: -1, snap: true}
	visibilityToggle := w.room.sectionToggles["visibility"]
	w.room = roomEditor{env: environmentBrush{operation: "paint", shape: "cell", opacity: "medium"}, overlays: [8]bool{artOverlay: true, normalArtwork: true, highArtwork: true}, tileCount: len(tiles.Tiles), roomViewport: roomViewport{zoom: generatedMapWorkspace.DefaultZoom}}
	if visibilityToggle {
		w.room.toggleSection("visibility")
	}
	w.room.setPanel(w.mapLayout().canvas)
	w.room.syncPicker(tiles)
	if cfg.Palettes != nil && cfg.Palettes.Slots[0] != cfg.Palettes.Slots[1] {
		alternate := pair[1]
		w.room.alternatePalette = &alternate
		w.tiles.SetAlternatePalette(alternate)
	}
	if cfg.Tilemap != nil {
		w.room.Layers = layers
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
	}
	if cfg.Palettes == nil {
		cfg.Palettes = projectassets.NewPalettes(tiles.Palette)
	}
	w.palettes = paletteEditor{catalog: *cfg.Palettes, library: assetlibrary.Library{Dir: sharedDir}}
	for i, pattern := range tiles.Tiles {
		if slices.ContainsFunc(pattern[:], func(c byte) bool { return c != pattern[0] }) {
			w.palettes.sample = i
			break
		}
	}
	w.tiles.OnTilesChanged(func(change projectassets.TileChange) {
		if change.Palette {
			g, _ := w.tiles.Snapshot()
			p := &w.palettes.catalog
			p.Assets[p.Index(p.Slots[0])].Colors = g.Palette
		}
	})
	w.tiles.OnTilesChanged(w.mapTilesChanged)
	w.tiles.OnTilesChanged(w.spriteTilesChanged)
	w.tiles.SetTileChangeHandlers(func(from, to int) bool {
		for i := range w.roomCount() {
			if !w.roomAt(i).canSwap(from, to) {
				return false
			}
		}
		for i := range w.roomCount() {
			w.roomAt(i).swap(from, to)
		}
		w.actors.swap(from, to)
		w.clearActorHistory()
		return true
	}, func() int {
		if w.room.Visual != nil {
			return tilemap.PatternLimit
		}
		return tile.MaxTiles
	}, w.remapRemovedTiles)
	w.editorHistory = [logTab + 1]editorHistory{}
	w.effectBindings = maps.Clone(cfg.Effects)
	w.sound.SetEffectHandlers(func(old, new string) {
		for asset, name := range w.effectBindings {
			if name == old {
				w.effectBindings[asset] = new
			}
		}
	}, w.canRemoveEffect)
	w.playingROM = nil
	w.tab, w.dialog = tilesTab, noDialog
	w.tiles.Activate()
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
	w.room.placement.Release()
	w.tiles.CommitGesture()
	w.sound.CommitGesture()
	w.finishEditorHistory(false)
	cfg, err := w.project.readConfig()
	if err != nil {
		return err
	}
	tiles, layout := w.tiles.Snapshot()
	var pending *editorCheckpoint
	if w.sound.HasTextFocus() {
		pending = w.checkpointSoundEdit()
	}
	effects, err := w.sound.Snapshot()
	if pending != nil && pending.revision != w.sound.EditRevision() {
		w.recordEditorHistory(soundTab, *pending)
	}
	if err != nil {
		return err
	}
	cfg.Palettes = &w.palettes.catalog
	if err := cfg.SetGraphics(tiles); err != nil {
		return err
	}
	cfg.TileLayout, cfg.Sound = layout, &effects
	cfg.ActorLibrary = &w.actors.library
	if w.room.Visual != nil {
		if err := w.saveRooms(&cfg, tiles); err != nil {
			return err
		}
	} else {
		cfg.Tilemap, cfg.Environment, cfg.Scenery, cfg.Placements, cfg.Entities = nil, nil, nil, nil, nil
	}
	cfg.Effects = maps.Clone(w.effectBindings)
	if err := w.project.saveConfig(cfg); err != nil {
		return err
	}
	w.tiles.MarkSaved()
	w.actors.dirty = false
	w.actors.versions.MarkSaved()
	w.editorHistory[tilesTab].MarkSaved()
	w.editorHistory[palettesTab].MarkSaved()
	for i := range w.roomCount() {
		r := w.roomAt(i)
		r.history.MarkSaved()
		r.history.strokeRecorded = false
		r.dirty = false
		if len(w.rooms.entries) > 0 {
			w.rooms.entries[i].created = false
		}
	}
	w.editorHistory[soundTab].MarkSaved()
	w.sound.MarkSaved()
	w.name = cfg.Name
	return nil
}

func (w *workspace) canRemoveEffect(effect string) bool {
	for _, name := range w.effectBindings {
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
	w.rooms.open = false
	w.logDragging = false
	w.logScrollDragging = false
	w.logFilterOpen = false
	w.editorHistory[w.tab].Finish(false)
	if w.tab == tilesTab && w.tiles != nil {
		w.tiles.Deactivate()
	}
	w.stopSound()
	if w.tab == playTab && w.play != nil {
		if err := w.play.Update(false); err != nil {
			w.event(slog.LevelError, "EMU", "Playback could not pause", slog.String("error", err.Error()))
		}
	}
	if next == mapTab {
		w.room.revealPicker = true
	}
	w.room.placement.Cancel()
	w.room.scroll = ui.CanvasScroll{}
	w.room.pan = ui.CanvasPan{}
	w.room.pickerDrag = false
	w.room.inspectorDrag = false
	w.room.searchField.Blur()
	w.room.entities.field.Blur()
	for i := range w.room.position.fields {
		w.room.position.fields[i].Blur()
	}

	w.room.pickerFilter.Open = false
	w.room.cancelSelectionMove()
	w.room.env.dragging = false
	w.room.entities.mode = ""
	w.room.moveEntity = false
	w.room.history.strokeRecorded = false
	w.actors.graphicPicker = entityGraphicPicker{}
	w.actors.canvasScroll = ui.CanvasScroll{}
	w.actors.canvasPan = ui.CanvasPan{}
	w.actors.listOffset = 0
	w.actors.field = ""
	w.palettes.cancel()
	w.palettes.search.Blur()
	w.palettes.menu = 0
	w.palettes.resizing = false
	w.tab = next
	if next == palettesTab {
		w.palettes.refresh()
	}
	if next == tilesTab && w.tiles != nil {
		w.tiles.Activate()
	}
}

func (w *workspace) stopSound() {
	if w.sound != nil {
		w.sound.Deactivate()
	}
}

func (w *workspace) finish(err error) error {
	w.room.placement.Cancel()
	w.stopSound()
	if w.tiles != nil {
		w.tiles.Dispose()
	}
	return errors.Join(err, w.closePlayback())
}

func (w *workspace) closePlayback() error {
	if w.play == nil {
		return nil
	}
	closeErr := w.play.Close()
	w.play = nil
	return closeErr
}

func (w *workspace) reportSave() {
	if err := w.save(); err != nil {
		w.event(slog.LevelError, "PROJECT", "Project save failed", slog.String("error", err.Error()))
		return
	}
	w.success("PROJECT", "Project saved", slog.String("name", w.name))
}

// runQueuedBuild waits for Draw to present progress before compiling.
func (w *workspace) runQueuedBuild() {
	if w.queuedBuild == noBuild || !w.buildStatusDrawn {
		return
	}
	play := w.queuedBuild == buildAndPlayROM
	w.queuedBuild, w.buildStatusDrawn = noBuild, false
	_ = w.build(play)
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
		slog.Int("free_bytes", usage.RemainingBytes()), slog.Int("capacity_bytes", usage.CapacityBytes),
		slog.Int("directory_bytes", usage.DirectoryBytes), slog.Any("bank_free_bytes", usage.BankFreeBytes))
	w.success("BUILD", "ROM generated",
		slog.Int("size", usage.ImageBytes()), duration, slog.Int("free_bytes", usage.RemainingBytes()))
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
		return w.play.SetPaused(false)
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
	if err := w.closePlayback(); err != nil {
		return err
	}
	w.play = frontend.NewPlayback(machine)
	w.playingROM = rom
	w.selectTab(playTab)
	region := "unknown"
	if config.Profile.Region == emulator.RegionNTSC {
		region = "NTSC"
	}
	w.success("EMU", message, slog.String("region", region))
	return nil
}
