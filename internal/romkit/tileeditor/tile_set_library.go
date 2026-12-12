package tileeditor

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

type libraryField uint8

const (
	noLibraryField libraryField = iota
	librarySearch
	libraryName
)

type tileSetLibraryPanel struct {
	open, publish bool
	focus         libraryField
	query, name   string
	entries       []assetlibrary.Entry
	matches       []assetlibrary.Entry
	entry         assetlibrary.Entry
	local         tile.SetID
	preview       tile.Project
	listStart     int
	previewY      int
	previewZoom   int
}

func (editor *editor) openTileSetLibrary() {
	editor.closeGeneration()
	panel := &editor.setLibrary
	panel.open = true
	if panel.publish {
		editor.refreshLocalTileSet()
	} else {
		editor.refreshTileSets()
	}
}

func (editor *editor) refreshTileSets() {
	entries, err := editor.tileSets.TileSets()
	if err != nil {
		editor.report("Read Tile Set library failed: "+err.Error(), true)
		return
	}
	panel := &editor.setLibrary
	start := panel.listStart
	panel.entries = entries
	panel.search()
	panel.listStart = start
}

func (editor *editor) refreshLocalTileSet() {
	panel := &editor.setLibrary
	sets := tileSetChoices(editor.project)
	if slices.ContainsFunc(sets, func(set tile.TileSet) bool { return set.ID == panel.local }) {
		panel.preview = editor.project.CopySet(panel.local)
		return
	}
	editor.selectLocalTileSet(editor.project.SetForSlot(editor.selectedTile))
}

func (panel *tileSetLibraryPanel) zoomStep() int {
	if panel.previewZoom == 0 {
		return ui.ZoomSteps
	}
	return panel.previewZoom
}

func (panel *tileSetLibraryPanel) search() {
	query := strings.ToLower(strings.TrimSpace(panel.query))
	panel.matches = panel.matches[:0]
	panel.listStart = 0
	selected := false
	for _, entry := range panel.entries {
		if strings.Contains(strings.ToLower(entry.Name), query) {
			panel.matches = append(panel.matches, entry)
			selected = selected || entry.ID == panel.entry.ID
		}
	}
	if !selected {
		panel.entry, panel.preview, panel.name = assetlibrary.Entry{}, tile.Project{}, ""
	}
}

func (editor *editor) selectLibraryTileSet(entry assetlibrary.Entry) {
	panel := &editor.setLibrary
	project, err := editor.tileSets.LoadTileSet(entry)
	if err != nil {
		panel.entry, panel.preview, panel.name = assetlibrary.Entry{}, tile.Project{}, ""
		editor.report("Read Tile Set failed: "+err.Error(), true)
		return
	}
	panel.entry, panel.preview, panel.name, panel.previewY = entry, project, entry.Name, 0
	editor.report("", false)
}

func (editor *editor) selectLocalTileSet(set tile.TileSet) {
	panel := &editor.setLibrary
	panel.local, panel.preview, panel.name, panel.previewY = set.ID, editor.project.CopySet(set.ID), set.Name, 0
	editor.report("", false)
}

func (editor *editor) importLibraryTileSet(name string, entry assetlibrary.Entry, project tile.Project) error {
	limit := tile.MaxTiles
	if editor.tileLimit != nil {
		limit = editor.tileLimit()
	}
	first := len(editor.project.Tiles)
	if first+len(project.Tiles) > limit {
		return fmt.Errorf("import would exceed the workspace's %d tile slots", limit)
	}
	if err := editor.project.ImportSet(name, entry.ID, project); err != nil {
		return err
	}
	editor.selectedTile = first
	editor.tileFilter = TileSetFilter{Set: editor.project.SetForSlot(first).ID}
	editor.showRoom = false
	editor.setLibrary.open = false
	editor.markDirty()
	return nil
}

func (editor *editor) updateTileSetLibrary(layout editorLayout) {
	panel := &editor.setLibrary
	bounds := tileSetLibraryBounds(layout)
	sets := tileSetChoices(editor.project)
	count := len(panel.matches)
	if panel.publish {
		count = len(sets)
	}
	visible := bounds.list.Dy() / libraryRowHeight
	panel.listStart = min(panel.listStart, max(0, count-visible))
	_, wheel := ebiten.Wheel()
	if editor.cursor.In(bounds.list) {
		panel.listStart = min(max(0, count-visible), max(0, panel.listStart-int(wheel)))
	}
	if editor.cursor.In(bounds.preview) && len(panel.preview.Tiles) > 0 {
		_, y, zoom := ui.CanvasWheel()
		panel.previewY -= int(y * 40)
		if zoom != 0 {
			panel.previewZoom = ui.ZoomByWheel(panel.zoomStep(), zoom)
		}
	}
	if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			panel.focus = noLibraryField
		}
		switch panel.focus {
		case librarySearch:
			before := panel.query
			editTileSetText(&panel.query)
			if before != panel.query {
				panel.search()
			}
		case libraryName:
			editTileSetText(&panel.name)
		}
		return
	}

	panel.focus = noLibraryField
	cursor := editor.cursor
	switch {
	case cursor.In(bounds.operation(0)):
		if panel.publish {
			*panel = tileSetLibraryPanel{open: true, previewZoom: panel.previewZoom}
			editor.refreshTileSets()
		}
	case cursor.In(bounds.operation(1)):
		if !panel.publish {
			panel.publish, panel.listStart = true, 0
			editor.selectLocalTileSet(editor.project.SetForSlot(editor.selectedTile))
			for index, set := range sets {
				if set.ID == panel.local {
					panel.listStart = max(0, index-visible+1)
					break
				}
			}
		}
	case !panel.publish && cursor.In(bounds.search):
		panel.focus = librarySearch
	case len(panel.preview.Tiles) > 0 && cursor.In(bounds.name):
		panel.focus = libraryName
	case len(panel.preview.Tiles) > 0 && cursor.In(bounds.apply):
		name := strings.TrimSpace(panel.name)
		if panel.publish {
			if err := editor.tileSets.PublishTileSet(name, panel.preview); err != nil {
				editor.report("Publish failed: "+err.Error(), true)
				return
			}
			editor.report("Published "+name, false)
		} else {
			if err := editor.importLibraryTileSet(name, panel.entry, panel.preview); err != nil {
				editor.report("Import failed: "+err.Error(), true)
				return
			}
			editor.report("Imported "+name+". Save to keep the local set.", false)
		}
	case cursor.In(bounds.list):
		index := panel.listStart + (cursor.Y-bounds.list.Min.Y)/libraryRowHeight
		if index < min(count, panel.listStart+visible) {
			if panel.publish {
				editor.selectLocalTileSet(sets[index])
			} else {
				editor.selectLibraryTileSet(panel.matches[index])
			}
		}

	}
}

const libraryRowHeight = 30

type tileSetLibraryLayout struct {
	inspector, canvas, preview, search, list, name, apply image.Rectangle
}

func tileSetLibraryBounds(layout editorLayout) tileSetLibraryLayout {
	inspector, canvas := layout.inspector, layout.canvas
	inner := inspector.Inset(ui.PanelPadding)
	return tileSetLibraryLayout{
		inspector: inspector, canvas: canvas,
		preview: box(canvas.Min.X+12, canvas.Min.Y+44, canvas.Dx()-24, canvas.Dy()-56),
		search:  box(inner.Min.X, inner.Min.Y+42, inner.Dx(), 30),
		list:    image.Rect(inner.Min.X, inner.Min.Y+80, inner.Max.X, inner.Max.Y-92),
		name:    box(inner.Min.X, inner.Max.Y-66, inner.Dx(), 30),
		apply:   box(inner.Min.X, inner.Max.Y-30, inner.Dx(), 30),
	}
}

func (layout tileSetLibraryLayout) operation(index int) image.Rectangle {
	return ui.PanelButtonBounds(layout.inspector, ui.PanelPadding, index, 2, ui.PanelButtonHeight)
}

func (editor *editor) drawLibraryInspector(screen *ebiten.Image, layout editorLayout) {
	panel := &editor.setLibrary
	bounds := tileSetLibraryBounds(layout)
	for index, caption := range []string{"Browse", "Publish"} {
		editor.button(screen, bounds.operation(index), caption, index == 0 && !panel.publish || index == 1 && panel.publish)
	}
	action := "Import set"
	count := len(panel.matches)
	sets := tileSetChoices(editor.project)
	if panel.publish {
		count, action = len(sets), "Publish set"
		editor.label(screen, "Local Tile Sets", bounds.search.Min.X, bounds.search.Min.Y+5, ui.CompactFontSize, theme.SecondaryText)
	} else {
		editor.drawLibraryField(screen, bounds.search, panel.query, "Search Tile Sets", panel.focus == librarySearch)
	}
	visible := bounds.list.Dy() / libraryRowHeight
	start := min(panel.listStart, max(0, count-visible))
	for index := start; index < min(count, start+visible); index++ {
		var name string
		var selected bool
		if panel.publish {
			name, selected = sets[index].Name, sets[index].ID == panel.local
		} else {
			name, selected = panel.matches[index].Name, panel.matches[index].ID == panel.entry.ID
		}
		row := box(bounds.list.Min.X, bounds.list.Min.Y+(index-start)*libraryRowHeight, bounds.list.Dx(), libraryRowHeight-2)
		editor.button(screen.SubImage(row).(*ebiten.Image), row, name, selected)
	}
	if count == 0 {
		editor.label(screen, "No matching Tile Sets.", bounds.list.Min.X, bounds.list.Min.Y+6, ui.CompactFontSize, theme.SecondaryText)
	}
	if len(panel.preview.Tiles) == 0 {
		return
	}
	nameLabel := "Import name"
	if panel.publish {
		nameLabel = "Publication name"
	}
	editor.label(screen, nameLabel, bounds.name.Min.X, bounds.name.Min.Y-20, ui.CompactFontSize, theme.SecondaryText)
	editor.drawLibraryField(screen, bounds.name, panel.name, nameLabel, panel.focus == libraryName)
	editor.button(screen, bounds.apply, action, true)
}

func (editor *editor) drawLibraryPreview(screen *ebiten.Image, layout editorLayout) {
	panel := &editor.setLibrary
	if len(panel.preview.Tiles) == 0 {
		return
	}
	bounds := tileSetLibraryBounds(layout)
	caption := panel.entry.Name
	if panel.publish {
		sets := tileSetChoices(editor.project)
		if index := slices.IndexFunc(sets, func(set tile.TileSet) bool { return set.ID == panel.local }); index >= 0 {
			caption = sets[index].Name
		}
	}
	header := image.Rect(bounds.preview.Min.X, bounds.canvas.Min.Y+10, bounds.preview.Max.X, bounds.preview.Min.Y)
	editor.label(screen.SubImage(header).(*ebiten.Image), fmt.Sprintf("%s · %d tiles", caption, len(panel.preview.Tiles)), header.Min.X, header.Min.Y, ui.BodyFontSize, theme.Text)
	editor.drawTileSetPreview(screen, bounds.preview)
}

func (editor *editor) drawLibraryField(screen *ebiten.Image, bounds image.Rectangle, value, placeholder string, focused bool) {
	fill, foreground := theme.Control, theme.Text
	if focused {
		fill = theme.Accent
		value += "▏"
	} else if value == "" {
		value, foreground = placeholder, theme.SecondaryText
	}
	rect(screen, bounds, fill)
	editor.label(screen.SubImage(bounds.Inset(4)).(*ebiten.Image), value, bounds.Min.X+8, bounds.Min.Y+5, ui.CompactFontSize, foreground)
}

func (editor *editor) drawTileSetPreview(screen *ebiten.Image, area image.Rectangle) {
	panel := &editor.setLibrary
	scale := panel.zoomStep()
	stride := tile.Side*scale + 8
	columns := max(1, area.Dx()/stride)
	count := len(panel.preview.Tiles)
	rows := (count + columns - 1) / columns
	panel.previewY = min(max(0, panel.previewY), max(0, rows*stride-area.Dy()))
	clipped := screen.SubImage(area).(*ebiten.Image)
	start := (panel.previewY / stride) * columns
	end := min(count, ((panel.previewY+area.Dy()+stride-1)/stride)*columns)
	for slot := start; slot < end; slot++ {
		position := area.Min.Add(image.Pt(slot%columns*stride, slot/columns*stride-panel.previewY))
		tilepreview.Draw(clipped, position, scale, panel.preview.Tiles[slot], panel.preview.Palette, false)
	}
}
