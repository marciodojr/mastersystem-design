package editor

import (
	"image"
	"log/slog"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func (w *workspace) hasTextFocus() bool {
	return w.actorSearching() || (w.Tab == shell.SpritesTab && w.spriteSource.Picker().Filter.Open) || w.palettes.Search.Focused() || w.palettes.Field.Focused() || (w.Tab == shell.MapTab && w.Map.HasTextFocus()) ||
		(w.Tab == shell.EntitiesTab && w.actors.GraphicPicker.Open) ||
		((w.Tab == shell.SpritesTab || w.Tab == shell.EntitiesTab) && w.actors.Field != "") ||
		(w.Tab == shell.SoundTab && w.sound != nil && w.sound.HasTextFocus()) ||
		(w.Tab == shell.TilesTab && w.tiles != nil && w.tiles.HasTextFocus())
}

// A field may still belong to Sprites while a different tab saves the project.
func (w *workspace) pendingSpriteField() string {
	if w.Tab == shell.SpritesTab {
		return w.actors.Field
	}
	return w.actors.SuspendedSpriteDraft.Field
}

func (w *workspace) saveHint() string {
	if w.Tab == shell.EntitiesTab && w.actors.Field != "" {
		return "Press Enter to include the " + w.actors.Field + " or Esc to cancel"
	}
	field := w.pendingSpriteField()
	if field == "" {
		return ""
	}
	if w.Tab != shell.SpritesTab {
		hint := "Return to Sprites to confirm the " + field
		if w.hasProjectEdits() {
			hint = "Save confirmed changes only · " + hint
			if !w.hasTextFocus() {
				return interaction.Shortcut("project.save").Hint(hint)
			}
		}
		return hint
	}
	if w.hasProjectEdits() {
		return "Save confirmed changes only · Press Enter first to include the " + field
	}
	return "Press Enter to confirm the " + field + " before saving"
}

func (w *workspace) statusBar() ui.StatusBar {
	_, message, _ := strings.Cut(w.Logs.Latest.Text, "] ")
	if w.Logs.Latest.Footer != "" {
		message = w.Logs.Latest.Footer
	}
	status := ui.StatusBar{
		CompactMiddle: w.Logs.Latest.Footer != "" && w.Logs.Latest.Kind == ui.StatusSuccess,
		Context:       w.name, Message: message, Kind: w.Logs.Latest.Kind,
		Unsaved: w.hasProjectEdits(), ROMLoaded: w.play != nil,
	}
	if w.QueuedBuild != shell.NoBuild {
		status.Kind, status.Message = ui.StatusProgress, "Compiling ROM"
	}
	return status
}

func (w *workspace) runShellAction(item shell.Action) {
	switch item.Action {
	case "project.save":
		if w.hasProjectEdits() {
			w.reportSave()
		}
	case "project.open_folder":
		if w.desktop != nil {
			w.showHub("home")
		} else {
			w.chooseProjectFolder()
		}
	case "emulator.restart":
		if err := w.restart(); err != nil {
			w.Logs.Event(slog.LevelError, "EMU", "Restart failed", slog.String("error", err.Error()))
		}
	}
}

func (w *workspace) click(point image.Point) bool {
	return w.Click(point, w.selectTab, w.runShellAction, w.clickEmulatorToolbar)
}
