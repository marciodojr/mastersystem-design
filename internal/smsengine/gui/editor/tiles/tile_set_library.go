package tiles

import (
	"fmt"
	"image"
	"strings"
	"time"

	editorview "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/view"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileset"
	"golang.org/x/image/draw"
)

type libraryField uint8

const (
	noLibraryField libraryField = iota
	librarySearch
	libraryName
)

type libraryCard struct {
	project tile.Project
	sheet   *ebiten.Image
	groups  int
}

type tileSetLibraryPanel struct {
	list, reverse, review      bool
	referencesClosed           bool
	scale, tile, referenceSlot int
	searchInput, nameInput     interaction.TextInput

	delay         searchDelay
	cache         map[string]libraryCard
	problem       string
	next          int
	locals        []tile.Project
	open, publish bool
	focus         libraryField
	query, name   string
	entries       []assetlibrary.Entry
	matches       []assetlibrary.Entry
	entry         assetlibrary.Entry
	local         tile.SetID
	preview       tile.Project
	listStart     int
	previewZoom   int
}

func tileCountLabel(n int) string {
	if n == 1 {
		return "1 tile"
	}
	return fmt.Sprintf("%d tiles", n)
}

func (e *editor) libraryPalette(project tile.Project) [tile.Colors]byte {
	return e.setPalette(project.SetForSlot(0), e.setLibrary.referenceSlot)
}

func (e *editor) importNotice(project tile.Project) string {
	const unchanged = "Copies indices · keeps game colors"
	selected := e.setLibrary.tile
	if selected < 0 || selected >= len(project.Tiles) {
		return unchanged
	}
	var reference, game [2][tile.Colors]byte
	var compared [2]bool
	for slot, id := range project.SetForSlot(0).PreviewPaletteIDs {
		if preview, ok := e.colors.previews.assets[id]; ok {
			reference[slot], game[slot] = preview.colors, e.mapBank(slot)
			compared[slot] = true
		}
	}

	var different [2]bool
	var seen [tile.Colors]bool
	for _, index := range project.Tiles[selected] {
		if seen[index] {
			continue
		}
		seen[index] = true
		// A map cell can switch banks, but the pixel has only one index.
		var matches [2]uint16
		for slot, ok := range compared {
			if !ok {
				continue
			}
			want := reference[slot][index]
			if game[slot][index] != want {
				different[slot] = true
			}
			for i, color := range game[slot] {
				if color == want {
					matches[slot] |= 1 << i
				}
			}
		}
		if matches[0] != 0 && matches[1] != 0 && matches[0]&matches[1] == 0 {
			return "Copy changes colors · no shared index"
		}
	}
	switch different {
	case [2]bool{true, true}:
		return "Copy changes colors in slots 0 and 1"
	case [2]bool{true, false}:
		return "Copy changes colors in slot 0"
	case [2]bool{false, true}:
		return "Copy changes colors in slot 1"
	default:
		return unchanged
	}
}

func (editor *editor) openTileSetLibrary() {
	editor.closeGeneration()
	editor.refreshPreviews()
	panel := &editor.setLibrary
	panel.open = true
	if panel.publish {
		editor.refreshLocalTileSet()
	} else {
		editor.refreshTileSets()
	}
}

func (p *tileSetLibraryPanel) clearCards() {
	for _, card := range p.cache {
		if card.sheet != nil {
			card.sheet.Dispose()
		}
	}
	p.cache = nil
}

func (editor *editor) refreshTileSets() {
	editor.setLibrary.delay.Cancel()
	entries, err := editor.tileSets.TileSets()
	editor.setLibrary.clearCards()
	editor.setLibrary.cache = make(map[string]libraryCard)
	editor.setLibrary.next = 0
	editor.setLibrary.problem = ""
	if err != nil {
		editor.setLibrary.problem = "Library unavailable"
		editor.setLibrary.entries = nil
		editor.setLibrary.matches = nil
		editor.setLibrary.preview = tile.Project{}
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
	if panel.locals == nil {
		editor.cacheLocal()
	}
	sets := editorview.TileSetChoices(editor.project)
	for i, set := range sets {
		if set.ID == panel.local {
			panel.preview = panel.locals[i]
			return
		}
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
	panel.delay.Cancel()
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
	project, err := editor.tileSets.PreviewTileSet(entry, editor.project.Palette)
	if err != nil {
		panel.entry, panel.preview, panel.name = assetlibrary.Entry{}, tile.Project{}, ""
		editor.report("Read Tile Set failed: "+err.Error(), true)
		return
	}
	panel.entry, panel.preview, panel.name = entry, project, entry.Name
	panel.referenceSlot = 0
	if ids := project.SetForSlot(0).PreviewPaletteIDs; ids[0] == "" && ids[1] != "" {
		panel.referenceSlot = 1
	}
	panel.tile = 0
	panel.review = false
	editor.docks[tileModeLibrary].offset = 0
	editor.report("", false)
}

func (editor *editor) selectLocalTileSet(set tile.TileSet) {
	panel := &editor.setLibrary
	panel.local, panel.name = set.ID, set.Name
	panel.referenceSlot = 0
	panel.preview = tile.Project{}
	for i, choice := range editorview.TileSetChoices(editor.project) {
		if choice.ID == set.ID && i < len(panel.locals) {
			panel.preview = panel.locals[i]
			break
		}
	}
	if len(panel.preview.Tiles) == 0 {
		panel.preview = editor.project.PreviewSet(set.ID)
	}
	panel.tile = 0
	panel.review = false
	editor.docks[tileModeLibrary].offset = 0
	editor.report("", false)
}

func (editor *editor) importLibraryTileSet(name string, entry assetlibrary.Entry, project tile.Project) error {
	if err := tileset.ImportLibrarySet(&editor.project, name, editor.tileSets, entry, project); err != nil {
		return err
	}
	sets := editor.project.Catalog.Sets
	editor.chooseSet(sets[len(sets)-1].ID)
	editor.showRoom = false
	editor.setLibrary.open = false
	editor.markDirty()
	return nil
}

// Only local Publish cards follow edits. Browse cards are library snapshots.
func (e *editor) localTilesChanged(change projectassets.TileChange) {
	p := &e.setLibrary
	if !p.publish {
		return
	}
	if p.locals == nil || change.Structure || change.Palette || change.Sets {
		p.locals = nil
		e.refreshLocalTileSet()
		return
	}
	affected := map[tile.SetID]bool{}
	for _, entry := range change.Patterns() {
		affected[entry.Set] = true
	}
	for i, set := range editorview.TileSetChoices(e.project) {
		if !affected[set.ID] {
			continue
		}
		p.locals[i] = e.project.PreviewSet(set.ID)
		if p.local == set.ID {
			p.preview = p.locals[i]
			p.review = false
		}
	}
}

func (e *editor) cacheLocal() {
	p := &e.setLibrary
	p.locals = nil
	p.review = false
	for _, set := range editorview.TileSetChoices(e.project) {
		p.locals = append(p.locals, e.project.PreviewSet(set.ID))
	}
}

func (e *editor) card(i int) (string, libraryCard, bool) {
	p := &e.setLibrary
	if p.publish {
		set := editorview.TileSetChoices(e.project)[i]
		sheet, _ := e.project.SheetFor(set.ID)
		return set.Name, libraryCard{project: p.locals[i], sheet: e.sheetThumbnail(set), groups: len(sheet.Groups)}, set.ID == p.local
	}
	entry := p.matches[i]
	return entry.Name, p.cache[entry.ID], entry.ID == p.entry.ID
}

func (p *tileSetLibraryPanel) gallerySize(width int) (cols, height int) {
	if p.list {
		return 1, 68 + p.scale*10
	}
	return max(1, width/(184+p.scale*32)), 126 + p.scale*18
}

func (e *editor) gallery(s *ebiten.Image, l editorLayout, click bool) {
	p := &e.setLibrary
	area := l.canvas.Inset(10)
	count := len(p.matches)
	if p.publish {
		count = len(p.locals)
	}
	if count == 0 {
		if s != nil {
			msg := "No matching tile sets."
			if len(p.entries) == 0 {
				msg = "No shared sets yet. Publish a local set to begin."
			}
			if p.problem != "" {
				msg = p.problem
			}
			e.caption(s, area, msg)
		}
		return
	}
	cols, height := p.gallerySize(area.Dx())
	if s == nil {
		_, vertical, zoom := e.Events.CanvasWheelAt(e.cursor, area)
		if next := min(3, max(-1, p.scale+wheelStep(zoom))); next != p.scale {
			// Keep the hovered card's row in view when the grid reflows.
			pos := e.cursor.Sub(area.Min)
			index := min(count-1, (p.listStart+pos.Y/height)*cols+min(cols-1, pos.X/(area.Dx()/cols)))
			p.scale = next
			cols, height = p.gallerySize(area.Dx())
			p.listStart = index/cols - min(pos.Y/height, max(0, area.Dy()/height-1))
		} else {
			p.listStart -= wheelStep(vertical)
		}
	}
	width := area.Dx() / cols
	visible := max(1, area.Dy()/height)
	p.listStart = min(max(0, p.listStart), max(0, (count+cols-1)/cols-visible))
	first := p.listStart * cols
	last := min(count, first+cols*visible)
	if s != nil && p.publish {
		start, end := first, last
		if p.reverse {
			start, end = count-last, count-first
		}
		e.browser.sheets.keepVisible(editorview.TileSetChoices(e.project)[start:end])
	}
	for j := 0; j < last-first; j++ {
		i := p.listStart*cols + j
		if p.reverse {
			i = count - i - 1
		}
		r := box(area.Min.X+j%cols*width, area.Min.Y+j/cols*height, width-6, height-6)
		if s == nil {
			if click && e.cursor.In(r) {
				if p.publish {
					e.selectLocalTileSet(editorview.TileSetChoices(e.project)[i])
				} else {
					e.selectLibraryTileSet(p.matches[i])
				}
			}
			continue
		}
		name, card, selected := e.card(i)
		project := card.project
		ui.Pointer(s, r)
		ui.Hint(s, r, "Select tile set · "+name)
		fill := theme.Control
		if e.cursor.In(r) {
			fill = theme.Hover
		}
		rect(s, r, fill)
		if selected {
			border(s, r, 2, theme.Focus)
		}
		mosaic := r.Inset(6)
		mosaic.Max.Y -= 42
		label := box(mosaic.Min.X, mosaic.Max.Y+2, mosaic.Dx(), 20)
		if p.list {
			mosaic = r.Inset(6)
			mosaic.Max.X = mosaic.Min.X + 100
			label = box(mosaic.Max.X+8, r.Min.Y+6, r.Dx()-120, 20)
		}
		rect(s, mosaic, theme.Canvas)
		if card.sheet != nil {
			drawFittedSheet(s, mosaic, card.sheet)
		}
		e.caption(s, label, name)
		detail := tileCountLabel(len(project.Tiles))
		if card.groups > 0 {
			detail += " · " + groupCount(card.groups)
		}
		if len(project.Tiles) == 0 && !p.publish {
			detail = "Loading…"
			if _, ok := p.cache[p.matches[i].ID]; ok {
				detail = "Unavailable"
			}
		}
		e.caption(s, label.Add(image.Pt(0, 19)), detail)
	}
}

func (e *editor) drawLibraryPreview(s *ebiten.Image, l editorLayout) { e.gallery(s, l, false) }

func (e *editor) drawLibraryInspector(s *ebiten.Image, l editorLayout) {
	e.libraryPanel(s, l, false)
	e.drawPreviewChoices(s)
}

func groupCount(n int) string {
	if n == 1 {
		return "1 group"
	}
	return fmt.Sprintf("%d groups", n)
}

func (e *editor) loadLibraryCard(entry assetlibrary.Entry) (libraryCard, error) {
	project, err := e.tileSets.PreviewTileSet(entry, e.project.Palette)
	if err != nil {
		return libraryCard{}, err
	}
	set, err := tileset.LibrarySheet(e.tileSets, entry, project)
	if err != nil {
		return libraryCard{}, err
	}
	img, err := set.Preview()
	if err != nil {
		return libraryCard{}, err
	}
	// Bound the cached texture even for long strips of animation frames.
	size := img.Bounds().Size()
	if longest := max(size.X, size.Y); longest > 512 {
		size = size.Mul(512).Div(longest)
		small := image.NewRGBA(box(0, 0, max(1, size.X), max(1, size.Y)))
		draw.NearestNeighbor.Scale(small, small.Bounds(), img, img.Bounds(), draw.Src, nil)
		img = small
	}
	return libraryCard{project: project, sheet: ebiten.NewImageFromImage(img), groups: len(set.Groups)}, nil
}

func (e *editor) updateTileSetLibrary(l editorLayout, click bool) {
	p := &e.setLibrary
	if !p.publish && p.cache != nil && p.next < len(p.entries) {
		entry := p.entries[p.next]
		p.next++
		card, err := e.loadLibraryCard(entry)
		if err != nil {
			e.report(err.Error(), true)
		}
		p.cache[entry.ID] = card
	}
	e.libraryPanel(nil, l, click)
	if !p.open {
		return
	}
	e.gallery(nil, l, click)
	if !l.browser.Empty() && e.cursor.In(l.browser) {
		_, wheel, zoom := e.Events.CanvasWheelAt(e.cursor, l.browser)
		if zoom != 0 {
			p.previewZoom = ui.ZoomByWheel(p.zoomStep(), zoom)
		} else {
			e.docks[tileModeLibrary].offset -= wheelStep(wheel)
		}
		if click {
			if i := e.thumbs(l, len(p.preview.Tiles)).at(e.cursor); i >= 0 {
				p.tile = i
			}
		}
	}
}

func (e *editor) libraryPanel(s *ebiten.Image, l editorLayout, click bool) {
	p := &e.setLibrary
	r := l.inspector.Inset(10)
	x, y, w := r.Min.X, r.Min.Y, r.Dx()
	for i, item := range libraryOps {
		label, publish := item.label, item.id == "publish"
		b := box(x+i*w/2, y, w/2-4, 28)
		if s != nil {
			e.button(s, b, label, p.publish == publish)
			ui.Hint(s, b, item.hint)
		}
		if click && e.cursor.In(b) && p.publish != publish {
			p.focus = noLibraryField
			p.searchInput.Blur()
			p.delay.Cancel()
			p.nameInput.Blur()
			p.publish = publish
			p.review = false
			p.listStart = 0
			if p.publish {
				e.cacheLocal()
				e.selectLocalTileSet(e.project.SetForSlot(e.selectedTile))
			} else {
				p.entry = assetlibrary.Entry{}
				p.preview = tile.Project{}
				e.refreshTileSets()
			}
			return
		}
	}
	y += 34
	field := func(b image.Rectangle, f *interaction.TextInput, value *string, placeholder string, id libraryField) {
		if s != nil {
			theme.DrawTextInput(s, e.face, b, *f, *value, placeholder, true)
			return
		}
		before := *value
		var captured bool
		if id == librarySearch {
			*value, captured = e.editSearch(e.Events, f, b, click, *value)
		} else {
			*value, captured = ui.EditTextInput(e.face, f, e.Events, b, e.cursor, click, *value, 96, nil)
		}
		if captured {
			p.focus = id
			if e.Events.Pressed("cancel") || e.Events.Pressed("confirm") {
				p.focus = noLibraryField
			}
		}
		if before != *value {
			p.review = false
		}
		if id == librarySearch && p.delay.ready(time.Now(), before, *value, e.Events, captured) {
			p.search()
		}
	}
	if click {
		p.focus = noLibraryField
	}
	if !p.publish {
		field(box(x, y, w, 28), &p.searchInput, &p.query, tileLabels["search"], librarySearch)
		y += 34
	}
	if len(p.preview.Tiles) == 0 {
		if s != nil {
			e.caption(s, box(x, y, w, 32), "Select a set in the gallery.")
		}
		return
	}
	p.tile = min(p.tile, len(p.preview.Tiles)-1)
	apply := box(x, r.Max.Y-30, w, 30)
	field(box(x, apply.Min.Y-34, w, 28), &p.nameInput, &p.name, tileLabels["name"], libraryName)
	action := tileLabels["import_set"]
	if p.publish {
		action = tileLabels["review"]
		if p.review {
			action = tileLabels["confirm"]
		}
	}
	details := box(x, y+24, w, apply.Min.Y-34-y-24)
	if p.publish {
		e.publicationDetails(s, r, details, click)
	} else if e.libraryComparison(s, details, click) {
		return
	}
	if s != nil {
		e.button(s, apply, action, true)
		switch {
		case p.review:
			ui.Hint(s, apply, "Publish this tile set in the shared library")
		case p.publish:
			ui.Hint(s, apply, "Check the tile set before publishing")
		default:
			ui.Hint(s, apply, "Copy the selected set into the project for editing")
		}
		name := p.entry.Name
		source := "Library"
		if p.publish {
			source = "Project"
			for _, set := range editorview.TileSetChoices(e.project) {
				if set.ID == p.local {
					name = set.Name
				}
			}
		}
		e.caption(s, box(x, y, w, 22), fmt.Sprintf("%s  ·  %s  ·  %s", source, tileCountLabel(len(p.preview.Tiles)), name))
		return
	}
	if !click || !e.cursor.In(apply) {
		return
	}
	name := strings.TrimSpace(p.name)
	if p.publish {
		if !p.review {
			p.review = true
			return
		}
		snapshot := e.project.CopySetWithSheet(p.local)
		pair := tile.PalettePair{e.mapBank(0), e.mapBank(1)}
		if err := e.tileSets.PublishTileSetWithPalettes(name, snapshot, pair); err != nil {
			e.report("Publish failed: "+err.Error(), true)
			return
		}
		p.review = false
		e.report("Published "+name, false)
	} else {
		if err := e.importLibraryTileSet(name, p.entry, p.preview); err != nil {
			e.report("Import failed: "+err.Error(), true)
			return
		}
		e.report("Imported "+name+". Save to keep the local set.", false)
	}
}

// Keep publication references apart from the two live game slots. A missing
// reference falls back to game colors and never blocks the tile import.
func (e *editor) libraryComparison(s *ebiten.Image, r image.Rectangle, click bool) bool {
	p := &e.setLibrary
	x, y, w := r.Min.X, r.Min.Y, r.Dx()
	ids := p.preview.SetForSlot(0).PreviewPaletteIDs
	for i := range 2 {
		b := box(x+i*60, y, 56, 26)
		if click && e.cursor.In(b) {
			p.referenceSlot = i
			return true
		}
		if s != nil {
			e.button(s, b, fmt.Sprintf("Slot %d", i), i == p.referenceSlot)
			ui.Hint(s, b, "Compare library colors with "+e.slotLabel(i))
		}
	}
	id := ids[p.referenceSlot]
	_, ok := e.colors.previews.assets[id]
	copyButton := box(x+122, y, w-122, 26)
	enabled := ok && e.copyPalette != nil
	if enabled && click && e.cursor.In(copyButton) {
		e.copyPalette(id)
		return true
	}
	if s == nil {
		return false
	}
	state := ui.SelectionState(false, e.cursor.In(copyButton))
	if !enabled {
		state = ui.ButtonDisabled
	}
	theme.DrawCenteredButton(s, e.face, copyButton, tileLabels["copy_palette"], state, 1)
	ui.Hint(s, copyButton, "Copy only the reference palette into the project")
	original := "Library"
	if id == "" {
		original = "Game fallback"
	} else if !ok {
		original = "Missing"
	}
	for i, label := range []string{original, e.slotLabel(p.referenceSlot)} {
		col := x + i*w/2
		e.caption(s, box(col, y+28, w/2-4, 20), label)
		b := box(col, y+49, w/2-4, max(8, r.Dy()-49-43))
		colors := e.mapBank(p.referenceSlot)
		if i == 0 {
			colors = e.libraryPalette(p.preview)
		}
		rect(s, b, theme.Canvas)
		z := max(1, min(b.Dx(), b.Dy())/8)
		tilepreview.Draw(s, b.Min.Add(b.Size().Sub(image.Pt(z*8, z*8)).Div(2)), z, p.preview.Tiles[p.tile], colors, false)
		tilepreview.DrawStrip(s, box(col, b.Max.Y+2, b.Dx(), 12), colors)
		ui.Hint(s, b, []string{"Original colors · " + e.colors.previews.label(id), "Game colors · " + e.slotLabel(p.referenceSlot)}[i])
	}
	e.caption(s, box(x, r.Max.Y-26, w, 23), e.importNotice(p.preview))
	return false
}

// Keep the name and review controls fixed while references are expanded.
// At the minimum height the bottom browser still previews the selected slot.
func (e *editor) publicationDetails(s *ebiten.Image, clip, area image.Rectangle, click bool) {
	p := &e.setLibrary
	h := ui.ExpansionHeight(ui.DropdownTriggerHeight+44, p.referencesClosed)
	panel := ui.LayoutExpansion(box(area.Min.X, area.Min.Y, area.Dx(), h))
	if click && e.cursor.In(panel.Header) {
		p.referencesClosed = !p.referencesClosed
		return
	}
	theme.DrawExpansion(s, e.face, panel, tileLabels["references"])
	if !p.referencesClosed {
		e.publicationReferences(s, clip, panel.Content, click)
	}
	if s == nil {
		return
	}
	palette := e.libraryPalette(p.preview)
	top := area.Min.Y + h + ui.PanelButtonGap
	bottom := area.Max.Y - 26
	if p.referencesClosed {
		tilepreview.DrawStrip(s, box(area.Min.X, bottom-18, area.Dx(), 16), palette)
		bottom -= 21
	}
	if bottom-top >= 32 {
		preview := box(area.Min.X, top, area.Dx(), bottom-top)
		rect(s, preview, theme.Canvas)
		z := min(preview.Dx(), preview.Dy()) / tile.Side
		tilepreview.Draw(s, preview.Min.Add(preview.Size().Sub(image.Pt(z*tile.Side, z*tile.Side)).Div(2)), z, p.preview.Tiles[p.tile], palette, false)
	}
	info := "Includes tiles and assigned previews"
	if p.review {
		info = fmt.Sprintf("Publish %d tiles and previews?", len(p.preview.Tiles))
	}
	if sheet, ok := e.project.SheetFor(p.local); ok && len(sheet.Groups) > 0 {
		info = fmt.Sprintf("Sheet · %d × %d · %s", sheet.Columns, sheet.Rows, groupCount(len(sheet.Groups)))
		if p.review {
			info = "Publish this sheet and " + groupCount(len(sheet.Groups)) + "?"
		}
	}
	e.caption(s, box(area.Min.X, area.Max.Y-26, area.Dx(), 26), info)
}

func (e *editor) publicationReferences(s *ebiten.Image, clip, body image.Rectangle, click bool) {
	p := &e.setLibrary
	x, y := body.Min.X, body.Min.Y
	for slot := range 2 {
		b := box(x+slot*60, y, 56, ui.DropdownTriggerHeight)
		if click && e.cursor.In(b) {
			p.referenceSlot = slot
			return
		}
		if s != nil {
			e.button(s, b, fmt.Sprintf("Slot %d", slot), slot == p.referenceSlot)
			ui.Hint(s, b, "Choose a publication reference for "+e.slotLabel(slot))
		}
	}
	selector := box(x+120, y, body.Dx()-120, ui.DropdownTriggerHeight)
	e.previewTrigger(s, clip, selector, p.referenceSlot, click)
	if s == nil {
		return
	}
	ui.Hint(s, selector, "Choose a library reference for this tile set · Game colors stay unchanged")
	for i, label := range []string{"Reference", "Game"} {
		yy := selector.Max.Y + 2 + i*19
		colors := e.mapBank(p.referenceSlot)
		if i == 0 {
			colors = e.libraryPalette(p.preview)
		}
		e.caption(s, box(x, yy, 78, 18), label)
		tilepreview.DrawStrip(s, box(x+80, yy+3, body.Dx()-80, 12), colors)
	}
}
