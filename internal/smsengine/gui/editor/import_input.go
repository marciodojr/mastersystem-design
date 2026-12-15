package editor

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/artwork"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/tiles"
)

func (a *artImport) browse(folder string) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		if a.folder == "" {
			a.folder = folder
			a.files = nil
			a.first = 0
		}
		a.browseMessage = err.Error()
		return
	}
	a.browseMessage = "No PNG or WebP files here. Open another folder or choose Up."
	a.folder = folder
	a.fileFocus = 0
	a.first = 0
	a.files = nil
	for _, entry := range entries {
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if !entry.IsDir() {
			if ext != ".png" && ext != ".webp" {
				continue
			}
			a.browseMessage = "Scroll to browse PNG and WebP files"
		}
		a.files = append(a.files, entry)
	}
}

func (w *workspace) fileInput(in interaction.Input, l importLayout) {
	a := w.importer
	c := in.Cursor
	n := l.files.Dy() / 36
	a.first = max(0, min(len(a.files)-n, a.first-int(in.WheelY)*3))
	// Up and Cancel precede the file rows in the built-in browser.
	count := len(a.files) + 2
	step := importStep(in)
	if step == 0 {
		step = importDirection(in).Y
	}
	if step != 0 {
		a.fileFocus = (a.fileFocus + step + count) % count
		if row := a.fileFocus - 2; row >= 0 {
			a.first = max(0, min(row, max(a.first, row-n+1)))
		}
		return
	}
	index := -1
	if in.Pressed("cancel") {
		index = 1
	} else if in.Left.Clicked {
		switch {
		case c.In(l.controls["up"]):
			index = 0
		case c.In(l.controls["pickerCancel"]):
			index = 1
		case c.In(l.files):
			row := (c.Y - l.files.Min.Y) / 36
			if row < n {
				index = a.first + row + 2
			}
		}
	} else if importActivate(in) {
		index = a.fileFocus
	}
	if index < 0 || index >= count {
		return
	}
	switch index {
	case 0:
		a.browse(filepath.Dir(a.folder))
		return
	case 1:
		w.cancelArtworkPicker()
		return
	}
	file := a.files[index-2]
	path := filepath.Join(a.folder, file.Name())
	if file.IsDir() {
		a.browse(path)
		return
	}
	w.selectArtwork(path)
}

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
	if in.WheelY != 0 {
		step := 2
		if in.WheelY < 0 {
			step = -2
		}
		a.zoom = max(1, min(48, z+step))
		a.pan = c.Sub(l.grid.Min).Sub(c.Sub(bounds.Min).Mul(a.zoom).Div(z))
		return
	}
	if !a.enabled("grid") || !in.Left.Clicked || !c.In(bounds) {
		return
	}
	a.pixel = c.Sub(bounds.Min).Div(z)
	if a.selecting() {
		a.selectionAnchor = a.pixel
		a.previewSelection(a.pixel)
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
		a.selectionAnchor = p
		a.previewSelection(p)
		a.commitSelection()
		return
	}
	before := a.snapshot()
	count := len(a.edits)
	a.edits = slices.DeleteFunc(a.edits, func(e artwork.Correction) bool { return e.X == p.X && e.Y == p.Y })
	if a.tool != "erase" {
		a.edits = append(a.edits, artwork.Correction{Pixel: artwork.Pixel{X: p.X, Y: p.Y, Index: a.ink}, Scope: "local"})
	} else if count == len(a.edits) {
		return
	}
	a.record(before)
	w.previewImport()
}

func (w *workspace) updateImport(in interaction.Input) {
	a := w.importer
	l := a.layout(w.Size)
	if a.folder != "" {
		w.fileInput(in, l)
		return
	}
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
	if in.Pressed("cancel") && (!a.selectionPreview.Empty() || len(a.selection) > 0) {
		a.clearSelection()
		return
	}
	if !a.selectionPreview.Empty() {
		b, z := a.gridBounds(l.grid)
		if in.Cursor.In(b.Intersect(l.grid)) {
			a.previewSelection(in.Cursor.Sub(b.Min).Div(z))
		}
		if !in.Left.Down {
			a.commitSelection()
		}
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
			a.moveCursor(delta, l)
		}
		if importActivate(in) {
			action = a.focus
		}
	}
	if action == "cancel" || in.Pressed("cancel") {
		w.closeImport()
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
	case "fillSelection":
		a.fillSelection()
		w.previewImport()
		return
	case "original", "indexed":
		a.showOriginal = action == "original"
		return
	case "settings", "info", "colors", "destination":
		a.collapsed[action] = !a.collapsed[action]
		return
	case "pencil", "erase", "pick", "selectPixels", "selectTiles":
		if action != a.tool {
			a.clearSelection()
		}
		a.tool = action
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
	case "background":
		before := a.snapshot()
		a.background = a.ink
		a.record(before)
	case "exact":
		a.exact = !a.exact
	case "optimize":
		a.optimize = !a.optimize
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
			a.placement = in.Cursor.Sub(l.scene.Min).Div(8)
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
