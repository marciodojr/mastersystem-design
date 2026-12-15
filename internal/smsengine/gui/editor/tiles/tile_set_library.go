package tiles

import (
	"fmt"
	"image"
	"strings"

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
	list, reverse, review  bool
	scale, tile            int
	searchInput, nameInput interaction.TextInput
	cache                  map[string]libraryCard
	problem                string
	next                   int
	locals                 []tile.Project
	open, publish          bool
	focus                  libraryField
	query, name            string
	entries                []assetlibrary.Entry
	matches                []assetlibrary.Entry
	entry                  assetlibrary.Entry
	local                  tile.SetID
	preview                tile.Project
	listStart              int
	previewZoom            int
}

func (e *editor) libraryPalette(project tile.Project) [tile.Colors]byte {
	slot := 0
	if e.colors.bank {
		slot = 1
	}
	return e.setPalette(project.SetForSlot(0), slot)
}

func (e *editor) importNotice(project tile.Project) string {
	var different [2]bool
	for slot, id := range project.SetForSlot(0).PreviewPaletteIDs {
		if preview, ok := e.colors.previews.assets[id]; ok && preview.colors != e.mapBank(slot) {
			different[slot] = true
		}
	}
	switch different {
	case [2]bool{true, true}:
		return "Map colors differ in slots 0 and 1"
	case [2]bool{true, false}:
		return "Map colors differ in slot 0"
	case [2]bool{false, true}:
		return "Map colors differ in slot 1"
	default:
		return "Copies indices · keeps map colors"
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
	panel.tile = 0
	panel.review = false
	editor.docks[tileModeLibrary].offset = 0
	editor.report("", false)
}

func (editor *editor) selectLocalTileSet(set tile.TileSet) {
	panel := &editor.setLibrary
	panel.local, panel.name = set.ID, set.Name
	panel.preview = tile.Project{}
	for i, choice := range editorview.TileSetChoices(editor.project) {
		if choice.ID == set.ID && i < len(panel.locals) {
			panel.preview = panel.locals[i]
			break
		}
	}
	if len(panel.preview.Tiles) == 0 {
		panel.preview = editor.project.CopySet(set.ID)
	}
	panel.tile = 0
	panel.review = false
	editor.docks[tileModeLibrary].offset = 0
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
	if err := tileset.ImportLibrarySet(&editor.project, name, editor.tileSets, entry, project); err != nil {
		return err
	}
	editor.selectedTile = first
	editor.tileFilter = editorview.TileSetFilter{Set: editor.project.SetForSlot(first).ID}
	if !editor.openSheet(editor.tileFilter.Set) {
		editor.resetArt()
	}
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
		p.locals[i] = e.project.CopySet(set.ID)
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
		p.locals = append(p.locals, e.project.CopySet(set.ID))
	}
}

func (e *editor) card(i int) (string, libraryCard, bool) {
	p := &e.setLibrary
	if p.publish {
		set := editorview.TileSetChoices(e.project)[i]
		return set.Name, libraryCard{project: p.locals[i]}, set.ID == p.local
	}
	entry := p.matches[i]
	return entry.Name, p.cache[entry.ID], entry.ID == p.entry.ID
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
	cols := max(1, area.Dx()/(184+p.scale*32))
	height := 126 + p.scale*18
	if p.list {
		cols = 1
		height = 68 + p.scale*10
	}
	width := area.Dx() / cols
	visible := max(1, area.Dy()/height)
	if s == nil && e.cursor.In(area) {
		wheel := e.Events.WheelY
		p.listStart -= wheelStep(wheel)
	}
	p.listStart = min(max(0, p.listStart), max(0, (count+cols-1)/cols-visible))
	for j := 0; j < cols*visible && p.listStart*cols+j < count; j++ {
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
		} else {
			z := max(1, min(mosaic.Dy()/8, mosaic.Dx()/(8*min(4, max(1, len(project.Tiles))))))
			across := max(1, mosaic.Dx()/(8*z))
			palette := e.libraryPalette(project)
			for k, t := range project.Tiles {
				pos := mosaic.Min.Add(image.Pt(k%across, k/across).Mul(z * 8))
				if pos.Y+z*8 > mosaic.Max.Y {
					break
				}
				tilepreview.Draw(s, pos, z, t, palette, false)
			}
		}
		e.caption(s, label, name)
		detail := fmt.Sprintf("%d tiles", len(project.Tiles))
		if len(project.Tiles) == 1 {
			detail = "1 tile"
		}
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

func (e *editor) drawLibraryInspector(s *ebiten.Image, l editorLayout) { e.libraryPanel(s, l, false) }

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
	if err != nil || set == nil {
		return libraryCard{project: project}, err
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
		wheel := e.Events.WheelY
		if e.Events.Held("canvas.zoom") && wheel != 0 {
			p.previewZoom = ui.ZoomByWheel(p.zoomStep(), wheel)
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
		*value, captured = f.Update(e.Events, b, e.cursor, click, *value, 96, nil)
		if captured {
			p.focus = id
			if e.Events.Pressed("cancel") || e.Events.Pressed("confirm") {
				p.focus = noLibraryField
			}
		}
		if before != *value {
			p.review = false
			if id == librarySearch {
				p.search()
			}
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
		e.caption(s, box(x, y, w, 22), fmt.Sprintf("%s  ·  %d tiles  ·  %s", source, len(p.preview.Tiles), name))
		y += 24
		height := apply.Min.Y - 34 - y - 50
		preview := box(x, y, w, height)
		rect(s, preview, theme.Canvas)
		z := max(1, min(w, height)/8)
		palette := e.libraryPalette(p.preview)
		tilepreview.Draw(s, preview.Min.Add(preview.Size().Sub(image.Pt(z*8, z*8)).Div(2)), z, p.preview.Tiles[p.tile], palette, false)
		y += height + 3
		for i, v := range palette {
			rect(s, box(x+i*w/16, y, w/16-2, 16), tilepreview.Color(v))
		}
		info := e.importNotice(p.preview)
		if p.publish {
			info = "Includes tiles and assigned previews"
			if p.review {
				info = fmt.Sprintf("Publish %d tiles and previews?", len(p.preview.Tiles))
			}
			if sheet, ok := e.project.SheetFor(p.local); ok && len(sheet.Groups) > 0 {
				info = fmt.Sprintf("Sheet · %d × %d · %s", sheet.Columns, sheet.Rows, groupCount(len(sheet.Groups)))
				if p.review {
					info = "Publish this sheet and " + groupCount(len(sheet.Groups)) + "?"
				}
			}
		}
		e.caption(s, box(x, y+19, w, 26), info)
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
