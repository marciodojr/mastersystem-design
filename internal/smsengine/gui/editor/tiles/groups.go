package tiles

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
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

func sliceGrid(s tile.Sheet, selection image.Rectangle) (image.Point, string) {
	if selection.Empty() {
		return image.Point{}, tileLabels["slice_selection"]
	}
	grid, ok := s.FrameGrid(image.Rect(0, 0, s.Columns, s.Rows), selection.Size())
	if ok {
		return grid, ""
	}
	if s.Padding != 0 {
		return image.Point{}, tileLabels["slice_padding"]
	}
	return image.Point{}, fmt.Sprintf(tileLabels["slice_size"], selection.Dx(), selection.Dy(), s.Columns, s.Rows)
}

func sliceHint(grid, frame image.Point) string {
	count := grid.X * grid.Y
	if count == 1 {
		return fmt.Sprintf(tileLabels["slice_hint_single"], frame.X, frame.Y)
	}
	return fmt.Sprintf(tileLabels["slice_hint"], count, frame.X, frame.Y)
}

func (e *editor) focusGroup(r image.Rectangle) {
	e.art.selection = image.Rectangle{Min: r.Min.Mul(8), Max: r.Max.Mul(8)}
	e.art.mask = nil
	e.art.step = 8
	e.locateCell(r.Min.Y*e.sheet.layout.Columns + r.Min.X)
	e.centerSelection()
}

func (e *editor) centerSelection() {
	e.zoomAnchor = zoomAnchor{}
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
	if action == "slice" {
		if _, reason := sliceGrid(s, region); reason != "" {
			e.report(reason, true)
			return
		}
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
		e.confirmGroup(next, err, "confirmFrame", boundsSummary(s, region), action)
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
			name := s.Groups[index].Name
			e.confirmGroup(next, err, "confirmRemove", name+" · Artwork will be kept.", action)
			if err == nil {
				d.pendingStatus = "Removed " + name + ". Artwork kept."
			}
			return
		}
		group := &groups[index]
		group.PoseOnly = !group.PoseOnly
		next, err := e.project.WithGroups(s.Set, groups)
		if err != nil {
			e.reviewSheet(next, err)
			return
		}
		status := group.Name + " is available in Map."
		if group.PoseOnly {
			status = group.Name + " is hidden from Map."
		}
		e.commitSheetWithStatus(next, status)
	}
}

// removedCells counts occupied sheet positions, including blank tiles.
// Intersecting with the original sheet also handles growth on the other axis.
func removedCells(s tile.Sheet, keep image.Rectangle) int {
	retained := keep.Intersect(image.Rect(0, 0, s.Columns, s.Rows))
	count := retained.Dx() * retained.Dy()
	if s.Padding > 0 && retained.Max.Y == s.Rows {
		padding := image.Rect(s.Columns-s.Padding, s.Rows-1, s.Columns, s.Rows)
		count -= retained.Intersect(padding).Dx()
	}
	return len(s.Cells) - count
}

func boundsSummary(s tile.Sheet, keep image.Rectangle) string {
	removed := removedCells(s, keep)
	return fmt.Sprintf(tileLabels["crop_summary"], s.Columns, s.Rows, keep.Dx(), keep.Dy(), tileCountLabel(removed))
}

func (e *editor) confirmGroup(next tile.Project, err error, title, message, accept string) {
	if err != nil {
		e.report(err.Error(), true)
		return
	}
	e.sheet.pending = &next
	if accept == "frame" {
		e.sheet.boundsPreview = true
		e.report("Review the new bounds.", false)
	}
	e.confirmDialog.Request(sheetLabel(title), message, sheetLabel(accept))
}

func (e *editor) acceptGroupName(edit *setNameEdit) {
	s := e.sheet.layout
	r := e.selectedRegion()
	name := strings.TrimSpace(edit.name)
	if edit.groupAction == "renameGroup" {
		i := slices.IndexFunc(s.Groups, func(g tile.SheetGroup) bool { return g.ID == edit.groupID })
		if i < 0 {
			e.setName = nil
			return
		}
		previous := s.Groups[i].Name
		if previous == name {
			e.setName = nil
			e.report(tileLabels["group_rename_unchanged"], false)
			return
		}
		groups := slices.Clone(s.Groups)
		groups[i].Name = name
		next, err := e.project.WithGroups(s.Set, groups)
		if err != nil {
			e.report(err.Error(), true)
			return
		}
		e.setName = nil
		e.commitSheetWithStatus(next, fmt.Sprintf(tileLabels["group_renamed"], previous, name))
		return
	}
	frame := r.Size()
	if edit.groupAction == "slice" {
		if name == "" {
			e.report(tileLabels["prefix_required"], true)
			return
		}
		r = image.Rect(0, 0, s.Columns, s.Rows)
	}
	batch, err := s.GroupFrames(r, frame, name)
	if err != nil {
		if conflict, ok := err.(tile.DuplicateGroupName); ok && edit.groupAction == "slice" {
			e.report(fmt.Sprintf(tileLabels["prefix_conflict"], string(conflict)), true)
		} else {
			e.report(err.Error(), true)
		}
		return
	}
	next, err := e.project.WithGroups(s.Set, slices.Concat(s.Groups, batch))
	if err != nil {
		e.report(err.Error(), true)
		return
	}
	e.setName = nil
	if edit.groupAction == "slice" {
		e.sheet.pendingPrefix = edit
		summary := tileLabels["slice_single"]
		if len(batch) > 1 {
			grid, _ := s.FrameGrid(r, frame)
			summary = fmt.Sprintf(tileLabels["slice_count"], len(batch), grid.X, grid.Y)
		}
		e.confirmGroup(next, nil, "confirmSlice", summary, "slice")
		return
	}
	e.art.selectionSource = selectionSource{focusedGroup: batch[0].ID}
	e.commitSheetWithStatus(next, fmt.Sprintf(tileLabels["created_with_size"], name, frame.X, frame.Y))
}

func (e *editor) activeGroup(sel image.Rectangle) int {
	if e.art.wholeSet || sel.Empty() {
		return -1
	}
	return slices.IndexFunc(e.sheet.layout.Groups, func(g tile.SheetGroup) bool {
		return (e.art.focusedGroup == 0 || g.ID == e.art.focusedGroup) && g.Bounds() == sel
	})
}

func (e *editor) groupPanel(screen *ebiten.Image, r image.Rectangle, click func(image.Rectangle, string, bool) bool) {
	d := e.sheet
	s := d.layout
	sel := e.selectedRegion()
	grid, sliceReason := sliceGrid(s, sel)
	active := e.activeGroup(sel)
	button := func(i int, id string, enabled, on bool) bool {
		b := box(r.Min.X+(i%2)*(r.Dx()/2), r.Min.Y+groupActionTop+(i/2)*32, r.Dx()/2-3, 28)
		if !enabled {
			if screen != nil && b.Overlaps(screen.Bounds()) {
				theme.DrawCenteredButton(screen, e.face, b, sheetLabel(id), ui.ButtonDisabled, 1)
				hint := sheetHint(id)
				switch id {
				case "removeGroup":
					hint = tileLabels["remove_group_selection"]
				case "pose":
					hint = tileLabels["pose_selection"]
				case "slice":
					hint = sliceReason
				}
				ui.Hint(screen, b, hint)
			}
			return false
		}
		hit := click(b, sheetLabel(id), on)
		if screen != nil && ui.Hovered(screen, b) {
			hint := sheetHint(id)
			if id == "removeGroup" {
				hint = fmt.Sprintf(hint, s.Groups[active].Name)
			} else if id == "slice" {
				hint = sliceHint(grid, sel.Size())
			}
			ui.Hint(screen, b, hint)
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
		button(2, "slice", sliceReason == "", false) || button(3, "frame", true, false) ||
		button(4, "renameGroup", active >= 0, false) || button(5, "removeGroup", active >= 0, false) {
		return
	}
	if screen != nil {
		e.drawGroupGrid(screen, r, active)
	}
}

// Keep the generated suffixes visible even when the shared prefix is long.
func sliceNames(face *text.GoTextFace, groups []tile.SheetGroup, prefix string, width int) (string, string) {
	first := groups[0].Name
	if len(groups) == 1 {
		return ui.ShortLabel(face, first, width), first
	}
	last := groups[len(groups)-1].Name
	const arrow = " → "
	start, end := strings.TrimPrefix(first, prefix), strings.TrimPrefix(last, prefix)
	fixed, _ := text.Measure(start+arrow+end, face, 0)
	short := ui.ShortLabel(face, prefix, (width-int(fixed)-1)/2)
	return short + start + arrow + short + end, first + arrow + last
}

func (e *editor) drawSliceNames(screen *ebiten.Image, body image.Rectangle) {
	d := e.sheet
	pending, ok := d.pending.SheetFor(d.layout.Set)
	if !ok || len(pending.Groups) <= len(d.layout.Groups) {
		return
	}
	batch := pending.Groups[len(d.layout.Groups):]
	face := &text.GoTextFace{Source: e.face, Size: ui.BodyFontSize}
	label, full := sliceNames(face, batch, strings.TrimSpace(d.pendingPrefix.name), body.Dx())
	body.Min.Y += body.Dy() / 2
	ui.DrawLabel(screen, face, label, body.Min, theme.Text)
	if label != full {
		ui.Hint(screen, body, full)
		ui.PlaceHintAbove(screen, body, e.confirmDialog.Dialog.Bounds)
	}
}
