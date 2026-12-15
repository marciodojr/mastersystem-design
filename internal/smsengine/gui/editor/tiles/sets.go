package tiles

import (
	"image"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

type setNameEdit struct {
	blank    bool
	field    interaction.TextInput
	id       tile.SetID
	copyFrom tile.SetID
	name     string
}

// HasTextFocus reports whether the editor has reserved keyboard input.
func (editor *editor) HasTextFocus() bool {
	return editor.arrangement != nil || editor.confirmDialog.Open || editor.browser.focus || editor.generation.typing || editor.setName != nil || editor.removal != nil || editor.setLibrary.focus != noLibraryField
}

func (editor *editor) updateSetName() {
	edit := editor.setName
	switch {
	case editor.Events.Pressed("cancel"):
		editor.setName = nil
	case editor.Events.Pressed("confirm"):
		if edit.blank {
			p := editor.project.Clone()
			if _, err := p.SizeSheet(0, edit.name, 1, 1, 0); err != nil {
				editor.report(err.Error(), true)
				return
			}
			editor.sizing = true
			editor.sheetName = edit.name
			editor.arrangement = &tile.Sheet{Columns: 8, Rows: 8}
			editor.setName = nil
			return
		}
		firstNewSlot := len(editor.project.Tiles)
		var err error
		var action string
		switch {
		case edit.copyFrom != 0:
			err = editor.project.DuplicateSet(edit.copyFrom, edit.name)
			action = "duplicated"
		case edit.id != 0:
			err = editor.project.RenameSet(edit.id, edit.name)
			action = "renamed"
		default:
			err = editor.project.CreateSet(edit.name)
			action = "created"
		}
		if err != nil {
			editor.report(err.Error(), true)
			return
		}
		if edit.copyFrom != 0 && firstNewSlot == len(editor.project.Tiles) {
			sets := editor.project.Catalog.Sets
			editor.tileFilter.Set = sets[len(sets)-1].ID
			editor.openSheet(editor.tileFilter.Set)
		} else if firstNewSlot < len(editor.project.Tiles) {
			editor.selectedTile = firstNewSlot
			editor.resetArt()
			editor.tileFilter.Set = editor.project.SetForSlot(firstNewSlot).ID
			editor.showRoom = false
		}
		editor.report("Tile set "+action+": "+edit.name, false)
		editor.markDirty()
		editor.setName = nil
	default:
		if editor.Events.Pressed("text.select_all") {
			edit.name = ""
		}
		edit.name, _ = edit.field.Update(editor.Events, image.Rectangle{}, editor.cursor, false, edit.name, 96, nil)
	}
}
