package tiles

import (
	"fmt"
	"image"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileset"
	"golang.org/x/image/draw"
)

type libraryCard struct {
	sheet         *ebiten.Image
	columns, rows int
}

type tileSetLibraryPanel struct {
	sheetGuides
	previewNavigation
	inspector              expansionStack
	browse, publishBrowser sheetBrowser
	comparison             sheetComparison
	review                 bool
	artwork                tile.PalettePair
	compared               [2]bool
	cell, referenceSlot    int
	nameInput              interaction.TextInput
	cache                  map[string]libraryCard
	problem                string
	open, publish          bool
	name                   string
	entries, matches       []assetlibrary.Entry
	entry                  assetlibrary.Entry
	local                  tile.SetID
	preview                tile.Project
}

func tileCountLabel(n int) string {
	if n == 1 {
		return "1 tile"
	}
	return fmt.Sprintf("%d tiles", n)
}

func (e *editor) publicationSet() tile.TileSet {
	if e.project.Catalog == nil {
		return tile.TileSet{}
	}
	for _, set := range e.project.Catalog.Sets {
		if set.ID == e.setLibrary.local {
			return set
		}
	}
	return tile.TileSet{}
}

func (e *editor) importNotice(project tile.Project) string {
	const unchanged = "Copies indices · keeps game colors"
	p := &e.setLibrary
	if p.cell < 0 || p.cell >= len(p.comparison.set.Cells) {
		return unchanged
	}
	selected := p.comparison.set.Cells[p.cell].Pattern
	if selected < 0 || selected >= len(project.Tiles) {
		return unchanged
	}
	reference, compared := e.setLibrary.artwork, e.setLibrary.compared
	game := tile.PalettePair{e.mapBank(0), e.mapBank(1)}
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
	panel := &editor.setLibrary
	panel.open = true
	if panel.publish {
		editor.refreshLocalTileSet()
	} else {
		editor.refreshTileSets()
	}
}

func (e *editor) selectLibrarySource(publish bool) {
	p := &e.setLibrary
	if p.publish == publish {
		return
	}
	p.clearSelection()
	p.publish = publish
	if publish {
		p.clearLibraryCards()
		e.selectLocalTileSet(e.activeSet())
		p.publishBrowser.reveal = true
		return
	}
	e.refreshTileSets()
}

func (p *tileSetLibraryPanel) dispose() {
	p.comparison.clear()
	p.clearLibraryCards()
}

func (p *tileSetLibraryPanel) clearLibraryCards() {
	for _, card := range p.cache {
		if card.sheet != nil {
			card.sheet.Dispose()
		}
	}
	p.cache = nil
}

func (p *tileSetLibraryPanel) clearSelection() {
	p.comparison.clear()
	p.preview, p.entry, p.name = tile.Project{}, assetlibrary.Entry{}, ""
	p.inspector.scroll = 0
	p.nameInput.Blur()
	p.review = false
	p.cell, p.referenceSlot = 0, 0
	p.previewNavigation = previewNavigation{}
}

func (e *editor) refreshTileSets() {
	p := &e.setLibrary
	p.clearLibraryCards()
	p.cache = make(map[string]libraryCard)
	p.problem = ""
	entries, err := e.tileSets.TileSets()
	if err != nil {
		p.problem = "Library unavailable"
		e.report("Read Tile Set library failed: "+err.Error(), true)
	}
	p.entries = entries
	offset := p.browse.offset
	e.applyBrowserSearch(&p.browse)
	p.browse.offset = offset
}

func (e *editor) refreshLocalTileSet() {
	if set := e.publicationSet(); set.ID != 0 {
		e.refreshPublicationPreview(set)
		return
	}
	e.selectLocalTileSet(e.activeSet())
}

func (p *tileSetLibraryPanel) filterEntries() {
	p.matches = p.matches[:0]
	selected := false
	for _, entry := range p.entries {
		if strings.Contains(strings.ToLower(entry.Name), p.browse.applied) {
			p.matches = append(p.matches, entry)
			selected = selected || entry.ID == p.entry.ID
		}
	}
	// Undoing a hidden Browse query must leave the Publish draft intact.
	if !selected && !p.publish {
		p.clearSelection()
	}
}

func (editor *editor) selectLibraryTileSet(entry assetlibrary.Entry) {
	panel := &editor.setLibrary
	panel.clearSelection()
	project, set, err := editor.readLibrarySheet(entry)
	if err != nil {
		editor.report("Read tile set failed: "+err.Error(), true)
		return
	}
	panel.comparison.set = *set
	panel.artwork, panel.compared = set.Palettes()
	if ids := set.Previews; ids != [2]string{} {
		panel.compared = [2]bool{ids[0] != "", ids[1] != ""}
	}
	panel.entry, panel.preview, panel.name = entry, project, entry.Name
	editor.report("", false)
}

func (editor *editor) selectLocalTileSet(set tile.TileSet) {
	panel := &editor.setLibrary
	panel.clearSelection()
	panel.local, panel.name = set.ID, set.Name
	editor.report("", false)
	editor.refreshPublicationPreview(set)
}

func (e *editor) refreshPublicationPreview(set tile.TileSet) {
	p := &e.setLibrary
	p.comparison.clear()
	p.review = false
	sheet, err := tileset.Inspect(e.project, e.artworkPair(set), set.Name)
	if err != nil {
		e.report("Preview failed: "+err.Error(), true)
		return
	}
	p.comparison.set = sheet
	p.cell = min(p.cell, len(sheet.Cells)-1)
}

func (editor *editor) importLibraryTileSet(name string, entry assetlibrary.Entry, project tile.Project) error {
	if editor.palettes == nil {
		editor.palettes = projectassets.NewPalettes(editor.project.Palette)
	}
	if err := tileset.ImportLibrarySet(&editor.project, editor.palettes, name, editor.tileSets, entry, project); err != nil {
		return err
	}
	sets := editor.project.Catalog.Sets
	editor.chooseSet(sets[len(sets)-1].ID)
	editor.setLibrary.open = false
	editor.markDirty()
	return nil
}

// The browser already caches visible project cards. Only rebuild the selected
// publication preview when its artwork changes, leaving Browse independent.
func (e *editor) localTilesChanged(change projectassets.TileChange) {
	p := &e.setLibrary
	if !p.publish {
		return
	}
	if change.Structure || change.Palette || change.Sets {
		e.refreshLocalTileSet()
		return
	}
	for _, entry := range change.Patterns() {
		if entry.Set == p.local {
			e.refreshLocalTileSet()
			return
		}
	}
}

func (e *editor) librarySource() sheetSource {
	p := &e.setLibrary
	src := sheetSource{title: tileLabels["library_sets"], verb: "Preview ", count: len(p.matches), active: -1, empty: tileLabels["library_none"]}
	if len(p.entries) == 0 {
		src.empty = tileLabels["library_empty"]
	}
	if p.problem != "" {
		src.empty = p.problem
	}
	for i, entry := range p.matches {
		if entry.ID == p.entry.ID {
			src.active = i
			break
		}
	}
	src.selectAt = func(i int) { e.selectLibraryTileSet(p.matches[i]) }
	src.card = func(i int) (string, string, *ebiten.Image) {
		entry := p.matches[i]
		card, ok := p.cache[entry.ID]
		if !ok {
			return entry.Name, "Loading…", nil
		}
		if card.sheet == nil {
			return entry.Name, "Unavailable", nil
		}
		return entry.Name, fmt.Sprintf("%d × %d tiles", card.columns, card.rows), card.sheet
	}
	src.visible = func(first, end int, drawing bool) {
		if !drawing {
			e.loadVisibleCards(p.matches[first:end])
		}
	}
	return src
}

// Limit library reads to one visible card per update. The selected sheet has
// its own texture, so scrolling it out of the dock cannot blank the canvas.
func (e *editor) loadVisibleCards(entries []assetlibrary.Entry) {
	p := &e.setLibrary
	visible := make(map[string]bool, len(entries))
	loaded := false
	for _, entry := range entries {
		visible[entry.ID] = true
		if _, ok := p.cache[entry.ID]; ok || loaded {
			continue
		}
		card, err := e.loadLibraryCard(entry)
		if err != nil {
			e.report(err.Error(), true)
		}
		p.cache[entry.ID] = card
		loaded = true
	}
	for id, card := range p.cache {
		if !visible[id] {
			if card.sheet != nil {
				card.sheet.Dispose()
			}
			delete(p.cache, id)
		}
	}
}

func groupCount(n int) string {
	if n == 1 {
		return "1 group"
	}
	return fmt.Sprintf("%d groups", n)
}

func (e *editor) readLibrarySheet(entry assetlibrary.Entry) (tile.Project, *tileset.Set, error) {
	project, err := e.tileSets.PreviewTileSet(entry, e.project.Palette)
	if err != nil {
		return tile.Project{}, nil, err
	}
	set, err := tileset.LibrarySheet(e.tileSets, entry, project)
	return project, set, err
}

func (e *editor) loadLibraryCard(entry assetlibrary.Entry) (libraryCard, error) {
	_, set, err := e.readLibrarySheet(entry)
	if err != nil {
		return libraryCard{}, err
	}
	img, err := set.Preview()
	if err != nil {
		return libraryCard{}, err
	}
	return libraryCard{sheet: boundedSheetTexture(img), columns: set.Columns, rows: set.Rows}, nil
}

func boundedSheetTexture(img *image.RGBA) *ebiten.Image {
	// Bound the cached texture even for long strips of animation frames.
	size := img.Bounds().Size()
	if longest := max(size.X, size.Y); longest > 512 {
		size = size.Mul(512).Div(longest)
		small := image.NewRGBA(box(0, 0, max(1, size.X), max(1, size.Y)))
		draw.NearestNeighbor.Scale(small, small.Bounds(), img, img.Bounds(), draw.Src, nil)
		img = small
	}
	return ebiten.NewImageFromImage(img)
}

func (p *tileSetLibraryPanel) hasCopyName() bool {
	return strings.TrimSpace(p.name) != ""
}

func (e *editor) applyLibraryAction() {
	p := &e.setLibrary
	if !p.hasCopyName() {
		p.review = false
		return
	}
	name := strings.TrimSpace(p.name)
	if p.publish {
		if !p.review {
			p.review = true
			return
		}
		snapshot := e.project.CopySetWithSheet(p.local)
		pair := e.artworkPair(e.publicationSet())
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

// SetCatalog swaps the browse results without changing the current drawing.
func (v *View) SetCatalog(dir string) {
	v.tileSets.Dir = dir
	p := &v.setLibrary
	if p.open && !p.publish {
		p.clearSelection()
		v.refreshTileSets()
	}
}
func (v *View) BrowsingCatalog() bool { return v.setLibrary.open && !v.setLibrary.publish }
