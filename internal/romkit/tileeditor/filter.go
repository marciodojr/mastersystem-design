package tileeditor

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

const visibleTileSets = 8

// TileSetFilter selects local sets in an editor's tile browser.
type TileSetFilter struct {
	Set   tile.SetID
	Open  bool
	first int
}

func tileSetDropdown(toolbar ui.EditorToolbar) ui.Dropdown {
	return ui.Dropdown{Trigger: toolbar.LeftField(394, 166), RowHeight: 28}
}

func tileSetChoices(project tile.Project) []tile.TileSet {
	if project.Catalog != nil {
		return project.Catalog.Sets
	}
	return nil
}

// Captures reports whether a press belongs to the trigger or its open list.
func (filter TileSetFilter) Captures(cursor image.Point, toolbar ui.EditorToolbar) bool {
	return filter.Open || cursor.In(tileSetDropdown(toolbar).Trigger)
}

// Click toggles the dropdown or selects a choice. It reports a changed filter.
func (filter *TileSetFilter) Click(cursor image.Point, toolbar ui.EditorToolbar, project tile.Project) bool {
	dropdown := tileSetDropdown(toolbar)
	if cursor.In(dropdown.Trigger) {
		filter.Open = !filter.Open
		filter.first = 0
		return false
	}
	if !filter.Open {
		return false
	}
	filter.Open = false
	sets := tileSetChoices(project)
	row := dropdown.RowAt(cursor, min(visibleTileSets, len(sets)+1-filter.first))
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
	count := len(tileSetChoices(project)) + 1
	dropdown := tileSetDropdown(toolbar)
	if filter.Open && dropdown.RowAt(cursor, min(visibleTileSets, count-filter.first)) >= 0 {
		filter.first = min(max(0, filter.first-int(wheel)), max(0, count-visibleTileSets))
	}
}

// Draw renders a set selector using the same dropdown geometry as its input.
func (filter TileSetFilter) Draw(screen *ebiten.Image, face *text.GoTextFaceSource, toolbar ui.EditorToolbar, project tile.Project) {
	dropdown := tileSetDropdown(toolbar)
	sets := tileSetChoices(project)
	caption := "All tiles"
	for _, set := range sets {
		if set.ID == filter.Set {
			caption = set.Name
			break
		}
	}
	// Confine long names to the label region of the trigger.
	theme.DrawDropdown(screen, face, dropdown, "", filter.Open)
	labelBounds := dropdown.Trigger.Inset(1)
	labelBounds.Max.X -= 28
	ui.DrawButtonLabel(screen.SubImage(labelBounds).(*ebiten.Image), face, caption,
		dropdown.Trigger.Min.Add(image.Pt(ui.ButtonPadding, 11)), theme.Text)
	if !filter.Open {
		return
	}
	for row := range min(visibleTileSets, len(sets)+1-filter.first) {
		index := filter.first + row
		name, id := "All tiles", tile.SetID(0)
		if index > 0 {
			name, id = sets[index-1].Name, sets[index-1].ID
		}
		bounds := dropdown.Row(row)
		theme.DrawButton(screen.SubImage(bounds).(*ebiten.Image), face, bounds, name, filter.Set == id)
	}
}
