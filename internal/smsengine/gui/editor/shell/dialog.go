package shell

import (
	"image"
	"log/slog"
	"math"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

type Dialog int

const (
	NoDialog Dialog = iota
	FolderDialog
	ReplaceDialog
	CloseDialog
	CloseImportDialog
	CloseBothDialog
	CancelImportDialog
)

func (d Dialog) Closing() bool {
	return d == CloseDialog || d == CloseImportDialog || d == CloseBothDialog
}

func (w *State) DialogLayout() ui.Dialog {
	dialog := ui.LayoutDialog(w.Size, workspaceDialogWidth, workspaceDialogBodyHeight)
	if w.Dialog == ReplaceDialog && w.returnToField {
		// Keep the entire previous Open target inert on a double-click.
		offset := image.Pt(0, dialog.Confirm.Dy()+ui.PanelPadding)
		dialog.Bounds = dialog.Bounds.Add(offset)
		dialog.Body = dialog.Body.Add(offset)
		dialog.Cancel = dialog.Cancel.Add(offset)
		dialog.Confirm = dialog.Confirm.Add(offset)
	}
	return dialog
}

func (w *State) UpdateDialog(cursor image.Point, clicked bool) error {
	switch w.DialogLayout().Action(w.Events, cursor, clicked) {
	case ui.DialogCancel:
		if w.Dialog == ReplaceDialog && w.returnToField {
			w.Dialog = FolderDialog
			w.FolderField.Focus(w.Folder)
		} else {
			w.Dialog = NoDialog
		}
	case ui.DialogConfirm:
		switch w.Dialog {
		case CloseDialog, CloseImportDialog, CloseBothDialog:
			return ebiten.Termination
		case CancelImportDialog:
			w.Dialog = NoDialog
			w.DiscardImport()
		case ReplaceDialog:
			w.openDialogFolder()
		case FolderDialog:
			w.ConfirmFolder(w.Folder)
		}
	default:
		if w.Dialog == FolderDialog {
			w.editFolderPath(cursor, clicked)
		}
	}
	return nil
}

// ConfirmFolder uses the same replacement guard for typed and picked paths.
func (w *State) ConfirmFolder(path string) {
	w.returnToField = w.Dialog == FolderDialog
	w.Folder = path
	if strings.TrimSpace(path) == "" {
		w.Dialog, w.FolderError = FolderDialog, "Enter a project folder."
	} else if w.HasUnsavedChanges() {
		w.Dialog = ReplaceDialog
	} else {
		w.openDialogFolder()
	}
}

// ConfirmingPickedFolder distinguishes a picker result from a typed path,
// which may intentionally name a directory that does not exist yet.
func (w *State) ConfirmingPickedFolder() bool {
	return w.Dialog == ReplaceDialog && !w.returnToField
}

func (w *State) FolderBounds() image.Rectangle {
	field := w.DialogLayout().Body
	field.Max.Y = field.Min.Y + 36
	return field
}

func (w *State) editFolderPath(cursor image.Point, clicked bool) {
	in := w.Events
	if w.FolderField.Focused() && !clicked {
		switch {
		case in.Pressed("text.copy"):
			first, last := w.FolderField.Selection()
			if first != last {
				if err := w.Clipboard.Copy(string([]rune(w.Folder)[first:last])); err != nil {
					w.FolderError = "Could not copy the selected path."
				}
			}
			return
		case in.Pressed("text.paste"):
			text := string(in.Text)
			if text == "" {
				var err error
				text, err = readClipboard()
				if err != nil {
					w.FolderError = "Could not read text from the clipboard."
					return
				}
			}
			text = strings.TrimRight(text, "\r\n")
			if text == "" || !utf8.ValidString(text) || strings.IndexFunc(text, unicode.IsControl) >= 0 {
				w.FolderError = "Paste a single folder path."
				return
			}
			in.Text = []rune(text)
		}
	}
	value, _ := ui.EditTextInput(w.Face.Source, &w.FolderField, in, w.FolderBounds(), cursor, clicked, w.Folder, math.MaxInt, nil)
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

func (w *State) DrawDialog(screen *ebiten.Image, generatorDraft bool) {
	if w.Dialog == NoDialog {
		return
	}
	dialog := w.DialogLayout()
	prompt := dialogPrompts[w.Dialog]
	if generatorDraft {
		switch w.Dialog {
		case CloseDialog, ReplaceDialog:
			prompt.Message = generatorMessage
		case CloseBothDialog:
			prompt.Message = generatorImportMessage
		}
	}
	theme.DrawDialog(screen, w.Face.Source, dialog, prompt.Title, prompt.Confirm)
	if w.Dialog.Closing() {
		ui.Hint(screen, dialog.Confirm, closeConfirmHint)
	}
	if w.Dialog == CancelImportDialog {
		ui.Hint(screen, dialog.Confirm, discardImportHint)
	}
	switch w.Dialog {
	case CloseImportDialog, CloseBothDialog, CancelImportDialog:
		ui.Hint(screen, dialog.Cancel, keepDraftHint)
	case FolderDialog, CloseDialog:
		ui.Hint(screen, dialog.Cancel, FolderCancelHint)
	}
	if w.Dialog == FolderDialog {
		ui.Hint(screen, dialog.Confirm, folderConfirmHint)
		field := w.FolderBounds()
		theme.DrawTextInput(screen, w.Face.Source, field, w.FolderField, w.Folder, folderPlaceholder, true)
		if w.FolderError != "" {
			ui.PlaceHintAbove(screen, field, dialog.Bounds)
			w.Label(screen, w.Short(w.FolderError, field.Dx()), field.Min.X, field.Max.Y+6, theme.Warning)
		}
		return
	}
	if w.Dialog == ReplaceDialog {
		ui.Hint(screen, dialog.Confirm, replaceConfirmHint)
		w.Label(screen, w.destinationLabel(dialog.Body.Dx()), dialog.Body.Min.X, dialog.Body.Min.Y+dialog.Body.Dy()/2, theme.Text)
		hint := FolderCancelHint
		if w.returnToField {
			hint = folderReturnPathHint
		}
		ui.Hint(screen, dialog.Cancel, hint)
	}
	w.Label(screen, prompt.Message, dialog.Body.Min.X, dialog.Body.Min.Y, theme.Text)
}

// destinationLabel keeps the chosen folder visible even under a long parent path.
func (w *State) destinationLabel(width int) string {
	path := strings.ReplaceAll(strings.ReplaceAll(w.Folder, "\n", "\\n"), "\r", "\\r")
	fits := func(label string) bool { size, _ := text.Measure(label, w.Face, 0); return size <= float64(width) }
	if fits(path) {
		return path
	}
	runes := []rune(path)
	start := sort.Search(len(runes), func(i int) bool { return fits("…" + string(runes[i:])) })
	return "…" + string(runes[start:])
}
