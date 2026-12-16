package tiles

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

const (
	groupHeader = 132
	groupRow    = 54
)

func (e *editor) fillRegion() {
	if e.art.selection.Empty() {
		e.report("Select pixels or tiles to fill.", true)
		return
	}
	e.applyPixels("fillRegion")
}

func (e *editor) selectedRegion() image.Rectangle {
	r := e.art.selection
	if r.Empty() || e.art.mask != nil || r.Min.X%8 != 0 || r.Min.Y%8 != 0 || r.Max.X%8 != 0 || r.Max.Y%8 != 0 {
		return image.Rectangle{}
	}
	return image.Rectangle{Min: r.Min.Div(8), Max: r.Max.Div(8)}
}

func (e *editor) focusGroup(r image.Rectangle) {
	e.art.selection = image.Rectangle{Min: r.Min.Mul(8), Max: r.Max.Mul(8)}
	e.art.mask = nil
	e.art.step = 8
	e.locateCell(r.Min.Y*e.sheet.layout.Columns + r.Min.X)
	e.zoomShift = image.Point{}
	l := e.layout()
	center := e.art.selection.Min.Add(e.art.selection.Size().Div(2)).Add(l.inset).Mul(l.pixelSize)
	e.panned = true
	e.pixelOffset = l.panel.Content(l.content.Bounds.Size(), center.Sub(l.panel.Viewport.Size().Div(2))).Offset
}

func (e *editor) groupAction(action string, index int) {
	d := e.sheet
	s := d.layout
	region := e.selectedRegion()
	if action == "colors" {
		d.groupsOpen = false
		e.colors.scroll = 0
		return
	}
	if action == "frame" && e.art.selection.Empty() {
		// Use the existing size preview when adding blank margins.
		e.arrangement = &s
		return
	}
	if region.Empty() {
		e.report("Select a rectangle of whole tiles.", true)
		return
	}
	switch action {
	case "frame":
		if region == image.Rect(0, 0, s.Columns, s.Rows) {
			e.report("These are already the saved bounds.", false)
			return
		}
		next, err := e.project.FrameSheet(s.Set, region, s.Cells[d.active].Palette)
		e.confirmGroup(next, err, "confirmFrame", fmt.Sprintf("Keep %d × %d tiles. Artwork outside will be removed.", region.Dx(), region.Dy()), action)
	case "newGroup", "slice", "renameGroup":
		edit := &setNameEdit{groupAction: action}
		if action == "renameGroup" {
			edit.name = s.Groups[index].Name
			edit.groupID = s.Groups[index].ID
		}
		edit.field.Focus(edit.name)
		e.setName = edit
	case "pose", "visible", "removeGroup":
		groups := slices.Clone(s.Groups)
		if action == "removeGroup" {
			next, err := e.project.WithGroups(s.Set, slices.Delete(groups, index, index+1))
			e.confirmGroup(next, err, "confirmRemove", s.Groups[index].Name+" · Artwork will be kept.", action)
			return
		}
		groups[index].PoseOnly = !groups[index].PoseOnly
		next, err := e.project.WithGroups(s.Set, groups)
		e.reviewSheet(next, err, false)
	}
}

func (e *editor) confirmGroup(next tile.Project, err error, title, message, accept string) {
	if err == nil && e.checkSheet != nil {
		_, err = e.checkSheet(next)
	}
	if err != nil {
		e.report(err.Error(), true)
		return
	}
	e.sheet.pending = &next
	e.confirmDialog.Request(sheetLabel(title), message, sheetLabel(accept))
}

func (e *editor) acceptGroupName(edit *setNameEdit) {
	s := e.sheet.layout
	r := e.selectedRegion()
	name := strings.TrimSpace(edit.name)
	if edit.groupAction == "renameGroup" {
		groups := slices.Clone(s.Groups)
		i := slices.IndexFunc(groups, func(g tile.SheetGroup) bool { return g.ID == edit.groupID })
		if i < 0 {
			e.setName = nil
			return
		}
		groups[i].Name = name
		next, err := e.project.WithGroups(s.Set, groups)
		if err != nil {
			e.report(err.Error(), true)
			return
		}
		e.setName = nil
		if name != s.Groups[i].Name {
			e.reviewSheet(next, nil, false)
		}
		return
	}
	frame := r.Size()
	if edit.groupAction == "slice" {
		r = image.Rect(0, 0, s.Columns, s.Rows)
	}
	batch, err := s.GroupFrames(r, frame, name)
	if err != nil {
		e.report(err.Error(), true)
		return
	}
	next, err := e.project.WithGroups(s.Set, slices.Concat(s.Groups, batch))
	e.setName = nil
	if edit.groupAction == "slice" {
		e.confirmGroup(next, err, "confirmSlice", fmt.Sprintf("%d × %d frames, left to right by row. %s → %s", s.Columns/frame.X, s.Rows/frame.Y, batch[0].Name, batch[len(batch)-1].Name), "slice")
		return
	}
	if err == nil {
		e.sheet.focusedGroup = batch[0].ID
	}
	e.reviewSheet(next, err, false)
}

// Render and hit-test the same scrollable inspector rows. Pose thumbnails share
// a scale and a bottom-center origin so frame-to-frame movement stays visible.
func (e *editor) groupPanel(screen *ebiten.Image, r image.Rectangle, click func(image.Rectangle, string, bool) bool) {
	d := e.sheet
	s := d.layout
	sel := e.selectedRegion()
	active := slices.IndexFunc(s.Groups, func(g tile.SheetGroup) bool { return g.ID == d.focusedGroup && g.Bounds() == sel })
	if active < 0 {
		active = slices.IndexFunc(s.Groups, func(g tile.SheetGroup) bool { return g.Bounds() == sel })
	}
	button := func(i int, id string, on bool) bool {
		b := box(r.Min.X+(i%2)*(r.Dx()/2), r.Min.Y+(i/2)*32, r.Dx()/2-3, 28)
		hit := click(b, sheetLabel(id), on)
		if screen != nil {
			ui.Hint(screen, b, sheetHint(id))
		}
		if hit {
			e.groupAction(id, active)
		}
		return hit
	}
	for i, id := range []string{"colors", "newGroup", "slice", "frame"} {
		if button(i, id, false) {
			return
		}
	}
	if active >= 0 {
		pose := s.Groups[active].PoseOnly
		id := "pose"
		if pose {
			id = "visible"
		}
		if button(4, "renameGroup", false) || button(5, "removeGroup", false) || button(6, id, pose) {
			return
		}
	}
	if e.placeSheet != nil {
		b := box(r.Min.X+r.Dx()/2, r.Min.Y+96, r.Dx()/2-3, 28)
		if click(b, sheetLabel("place"), false) {
			a := e.art.area()
			e.placeSheet(s.Set, image.Rectangle{Min: a.Min.Div(8), Max: a.Max.Add(image.Pt(7, 7)).Div(8)}, e.art.placementMask())
			return
		}
		if screen != nil {
			ui.Hint(screen, b, sheetHint("place"))
		}
	}
	maxSide := 1
	for _, g := range s.Groups {
		maxSide = max(maxSide, g.Width, g.Height)
	}
	for i := -1; i < len(s.Groups); i++ {
		b := box(r.Min.X, r.Min.Y+groupHeader+(i+1)*groupRow, r.Dx(), groupRow-4)
		if screen != nil && !b.Overlaps(screen.Bounds()) {
			continue
		}
		region := image.Rect(0, 0, s.Columns, s.Rows)
		name := sheetLabel("whole")
		side := max(s.Columns, s.Rows)
		if i >= 0 {
			g := s.Groups[i]
			region = g.Bounds()
			name = g.Name
			side = maxSide
			if g.PoseOnly {
				name += " · Pose"
			}
		}
		if click(b, "", i == active && i >= 0 || i < 0 && active < 0 && sel == region) {
			d.focusedGroup = 0
			if i >= 0 {
				d.focusedGroup = s.Groups[i].ID
			}
			e.focusGroup(region)
			return
		}
		if screen == nil {
			continue
		}
		e.caption(screen, box(b.Min.X+54, b.Min.Y, b.Dx()-56, b.Dy()), name)
		ui.Hint(screen, b, fmt.Sprintf("Select %s · %d × %d tiles", name, region.Dx(), region.Dy()))
		e.groupPreview(screen, b, region, side)
	}
}

func (e *editor) groupPreview(screen *ebiten.Image, b, r image.Rectangle, side int) {
	d := e.sheet
	size := max(1, 44/side)
	// Downsample large sheets to the same small preview area.
	scale := max(1, size/8)
	if size >= 8 {
		size = scale * 8
	}
	x0, y0 := b.Min.X+25-r.Dx()*size/2, b.Max.Y-3-r.Dy()*size
	for y := range r.Dy() {
		for x := range r.Dx() {
			i := (y+r.Min.Y)*d.layout.Columns + x + r.Min.X
			if i >= len(d.pixels) {
				continue
			}
			pos := image.Pt(x0+x*size, y0+y*size)
			bank := e.bank(d.layout.Cells[i].Palette == 1)
			if size >= 8 {
				tilepreview.Draw(screen, pos, scale, d.pixels[i], bank, false)
			} else {
				if !pos.In(box(b.Min.X, b.Min.Y, 50, b.Dy())) {
					continue
				}
				for py := range size {
					for px := range size {
						ink := d.pixels[i][py*8/size*8+px*8/size]
						rect(screen, box(pos.X+px, pos.Y+py, 1, 1), tilepreview.Color(bank[ink]))
					}
				}
			}
		}
	}
}
