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
)

type importLayout struct {
	controls                   map[string]image.Rectangle
	grid, source, scene, files image.Rectangle
	swatches                   [16]image.Rectangle
}

func importLayoutFor(size image.Point) importLayout {
	W, H := size.X, size.Y
	box := func(x, y, width int) image.Rectangle { return image.Rect(x, y, x+width, y+34) }
	l := importLayout{controls: map[string]image.Rectangle{
		"preview": box(W-122, 16, 104),
		"name":    box(20, 98, 220), "columns": box(20, 160, 105), "rows": box(135, 160, 105),
		"columnsSlider": image.Rect(20, 198, 125, 222), "rowsSlider": image.Rect(135, 198, 240, 222),
		"ratio":    image.Rect(20, 226, 240, 250),
		"palette0": box(20, 254, 105), "palette1": box(135, 254, 105),
		"optimize": image.Rect(20, 292, 240, 316), "exact": image.Rect(20, 320, 240, 344),
		"none": box(20, 374, 80), "base": box(105, 374, 56), "scenery": box(166, 374, 74),
		"background": box(20, 500, 220), "x": box(20, 440, 105), "y": box(135, 440, 105),
		"reset": box(W-414, 70, 110), "cancel": box(W-240, H-59, 100), "apply": box(W-130, H-59, 110),
		"up": box(20, 16, 80), "pickerCancel": box(W-122, 16, 104),
	}, grid: image.Rect(260, 114, W-304, H-192),
		source: image.Rect(W-282, 106, W-26, H-338),
		scene:  image.Rect(W-282, H-290, W-26, H-98),
		files:  image.Rect(20, 74, W-20, H-80)}
	l.controls["grid"], l.controls["scene"] = l.grid, l.scene
	for i := range l.swatches {
		width := l.grid.Dx() / 8
		l.swatches[i] = box(l.grid.Min.X+i%8*width, H-182+i/8*39, width-4)
		l.controls[swatchIDs[i]] = l.swatches[i]
	}
	return l
}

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
		w.closeImport()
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
	a.edits = nil
	a.pixel = image.Point{}
	a.zoom = 0
	a.pan = image.Point{}
	a.panning = false
}

// Center a fitting sheet. For larger sheets clamp the pan to keep the edges reachable.
func (a *artImport) gridBounds(view image.Rectangle) (image.Rectangle, int) {
	size := a.review.grid.Bounds().Size()
	z := a.zoom
	if z == 0 {
		z = max(2, min(32, view.Dx()/size.X, view.Dy()/size.Y))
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
		a.zoom = max(2, min(48, z+step))
		a.pan = c.Sub(l.grid.Min).Sub(c.Sub(bounds.Min).Mul(a.zoom).Div(z))
		return
	}
	if !in.Left.Clicked || !c.In(bounds) {
		return
	}
	a.paintPixel(c.Sub(bounds.Min).Div(z))
	w.previewImport()
}

func (a *artImport) paintPixel(p image.Point) {
	a.pixel = p
	a.edits = slices.DeleteFunc(a.edits, func(e artwork.Correction) bool { return e.X == p.X && e.Y == p.Y })
	a.edits = append(a.edits, artwork.Correction{Pixel: artwork.Pixel{X: p.X, Y: p.Y, Index: a.ink}, Scope: "local"})
}

func (w *workspace) updateImport(in interaction.Input) {
	a := w.importer
	l := importLayoutFor(w.Size)
	if a.picker != nil {
		if in.Pressed("cancel") || importActivate(in) || in.Left.Clicked && in.Cursor.In(l.controls["cancel"]) {
			w.closeImport()
		} else {
			w.pollArtworkPicker()
		}
		return
	}
	if a.folder != "" {
		w.fileInput(in, l)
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
	action := ""
	if in.Left.Clicked {
		a.focus = ""
		for _, id := range importOrder {
			if a.enabled(id) && in.Cursor.In(l.controls[id]) {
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
		if !a.enabled(id) {
			f.Blur()
			continue
		}
		old := f.value
		ui.TextInputPointer(w.Face.Source, &f.TextInput, in, l.controls[id], f.value)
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
	case "columnsSlider", "rowsSlider":
		if in.Left.Clicked {
			id := strings.TrimSuffix(action, "Slider")
			a.sliding = id
			a.slide(l, id, a.sizeSlider(l, id).StepAt(in.Cursor.X)+1)
		}
		return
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
		fit := fitArtwork(a.sourceSize, limit)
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
		a.background = a.ink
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
		a.edits = nil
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
		a.paintPixel(a.pixel)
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
