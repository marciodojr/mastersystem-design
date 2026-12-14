package editor

import (
	"image"
	"log/slog"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
	mapeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/palettes"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/view"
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
	case shell.PalettesTab:
		if !w.palettes.Browse {
			return toolbar.CenteredButton(index, len(palettes.Tools)+2)
		}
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
		return toolbar.WithZoomActions().WithoutZoom().HistoryZoomControl(index)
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
	if w.Tab == shell.MapTab {
		return // Map draws its history alongside its viewport controls.
	}
	for _, redo := range []bool{false, true} {
		label := "Undo"
		if redo {
			label = "Redo"
		}
		if w.Tab == shell.TilesTab && w.tiles != nil {
			label = w.tiles.HistoryLabel(redo)
		}
		w.DrawHistoryButton(screen, w.historyBounds(redo), redo, w.canRestore(redo), label)
	}
}

func (w *workspace) drawToolbarHint(screen *ebiten.Image) {
	toolbar := w.SecondaryToolbar()
	cursor := w.DrawCursor(screen)
	if w.Dialog != shell.NoDialog {
		return
	}
	if cursor.In(w.Frame().Top) {
		for i, bounds := range shell.ActionRects(w.Size.X) {
			if cursor.In(bounds) {
				item := shell.Actions[i]
				hint := interaction.Shortcut(item.Action).Hint(item.Label)
				if hint != item.Label {
					theme.DrawToolbarHint(screen, w.Face.Source, ui.EditorToolbar{Toolbar: ui.Toolbar{Bounds: w.Frame().Top}}, cursor, hint)
				}
				return
			}
		}
	}
	if w.Tab == shell.TilesTab || !cursor.In(toolbar.Bounds) {
		return
	}
	hint := ""
	switch {
	case cursor.In(w.historyBounds(false)):
		hint = w.historyHint(false)
	case cursor.In(w.historyBounds(true)):
		hint = w.historyHint(true)
	default:
		switch w.Tab {
		case shell.PalettesTab:
			if !w.palettes.Browse {
				for i, label := range palettes.Tools {
					if cursor.In(toolbar.CenteredButton(i+2, len(palettes.Tools)+2)) {
						hint = label
					}
				}
			}
		case shell.SpritesTab, shell.EntitiesTab:
			l := w.actorLayout()
			local := cursor.Sub(w.ContentBounds().Min)
			if local.In(l.Toolbar.GridButton()) {
				hint = "Grid"
			}
			if w.Tab == shell.SpritesTab && local.In(animationSwitch(l)) {
				hint = actorview.AnimationView.Title
				if w.actors.AnimationMode {
					hint = actorview.SpriteView.Title
				}
			}
		case shell.MapTab:
			if w.Map.Room.Visual != nil && mapeditor.Workspace.RegionEnabled("workspace_toolbar") && cursor.In(mapeditor.Toolbar.ControlBounds(toolbar, "grid")) {
				hint = "Grid"
			}
		case shell.PlayTab:
			for i, r := range w.EmulatorBounds() {
				if cursor.In(r) {
					item, _ := w.EmulatorControl(shell.EmulatorToolbar.Items[i])
					hint = item.Label
					break
				}
			}
		}
	}
	theme.DrawToolbarHint(screen, w.Face.Source, toolbar, cursor, hint)
}

func (w *workspace) historyHint(redo bool) string {
	label := "Undo"
	if redo {
		label = "Redo"
	}
	if w.Tab == shell.PlayTab || w.Tab == shell.LogTab {
		return label
	}
	return view.HistoryHint(label, redo)
}
