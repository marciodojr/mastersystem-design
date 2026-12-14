package editor

import (
	"log/slog"

	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/history"
)

func (w *workspace) hasUnsavedChanges() bool {
	return w.History.Dirty(history.Palettes) || w.Map.RoomsDirty() || w.actors.Dirty || w.actors.Field != "" ||
		w.tiles != nil && w.tiles.HasUnsavedChanges() ||
		w.sound != nil && w.sound.HasUnsavedChanges()
}

func (w *workspace) showDialog(kind shell.Dialog) {
	w.Map.Rooms.Open = false
	w.Map.Room.Placement.Cancel()
	if w.Tab == shell.TilesTab && w.tiles != nil {
		w.tiles.CancelGesture()
		w.History.Cancel(w.historyKind())
	}
	w.Dialog = kind
	if kind == shell.FolderDialog {
		w.FolderField.Focus(w.Folder)
	}
	w.stopSound()
	if w.Tab == shell.PlayTab && w.play != nil {
		if err := w.play.Update(false); err != nil {
			w.Logs.Event(slog.LevelError, "EMU", "Playback could not pause", slog.String("error", err.Error()))
		}
	}
	w.Logs.Deactivate()
}
