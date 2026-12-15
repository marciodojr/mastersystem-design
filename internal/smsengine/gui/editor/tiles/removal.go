package tiles

import (
	"fmt"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
)

type tileRemoval struct {
	slots []int
	label string
}

func (editor *editor) confirmRemoval() {
	selected := editor.activeSet()
	slots := editor.project.AppendSetSlots(nil, selected.ID, len(editor.project.Tiles))
	removal := tileRemoval{slots: slots, label: fmt.Sprintf("set %q (%d tiles)", selected.Name, len(slots))}
	editor.cancelStroke()
	editor.removal = &removal
	prompt := removePrompt
	prompt.Message = strings.Replace(prompt.Message, "{selection}", removal.label, 1)
	editor.confirmDialog.Show(prompt)
	editor.report(interaction.ConfirmationHelp("{confirm} removes. {cancel} cancels. Check numeric ROM references for ")+removal.label+".", false)
}

// CancelRemoval dismisses a pending deletion when leaving Tiles.
func (editor *editor) CancelRemoval() {
	if editor.removal != nil {
		editor.removal = nil
		editor.confirmDialog.Open = false
		editor.report("Set removal canceled.", false)
	}
}

func (editor *editor) removeTiles(slots []int) error {
	plan, err := projectassets.PlanRemoval(editor.project, slots, editor.previewLayout)
	if err != nil {
		return err
	}
	if editor.remapTiles != nil {
		if err := editor.remapTiles(plan); err != nil {
			return err
		}
	}
	editor.project, editor.previewLayout = plan.Project, plan.Preview
	if selected, survives := plan.Slot(editor.selectedTile); survives {
		editor.selectedTile = selected
	} else {
		editor.selectedTile = min(editor.selectedTile, len(plan.Project.Tiles)-1)
	}
	editor.resetArt()
	editor.chooseSet(editor.project.SetForSlot(editor.selectedTile).ID)
	editor.markDirty()
	return nil
}
