package shell

import (
	"image"
	"log/slog"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

type Dialog int

const (
	NoDialog Dialog = iota
	FolderDialog
	ReplaceDialog
	CloseDialog
)

func (w *State) DialogLayout() ui.Dialog {
	return ui.LayoutDialog(w.Size, workspaceDialogWidth, workspaceDialogBodyHeight)
}

func (w *State) UpdateDialog(cursor image.Point, clicked bool) error {
	switch w.DialogLayout().Action(cursor, clicked) {
	case ui.DialogCancel:
		if w.Dialog == ReplaceDialog {
			w.Dialog = FolderDialog
			w.FolderField.Focus(w.Folder)
		} else {
			w.Dialog = NoDialog
		}
	case ui.DialogConfirm:
		switch w.Dialog {
		case CloseDialog:
			return ebiten.Termination
		case ReplaceDialog:
			w.openDialogFolder()
		case FolderDialog:
			if strings.TrimSpace(w.Folder) == "" {
				w.FolderError = "Enter a project folder."
			} else if w.HasUnsavedChanges() {
				w.Dialog = ReplaceDialog
			} else {
				w.openDialogFolder()
			}
		}
	default:
		if w.Dialog == FolderDialog {
			w.editFolderPath(cursor, clicked)
		}
	}
	return nil
}

func (w *State) FolderBounds() image.Rectangle {
	field := w.DialogLayout().Body
	field.Max.Y = field.Min.Y + 36
	return field
}

func (w *State) editFolderPath(cursor image.Point, clicked bool) {
	if ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta) {
		if inpututil.IsKeyJustPressed(ebiten.KeyA) {
			w.Folder, w.FolderError = "", ""
			w.FolderField.Focus("")
		}
		return
	}
	value, _ := w.FolderField.Update(w.FolderBounds(), cursor, clicked, w.Folder, math.MaxInt, nil)
	if value != w.Folder {
		w.Folder, w.FolderError = value, ""
	}
}

func (w *State) openDialogFolder() {
	if err := w.Open(w.Folder); err != nil {
		w.Event(slog.LevelError, "PROJECT", "Project open failed", slog.String("error", err.Error()))
		w.Dialog, w.FolderError = FolderDialog, err.Error()
		w.FolderField.Focus(w.Folder)
	}
}

func (w *State) DrawDialog(screen *ebiten.Image) {
	if w.Dialog == NoDialog {
		return
	}
	dialog := w.DialogLayout()
	prompt := dialogPrompts[w.Dialog]
	theme.DrawDialog(screen, w.Face.Source, dialog, prompt.Title, prompt.Confirm)
	if w.Dialog == FolderDialog {
		field := w.FolderBounds()
		theme.DrawTextInput(screen, w.Face.Source, field, w.FolderField, w.Folder, folderPlaceholder, true)
		if w.FolderError != "" {
			w.Label(screen, w.Short(w.FolderError, field.Dx()), field.Min.X, field.Max.Y+6, theme.Warning)
		}
		return
	}
	w.Label(screen, prompt.Message, dialog.Body.Min.X, dialog.Body.Min.Y, theme.Text)
}
