package tileeditor

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

type previewAsset struct {
	name   string
	colors [tile.Colors]byte
}

type previewChoices struct {
	assets      map[string]previewAsset
	ids         []string
	menu        ui.Dropdown
	open        bool
	slot, first int
}

// Palette files are optional for editing. Never read the library during a draw.
func (e *editor) refreshPreviews() {
	e.colors.previews = previewChoices{ids: []string{""}}
	entries, err := e.tileSets.Palettes()
	if err != nil {
		e.report("Read preview palettes: "+err.Error(), true)
		return
	}
	choices := &e.colors.previews
	choices.assets = make(map[string]previewAsset)
	for _, entry := range entries {
		colors, err := e.tileSets.LoadPalette(entry)
		if err != nil {
			e.report("Preview "+entry.Name+": "+err.Error(), true)
			continue
		}
		choices.assets[entry.ID] = previewAsset{entry.Name, colors}
		choices.ids = append(choices.ids, entry.ID)
	}
}

func (e *editor) previewIDs() [2]string {
	return e.project.SetForSlot(e.selectedTile).PreviewPaletteIDs
}

func (e *editor) previewReadOnly() bool { return e.colors.bank || e.previewIDs()[0] != "" }

func (e *editor) assignPreview(slot int, id string) {
	current := e.project.SetForSlot(e.selectedTile)
	if current.PreviewPaletteIDs[slot] == id {
		return
	}
	e.project.EnsureCatalog()
	for i, set := range e.project.Catalog.Sets {
		if set.ID == current.ID {
			e.project.Catalog.Sets[i].PreviewPaletteIDs[slot] = id
			e.markDirty()
			return
		}
	}
}

func (p *previewChoices) label(id string) string {
	if id == "" {
		return "Map colors"
	}
	if a, ok := p.assets[id]; ok {
		return a.name
	}
	return "Missing"
}

func (e *editor) previewTrigger(s *ebiten.Image, clip, b image.Rectangle, slot int, left bool) {
	if !clip.Overlaps(b) {
		return
	}
	p := &e.colors.previews
	menu := ui.NewCompactDropdown(b)
	id := e.previewIDs()[slot]
	if s != nil {
		theme.DrawDropdown(s, e.face, menu, p.label(id), p.open && p.slot == slot)
		return
	}
	if !left || !e.cursor.In(b) || !e.cursor.In(clip) {
		return
	}
	e.refreshPreviews()
	above, below := b.Min.Y-clip.Min.Y, clip.Max.Y-b.Max.Y
	if above > below {
		menu = menu.Above()
	}
	p.menu = menu.WithRowLimit(max(1, min(7, max(above, below)/ui.DropdownRowHeight)))
	p.open, p.slot = true, slot
	for i, choice := range p.ids {
		if choice == id {
			p.first = max(0, i+1-p.menu.VisibleRows(len(p.ids)))
			break
		}
	}
}

func (e *editor) previewInput(clicked bool) {
	p := &e.colors.previews
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		p.open = false
		return
	}
	n := p.menu.VisibleRows(len(p.ids))
	_, wheel := ebiten.Wheel()
	p.first = min(max(0, p.first-int(wheel)), len(p.ids)-n)
	if clicked {
		if row := p.menu.RowAt(e.cursor, n); row >= 0 {
			e.assignPreview(p.slot, p.ids[p.first+row])
		}
		p.open = false
	}
}

func (e *editor) drawPreviewChoices(s *ebiten.Image) {
	p := &e.colors.previews
	if !p.open {
		return
	}
	current := e.previewIDs()[p.slot]
	for row := range p.menu.VisibleRows(len(p.ids)) {
		id := p.ids[p.first+row]
		theme.DrawDropdownOption(s, e.face, p.menu, row, p.label(id), id == current)
	}
}
