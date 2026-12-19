package editor

import (
	"fmt"
	"image"
	"math"
	"strconv"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

var roomSize = image.Pt(tilemap.Columns, tilemap.Rows)

func scaledTiles(value, from, to int) int {
	return max(1, int(math.Round(float64(value)*float64(to)/float64(from))))
}

// Fit the source in a whole-tile rectangle, keeping at least one tile per axis.
func fitArtwork(src, limit image.Point) image.Point {
	if float64(src.X)*float64(limit.Y) >= float64(src.Y)*float64(limit.X) {
		return image.Pt(limit.X, scaledTiles(limit.X, src.X, src.Y))
	}
	return image.Pt(scaledTiles(limit.Y, src.Y, src.X), limit.Y)
}

func (a *artImport) setSize(size image.Point) {
	a.fields["columns"].value = strconv.Itoa(size.X)
	a.fields["rows"].value = strconv.Itoa(size.Y)
}

// Always scale from the original pixels so rounding never accumulates.
func (a *artImport) linkDimension(id string) {
	n := a.number(id)
	if !a.lockRatio || a.crop.Size() == (image.Point{}) || n < 1 || n > 65536 {
		return
	}
	if id == "columns" {
		a.fields["rows"].value = strconv.Itoa(scaledTiles(n, a.crop.Size().X, a.crop.Size().Y))
	} else {
		a.fields["columns"].value = strconv.Itoa(scaledTiles(n, a.crop.Size().Y, a.crop.Size().X))
	}
}

func (a *artImport) sizeSlider(l importLayout, id string) ui.StepSlider {
	limit := roomSize
	if a.lockRatio {
		limit = fitArtwork(a.crop.Size(), roomSize)
	}
	steps := limit.X
	if id == "rows" {
		steps = limit.Y
	}
	box := l.controls[id+"Slider"]
	box.Min.X += 8
	box.Max.X -= 8
	return ui.StepSlider{Bounds: box, Steps: steps}
}

func (a *artImport) slide(l importLayout, id string, value int) bool {
	steps := a.sizeSlider(l, id).Steps
	value = max(1, min(steps, value))
	if value == a.number(id) {
		return false
	}
	a.fields[id].value = strconv.Itoa(value)
	if a.lockRatio && value == steps {
		a.setSize(fitArtwork(a.crop.Size(), roomSize))
	} else {
		a.linkDimension(id)
	}
	a.resetGrid()
	a.invalidate()
	return true
}

// Use the converted sheet, including any padding added to native artwork.
func (a *artImport) destinationHint(at image.Point) string {
	if a.review == nil {
		return ""
	}
	if a.review.scene == nil {
		return "Create a map before placing artwork."
	}
	if a.layer == "" {
		return "Set only leaves the map unchanged. Choose Base or Scenery to place artwork."
	}
	recipe := a.review.Result.Recipe
	size := image.Pt(recipe.Columns, recipe.Rows)
	stamp := tilemap.Stamp{Size: size}
	if stamp.Fits(at) {
		return ""
	}
	if !stamp.Fits(image.Point{}) {
		return fmt.Sprintf("%d × %d tiles exceed the %d × %d room. Resize the artwork or choose Set only.", size.X, size.Y, roomSize.X, roomSize.Y)
	}
	if size == roomSize {
		return "This fills the room. Place it at the top-left cell (0, 0)."
	}
	limit := roomSize.Sub(size)
	axis := func(name string, last int) string {
		if last == 0 {
			return name + " 0"
		}
		return fmt.Sprintf("%ss 0–%d", name, last)
	}
	return fmt.Sprintf("%d × %d tiles cross the room edge. Use %s and %s.", size.X, size.Y, axis("column", limit.X), axis("row", limit.Y))
}
