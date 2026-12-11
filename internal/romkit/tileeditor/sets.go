package tileeditor

import (
	"unicode"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

type setNameEdit struct {
	id       tile.SetID
	copyFrom tile.SetID
	name     string
}

// HasTextFocus reports whether the editor has reserved keyboard input.
func (editor *editor) HasTextFocus() bool {
	return editor.setName != nil || editor.removal != nil || editor.setLibrary.focus != noLibraryField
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
			editor.tileFilter.Set = editor.project.SetForSlot(firstNewSlot).ID
			editor.showRoom = false
		}
		editor.report("Tile set "+action+": "+edit.name, false)
		editor.markDirty()
		editor.setName = nil
	default:
		editTileSetText(&edit.name)
	}
}

func editTileSetText(value *string) {
	switch {
	case (ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)) && inpututil.IsKeyJustPressed(ebiten.KeyA):
		*value = ""
	case inpututil.IsKeyJustPressed(ebiten.KeyBackspace) && *value != "":
		_, size := utf8.DecodeLastRuneInString(*value)
		*value = (*value)[:len(*value)-size]
	default:
		for _, char := range ebiten.AppendInputChars(nil) {
			if !unicode.IsControl(char) && utf8.RuneCountInString(*value) < 96 {
				*value += string(char)
			}
		}
	}
}
