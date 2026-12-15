package tiles

import (
	"fmt"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
)

type tileRemoval struct {
	set   bool
	slots []int
	label string
}

func (editor *editor) confirmRemoval(set bool) {
	slot := editor.selectedTile
	if editor.sheet != nil && len(editor.sheet.layout.Stored) > 0 && !set {
		editor.report("Use Resize sheet to trim stored artwork.", true)
		return
	}
	removal := tileRemoval{set: set, slots: []int{slot}, label: fmt.Sprintf("tile %d", slot+1)}
	if set {
		selected := editor.activeSet()
		removal.slots = editor.project.AppendSetSlots(nil, selected.ID, len(editor.project.Tiles))
		removal.label = fmt.Sprintf("set %q (%d tiles)", selected.Name, len(removal.slots))
	}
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
		editor.report("Tile removal canceled.", false)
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
	editor.selectFilteredTile()
	editor.markDirty()
	return nil
}
