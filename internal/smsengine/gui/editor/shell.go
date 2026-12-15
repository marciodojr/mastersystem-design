package editor

import (
	"image"
	"log/slog"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func (w *workspace) hasTextFocus() bool {
	return w.palettes.Search.Focused() || w.palettes.Field.Focused() || (w.Tab == shell.MapTab && w.Map.HasTextFocus()) ||
		(w.Tab == shell.EntitiesTab && w.actors.GraphicPicker.Open) ||
		((w.Tab == shell.SpritesTab || w.Tab == shell.EntitiesTab) && w.actors.Field != "") ||
		(w.Tab == shell.SoundTab && w.sound != nil && w.sound.HasTextFocus()) ||
		(w.Tab == shell.TilesTab && w.tiles != nil && w.tiles.HasTextFocus())
}

func (w *workspace) statusBar() ui.StatusBar {
	_, message, _ := strings.Cut(w.Logs.Latest.Text, "] ")
	if w.Logs.Latest.Footer != "" {
		message = w.Logs.Latest.Footer
	}
	status := ui.StatusBar{
		CompactMiddle: w.Logs.Latest.Footer != "" && w.Logs.Latest.Kind == ui.StatusSuccess,
		Context:       w.name, Message: message, Kind: w.Logs.Latest.Kind,
		Unsaved: w.hasUnsavedChanges(), ROMLoaded: w.play != nil,
	}
	if w.QueuedBuild != shell.NoBuild {
		status.Kind, status.Message = ui.StatusProgress, "Compiling ROM"
	}
	return status
}

func (w *workspace) runShellAction(item shell.Action) {
	switch item.Action {
	case "project.save":
		if w.hasUnsavedChanges() {
			w.reportSave()
		}
	case "project.open_folder":
		w.chooseProjectFolder()
	case "emulator.restart":
		if err := w.restart(); err != nil {
			w.Logs.Event(slog.LevelError, "EMU", "Restart failed", slog.String("error", err.Error()))
		}
	}
}

func (w *workspace) click(point image.Point) bool {
	return w.Click(point, w.selectTab, w.runShellAction, w.clickEmulatorToolbar)
}
