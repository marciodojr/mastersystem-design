package tiles

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

func (e *editor) updateTileSetLibrary(l editorLayout, click bool) {
	p := &e.setLibrary
	if click && !e.cursor.In(l.inspector) {
		p.nameInput.Blur()
	}
	if e.sheetList(nil, l, click) && !p.pan.Active() && !p.previewScroll.Dragging() && !p.inspector.drag.Dragging() {
		return
	}
	if e.Events.Pressed("cancel") {
		p.review = false
	}
	e.libraryPanel(nil, l, click)
	if p.open && !p.nameInput.Focused() && !p.inspector.drag.Dragging() {
		e.libraryCanvasInput(l.panel, click)
	}
}

func (e *editor) drawLibraryInspector(s *ebiten.Image, l editorLayout) {
	e.libraryPanel(s, l, false)
}

func (p *tileSetLibraryPanel) layoutInspector(r image.Rectangle) expansionLayout {
	const h = ui.PanelButtonHeight
	const gap = ui.PanelButtonGap
	heights := [3]int{h, h + gap + 22, 2*h + gap}
	if len(p.comparison.set.Cells) == 0 {
		heights[1], heights[2] = 0, 0
	} else if p.publish {
		heights[1] = 2*(h+gap) + 2*tilepreview.PaletteGridHeight + gap
	}
	// On short screens Source and colors share the available space. Apply
	// this only to the layout so resizing back restores both user choices.
	stack := p.inspector
	compact := -1
	if r.Dy() < 360 && heights[1] > 0 {
		compact = 1
		if colors := stack.closed[1]; colors != nil && !*colors {
			closed := true
			stack.closed[0] = &closed
		}
	}
	l := stack.layout(r, heights, compact, 0)
	p.inspector.scroll = stack.scroll
	return l
}

func (e *editor) libraryPanel(s *ebiten.Image, l editorLayout, click bool) {
	p := &e.setLibrary
	a := p.layoutInspector(l.inspector)
	s, consumed := e.stackInput(s, l.inspector, &p.inspector, a, click)
	if consumed {
		return
	}
	click = click && e.cursor.In(a.clip)
	keys := [3]string{"library_source", "library_colors", "library_import"}
	if p.publish {
		keys[1], keys[2] = "references", "library_publish"
	}
	ready := len(p.comparison.set.Cells) > 0
	for i, key := range keys {
		if !ready && i > 0 {
			break
		}
		panel := a.panels[i]
		if click && e.cursor.In(panel.Header) {
			p.nameInput.Blur()
			closed := !panel.Body.Empty()
			p.inspector.closed[i] = &closed
			if !closed && i == 0 && l.inspector.Dy() < 360 && !a.panels[1].Body.Empty() {
				// Let the compact layout fold colors only while space is tight.
				p.inspector.closed[1] = nil
			}
			if !closed {
				next := p.layoutInspector(l.inspector)
				p.inspector.scroll += max(0, next.panels[i].Content.Max.Y+ui.PanelButtonGap-next.clip.Max.Y)
			}
			p.review = false
			return
		}
		theme.DrawExpansion(s, e.face, panel, tileLabels[key])
	}
	source := a.panels[0].Content
	if !source.Empty() {
		for i, item := range libraryOps {
			publish := item.id == "publish"
			r := splitRow(source, i, len(libraryOps))
			if s != nil {
				e.button(s, r, item.label, p.publish == publish)
				ui.Hint(s, r, item.hint)
			}
			if click && e.cursor.In(r) {
				e.selectLibrarySource(publish)
				return
			}
		}
	}
	if !ready {
		return
	}
	if colors := a.panels[1].Content; !colors.Empty() {
		if p.publish {
			e.publicationPalettes(s, colors, l.inspector.Dx(), click)
		} else {
			e.libraryComparison(s, colors, click)
		}
	}
	dest := a.panels[2].Content
	if dest.Empty() {
		return
	}
	name := box(dest.Min.X, dest.Min.Y, dest.Dx(), ui.PanelButtonHeight)
	apply := name.Add(image.Pt(0, ui.PanelButtonHeight+ui.PanelButtonGap))
	if s == nil {
		before := p.name
		p.name, _ = ui.EditTextInput(e.face, &p.nameInput, e.Events, name, e.cursor, click, p.name, setNameLimit, nil)
		if before != p.name {
			p.review = false
		}
		if click && e.cursor.In(apply) {
			e.applyLibraryAction()
		}
		return
	}
	theme.DrawTextInput(s, e.face, name, p.nameInput, p.name, tileLabels["name"], true)
	nameHint := "library_name"
	label, hint := "import_set", "library_copy"
	if p.publish {
		nameHint = "library_publish_name"
		label, hint = "review", "library_review"
		if p.review {
			label, hint = "confirm", "library_confirm"
		}
	}
	ui.Hint(s, name, tileLabels[nameHint])
	if !p.hasCopyName() {
		theme.DrawCenteredButton(s, e.face, apply, tileLabels[label], ui.ButtonDisabled, 1)
		ui.Hint(s, apply, tileLabels["library_required"])
		return
	}
	e.button(s, apply, tileLabels[label], true)
	ui.Hint(s, apply, tileLabels[hint])
}

func (e *editor) libraryComparison(s *ebiten.Image, r image.Rectangle, click bool) bool {
	c := &e.setLibrary.comparison
	for i, id := range []string{"original_colors", "game_zero", "game_one"} {
		b := splitRow(box(r.Min.X, r.Min.Y, r.Dx(), ui.PanelButtonHeight), i, 3)
		if click && e.cursor.In(b) {
			if err := c.render(i, e.mapBank(max(0, i-1))); err != nil {
				e.report(err.Error(), true)
			}
			return true
		}
		if s != nil {
			e.button(s, b, tileLabels[id], i == c.mode)
			hint := tileLabels["library_artwork"]
			if i > 0 {
				hint = fmt.Sprintf(tileLabels["library_game"], i-1)
			}
			ui.Hint(s, b, hint)
		}
	}
	if s != nil {
		summary := tileLabels["library_original"]
		if c.mode != 0 {
			summary = fmt.Sprintf(tileLabels["library_changed"], c.changed, len(c.set.Cells))
		}
		e.caption(s, box(r.Min.X, r.Max.Y-22, r.Dx(), 22), summary)
	}
	return false
}

func (e *editor) publicationPalettes(s *ebiten.Image, body image.Rectangle, inspectorWidth int, click bool) {
	const gap = ui.PanelButtonGap
	const step = ui.PanelButtonHeight + gap
	const previewSize = 64
	p := &e.setLibrary
	set := e.publicationSet()
	pair := e.artworkPair(set)
	for i, colors := range pair {
		b := box(body.Min.X, body.Min.Y+i*step, body.Dx()-previewSize-gap, ui.PanelButtonHeight)
		if click && e.cursor.In(b) {
			p.referenceSlot = i
		}
		if s == nil {
			continue
		}
		label := fmt.Sprintf("Slot %d", i)
		if e.palettes != nil {
			if index := e.palettes.Index(set.PaletteIDs[i]); index >= 0 {
				label += " · " + e.palettes.Assets[index].Name
			}
		}
		face := &text.GoTextFace{Source: e.face, Size: ui.ButtonFontSize}
		e.button(s, b, ui.ShortLabel(face, label, b.Dx()-10), p.referenceSlot == i)
		ui.Hint(s, b, label+" · Preview the selected tile in this artwork palette")
		y := body.Min.Y + 2*step + i*(tilepreview.PaletteGridHeight+gap)
		grid := tilepreview.PaletteBounds(body, y, inspectorWidth)
		if p.referenceSlot == i {
			// The scrollbar leaves little room on either side.
			rect(s, box(grid.Min.X, grid.Min.Y-4, grid.Dx(), 2), theme.Focus)
			rect(s, box(grid.Min.X, grid.Max.Y+2, grid.Dx(), 2), theme.Focus)
		}
		tilepreview.DrawPaletteGrid(s, e.face, grid, colors, false)
	}
	if s != nil {
		set := &p.comparison.set
		cell := set.Cells[p.cell]
		tilepreview.Draw(s, image.Pt(body.Max.X-previewSize, body.Min.Y+1), 8, cell.Transform.Apply(set.Patterns[cell.Pattern]), pair[p.referenceSlot], false)
	}
}
