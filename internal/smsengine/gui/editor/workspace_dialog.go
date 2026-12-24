package editor

import (
	"log/slog"

	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/history"
)

func (w *workspace) hasProjectEdits() bool {
	return w.History.Dirty(history.Palettes) || w.Map.RoomsDirty() || w.actors.Dirty ||
		w.tiles != nil && w.tiles.HasProjectEdits() ||
		w.sound != nil && w.sound.HasProjectEdits()
}

// Protect unfinished fields on close or replacement even before Save is enabled.
func (w *workspace) hasUnsavedChanges() bool {
	return w.hasProjectEdits() || w.actors.Field != "" || w.actors.SuspendedSpriteDraft.Field != "" ||
		w.tiles != nil && w.tiles.HasUnsavedChanges() ||
		w.sound != nil && w.sound.HasUnsavedChanges()
}

func (w *workspace) showDialog(kind shell.Dialog) {
	w.Map.Rooms.Open = false
	w.Map.Room.Placement.Cancel()
	w.cancelActorNavigation()
	if w.Tab == shell.TilesTab && w.tiles != nil {
		w.tiles.CancelGesture()
		if a := w.importer; a != nil {
			a.erasing = nil
		}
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

func (w *workspace) chooseProjectFolder() {
	w.Folder, w.FolderError = w.project.Root, ""
	w.folderPicker = startDesktopPicker(w.Folder, "Open folder", "--directory")
	if w.folderPicker == nil {
		w.startFolderBrowser()
		return
	}
	// Suspend gestures and playback while the desktop owns the input.
	w.showDialog(shell.NoDialog)
}

func (w *workspace) cancelFolderPicker() {
	if w.folderPicker != nil {
		w.folderPicker.cancel()
		w.folderPicker = nil
	}
}

func (w *workspace) pollFolderPicker() {
	select {
	case result := <-w.folderPicker.done:
		w.cancelFolderPicker()
		w.PointerClaimed = true
		if result.err != nil {
			w.startFolderBrowser()
		} else if result.path != "" {
			w.ConfirmFolder(result.path)
		}
	default:
	}
}

func (w *workspace) startFolderBrowser() {
	w.showDialog(shell.NoDialog)
	w.folderBrowser = &fileBrowser{directoriesOnly: true}
	w.folderBrowser.browse(w.Folder)
}

func (w *workspace) updateFolderBrowser() {
	action, path := w.folderBrowser.update(w.Events, layoutBrowser(w.Size))
	if action == browserStay {
		return
	}
	w.folderBrowser = nil
	w.PointerClaimed = true
	switch action {
	case browserTypePath:
		w.Folder = path
		w.showDialog(shell.FolderDialog)
	case browserSelect:
		w.ConfirmFolder(path)
	}
}
