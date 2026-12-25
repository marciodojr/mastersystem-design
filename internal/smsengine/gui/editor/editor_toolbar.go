package editor

import (
	"image"
	"log/slog"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
	mapeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func (w *workspace) clickEmulatorToolbar(point image.Point) {
	bounds := w.EmulatorBounds()
	for i, item := range shell.EmulatorToolbar.Items {
		if item.Type != "button" || !point.In(bounds[i]) {
			continue
		}
		item, enabled := w.EmulatorControl(item)
		if !enabled {
			return
		}
		switch item.Action {
		case "emulator.pause":
			if err := w.play.SetPaused(true); err != nil {
				w.Logs.Event(slog.LevelError, "EMU", "Playback could not pause", slog.String("error", err.Error()))
			}
		case "project.build":
			w.QueuedBuild = shell.BuildROM
		case "project.build_and_play":
			w.QueuedBuild = shell.BuildAndPlayROM
		case "emulator.play":
			_ = w.playBuiltROM(item.Reset)
		case "emulator.restart":
			if err := w.restart(); err != nil {
				w.Logs.Event(slog.LevelError, "EMU", "Restart failed", slog.String("error", err.Error()))
			}
		}
		return
	}
}

func (w *workspace) historyBounds(redo bool) image.Rectangle {
	toolbar := w.SecondaryToolbar()
	index := 0
	if redo {
		index = 1
	}
	switch w.Tab {
	case shell.TilesTab:
		if w.tiles != nil {
			return w.tiles.HistoryButton(index).Add(w.ContentBounds().Min)
		}
	case shell.MapTab:
		if !mapeditor.Workspace.RegionEnabled("workspace_toolbar") {
			return image.Rectangle{}
		}
		undo, redoBounds := w.Map.Room.HistoryButtons(toolbar)
		if redo {
			return redoBounds
		}
		return undo
	case shell.SpritesTab:
		if !w.actors.AnimationMode {
			return toolbar.CenteredButton(index, actorview.SpriteToolbarCount)
		}
		return toolbar.CenteredButton(index, actorview.AnimationToolbarCount())
	case shell.EntitiesTab:
		return toolbar.WithZoomGrid().WithoutZoom().HistoryZoomControl(index)
	case shell.SoundTab:
		if w.sound != nil {
			return toolbar.CenteredButton(index, w.sound.ToolbarActionCount()+2)
		}
	case shell.PlayTab:
		return shell.EmulatorToolbarLayout(shell.EmulatorToolbar, toolbar).History[index]
	}
	return toolbar.CenteredButton(index, 2)
}

func (w *workspace) drawWorkspaceHistory(screen *ebiten.Image) {
	if w.Tab == shell.SpritesTab && w.actors.Track.Draft.Kind != "" {
		return
	}
	if w.Tab == shell.MapTab {
		return // Map draws its history alongside its viewport controls.
	}
	for _, redo := range []bool{false, true} {
		enabled := w.canRestore(redo)
		label := "Undo"
		if redo {
			label = "Redo"
		}
		if w.Tab == shell.TilesTab && w.tiles != nil {
			label = w.tiles.HistoryLabel(redo, enabled, w.History.NextIsSearch(redo))
		}
		if w.Tab == shell.SpritesTab && !enabled {
			switch {
			case w.actors.Field != "":
				label += " · Enter to confirm or Esc to cancel " + w.actors.Field
			case w.actorSearching():
				label += " · Leave the search field first"
			case w.spriteSource.Picker().Filter.Open:
				label += " · Close the tile set list first"
			case redo:
				label = "Nothing to redo"
			default:
				label = "Nothing to undo"
			}
		}
		w.DrawHistoryButton(screen, w.historyBounds(redo), redo, enabled, label)
	}
}
