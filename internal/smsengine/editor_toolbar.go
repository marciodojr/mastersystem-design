package smsengine

import (
	"image"
	"log/slog"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

var emulatorActions = [...]shellAction{buildAction, playAction, buildPlayAction, restartAction}

func (w *workspace) emulatorActionBounds(index int) image.Rectangle {
	return w.secondaryToolbar().CenteredButton(index+2, len(emulatorActions)+2)
}

func (w *workspace) clickEmulatorToolbar(point image.Point) {
	for i, action := range emulatorActions {
		if !point.In(w.emulatorActionBounds(i)) {
			continue
		}
		switch action {
		case buildAction, buildPlayAction:
			w.queuedBuild = action
		case playAction:
			_ = w.playBuiltROM(false)
		case restartAction:
			if err := w.restart(); err != nil {
				w.event(slog.LevelError, "EMU", "Restart failed", slog.String("error", err.Error()))
			}
		}
		return
	}
}

func (w *workspace) historyBounds(redo bool) image.Rectangle {
	toolbar := w.secondaryToolbar()
	index := 0
	if redo {
		index = 1
	}
	switch w.tab {
	case tilesTab:
		if w.tiles != nil {
			return w.tiles.HistoryButton(index).Add(w.contentBounds().Min)
		}
	case mapTab:
		if w.room.Visual != nil {
			return toolbar.ArtworkControl(index)
		}
	case spritesTab:
		return toolbar.WithZoomActions().HistoryZoomControl(index)
	case entitiesTab:
		return toolbar.WithZoomGrid().HistoryZoomControl(index)
	case soundTab:
		if w.sound != nil {
			return toolbar.CenteredButton(index, w.sound.ToolbarActionCount()+2)
		}
	case playTab:
		return toolbar.CenteredButton(index, len(emulatorActions)+2)
	case logTab:
		return w.logToolbarControl(index)
	}
	return toolbar.CenteredButton(index, 2)
}

func (w *workspace) drawWorkspaceToolbar(screen *ebiten.Image) {
	toolbar := w.secondaryToolbar()
	ui.FillRect(screen, toolbar.Bounds, theme.Panel)
	if w.tab == playTab {
		for i, action := range emulatorActions {
			w.toolbarButton(screen, w.emulatorActionBounds(i), actionLabels[action], action == buildPlayAction)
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
