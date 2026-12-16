package maps

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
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

type previewKey struct {
	choice    groupChoice
	transform tile.Transform
	palette   byte
	override  bool
	colors    tile.PalettePair
}

type groupBrowser struct {
	cachedBrush     previewKey
	pickerColors    tile.PalettePair
	groups          []groupChoice
	group           groupChoice
	overridePalette bool
	strokeProject   *tile.Project
	strokeAnchor    image.Point
	brushStatus     string
}

func (r *Room) syncGroups(p tile.Project) {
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
	q := strings.ToLower(strings.TrimSpace(r.Search))
	r.filteredGroups = r.filteredGroups[:0]
	for i, g := range r.groups {
		if strings.Contains(strings.ToLower(g.name), q) {
			r.filteredGroups = append(r.filteredGroups, i)
		}
	}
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

func (r *Room) useGroup(i int) {
	r.group = r.groups[i]
	r.Transform = tilemap.Identity
	r.overridePalette = false
	r.RevealPicker = true
}

func (r *Room) clearBrush() {
	r.group = groupChoice{}
	r.Transform = tilemap.Identity
	r.overridePalette = false
}

func groupCell(zoom int) int { return min(112, max(40, zoom*16)) }

func (r *Room) brushPalette() *byte {
	if r.overridePalette {
		return &r.palette
	}
	return nil
}

type groupSource struct {
	sheet  tile.Sheet
	pixels []tile.Tile
}

func sourceFor(p tile.Project, id tile.SetID) groupSource {
	s, _ := p.SheetFor(id)
	pix, _ := p.SheetPixels(id)
	return groupSource{s, pix}
}

func (src groupSource) paint(img *image.RGBA, box, region image.Rectangle, colors [2][tile.Colors]color.RGBA, t tile.Transform, palette *byte) {
	if region.Empty() {
		return
	}
	extent := region.Size().Mul(tile.Side)
	_, oriented := tilemap.TransformPoint(image.Point{}, extent, t)
	size := extent.Mul(box.Dx()).Div(oriented.X)
	if oriented.Y*box.Dx() > oriented.X*box.Dy() {
		size = extent.Mul(box.Dy()).Div(oriented.Y)
	}
	size = image.Pt(max(1, size.X), max(1, size.Y))
	_, rotated := tilemap.TransformPoint(image.Point{}, size, t)
	origin := box.Min.Add(box.Size().Sub(rotated).Div(2))
	for y := 0; y < size.Y; y++ {
		for x := 0; x < size.X; x++ {
			sx, sy := x*extent.X/size.X, y*extent.Y/size.Y
			i := (region.Min.Y+sy/tile.Side)*src.sheet.Columns + region.Min.X + sx/tile.Side
			if i >= len(src.pixels) || i >= len(src.sheet.Cells) {
				continue
			}
			bank := src.sheet.Cells[i].Palette
			if palette != nil {
				bank = *palette
			}
			at, _ := tilemap.TransformPoint(image.Pt(x, y), size, t)
			img.SetRGBA(origin.X+at.X, origin.Y+at.Y, colors[bank][src.pixels[i][sy%tile.Side*tile.Side+sx%tile.Side]])
		}
	}
}

func (w *Editor) drawActiveGroup(screen *ebiten.Image, l Layout, p tile.Project) {
	r := &w.Room
	box := l.BrushPreview
	info := l.BrushInfo.Inset(inspectorGap)
	ui.FillRect(screen, box, theme.Background)
	at := image.Pt(info.Min.X, info.Min.Y+(info.Dy()-60)/2)
	c := r.group
	if c.set == 0 {
		ui.DrawButtonLabel(screen, w.Face.Source, "Select a group", at, theme.SecondaryText)
		return
	}
	resized := r.brush == nil || r.brush.Bounds().Size() != box.Size()
	if resized {
		if r.brush != nil {
			r.brush.Dispose()
		}
		r.brush = ebiten.NewImage(box.Dx(), box.Dy())
	}
	key := previewKey{c, r.Transform, r.palette, r.overridePalette, r.MapPalettes(p)}
	if resized || r.PickerInvalid || r.cachedBrush != key {
		img := image.NewRGBA(r.brush.Bounds())
		sourceFor(p, c.set).paint(img, img.Bounds().Inset(4), c.region, tilepreview.Colors(key.colors), r.Transform, r.brushPalette())
		r.brush.WritePixels(img.Pix)
		r.cachedBrush = key
	}
	DrawScaled(screen, r.brush, box.Min, 1)
	_, size := tilemap.TransformPoint(image.Point{}, c.region.Size(), r.Transform)
	ui.DrawButtonLabel(screen, w.Face.Source, w.Short(c.title, info.Dx()), at, theme.Text)
	ui.DrawButtonLabel(screen, w.Face.Source, w.Short(c.setName, info.Dx()), at.Add(image.Pt(0, 21)), theme.SecondaryText)
	dimensions := fmt.Sprintf("%d × %d tiles", size.X, size.Y)
	if r.paletteChoice() == mixedPalette {
		dimensions += " · P0 + P1"
	}
	ui.DrawButtonLabel(screen, w.Face.Source, dimensions, at.Add(image.Pt(0, 42)), theme.SecondaryText)
	ui.Hint(screen, box.Union(l.BrushInfo), c.title+" · "+c.setName+" · "+dimensions)
}

func (w *Editor) drawGroupBrowser(screen *ebiten.Image, l Layout, p tile.Project) {
	r := &w.Room
	w.drawAssetSearch(screen, "tile_search", l.Search, r.SearchField)
	for i, control := range Inspector.TilesetControls {
		active, hint := r.skipBlanks, "Leave blank group cells unchanged when painting"
		if control.Option == tilesetGrid {
			active, hint = !r.hideThumbnailGrid, "Show borders around group pictures"
		}
		w.inspectorButton(screen, l.PickerOption(i), control.Label, active, true)
		ui.Hint(screen, l.PickerOption(i), hint)
	}
	r.clampPicker(l)
	ui.FillRect(screen, l.PickerPanel, theme.Background)
	start, end := assetWindow(r.PickerRow, l.PickerColumns, l.PickerRows, len(r.filteredGroups))
	key := [4]int{start, end, l.PickerColumns, l.PickerRows}
	if r.picker == nil || r.picker.Bounds().Size() != l.Picker.Size() {
		if r.picker != nil {
			r.picker.Dispose()
		}
		r.picker = ebiten.NewImage(l.Picker.Dx(), l.Picker.Dy())
		r.PickerInvalid = true
	}
	rect := func(i int) image.Rectangle {
		at := image.Pt(i%l.PickerColumns, i/l.PickerColumns).Mul(l.PickerCell)
		return image.Rectangle{Min: at, Max: at.Add(image.Pt(l.PickerCell, l.PickerCell))}
	}
	visible := r.filteredGroups[start:end]
	if r.PickerInvalid || r.pickerKey != key || r.pickerColors != r.MapPalettes(p) {
		r.pickerColors = r.MapPalettes(p)
		img := image.NewRGBA(r.picker.Bounds())
		sources := map[tile.SetID]groupSource{}
		colors := tilepreview.Colors(r.MapPalettes(p))
		for i, index := range visible {
			c := r.groups[index]
			if _, ok := sources[c.set]; !ok {
				sources[c.set] = sourceFor(p, c.set)
			}
			sources[c.set].paint(img, rect(i).Inset(3), c.region, colors, tilemap.Identity, nil)
		}
		r.picker.WritePixels(img.Pix)
		r.pickerKey = key
		r.PickerInvalid = false
	}
	DrawScaled(screen, r.picker, l.Picker.Min, 1)
	selected := r.groupIndex()
	for i, index := range visible {
		b := rect(i).Add(l.Picker.Min)
		ui.Pointer(screen, b)
		ui.Hint(screen, b, r.groups[index].name)
		if index == selected {
			outlineTile(screen, b, theme.Accent, 2)
		} else if !r.hideThumbnailGrid {
			outlineTile(screen, b, theme.Control, 1)
		}
	}
	theme.DrawScrollbar(screen, r.PickerScrollbar(l, len(r.filteredGroups)))
}

func (r *Room) drawGroupFootprint(view *ebiten.Image, origin, cell image.Point) {
	if r.Placement.Active() {
		cell = r.strokeAnchor
	}
	_, size := tilemap.TransformPoint(image.Point{}, r.group.region.Size(), r.Transform)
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
