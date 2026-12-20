package tiles

import (
	"errors"
	"fmt"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

type tileRemoval struct {
	slots []int
	label string
}

func (editor *editor) confirmRemoval() {
	selected := editor.activeSet()
	slots := editor.project.AppendSetSlots(nil, selected.ID, len(editor.project.Tiles))
	label := fmt.Sprintf("%q", selected.Name)
	if sheet, ok := editor.project.SheetFor(selected.ID); ok {
		label += fmt.Sprintf(" (%d × %d tiles)", sheet.Columns, sheet.Rows)
	}
	removal := tileRemoval{slots: slots, label: label}
	editor.cancelStroke()
	editor.removal = &removal
	prompt := removePrompt
	prompt.Message = strings.Replace(prompt.Message, "{selection}", removal.label, 1)
	if len(slots) > 0 {
		prompt.Message += " " + tileLabels["removal_warning"]
	}
	editor.confirmDialog.ShowWrapped(prompt, editor.face, editor.size)
	editor.report(removal.label+interaction.ConfirmationHelp(" · {confirm} removes · {cancel} cancels"), false)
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
	plan, err := projectassets.PlanRemoval(editor.project, slots)
	if errors.Is(err, tile.ErrLastTileSlot) {
		return errors.New(tileLabels["last_tile_slot"])
	}
	if err != nil {
		return err
	}
	if editor.remapTiles != nil {
		if err := editor.remapTiles(plan); err != nil {
			return err
		}
	}
	editor.project = plan.Project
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
