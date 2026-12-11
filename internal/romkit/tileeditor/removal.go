package tileeditor

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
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
	editor.painting, editor.zoomDragging = false, false
	editor.removal = &removal
	editor.report("Enter removes. Esc cancels. Check numeric ROM references for "+removal.label+".", false)
}

// CancelRemoval dismisses a pending deletion when leaving Tiles.
func (editor *editor) CancelRemoval() {
	if editor.removal != nil {
		editor.removal = nil
		editor.report("Tile removal canceled.", false)
	}
}

func (editor *editor) updateRemoval() {
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape), inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft):
		editor.CancelRemoval()
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter), inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter):
		removal := editor.removal
		editor.removal = nil
		if err := editor.removeTiles(removal.slots); err != nil {
			editor.report(err.Error(), true)
			return
		}
		editor.report("Removed "+removal.label+".", false)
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
	editor.selectFilteredTile()
	editor.markDirty()
	return nil
}
