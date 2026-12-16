package tiles

import (
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

type setNameEdit struct {
	groupAction string
	groupID     uint64
	field       interaction.TextInput
	id          tile.SetID
	copyFrom    tile.SetID
	name        string
}

// HasTextFocus reports whether the editor has reserved keyboard input.
func (editor *editor) HasTextFocus() bool {
	return editor.arrangement != nil || editor.confirmDialog.Open || editor.browser.sheets.search.Focused() || editor.generation.typing || editor.setName != nil || editor.removal != nil || editor.setLibrary.focus != noLibraryField
}

func (editor *editor) updateSetName() {
	edit := editor.setName
	switch {
	case editor.Events.Pressed("cancel"):
		editor.setName = nil
	case editor.Events.Pressed("confirm"):
		if edit.groupAction != "" {
			editor.acceptGroupName(edit)
			return
		}
		if edit.id == 0 && edit.copyFrom == 0 {
			p := editor.project.Clone()
			if _, err := p.SizeSheet(0, edit.name, 1, 1, 0); err != nil {
				editor.report(err.Error(), true)
				return
			}
			editor.sheetName = edit.name
			editor.arrangement = &tile.Sheet{Columns: 8, Rows: 8}
			editor.setName = nil
			return
		}
		var err error
		var action string
		switch {
		case edit.copyFrom != 0:
			err = editor.project.DuplicateSet(edit.copyFrom, edit.name)
			action = "duplicated"
		default:
			err = editor.project.RenameSet(edit.id, edit.name)
			action = "renamed"
		}
		if err != nil {
			editor.report(err.Error(), true)
			return
		}
		if edit.copyFrom != 0 {
			sets := editor.project.Catalog.Sets
			editor.chooseSet(sets[len(sets)-1].ID)
		}
		editor.report("Tile set "+action+": "+edit.name, false)
		editor.markDirty()
		editor.setName = nil
	default:
		bounds := editor.layout().nameField()
		edit.name, _ = ui.EditTextInput(editor.face, &edit.field, editor.Events, bounds, editor.cursor, editor.Events.Left.Clicked && editor.cursor.In(bounds), edit.name, 96, nil)
	}
}
