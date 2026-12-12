package tileeditor

import (
	"fmt"
	"strings"
)

type tileRemoval struct {
	set   bool
	slots []int
	label string
}

func (editor *editor) confirmRemoval(set bool) {
	slot := editor.selectedTile
	removal := tileRemoval{set: set, slots: []int{slot}, label: fmt.Sprintf("tile %d", slot+1)}
	if set {
		selected := editor.project.SetForSlot(slot)
		removal.slots = editor.project.AppendSetSlots(nil, selected.ID, len(editor.project.Tiles))
		removal.label = fmt.Sprintf("set %q (%d tiles)", selected.Name, len(removal.slots))
	}
	editor.painting = false
	editor.removal = &removal
	prompt := removePrompt
	prompt.Message = strings.Replace(prompt.Message, "{selection}", removal.label, 1)
	editor.confirmDialog.Show(prompt)
	editor.report("Enter removes. Esc cancels. Check numeric ROM references for "+removal.label+".", false)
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
	project, remap, err := editor.project.WithoutSlots(slots)
	if err != nil {
		return err
	}
	for row, cells := range editor.previewLayout {
		for column, index := range cells {
			next, survives := remap.Slot(index)
			if !survives || !editor.embedded && next != index {
				return fmt.Errorf("room preview row %d, column %d uses affected tile %d", row+1, column+1, index+1)
			}
		}
	}
	if editor.remapTiles != nil {
		if err := editor.remapTiles(remap, len(project.Tiles)); err != nil {
			return err
		}
	}
	for _, cells := range editor.previewLayout {
		for column, index := range cells {
			cells[column], _ = remap.Slot(index)
		}
	}
	if selected, survives := remap.Slot(editor.selectedTile); survives {
		editor.selectedTile = selected
	} else {
		editor.selectedTile = min(editor.selectedTile, len(project.Tiles)-1)
	}
	editor.project = project
	editor.resetArt()
	editor.selectFilteredTile()
	editor.markDirty()
	return nil
}
