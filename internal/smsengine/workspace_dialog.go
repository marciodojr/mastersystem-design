package smsengine

import (
	"image"
	"log/slog"
	"strings"
	"unicode/utf8"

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
	return w.room.dirty || w.actors.dirty || w.actors.field != "" ||
		w.tiles != nil && w.tiles.HasUnsavedChanges() ||
		w.sound != nil && w.sound.HasUnsavedChanges()
}

func (w *workspace) showDialog(kind workspaceDialog) {
	w.dialog = kind
	w.stopSound()
	if w.tab == playTab && w.play != nil {
		if err := w.play.Update(false); err != nil {
			w.event(slog.LevelError, "EMU", "Playback could not pause", slog.String("error", err.Error()))
		}
	}
	w.logDragging, w.logScrollDragging, w.logFilterOpen = false, false, false
}

func (w *workspace) dialogLayout() ui.Dialog {
	return ui.LayoutDialog(w.size, 560, 68)
}

func (w *workspace) updateDialog(cursor image.Point, clicked bool) error {
	switch w.dialogLayout().Action(cursor, clicked) {
	case ui.DialogCancel:
		if w.dialog == replaceDialog {
			w.dialog = folderDialog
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
			w.editFolderPath()
		}
	}
	return nil
}

func (w *workspace) editFolderPath() {
	if ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta) {
		if inpututil.IsKeyJustPressed(ebiten.KeyA) {
			w.folder, w.folderError = "", ""
		}
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) && w.folder != "" {
		_, size := utf8.DecodeLastRuneInString(w.folder)
		w.folder, w.folderError = w.folder[:len(w.folder)-size], ""
	}
	if input := ebiten.AppendInputChars(nil); len(input) != 0 {
		w.folder += string(input)
		w.folderError = ""
	}
}

func (w *workspace) openDialogFolder() {
	if err := w.open(w.folder); err != nil {
		w.event(slog.LevelError, "PROJECT", "Project open failed", slog.String("error", err.Error()))
		w.dialog, w.folderError = folderDialog, err.Error()
	}
}

func (w *workspace) drawDialog(screen *ebiten.Image) {
	if w.dialog == noDialog {
		return
	}
	dialog := w.dialogLayout()
	if w.dialog == folderDialog {
		theme.DrawDialog(screen, w.face.Source, dialog, "Open folder", "Open")
		field := dialog.Body
		field.Max.Y = field.Min.Y + 36
		w.textBox(screen, field, w.folder)
		if w.folderError != "" {
			w.label(screen, w.short(w.folderError, field.Dx()), field.Min.X, field.Max.Y+6, theme.Warning)
		}
		return
	}
	action := "Close"
	if w.dialog == replaceDialog {
		action = "Open folder"
	}
	theme.DrawDialog(screen, w.face.Source, dialog, action+" and discard changes?", "Discard changes")
	w.label(screen, "The current project has unsaved edits.", dialog.Body.Min.X, dialog.Body.Min.Y, theme.Text)
}
