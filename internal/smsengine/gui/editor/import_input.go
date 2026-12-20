package editor

import (
	"fmt"
	"image"

	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/marciodojr/mastersystem-design/internal/edit"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/artwork"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/tiles"
)

func (a *artImport) resetGrid() {
	a.importDraft = importDraft{}
	a.edits = nil
	a.pixel = image.Point{}
	a.zoom = 0
	a.pan = image.Point{}
	a.panning = false
}

// Center a fitting sheet. For larger sheets clamp the pan to keep the edges reachable.
func (a *artImport) gridBounds(view image.Rectangle) (image.Rectangle, int) {
	size := a.review.Grid.Bounds().Size()
	z := a.zoom
	if z == 0 {
		z = max(1, min(32, view.Dx()/size.X, view.Dy()/size.Y))
	}
	size = size.Mul(z)
	center := func(d, p int) int {
		if d >= 0 {
			return d / 2
		}
		return max(d, min(0, p))
	}
	origin := view.Min.Add(image.Pt(center(view.Dx()-size.X, a.pan.X), center(view.Dy()-size.Y, a.pan.Y)))
	return image.Rectangle{Min: origin, Max: origin.Add(size)}, z
}

func (w *workspace) editGrid(in interaction.Input, l importLayout) {
	a := w.importer
	if a.review == nil {
		return
	}
	c := in.Cursor
	bounds, z := a.gridBounds(l.grid)
	if !in.Right.Down {
		a.panning = false
	}
	if a.panning {
		a.pan = c.Sub(a.drag)
		return
	}
	if !c.In(l.grid) {
		return
	}
	if in.Right.Clicked {
		a.panning = true
		a.drag = c.Sub(bounds.Min.Sub(l.grid.Min))
		return
	}
	if x, y, zoom := in.CanvasWheelAt(c, l.grid); zoom != 0 {
		step := 2
		if zoom < 0 {
			step = -2
		}
		a.zoom = max(1, min(48, z+step))
		a.pan = c.Sub(l.grid.Min).Sub(c.Sub(bounds.Min).Mul(a.zoom).Div(z))
		return
	} else if x != 0 || y != 0 {
		offset := ui.ScrollCanvas(l.grid.Min.Sub(bounds.Min), bounds.Size().Sub(l.grid.Size()), x, y)
		a.pan = image.Point{}.Sub(offset)
		return
	}
	if !a.enabled("grid") || !in.Left.Clicked || !c.In(bounds) {
		return
	}
	a.pixel = c.Sub(bounds.Min).Div(z)
	if a.selecting() {
		// Keep the pixel selection and tool until the tile preview commits.
		a.rangeSelection = a.tool == "selectPixels" && in.Held("tile.range_selection")
		a.selectionToggle = !a.rangeSelection && in.Held("tile.toggle_selection")
		a.selectionAnchor = a.pixel
		a.previewSelection(a.pixel)
		return
	}
	if a.tool == "erase" && in.Left.Down {
		a.erasing = map[image.Point]bool{a.pixel: true}
		return
	}
	w.usePixelTool(a.pixel)
}

func (a *artImport) pixelIndex(p image.Point) byte {
	r := a.review.Result
	cell := r.Cells[p.Y/8*r.Recipe.Columns+p.X/8]
	return cell.Transform.Apply(r.Patterns[cell.Pattern])[p.Y%8*8+p.X%8]
}

func (w *workspace) usePixelTool(p image.Point) {
	a := w.importer
	a.pixel = p
	if a.tool == "pick" {
		a.ink = a.pixelIndex(p)
		a.tool = "pencil"
		return
	}
	if a.selecting() {
		a.selectionToggle = false
		a.selectionAnchor = p
		a.previewSelection(p)
		a.commitSelection()
		return
	}
	before := a.snapshot()
	ink := a.ink
	if a.tool == "erase" {
		ink = 0
	}
	a.edits = slices.DeleteFunc(a.edits, func(e artwork.Correction) bool { return e.X == p.X && e.Y == p.Y })
	a.edits = append(a.edits, artwork.Correction{Pixel: artwork.Pixel{X: p.X, Y: p.Y, Index: ink}, Scope: "local"})
	a.record(before)
	w.previewImport()
}

func (w *workspace) updateImport(in interaction.Input) {
	a := w.importer
	if a.folder != "" {
		folder, browser := a.folder, layoutBrowser(w.Size)
		switch action, path := a.fileBrowser.update(in, browser); action {
		case browserStay:
			// A child entry can occupy the same row as its parent folder.
			if in.Left.Clicked && in.Cursor.In(browser.files) && a.folder != folder {
				w.dismissClick.Start(time.Now(), in.Cursor)
			}
		case browserCancel:
			if in.Left.Clicked && in.Cursor.In(browser.cancel) {
				w.dismissClick.Start(time.Now(), in.Cursor)
			}
			w.cancelArtworkPicker()
		case browserSelect:
			w.selectArtwork(path)
		}
		return
	}
	l := a.layout(w.Size)
	if a.replace.Open {
		if importStep(in) != 0 {
			a.cancelFocused = !a.cancelFocused
			return
		}
		action := a.replace.Update(in, w.Size, in.Cursor, in.Left.Clicked)
		if importActivate(in) && action != ui.DialogCancel {
			a.replace.Open = false
			if a.cancelFocused {
				return
			}
			action = ui.DialogConfirm
		}
		if action == ui.DialogConfirm {
			a.chooseArtwork(filepath.Dir(a.path))
		}
		return
	}
	if a.cropping != nil {
		w.updateCrop(in, l)
		return
	}
	if a.erasing != nil {
		if in.Pressed("cancel") || a.review == nil {
			a.erasing = nil
			return
		}
		b, z := a.gridBounds(l.grid)
		if in.Cursor.In(b.Intersect(l.grid)) {
			p := in.Cursor.Sub(b.Min).Div(z)
			edit.GridLine(a.pixel, p, func(q image.Point) { a.erasing[q] = true })
			a.pixel = p
		}
		if !in.Left.Down {
			a.fillCells(a.erasing, 1, 0, false)
			a.erasing = nil
			w.previewImport()
		}
		return
	}
	if !a.selectionPreview.Empty() {
		modifier := interaction.Gesture("tile.toggle_selection")
		if a.rangeSelection {
			modifier = "tile.range_selection"
		}
		if in.CancelGesture(modifier) {
			a.cancelSelectionPreview()
			return
		}
		b, z := a.gridBounds(l.grid)
		if in.Cursor.In(b.Intersect(l.grid)) {
			a.previewSelection(in.Cursor.Sub(b.Min).Div(z))
		}
		if !in.Left.Down {
			a.commitSelection()
		}
		return
	}
	if len(a.selection) > 0 && in.Pressed("cancel") {
		a.clearSelection()
		return
	}
	if a.fields[a.focus] == nil {
		for _, id := range []string{"undo", "redo"} {
			if in.Pressed(interaction.Shortcut(id)) {
				if a.enabled(id) {
					w.restoreDraft(id == "redo")
				}
				return
			}
		}
	}
	if in.Left.Clicked && in.Cursor.In(tiles.ImportButton(l.rail)) {
		a.replace.Show(tiles.ReplaceImportPrompt())
		a.cancelFocused = false
		a.replace.Update(interaction.Input{}, w.Size, image.Point{}, false)
		return
	}
	if in.Left.Clicked && w.tiles.SelectRailMode(in.Cursor, l.rail) {
		a.hidden = true
		a.sliding = ""
		a.panning = false
		return
	}
	if a.sliding == "" && !a.panning && a.panel.Update(l.body, l.options, in.Cursor, in.Left.Clicked, in.Left.Down, in.WheelY) {
		return
	}
	if a.sliding != "" && !in.Pressed("cancel") {
		if in.Left.Down {
			id := a.sliding
			a.slide(l, id, a.sizeSlider(l, id).StepAt(in.Cursor.X)+1)
		} else {
			a.sliding = ""
			if a.review == nil {
				w.previewImport()
			}
		}
		return
	}
	if step := importStep(in); step != 0 {
		a.moveFocus(step, l)
		return
	}
	// A wheel scroll can leave the focused control outside the viewport.
	if a.focus != "" && !in.Left.Clicked && (len(in.Keys) > 0 || len(in.Text) > 0) {
		a.revealControl(l, a.focus)
	}
	action := ""
	if in.Left.Clicked {
		a.focus = ""
		for _, id := range importOrder {
			if a.enabled(id) && (!inInspector(id) || in.Cursor.In(l.body)) && in.Cursor.In(l.controls[id]) {
				a.focus = id
				break
			}
		}
		action = a.focus
	} else if a.fields[a.focus] == nil && in.Pressed("tile.import.erase") && a.enabled("erase") {
		action = "erase"
	} else if a.fields[a.focus] == nil && in.Pressed("tile.import.select_all") && a.enabled("grid") {
		step := a.selectionStep()
		a.selection = edit.GridSelection(nil, image.Rectangle{Max: a.review.Grid.Bounds().Size().Div(step)}, false)
		return
	} else if a.fields[a.focus] == nil && in.Pressed("tile.import.clear") && a.enabled("clear") {
		action = "clear"
	} else if a.fields[a.focus] == nil && in.Pressed("tile.import.line") && a.enabled("line") {
		action = "line"
	} else if a.fields[a.focus] == nil && in.Pressed("tile.import.wand") && a.enabled("wand") {
		action = "wand"
	} else if a.fields[a.focus] == nil && a.enabled("fillSelection") && (in.Pressed("tile.import.fill") || (in.Pressed("confirm") && (a.focus == "grid" || a.focus == ""))) {
		action = "fillSelection"
	} else if a.fields[a.focus] == nil && in.Pressed("tile.import.select") && a.enabled("selectPixels") {
		action = "selectPixels"
	} else if a.fields[a.focus] == nil && in.Pressed("tile.import.select_tiles") && a.enabled("selectTiles") {
		action = "selectTiles"
	} else if a.fields[a.focus] != nil {
		if in.Pressed("confirm") {
			w.previewImport()
			return
		}
	} else if a.enabled(a.focus) {
		if delta := importDirection(in); delta != (image.Point{}) {
			if id, slider := strings.CutSuffix(a.focus, "Slider"); slider {
				if a.slide(l, id, a.number(id)+delta.X-delta.Y) {
					w.previewImport()
				}
				return
			}
			previous := a.focus
			a.moveCursor(delta, l)
			if a.focus != previous {
				a.revealControl(a.layout(w.Size), a.focus)
			}
		}
		if importActivate(in) {
			action = a.focus
		}
	}
	if action == "cancel" || in.Pressed("cancel") {
		if a.changed() {
			w.showDialog(shell.CancelImportDialog)
		} else {
			w.closeImport()
		}
		return
	}
	for id, f := range a.fields {
		numeric := id != "name"
		if !a.enabled(id) || l.controls[id].Empty() {
			f.Blur()
			continue
		}
		old := f.value
		ui.TextInputPointer(w.Face.Source, &f.TextInput, in, l.controls[id].Intersect(l.body), f.value)
		f.value, _ = f.Edit(in, f.value, 4096, func(r rune) bool { return !numeric || r >= '0' && r <= '9' })
		if old != f.value {
			a.invalidate()
			if id == "columns" || id == "rows" {
				a.linkDimension(id)
				a.resetGrid()
			}
		}
	}
	switch action {
	case "undo", "redo":
		w.restoreDraft(action == "redo")
		return
	case "fillSelection", "clear":
		index := a.ink
		if action == "clear" {
			index = 0
		}
		a.fillCells(a.selection, a.selectionStep(), index, action == "fillSelection" && in.Shift)
		w.previewImport()
		return
	case "original", "indexed":
		a.showOriginal = action == "original"
		return
	case "settings", "info", "colors", "destination":
		a.collapsed[action] = !a.collapsed[action]
		return
	case "pencil", "erase", "pick", "selectPixels", "selectTiles", "line", "wand":
		oldStep := a.selectionStep()
		if action == "selectTiles" || action == "selectPixels" {
			a.tileSelection = action == "selectTiles"
		}
		a.tool = action
		if !a.selecting() || oldStep != a.selectionStep() {
			a.clearSelection()
		}
		return
	case "crop":
		a.cropping = &cropSelection{rect: a.crop, focus: 2}
		return
	case "uncrop":
		w.commitCrop(a.sampledSource.Bounds())
		return
	case "origins":
		a.showOrigins = !a.showOrigins
		return
	case "lines":
		a.hideGrid = !a.hideGrid
		return
	case "fit":
		a.zoom = 0
		a.pan = image.Point{}
		return
	case "larger", "smaller":
		delta := 1
		if action == "smaller" {
			delta = -1
		}
		b, z := a.gridBounds(l.grid)
		center := l.grid.Size().Div(2)
		a.zoom = max(1, min(48, z+delta))
		a.pan = center.Sub(l.grid.Min.Add(center).Sub(b.Min).Mul(a.zoom).Div(z))
		return
	case "columnsSlider", "rowsSlider":
		if in.Left.Clicked {
			id := strings.TrimSuffix(action, "Slider")
			a.sliding = id
			a.slide(l, id, a.sizeSlider(l, id).StepAt(in.Cursor.X)+1)
		}
		return
	case "native":
		a.native = !a.native
		if a.native {
			a.resized = image.Pt(a.number("columns"), a.number("rows"))
			a.setSize(a.crop.Size().Add(image.Pt(7, 7)).Div(8))
		} else {
			if a.resized.X < 1 || a.resized.Y < 1 {
				a.resized = fitArtwork(a.crop.Size(), roomSize)
			}
			a.setSize(a.resized)
		}
		a.resetGrid()
	case "ratio":
		a.lockRatio = !a.lockRatio
		if !a.lockRatio {
			return
		}
		size := image.Pt(a.number("columns"), a.number("rows"))
		limit := size
		if limit.X < 1 || limit.Y < 1 || limit.X > 65536 || limit.Y > 65536 {
			limit = roomSize
		}
		fit := fitArtwork(a.crop.Size(), limit)
		if size == fit {
			return
		}
		a.setSize(fit)
		a.resetGrid()
	case "apply":
		if err := w.applyImport(); err != nil {
			a.invalidate()
			a.focus = "preview"
			a.message = err.Error()
		}
		return
	case "preview":
		w.previewImport()
		return
	case "palette0":
		a.slot = 0
	case "palette1":
		a.slot = 1
	case "sprite":
		a.sprite = !a.sprite
	case "base":
		a.layer = "base"
	case "scenery":
		a.layer = "scenery"
	case "none":
		a.layer = ""
	case "reset":
		before := a.snapshot()
		a.edits = nil
		a.record(before)
		a.focus = "grid"
	case "scene":
		if in.Left.Clicked {
			at := in.Cursor.Sub(l.scene.Min).Div(8)
			if a.destinationHint(at) != "" {
				return
			}
			a.placement = at
		}
		a.fields["x"].value = fmt.Sprint(a.placement.X)
		a.fields["y"].value = fmt.Sprint(a.placement.Y)
	case "grid":
		if in.Left.Clicked {
			w.editGrid(in, l)
			return
		}
		w.usePixelTool(a.pixel)
		return
	default:
		if i := slices.Index(swatchIDs[:], action); i >= 0 {
			a.ink = byte(i)
			return
		}
		w.editGrid(in, l)
		return
	}
	w.previewImport()
}
