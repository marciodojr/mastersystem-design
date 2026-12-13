package smsengine

import (
	"image"
	"log/slog"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

type workspaceDialog int

const (
	noDialog workspaceDialog = iota
	folderDialog
	replaceDialog
	closeDialog
)

func (w *workspace) hasUnsavedChanges() bool {
	return w.editorHistory[palettesTab].Dirty() || w.roomsDirty() || w.actors.dirty || w.actors.field != "" ||
		w.tiles != nil && w.tiles.HasUnsavedChanges() ||
		w.sound != nil && w.sound.HasUnsavedChanges()
}

func (w *workspace) showDialog(kind workspaceDialog) {
	w.rooms.open = false
	w.room.placement.Cancel()
	if w.tab == tilesTab && w.tiles != nil {
		w.tiles.CancelGesture()
		w.editorHistory[w.tab].Finish(false)
	}
	w.dialog = kind
	if kind == folderDialog {
		w.folderField.Focus(w.folder)
	}
	w.stopSound()
	if w.tab == playTab && w.play != nil {
		if err := w.play.Update(false); err != nil {
			w.event(slog.LevelError, "EMU", "Playback could not pause", slog.String("error", err.Error()))
		}
	}
	w.logDragging, w.logScrollDragging, w.logFilterOpen = false, false, false
}

func (w *workspace) dialogLayout() ui.Dialog {
	return ui.LayoutDialog(w.size, workspaceDialogWidth, workspaceDialogBodyHeight)
}

func (w *workspace) updateDialog(cursor image.Point, clicked bool) error {
	switch w.dialogLayout().Action(cursor, clicked) {
	case ui.DialogCancel:
		if w.dialog == replaceDialog {
			w.dialog = folderDialog
			w.folderField.Focus(w.folder)
		} else {
			w.dialog = noDialog
		}
	case ui.DialogConfirm:
		switch w.dialog {
		case closeDialog:
			return ebiten.Termination
		case replaceDialog:
			w.openDialogFolder()
		case folderDialog:
			if strings.TrimSpace(w.folder) == "" {
				w.folderError = "Enter a project folder."
			} else if w.hasUnsavedChanges() {
				w.dialog = replaceDialog
			} else {
				w.openDialogFolder()
			}
		}
	default:
		if w.dialog == folderDialog {
			w.editFolderPath(cursor, clicked)
		}
	}
	return nil
}

func (w *workspace) folderBounds() image.Rectangle {
	field := w.dialogLayout().Body
	field.Max.Y = field.Min.Y + 36
	return field
}

func (w *workspace) editFolderPath(cursor image.Point, clicked bool) {
	if ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta) {
		if inpututil.IsKeyJustPressed(ebiten.KeyA) {
			w.folder, w.folderError = "", ""
			w.folderField.Focus("")
		}
		return
	}
	value, _ := w.folderField.Update(w.folderBounds(), cursor, clicked, w.folder, math.MaxInt, nil)
	if value != w.folder {
		w.folder, w.folderError = value, ""
	}
}

func (w *workspace) openDialogFolder() {
	if err := w.open(w.folder); err != nil {
		w.event(slog.LevelError, "PROJECT", "Project open failed", slog.String("error", err.Error()))
		w.dialog, w.folderError = folderDialog, err.Error()
		w.folderField.Focus(w.folder)
	}
}

func (w *workspace) drawDialog(screen *ebiten.Image) {
	if w.dialog == noDialog {
		return
	}
	dialog := w.dialogLayout()
	prompt := dialogPrompts[w.dialog]
	theme.DrawDialog(screen, w.face.Source, dialog, prompt.Title, prompt.Confirm)
	if w.dialog == folderDialog {
		field := w.folderBounds()
		theme.DrawTextInput(screen, w.face.Source, field, w.folderField, w.folder, folderPlaceholder, true)
		if w.folderError != "" {
			w.label(screen, w.short(w.folderError, field.Dx()), field.Min.X, field.Max.Y+6, theme.Warning)
		}
		return
	}
	w.label(screen, prompt.Message, dialog.Body.Min.X, dialog.Body.Min.Y, theme.Text)
}
