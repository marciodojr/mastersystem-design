package editor

import (
	"image"
	"log/slog"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/palettes"
)

func (w *workspace) emulatorActionBounds(index int) image.Rectangle {
	bounds := w.emulatorBounds()
	for itemIndex, item := range emulatorToolbar.Items {
		if item.Type == "button" {
			if index == 0 {
				return bounds[itemIndex]
			}
			index--
		}
	}
	return image.Rectangle{}
}

// Resolve the same label, icon and availability for drawing, hints and input.
func (w *workspace) emulatorControl(item toolbarItemConfig) (toolbarItemConfig, bool) {
	playing := w.play != nil && !w.play.Paused()
	switch item.Action {
	case "emulator.play":
		if playing {
			item.Action = "emulator.pause"
			item.Label = "Pause"
			item.Icon = "Pause"
		}
	case "project.build_and_play":
		return item, !playing
	case "emulator.restart":
		return item, playing
	}
	return item, true
}

func (w *workspace) clickEmulatorToolbar(point image.Point) {
	bounds := w.emulatorBounds()
	for i, item := range emulatorToolbar.Items {
		if item.Type != "button" || !point.In(bounds[i]) {
			continue
		}
		item, enabled := w.emulatorControl(item)
		if !enabled {
			return
		}
		switch item.Action {
		case "emulator.pause":
			if err := w.play.SetPaused(true); err != nil {
				w.event(slog.LevelError, "EMU", "Playback could not pause", slog.String("error", err.Error()))
			}
		case "project.build":
			w.queuedBuild = buildROM
		case "project.build_and_play":
			w.queuedBuild = buildAndPlayROM
		case "emulator.play":
			_ = w.playBuiltROM(item.Reset)
		case "emulator.restart":
			if err := w.restart(); err != nil {
				w.event(slog.LevelError, "EMU", "Restart failed", slog.String("error", err.Error()))
			}
		}
		return
	}
}

const toolbarDropdownInset = 16

// toolbarDropdown places a menu in the right-hand group, counting from the right.
func toolbarDropdown(bar image.Rectangle, width, fromRight int) ui.Dropdown {
	right := bar.Max.X - toolbarDropdownInset - fromRight*(width+ui.PanelButtonGap)
	return ui.NewDropdown(image.Rect(right-width, bar.Min.Y, right, bar.Max.Y))
}

func (w *workspace) historyBounds(redo bool) image.Rectangle {
	toolbar := w.secondaryToolbar()
	index := 0
	if redo {
		index = 1
	}
	switch w.tab {
	case palettesTab:
		if !w.palettes.Browse {
			return toolbar.CenteredButton(index, len(palettes.Tools)+2)
		}
	case tilesTab:
		if w.tiles != nil {
			return w.tiles.HistoryButton(index).Add(w.contentBounds().Min)
		}
	case mapTab:
		if !generatedMapWorkspace.regionEnabled("workspace_toolbar") {
			return image.Rectangle{}
		}
		undo, redoBounds := w.room.historyButtons(toolbar)
		if redo {
			return redoBounds
		}
		return undo
	case spritesTab:
		return toolbar.WithZoomActions().WithoutZoom().HistoryZoomControl(index)
	case entitiesTab:
		return toolbar.WithZoomGrid().WithoutZoom().HistoryZoomControl(index)
	case soundTab:
		if w.sound != nil {
			return toolbar.CenteredButton(index, w.sound.ToolbarActionCount()+2)
		}
	case playTab:
		return emulatorToolbarLayout(emulatorToolbar, toolbar).history[index]
	}
	return toolbar.CenteredButton(index, 2)
}

func (w *workspace) drawWorkspaceToolbar(screen *ebiten.Image) {
	if w.tab == mapTab {
		return // Map draws its configured toolbar in the editor surface.
	}
	toolbar := w.secondaryToolbar()
	ui.FillRect(screen, toolbar.Bounds, theme.Panel)
	if w.tab == playTab {
		bounds := w.emulatorBounds()
		for i, item := range emulatorToolbar.Items {
			switch item.Type {
			case "button":
				item, enabled := w.emulatorControl(item)
				state := ui.ButtonDisabled
				if enabled {
					state = ui.SelectionState(item.Variant == "primary", w.drawCursor(screen).In(bounds[i]))
				}
				theme.DrawActionFormat(screen, w.face.Source, bounds[i], toolbar.Format, item.Label, item.Icon, state)
			case "separator":
				ui.FillRect(screen, bounds[i], theme.Border)
			}
		}
	}
}

func (w *workspace) drawWorkspaceHistory(screen *ebiten.Image) {
	if w.tab == mapTab {
		return // Map draws its history alongside its viewport controls.
	}
	for _, redo := range []bool{false, true} {
		w.drawHistoryButton(screen, w.historyBounds(redo), redo, w.canRestoreEditorHistory(redo))
	}
}

func (w *workspace) drawToolbarHint(screen *ebiten.Image) {
	toolbar := w.secondaryToolbar()
	cursor := w.drawCursor(screen)
	if w.tab == tilesTab || w.dialog != noDialog || !cursor.In(toolbar.Bounds) {
		return
	}
	hint := ""
	switch {
	case cursor.In(w.historyBounds(false)):
		hint = "Undo"
	case cursor.In(w.historyBounds(true)):
		hint = "Redo"
	default:
		switch w.tab {
		case palettesTab:
			if !w.palettes.Browse {
				for i, label := range palettes.Tools {
					if cursor.In(toolbar.CenteredButton(i+2, len(palettes.Tools)+2)) {
						hint = label
					}
				}
			}
		case spritesTab, entitiesTab:
			l := w.actorLayout()
			local := cursor.Sub(w.contentBounds().Min)
			if local.In(l.Toolbar.GridButton()) {
				hint = "Grid"
			}
			if w.tab == spritesTab && local.In(animationSwitch(l)) {
				hint = generatedAnimationView.Title
				if w.actors.AnimationMode {
					hint = generatedSpriteView.Title
				}
			}
		case mapTab:
			if w.room.Visual != nil && generatedMapWorkspace.regionEnabled("workspace_toolbar") && cursor.In(generatedMapToolbar.controlBounds(toolbar, "grid")) {
				hint = "Grid"
			}
		case playTab:
			for i, r := range w.emulatorBounds() {
				if cursor.In(r) {
					item, _ := w.emulatorControl(emulatorToolbar.Items[i])
					hint = item.Label
					break
				}
			}
		}
	}
	theme.DrawToolbarHint(screen, w.face.Source, toolbar, cursor, hint)
}

func (w *workspace) emulatorBounds() []image.Rectangle {
	return emulatorToolbarLayout(emulatorToolbar, w.secondaryToolbar()).items
}
