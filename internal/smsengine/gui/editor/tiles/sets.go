package tiles

import (
	"fmt"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

const setNameLimit = 96

type setNameEdit struct {
	rejected    bool
	groupAction string
	groupID     uint64
	field       interaction.TextInput
	id          tile.SetID
	copyFrom    tile.SetID
	name        string
}

// HasTextFocus reports whether the editor has reserved keyboard input.
func (editor *editor) HasTextFocus() bool {
	return editor.arrangement != nil || editor.confirmDialog.Open || editor.browser.sheets.search.Focused() || editor.groups.search.Focused() || editor.generation.typing || editor.setName != nil || editor.removal != nil || editor.setLibrary.focus != noLibraryField
}

func (editor *editor) updateSetName() {
	edit := editor.setName
	switch {
	case editor.Events.Pressed("cancel"):
		switch edit.groupAction {
		case "":
			if edit.copyFrom != 0 {
				editor.report(tileLabels["duplicate_cancelled"], false)
			} else if edit.id != 0 {
				editor.report(tileLabels["rename_cancelled"], false)
			}
		case "renameGroup":
			editor.report(tileLabels["group_rename_cancel"], false)
		case "newGroup":
			editor.report(tileLabels["group_cancel"], false)
		}
		editor.setName = nil
	case editor.Events.Pressed("confirm"):
		if edit.groupAction != "" {
			editor.acceptGroupName(edit)
			return
		}
		if edit.copyFrom != 0 {
			if err := editor.project.DuplicateSet(edit.copyFrom, edit.name); err != nil {
				_, nameErr := editor.project.Catalog.ValidateSetName(edit.name, 0)
				edit.rejected = nameErr != nil
				editor.report(err.Error(), true)
				return
			}
			sets := editor.project.Catalog.Sets
			duplicate := sets[len(sets)-1]
			editor.chooseSet(duplicate.ID)
			editor.report(fmt.Sprintf(tileLabels["duplicate_success"], duplicate.Name), false)
		} else {
			previous := editor.activeSet().Name
			if err := editor.project.RenameSet(edit.id, edit.name); err != nil {
				edit.rejected = true
				editor.report(err.Error(), true)
				return
			}
			stored := editor.activeSet().Name
			if stored == previous {
				editor.setName = nil
				editor.report(tileLabels["rename_unchanged"], false)
				return
			}
			editor.report(fmt.Sprintf(tileLabels["rename_success"], stored), false)
		}
		editor.markDirty()
		editor.setName = nil
	default:
		bounds := editor.layout().nameField()
		previous := edit.name
		edit.name, _ = ui.EditTextInput(editor.face, &edit.field, editor.Events, bounds, editor.cursor, editor.Events.Left.Clicked && editor.cursor.In(bounds), edit.name, setNameLimit, nil)
		if edit.rejected && edit.name != previous {
			if _, err := editor.project.Catalog.ValidateSetName(edit.name, edit.id); err != nil {
				if editor.status != err.Error() {
					editor.report(err.Error(), true)
				}
			} else if editor.failed {
				editor.report(tileLabels["rename_valid"], false)
			}
		}
	}
}
