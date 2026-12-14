package sound

import (
	"image"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

func TestEffectRemovalUsesSharedDialogActions(t *testing.T) {
	editor := editor{project: sound.Library{Effects: []sound.Effect{{Name: "First"}, {Name: "Second"}}}}
	editor.selectEffect(0)
	editor.removeEffect()
	if !editor.confirmDialog.Open {
		t.Fatal("effect removal did not open the shared dialog")
	}
	window := image.Pt(900, 700)
	dialog := ui.LayoutDialog(window, 560, 68)
	if editor.confirmDialog.Update(interaction.Input{}, window, dialog.Cancel.Min, true) != ui.DialogCancel {
		t.Fatal("Cancel button did not cancel effect removal")
	}
	editor.confirmRemove = false
	editor.removeEffect()
	if editor.confirmDialog.Update(interaction.Input{}, window, dialog.Confirm.Min, true) != ui.DialogConfirm {
		t.Fatal("Confirm button did not confirm effect removal")
	}
	editor.confirmRemove = true
	editor.confirmDialog.Open = false
	editor.removeEffect()
	if len(editor.project.Effects) != 1 || editor.project.Effects[0].Name != "Second" {
		t.Fatal("confirmed effect removal did not remove the selected effect")
	}
}
