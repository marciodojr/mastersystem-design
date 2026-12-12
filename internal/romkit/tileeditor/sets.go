package tileeditor

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

type setNameEdit struct {
	field    ui.TextInput
	id       tile.SetID
	copyFrom tile.SetID
	name     string
}

// HasTextFocus reports whether the editor has reserved keyboard input.
func (editor *editor) HasTextFocus() bool {
	return editor.browser.focus || editor.generation.typing || editor.setName != nil || editor.removal != nil || editor.setLibrary.focus != noLibraryField
}

func (editor *editor) updateSetName() {
	edit := editor.setName
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		editor.setName = nil
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter):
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
		if firstNewSlot < len(editor.project.Tiles) {
			editor.selectedTile = firstNewSlot
			editor.resetArt()
			editor.tileFilter.Set = editor.project.SetForSlot(firstNewSlot).ID
			editor.showRoom = false
		}
		editor.report("Tile set "+action+": "+edit.name, false)
		editor.markDirty()
		editor.setName = nil
	default:
		if modifier() && inpututil.IsKeyJustPressed(ebiten.KeyA) {
			edit.name = ""
		}
		edit.name, _ = edit.field.Update(image.Rectangle{}, editor.cursor, false, edit.name, 96, nil)
	}
}
