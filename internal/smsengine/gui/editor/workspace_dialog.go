package editor

import (
	"log/slog"
	"time"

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
	w.Map.CancelBrowser()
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
	// Cancel overlaps Open folder in the built-in browser. Guard the
	// initiating click even if the desktop picker starts and then fails.
	if w.Events.Left.Clicked {
		w.dismissClick.Start(time.Now(), w.Events.Cursor)
	}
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
			if w.hub != nil {
				w.useFolder(result.path)
			} else {
				w.ConfirmFolder(result.path)
			}
		} else if w.hub != nil && w.hub.page == "open" {
			w.welcomeBack()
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
	action, path := w.updateBrowser(w.folderBrowser, w.Events)
	if action == browserStay {
		return
	}
	w.folderBrowser = nil
	w.PointerClaimed = true
	if h := w.hub; h != nil {
		switch action {
		case browserSelect:
			w.useFolder(path)
		case browserTypePath:
			w.welcomePush("path")
			w.hub.name = path
			w.hub.field.Focus(path)
		default:
			if h.page == "open" {
				w.welcomeBack()
			}
		}
		return
	}
	switch action {
	case browserTypePath:
		w.Folder = path
		w.showDialog(shell.FolderDialog)
	case browserSelect:
		w.ConfirmFolder(path)
		// Loading can outlast the double-click interval. Guard the exposed
		// tile-set cards once the next view is ready to receive input.
		if w.Events.Left.Clicked {
			w.dismissClick.Start(time.Now(), w.Events.Cursor)
		}
	}
}
