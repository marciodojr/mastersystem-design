package tiles

import (
	"image"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestRemovalConfirmationUsesSharedDialogActions(t *testing.T) {
	editor := editor{project: tile.NewProject(), size: image.Pt(900, 700)}
	if err := editor.project.CreateSet("Other"); err != nil {
		t.Fatal(err)
	}
	if err := editor.project.EnsureSheets(); err != nil {
		t.Fatal(err)
	}
	editor.chooseSet(2)
	editor.confirmRemoval()
	if !editor.confirmDialog.Open || editor.removal == nil {
		t.Fatal("tile removal did not open the shared dialog")
	}
	dialog := ui.LayoutDialog(editor.size, 560, 68)
	editor.cursor = dialog.Cancel.Min
	editor.confirmDialog.Open = true
	action := editor.confirmDialog.Update(interaction.Input{}, editor.size, editor.cursor, true)
	if action != ui.DialogCancel {
		t.Fatal("Cancel button did not cancel removal")
	}
	editor.CancelRemoval()
	if editor.removal != nil {
		t.Fatal("canceled removal remains pending")
	}
	editor.confirmRemoval()
	editor.cursor = dialog.Confirm.Min
	if editor.confirmDialog.Update(interaction.Input{}, editor.size, editor.cursor, true) != ui.DialogConfirm {
		t.Fatal("Confirm button did not confirm removal")
	}
	editor.confirmRemovalAccepted()
	if editor.removal != nil || len(editor.project.Tiles) != 1 {
		t.Fatal("confirmed removal did not remove the tile")
	}
}
