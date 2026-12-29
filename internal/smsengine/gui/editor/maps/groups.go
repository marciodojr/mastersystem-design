package maps

import (
	"image"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/groupgrid"
)

type groupChoice struct {
	set                  tile.SetID
	region               image.Rectangle
	name, title, setName string
	named                bool
	sourcePalette        int
	id                   uint64
}

// A group may contain both banks. Do not indicate a single source bank in that case.
const mixedPalette = -1

func groupPalette(s tile.Sheet, region image.Rectangle) int {
	bank := mixedPalette
	for y := region.Min.Y; y < region.Max.Y; y++ {
		for x := region.Min.X; x < region.Max.X; x++ {
			i := y*s.Columns + x
			if i >= len(s.Cells) {
				return bank
			}
			next := int(s.Cells[i].Palette)
			if bank != mixedPalette && bank != next {
				return mixedPalette
			}
			bank = next
		}
	}
	return bank
}

func (r *Room) paletteChoice() int {
	if r.overridePalette {
		return int(r.palette)
	}
	return r.group.sourcePalette
}

func groupChoices(p tile.Project, filter tile.SetID, query string) []groupChoice {
	if p.Catalog == nil {
		return nil
	}
	query = strings.ToLower(strings.TrimSpace(query))
	var choices []groupChoice
	for _, set := range p.Catalog.Sets {
		if filter != 0 && filter != set.ID {
			continue
		}
		s, ok := p.SheetFor(set.ID)
		if !ok {
			continue
		}
		add := func(name string, r image.Rectangle, id uint64) {
			if !strings.Contains(strings.ToLower(set.Name+" "+name), query) {
				return
			}
			title := name
			if filter == 0 {
				name = name + " · " + set.Name
			}
			choices = append(choices, groupChoice{sourcePalette: groupPalette(s, r), set: set.ID, region: r, name: name, title: title, setName: set.Name, named: id != 0, id: id})
		}
		add("Whole set", image.Rect(0, 0, s.Columns, s.Rows), 0)
		for _, g := range s.Groups {
			if !g.PoseOnly {
				add(g.Name, g.Bounds(), g.ID)
			}
		}
	}
	return choices
}

type groupBrowser struct {
	hoverStamp      stampPreview
	groups          []groupChoice
	group           groupChoice
	overridePalette bool
	strokeProject   *tile.Project
	strokeAnchor    image.Point
	brushStatus     string
}

func (r *Room) syncGroups(p tile.Project) {
	r.hoverStamp.key = stampKey{}
	r.groups = groupChoices(p, r.PickerFilter.Set, "")
	if len(r.groups) == 0 && r.PickerFilter.Set != 0 {
		r.PickerFilter.Set = 0
		r.groups = groupChoices(p, 0, "")
	}
	r.FilterPicker()
	if i := r.groupIndex(); i >= 0 {
		r.group = r.groups[i]
	} else {
		r.clearBrush()
	}
}

func (r *Room) FilterPicker() {
	r.filteredGroups = groupgrid.Filter(r.filteredGroups, r.Search, len(r.groups), r.groupName)
	r.PickerInvalid = true
}

func (r *Room) groupIndex() int {
	for i, c := range r.groups {
		if c.set == r.group.set && c.id == r.group.id {
			return i
		}
	}
	return -1
}

func (r *Room) resetGroupAppearance() {
	r.Transform = tilemap.Identity
	r.overridePalette = false
}

func (r *Room) useGroup(i int) {
	r.group = r.groups[i]
	r.resetGroupAppearance()
	r.RevealPicker = true
}

func (r *Room) clearBrush() {
	r.group = groupChoice{}
	r.resetGroupAppearance()
}

func (r *Room) groupName(i int) string { return r.groups[i].name }

func (r *Room) groupHint(i int) string {
	return groupgrid.ThumbnailHint(r.groupName(i), r.groups[i].region)
}

func (r *Room) brushPalette() *byte {
	if r.overridePalette {
		return &r.palette
	}
	return nil
}

func sourceFor(p tile.Project, id tile.SetID) groupgrid.Source {
	s, _ := p.SheetFor(id)
	pix, _ := p.SheetPixels(id)
	return groupgrid.Source{Sheet: s, Pixels: pix}
}

func (w *Editor) drawActiveGroup(screen *ebiten.Image, l Layout, p tile.Project) {
	r := &w.Room
	c := r.group
	preview := groupgrid.Preview{Name: c.title, SetName: c.setName, Region: c.region, Transform: r.Transform,
		Colors: r.MapPalettes(p), Palette: r.palette, Override: r.overridePalette, Mixed: r.paletteChoice() == mixedPalette}
	if set, ok := w.colorSet(p); ok {
		pair, err := w.Palettes.Catalog.ArtworkPair(set)
		preview.Artwork, preview.Compare = pair, err == nil && (pair != preview.Colors || r.overridePalette)
	}
	r.Browser.DrawPreview(screen, theme, w.Face.Source, l.BrushPreview, l.BrushInfo, preview, r.PickerInvalid, func() groupgrid.Source { return sourceFor(p, c.set) })
}

func (w *Editor) drawGroupBrowser(screen *ebiten.Image, l Layout, p tile.Project) {
	r := &w.Room
	w.drawAssetSearch(screen, "tile_search", l.Search, r.SearchField)
	ui.Hint(screen, l.Search, "Filter groups by name")
	for i, control := range Inspector.TilesetControls {
		b := l.PickerOption(i)
		if control.Option == tilesetGrid {
			r.Browser.DrawGridToggle(screen, theme, w.Face.Source, b, "Toggle group borders")
		} else {
			w.inspectorButton(screen, b, "skip", control.Label, r.skipBlanks, true)
			ui.Hint(screen, b, "Leave blank group cells unchanged when painting")
		}
	}
	r.clampPicker(l)
	sources := map[tile.SetID]groupgrid.Source{}
	r.Browser.Draw(screen, theme, l.groupGrid(), groupgrid.Items{
		Slots: r.filteredGroups, Selected: r.groupIndex(), Hint: r.groupHint,
		Colors: r.MapPalettes(p), Dirty: r.PickerInvalid,
		Picture: func(index int) (groupgrid.Source, image.Rectangle) {
			c := r.groups[index]
			if _, ok := sources[c.set]; !ok {
				sources[c.set] = sourceFor(p, c.set)
			}
			return sources[c.set], c.region
		},
	})
	r.PickerInvalid = false
}

func (r *Room) groupSize() image.Point {
	_, size := tilemap.TransformPoint(image.Point{}, r.group.region.Size(), r.Transform)
	return size
}

func (r *Room) drawGroupFootprint(view *ebiten.Image, origin, cell image.Point) {
	if r.Placement.Active() {
		cell = r.strokeAnchor
	}
	size := r.groupSize()
	outlineTile(view, image.Rectangle{Min: origin.Add(cell.Mul(r.CellSize())), Max: origin.Add(cell.Add(size).Mul(r.CellSize()))}, theme.Accent, 2)
}

// BrushName identifies the picture currently selected in the Map inspector.
func (r *Room) BrushName() string { return r.group.name }

// Pick only complete brushes. The room stores cells, so a shared pattern alone
// cannot identify which group was used to paint it.
func (r *Room) pickCell(cursor image.Point, p tile.Project) {
	at, ok := r.CellAt(cursor)
	if !ok || r.Visual == nil {
		return
	}
	cell := r.Visual[at.Y][at.X]
	var best groupChoice
	var orientation tile.Transform
	var override bool
	for _, c := range groupChoices(p, 0, "") {
		if c.region.Dx()*c.region.Dy() <= best.region.Dx()*best.region.Dy() {
			continue
		}
		stamp, _, err := tilemap.SheetStamp(p, c.set, c.region, tile.Identity, nil, cell.Priority, r.skipBlanks)
		if err != nil || len(stamp.Cells) == 0 {
			continue
		}
		if t, uniform, ok := stamp.Match(r.Layers, at, cell.Palette); ok {
			best, orientation, override = c, t, uniform
		}
	}
	if best.set == 0 {
		return
	}
	if r.PickerFilter.Set != best.set {
		r.PickerFilter.Set = 0
	}
	r.Search = ""
	r.group = best
	r.SyncPicker(p)
	r.Transform, r.Priority = orientation, cell.Priority
	r.overridePalette, r.palette = override, cell.Palette
	r.RevealPicker = true
}

func (r *Room) pickerSearchChanged() {
	r.FilterPicker()
	r.Browser.ResetScroll()
	r.RevealPicker = strings.TrimSpace(r.Search) == ""
}
