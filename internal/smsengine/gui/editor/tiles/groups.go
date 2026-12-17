package tiles

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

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
		e.reviewSheet(next, err)
	}
}

func (e *editor) confirmGroup(next tile.Project, err error, title, message, accept string) {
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
			e.reviewSheet(next, nil)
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
	e.reviewSheet(next, err)
}

func (e *editor) groupPanel(screen *ebiten.Image, r image.Rectangle, click func(image.Rectangle, string, bool) bool) {
	d := e.sheet
	s := d.layout
	sel := e.selectedRegion()
	active := slices.IndexFunc(s.Groups, func(g tile.SheetGroup) bool { return g.ID == d.focusedGroup && g.Bounds() == sel })
	if active < 0 {
		active = slices.IndexFunc(s.Groups, func(g tile.SheetGroup) bool { return g.Bounds() == sel })
	}
	button := func(i int, id string, enabled, on bool) bool {
		b := box(r.Min.X+(i%2)*(r.Dx()/2), r.Min.Y+groupActionTop+(i/2)*32, r.Dx()/2-3, 28)
		if !enabled {
			if screen != nil && b.Overlaps(screen.Bounds()) {
				theme.DrawCenteredButton(screen, e.face, b, sheetLabel(id), ui.ButtonDisabled, 1)
				ui.Hint(screen, b, sheetHint(id))
			}
			return false
		}
		hit := click(b, sheetLabel(id), on)
		if screen != nil {
			ui.Hint(screen, b, sheetHint(id))
		}
		if hit {
			e.groupAction(id, active)
		}
		return hit
	}
	pose := active >= 0 && s.Groups[active].PoseOnly
	visibility := "pose"
	if pose {
		visibility = "visible"
	}
	if button(0, "newGroup", !sel.Empty(), false) || button(1, visibility, active >= 0, pose) ||
		button(2, "slice", !sel.Empty(), false) || button(3, "frame", true, false) ||
		button(4, "renameGroup", active >= 0, false) || button(5, "removeGroup", active >= 0, false) {
		return
	}
	if screen != nil {
		e.drawGroupGrid(screen, r, active)
	}
}
