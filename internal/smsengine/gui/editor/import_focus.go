package editor

import (
	"image"
	"slices"
	"strconv"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
)

func importStep(in interaction.Input) int {
	if !in.Alt {
		if in.Pressed("tile.import.next") {
			return 1
		}
		if in.Pressed("tile.import.previous") {
			return -1
		}
	}
	return 0
}

func importActivate(in interaction.Input) bool {
	return in.Pressed("confirm") || in.Pressed("tile.import.activate")
}

func (a *artImport) enabled(id string) bool {
	if a.native {
		switch id {
		case "columns", "rows", "columnsSlider", "rowsSlider", "ratio", "exact":
			return false
		}
	}
	switch id {
	case "columnsSlider", "rowsSlider", "ratio":
		return a.sourceSize != (image.Point{})
	case "x", "y":
		return a.layer != ""
	case "uncrop":
		return a.sampledSource != nil && a.crop != a.sampledSource.Bounds()
	case "crop":
		return a.sampledSource != nil
	case "smaller", "larger", "fit", "original", "indexed":
		return a.review != nil
	case "undo":
		return !a.showOriginal && a.draftHistory.Len(false) > 0
	case "redo":
		return !a.showOriginal && a.draftHistory.Len(true) > 0
	case "palette0", "palette1":
		return !a.sprite
	case "fillSelection", "clear":
		return !a.showOriginal && a.review != nil && len(a.selection) > 0
	case "reset":
		return !a.showOriginal && len(a.edits) > 0
	case "apply":
		return a.canApply()
	case "grid", "pick", "erase", "pencil", "selectPixels", "selectTiles", "line", "wand", "lines", "origins":
		return !a.showOriginal && a.review != nil
	case "scene":
		return a.layer != "" && a.review != nil && a.review.scene != nil
	}
	return true
}

var swatchIDs = func() [16]string {
	var ids [16]string
	for i := range ids {
		ids[i] = "ink" + strconv.Itoa(i)
	}
	return ids
}()

var importOrder = func() []string {
	ids := []string{"info", "settings", "name", "columns", "rows", "columnsSlider", "rowsSlider", "native", "ratio", "exact", "colors", "palette0", "palette1"}
	ids = append(ids, swatchIDs[:]...)
	ids = append(ids, "sprite", "destination", "none", "base", "scenery", "x", "y", "scene")
	ids = append(ids, importViews...)
	ids = append(ids, "grid", "preview", "cancel", "apply")
	return append(ids, importTools...)
}()

func (a *artImport) moveFocus(step int, l importLayout) {
	if f := a.fields[a.focus]; f != nil {
		f.Blur()
	}
	i := slices.Index(importOrder, a.focus)
	if i < 0 && step < 0 {
		i = 0
	}
	for {
		i = (i + step + len(importOrder)) % len(importOrder)
		id := importOrder[i]
		if !a.enabled(id) || l.controls[id].Empty() {
			continue
		}
		a.focus = id
		a.revealControl(l, id)
		if f := a.fields[id]; f != nil {
			f.Focus(f.value)
		}
		if id == "scene" {
			a.placement = image.Pt(a.number("x"), a.number("y"))
		}
		a.moveCursor(image.Point{}, l)
		return
	}
}

func importDirection(in interaction.Input) image.Point {
	switch {
	case in.Pressed("tile.navigate.left"):
		return image.Pt(-1, 0)
	case in.Pressed("tile.navigate.right"):
		return image.Pt(1, 0)
	case in.Pressed("tile.navigate.up"):
		return image.Pt(0, -1)
	case in.Pressed("tile.navigate.down"):
		return image.Pt(0, 1)
	}
	return image.Point{}
}

func (a *artImport) moveCursor(delta image.Point, l importLayout) {
	clamp := func(p, size image.Point) image.Point {
		return image.Pt(max(0, min(size.X-1, p.X+delta.X)), max(0, min(size.Y-1, p.Y+delta.Y)))
	}
	switch a.focus {
	case "scene":
		a.placement = clamp(a.placement, l.scene.Size().Div(8))
	case "grid":
		a.pixel = clamp(a.pixel, a.review.Grid.Bounds().Size())
		b, z := a.gridBounds(l.grid)
		p := b.Min.Add(a.pixel.Mul(z))
		// Keep the entire keyboard cursor in view on zoomed sheets.
		visible := image.Pt(max(l.grid.Min.X, min(p.X, l.grid.Max.X-z)), max(l.grid.Min.Y, min(p.Y, l.grid.Max.Y-z)))
		if p != visible {
			a.pan = b.Min.Sub(l.grid.Min).Add(visible.Sub(p))
		}
	default:
		if i := slices.Index(swatchIDs[:], a.focus); i >= 0 {
			pos := clamp(image.Pt(i%8, i/8), image.Pt(8, 2))
			a.focus = swatchIDs[pos.Y*8+pos.X]
		}
	}
}
