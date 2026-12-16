package view

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

var theme = ui.DefaultTheme()

const visibleTileSets = 8

// TileSetFilter selects local sets in an editor's tile browser.
type TileSetFilter struct {
	Set   tile.SetID
	Open  bool
	first int
}

func tileSetDropdown(toolbar ui.EditorToolbar) ui.Dropdown {
	return ui.NewDropdown(toolbar.ArtworkSelector())
}

func TileSetChoices(project tile.Project) []tile.TileSet {
	if project.Catalog != nil {
		return project.Catalog.Sets
	}
	return nil
}

// Captures reports whether a press belongs to the trigger or its open list.
func (filter TileSetFilter) Captures(cursor image.Point, toolbar ui.EditorToolbar) bool {
	return filter.Open || cursor.In(tileSetDropdown(toolbar).Trigger())
}

// Click toggles the dropdown or selects a choice. It reports a changed filter.
func (filter *TileSetFilter) Click(cursor image.Point, toolbar ui.EditorToolbar, project tile.Project) bool {
	return filter.ClickMenu(cursor, tileSetDropdown(toolbar), project)
}

// ClickMenu handles input for a set selector at custom bounds.
func (filter *TileSetFilter) ClickMenu(cursor image.Point, dropdown ui.Dropdown, project tile.Project) bool {
	if cursor.In(dropdown.Trigger()) {
		filter.Open = !filter.Open
		filter.first = 0
		return false
	}
	if !filter.Open {
		return false
	}
	filter.Open = false
	sets := TileSetChoices(project)
	row := dropdown.RowAt(cursor, dropdown.VisibleRows(min(visibleTileSets, len(sets)+1-filter.first)))
	if row < 0 {
		return false
	}
	choice := filter.first + row
	set := tile.SetID(0)
	if choice > 0 {
		set = sets[choice-1].ID
	}
	changed := filter.Set != set
	filter.Set = set
	return changed
}

// Scroll moves through the choices while the dropdown is open.
func (filter *TileSetFilter) Scroll(toolbar ui.EditorToolbar, cursor image.Point, project tile.Project, wheel float64) {
	filter.ScrollMenu(tileSetDropdown(toolbar), cursor, project, wheel)
}

// ScrollMenu scrolls set choices within a custom menu.
func (filter *TileSetFilter) ScrollMenu(dropdown ui.Dropdown, cursor image.Point, project tile.Project, wheel float64) {
	count := len(TileSetChoices(project)) + 1
	if filter.Open && dropdown.RowAt(cursor, dropdown.VisibleRows(min(visibleTileSets, count-filter.first))) >= 0 {
		filter.first = min(max(0, filter.first-int(wheel)), max(0, count-dropdown.VisibleRows(visibleTileSets)))
	}
}

// Draw renders a set selector using the same dropdown geometry as its input.
func (filter TileSetFilter) Draw(screen *ebiten.Image, face *text.GoTextFaceSource, toolbar ui.EditorToolbar, project tile.Project) {
	filter.DrawMenu(screen, face, tileSetDropdown(toolbar), project)
}

// DrawMenu renders the set selector at custom bounds.
func (filter TileSetFilter) DrawMenu(screen *ebiten.Image, face *text.GoTextFaceSource, dropdown ui.Dropdown, project tile.Project) {
	sets := TileSetChoices(project)
	caption := "All tile sets"
	for _, set := range sets {
		if set.ID == filter.Set {
			caption = set.Name
			break
		}
	}
	theme.DrawDropdown(screen, face, dropdown, caption, filter.Open)
	if !filter.Open {
		return
	}
	for row := range dropdown.VisibleRows(min(visibleTileSets, len(sets)+1-filter.first)) {
		index := filter.first + row
		name, id := "All tile sets", tile.SetID(0)
		if index > 0 {
			name, id = sets[index-1].Name, sets[index-1].ID
		}
		theme.DrawDropdownOption(screen, face, dropdown, row, name, filter.Set == id)
	}
}
