// Package editor hosts the integrated ROM development workspace.
package editor

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"image"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/emulator"
	desktop "github.com/marciodojr/mastersystem-design/internal/frontend/ebiten"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/logs"
	mapeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/palettes"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/project"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	soundeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/sound"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/sprites"
	tileeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/tiles"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/view"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/history"
)

type workspace struct {
	shell.State
	Logs    logs.Editor
	Map     mapeditor.Editor
	History history.Session

	importer      *artImport
	folderPicker  *desktopPicker
	folderBrowser *fileBrowser
	dismissClick  interaction.DismissClick
	desktop       *project.Desktop
	hub           *projectHub
	welcome       welcomeView
	help          workspaceHelp
	codeExit      <-chan error
	libraryDir    string
	project       project.Project
	name          string
	tileModule    *tileeditor.Module
	tiles         *tileeditor.View
	sound         *soundeditor.View
	play          *desktop.Playback
	playingROM    []byte
	canvas        *ebiten.Image
	palettes      palettes.Editor
	actors        actorview.State
	spriteSource  sprites.Source
	spriteTabs    actorTabs
	entityTabs    actorTabs
	entitySave    ui.ConfirmDialog
}

const (
	initialWidth  = 1160
	initialHeight = 820
	minWidth      = 848
	minHeight     = 620
)

// Run opens or initializes a ROM workspace in the given directory.
func Run(dir, libraryDir string) error {
	w, err := newWorkspace()
	if err != nil {
		return err
	}
	w.libraryDir = libraryDir
	w.Map.LoadVisibilityPreference()
	defer w.Clipboard.Close()
	config, configErr := os.UserConfigDir()
	if configErr == nil {
		config = filepath.Join(config, "smsengine")
	}
	w.help.init(config)
	if dir == "" {
		if configErr != nil {
			return configErr
		}
		if err = w.startDesktop(config); err != nil {
			return err
		}
	} else if err := w.welcome.load(); err != nil {
		return err
	} else if err := w.open(dir); err != nil {
		return err
	}
	desktop.SetWindowIcon()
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
	w := &workspace{tileModule: tiles}
	w.Face = &text.GoTextFace{Source: face, Size: ui.BodyFontSize}
	w.Logs.TextFace = logFace
	w.Logs.LogFilter = shell.DefaultLogFilter
	w.Size = image.Pt(initialWidth, initialHeight)
	w.bindEditors()
	w.Map.Module, err = mapeditor.BindModule(&w.Map)
	if err != nil {
		return nil, err
	}
	return w, nil
}

func (w *workspace) Layout(width, height int) (int, int) {
	w.Size = image.Pt(max(1, width), max(1, height))
	w.Map.Room.SetPanel(w.Map.Layout().Canvas)
	if w.tiles != nil {
		size := w.ContentBounds().Size()
		w.tiles.Layout(size.X, size.Y)
	}
	return w.Size.X, w.Size.Y
}

func (w *workspace) requestClose() error {
	w.help.hide()
	w.hub = nil
	w.entitySave = ui.ConfirmDialog{}
	w.cancelActorNavigation()
	if w.actors.Dragging {
		w.actors.Dragging = false
		w.History.Cancel(w.historyKind())
	}
	if w.Dialog.Closing() {
		return nil
	}
	w.QueuedBuild, w.BuildStatusDrawn = shell.NoBuild, false
	w.cancelFolderPicker()
	w.folderBrowser = nil
	projectDirty := w.hasUnsavedChanges()
	draftDirty := w.importer.changed()
	switch {
	case draftDirty && projectDirty:
		w.showDialog(shell.CloseBothDialog)
	case draftDirty:
		w.showDialog(shell.CloseImportDialog)
	case projectDirty:
		w.showDialog(shell.CloseDialog)
	default:
		return ebiten.Termination
	}
	return nil
}

func (w *workspace) Update() error {
	select {
	case err := <-w.codeExit:
		w.codeExit = nil
		if err != nil {
			w.Logs.Event(slog.LevelError, "PROJECT", "VS Code exited with an error. Open the project folder manually.", slog.Any("error", err))
		}
	default:
	}
	if ebiten.IsWindowBeingClosed() && !w.Dialog.Closing() {
		return w.requestClose()
	}
	// The final frame on focus loss must not dispatch editor input.
	if !ebiten.IsFocused() {
		w.palettes.ClosePreviewMenu()
		if w.help.open {
			return nil
		}
		if w.Tab == shell.EntitiesTab {
			w.actors.EntityPlaying = false
			w.actors.GraphicPicker = actorview.Picker{}
			w.actors.Draft = actorview.Draft{}
			w.blurActorSearch()
		}
		w.cancelActorNavigation()
		if w.actors.Dragging {
			w.actors.Dragging = false
			w.History.Cancel(w.historyKind())
		}
		if w.tiles != nil && w.tiles.CancelGeneratorStroke() {
			w.History.Cancel(w.historyKind())
		}
		if a := w.importer; a != nil {
			a.erasing = nil
		}

		if w.Tab == shell.PlayTab && w.play != nil {
			return w.play.Update(false)
		}
		return nil
	}
	return w.dispatch(ui.ReadInput())
}

func (w *workspace) dispatch(events interaction.Input) error {
	events = w.dismissClick.Filter(time.Now(), events)
	w.Events = events
	if w.folderPicker != nil {
		w.pollFolderPicker()
		return nil
	}
	if w.Dialog != shell.NoDialog {
		previous := w.Dialog
		w.PointerClaimed = w.Events.Left.Down
		err := w.UpdateDialog(events.Cursor, events.Left.Clicked)
		// Start after loading, when the newly exposed controls can receive input.
		if events.Left.Clicked && w.Dialog != previous {
			w.dismissClick.Start(time.Now(), events.Cursor)
		}
		return err
	}
	if w.entitySave.Open {
		w.PointerClaimed = events.Left.Down
		if w.entitySave.Update(events, w.Size, events.Cursor, events.Left.Clicked) == ui.DialogConfirm {
			w.reportSave()
		}
		if !w.entitySave.Open && events.Left.Clicked {
			w.dismissClick.Start(time.Now(), events.Cursor)
		}
		return nil
	}
	if w.folderBrowser != nil {
		w.updateFolderBrowser()
		return nil
	}
	w.pollWelcomeLink()
	if w.hub != nil {
		return w.updateHub()
	}
	if w.help.open {
		w.updateHelp(time.Now())
		return nil
	}
	if w.QueuedBuild != shell.NoBuild {
		w.runQueuedBuild()
		return nil
	}
	// The desktop chooser owns input while the current Tiles view stays visible.
	if a := w.importer; a != nil && a.picker != nil {
		w.pollArtworkPicker()
		return nil
	}
	if w.helpAvailable() && (events.Left.Clicked && events.Cursor.In(w.helpButton()) ||
		events.Pressed("workspace.help") && !events.MouseHeld() && !events.Middle.Down) {
		w.showHelp(false)
		return nil
	}
	if w.importVisible() {
		if !w.importer.picking() && !w.importer.replace.Open && events.Left.Clicked && events.Cursor.In(w.Frame().Top) {
			w.click(events.Cursor)
			w.PointerClaimed = true
			return nil
		}
		w.updateImport(events)
		return nil
	}
	if w.Tab == shell.SpritesTab && w.actors.AnimationMode && w.actors.Track.Draft.Kind != "" {
		kind := w.historyKind()
		if events.Left.Clicked || events.Pressed("confirm") {
			w.History.Begin(kind)
		}
		w.animationEditor().Modal(nil, w.ContentBounds().Size())
		w.History.Finish(kind)
		return nil
	}
	if w.Tab == shell.MapTab && w.Map.MapDialogOpen() {
		w.Map.UpdateMap(events.Cursor.Sub(w.ContentBounds().Min), events.Left.Clicked, events.Left.Down)
		return nil
	}
	// Search is transient. Route Save before the key can reach the query.
	textFocused := w.hasTextFocus()
	searchFocused := w.actorSearching() || w.Tab == shell.TilesTab && w.tiles != nil && w.tiles.SearchFocused()
	for _, action := range shell.Actions {
		if !events.Pressed(interaction.Shortcut(action.Action)) {
			continue
		}
		if textFocused && !(searchFocused && action.Action == "project.save") {
			// A draft owns the keyboard. Explain a blocked Save without
			// intercepting ordinary typing if Save is bound to a plain key.
			if action.Action == "project.save" && (w.Tab == shell.SpritesTab || w.Tab == shell.EntitiesTab) && w.actors.Field != "" && events.Primary && !events.Alt {
				w.Logs.Event(slog.LevelInfo, w.actorView().Title, "Save skipped · Confirm the "+w.actors.Field+" with Enter or cancel with Esc")
			}
			continue
		}
		w.runShellAction(action)
		return nil
	}
	cursor := w.Events.Cursor
	clicked := w.Events.Left.Clicked
	pressed := w.Events.Left.Down
	if w.Tab == shell.TilesTab {
		pressed = pressed || w.Events.Right.Down
	}
	if w.historyInputAllowed() && !pressed && w.Tab != shell.MapTab {
		if redo, ok := w.Events.HistoryShortcut(); ok {
			w.restore(redo)
			return nil
		}
	}
	if clicked && w.Tab != shell.MapTab {
		for _, redo := range []bool{false, true} {
			if cursor.In(w.historyBounds(redo)) {
				w.restore(redo)
				w.PointerClaimed = true
				return nil
			}
		}
	}
	if !pressed {
		w.PointerClaimed = false
	}
	if clicked && w.desktopAction(cursor) {
		w.PointerClaimed = true
		return nil
	}
	if clicked && w.click(cursor) {
		w.PointerClaimed = true
		return nil
	}
	if w.Tab == shell.TilesTab {
		clicked = clicked || w.Events.Right.Clicked || len(w.Events.Keys) > 0
	}
	kind := w.historyKind()
	typingSearch := kind == history.Tiles && w.tiles != nil && w.tiles.SearchFocused() && !pressed
	if !typingSearch && w.startsEdit(clicked) {
		w.History.Begin(kind)
	}
	if !pressed {
		defer w.History.Finish(kind)
	}
	if active := w.activeEditor(); active != nil {
		return active.Update(view.Input{Events: w.Events, Claimed: w.PointerClaimed, Content: w.ContentBounds(), Toolbar: w.SecondaryToolbar()})
	}
	return nil
}

func (w *workspace) importVisible() bool {
	a := w.importer
	return w.Tab == shell.TilesTab && a != nil && !a.hidden && (a.path != "" || a.folder != "")
}

func (w *workspace) selectTab(next shell.Tab) {
	if w.Tab == next {
		return
	}
	w.deactivateEditor()
	w.Tab = next
	if w.importVisible() {
		w.previewImport()
	}
	if nextView := w.activeEditor(); nextView != nil {
		nextView.Activate()
	}
	w.offerHelp()
}

func (w *workspace) deactivateEditor() {
	w.History.Cancel(w.historyKind())
	if current := w.activeEditor(); current != nil {
		current.Deactivate()
	}
}

func (w *workspace) cancelActorNavigation() {
	if w.actors.HitDrag != nil {
		w.actors.HitDrag = nil
		w.History.Cancel(w.historyKind())
	}
	w.spriteSource.Picker().Browser.Dragging = false
	for i := range w.actors.Browsers {
		w.actors.Browsers[i].Resizing = false
		w.actors.Browsers[i].Scroll = ui.CanvasScroll{}
		w.actors.Inspectors[i].Drag = ui.CanvasScroll{}
	}
	w.actors.Track.Drag.Kind = ""
	w.actors.Track.Scroll = ui.CanvasScroll{}
	w.actors.FrameBrowser.Resizing = false
	w.actors.FrameBrowser.Scroll = ui.CanvasScroll{}
	w.actors.CanvasScroll = ui.CanvasScroll{}
	w.actors.CanvasPan = ui.CanvasPan{}
}

func (w *workspace) deactivateActors() {
	w.palettes.Menu = 0
	w.actors.PreviewPalette = 0
	w.actors.Playing = false
	w.actors.Dragging = false
	w.blurActorSearch()
	w.spriteSource.Picker().Filter.Open = false
	w.cancelActorNavigation()
	w.actors.GraphicPicker = actorview.Picker{}
	w.actors.EntityPlaying = false
	// Entities shares the actor tools, but must never receive a Sprites
	// keystroke or overwrite an unfinished name or duration.
	if w.Tab == shell.SpritesTab && w.actors.Field != "" {
		w.actors.SuspendedSpriteDraft = w.actors.Draft
	}
	w.actors.Draft = actorview.Draft{}
}

func (w *workspace) stopSound() {
	if w.sound != nil {
		w.sound.Deactivate()
	}
}

func (w *workspace) finish(err error) error {
	w.help.hide()
	w.spriteSource.Reset()
	w.cancelFolderPicker()
	w.closeImport()
	w.deactivateEditor()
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
		w.Logs.Event(slog.LevelError, "PROJECT", "Project save failed", slog.String("error", err.Error()))
		if errors.Is(err, os.ErrPermission) {
			w.Logs.Latest.Footer = "Save failed — permission denied. Check folder access."
		}
		return
	}
	message := "Project saved"
	if field := w.pendingSpriteField(); field != "" {
		message = "Saved without pending " + field
	}
	w.Logs.Success("PROJECT", message, slog.String("name", w.name), slog.String("path", w.project.Manifest))
	w.Logs.Latest.Footer = message + " · " + w.project.Manifest
}

// runQueuedBuild waits for Draw to present progress before compiling.
func (w *workspace) runQueuedBuild() {
	if w.QueuedBuild == shell.NoBuild || !w.BuildStatusDrawn {
		return
	}
	play := w.QueuedBuild == shell.BuildAndPlayROM
	w.QueuedBuild, w.BuildStatusDrawn = shell.NoBuild, false
	_ = w.build(play)
}

func (w *workspace) build(play bool) error {
	start := time.Now()
	w.Logs.Event(slog.LevelInfo, "BUILD", "ROM compilation started")
	usage, err := w.project.Build()
	duration := slog.Duration("duration", time.Since(start).Round(time.Millisecond))
	if err != nil {
		w.Logs.Event(slog.LevelError, "BUILD", "ROM compilation failed", slog.String("error", err.Error()), duration)
		return err
	}
	w.Logs.Event(slog.LevelDebug, "BUILD", "Cartridge payload measured",
		slog.Int("code_bytes", usage.CodeBytes), slog.Int("asset_bytes", usage.AssetBytes),
		slog.Int("free_bytes", usage.RemainingBytes()), slog.Int("capacity_bytes", usage.CapacityBytes),
		slog.Int("directory_bytes", usage.DirectoryBytes), slog.Any("bank_free_bytes", usage.BankFreeBytes))
	w.Logs.Success("BUILD", "ROM generated",
		slog.Int("size", usage.ImageBytes()), duration, slog.Int("free_bytes", usage.RemainingBytes()))
	if !play {
		return nil
	}
	return w.playBuiltROM(true)
}

func (w *workspace) playBuiltROM(reset bool) error {
	rom, err := os.ReadFile(w.project.Output)
	switch {
	case !reset && w.play != nil && (errors.Is(err, os.ErrNotExist) || err == nil && bytes.Equal(rom, w.playingROM)):
		w.selectTab(shell.PlayTab)
		return w.play.SetPaused(false)
	case errors.Is(err, os.ErrNotExist):
		err = fmt.Errorf("build a ROM first: %w", err)
	case err == nil:
		err = w.startPlayback(rom, "Emulator started")
	}
	if err != nil {
		w.Logs.Event(slog.LevelError, "EMU", "Playback could not start", slog.String("error", err.Error()))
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
	w.play = desktop.NewPlayback(machine)
	w.playingROM = rom
	w.selectTab(shell.PlayTab)
	region := "unknown"
	if config.Profile.Region == emulator.RegionNTSC {
		region = "NTSC"
	}
	w.Logs.Success("EMU", message, slog.String("region", region))
	return nil
}

// Bind the project-specific services after preparing a replacement. The
// editors keep their session state when the active tab changes.
func (w *workspace) bindEditors() {
	w.State.HasUnsavedChanges = w.hasUnsavedChanges
	w.State.Open = w.open
	w.State.DiscardImport = w.closeImport
	w.State.Event = w.Logs.Event

	w.State.Playing = func() bool { return w.play != nil && !w.play.Paused() }
	w.Logs.State = &w.State
	w.Map.State = &w.State
	w.Map.Actors = &w.actors
	w.Map.Palettes = &w.palettes
	w.Map.ReadConfig = w.project.ReadConfig
	w.Map.SaveMap = w.project.SaveMap
	w.Map.SaveProject = w.reportSave
	w.Map.DismissClick = func() { w.dismissClick.Start(time.Now(), w.Events.Cursor) }
	w.Map.Graphics = w.tiles.Snapshot
	w.Map.BrushConfig = w.sheetConfig
	w.Map.CommitBrush = w.commitMapBrush
	w.Map.Warn = w.Logs.Warn

	w.Map.OpenPalette = func(slot, ink int) {
		w.selectTab(shell.PalettesTab)
		w.palettes.FocusInk(w.palettes.Catalog.Index(w.palettes.Catalog.Slots[slot]), ink)
	}
	w.Map.AdoptArtwork = func(set tile.TileSet) {
		w.selectTab(shell.PalettesTab)
		w.palettes.ComparePair(set.PaletteIDs)
	}
	w.Map.KeepAdapted = w.keepAdapted
	w.History.Source = projectState{w}
}
