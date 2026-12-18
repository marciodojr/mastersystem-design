package editor

import (
	"image"
	"slices"

	"github.com/marciodojr/mastersystem-design/internal/edit"
	"github.com/marciodojr/mastersystem-design/internal/romkit/artwork"
)

// Draft history only covers edits on the current grid. Crop and resize replace
// that coordinate system. Apply still records one project transaction.
type importDraft struct {
	tileSelection    bool
	erasing          map[image.Point]bool
	previewCells     map[image.Point]bool
	draftHistory     edit.History[[]artwork.Correction]
	selection        map[image.Point]bool
	selectionToggle  bool
	rangeSelection   bool
	selectionAnchor  image.Point
	selectionPreview image.Rectangle
}

func (a *artImport) snapshot() []artwork.Correction {
	return slices.Clone(a.edits)
}

func (a *artImport) record(before []artwork.Correction) {
	if !slices.Equal(before, a.edits) {
		a.draftHistory.Record(before)
	}
}

func (w *workspace) restoreDraft(redo bool) {
	a := w.importer
	_ = a.draftHistory.Move(redo, func(state []artwork.Correction) ([]artwork.Correction, func(), error) {
		return a.edits, func() { a.edits = state; w.previewImport() }, nil
	})
}

func (a *artImport) selecting() bool {
	return a.tool == "selectPixels" || a.tool == "selectTiles" || a.tool == "line" || a.tool == "wand"
}
func (a *artImport) selectionStep() int {
	if a.rangeSelection || a.tool == "selectTiles" || a.tool == "line" && a.tileSelection {
		return 8
	}
	return 1
}
func (a *artImport) clearSelection() {
	a.selection = nil
	a.cancelSelectionPreview()
}

func (a *artImport) cancelSelectionPreview() {
	a.rangeSelection = false
	a.selectionToggle = false
	a.previewCells = nil
	a.selectionPreview = image.Rectangle{}
}

func (a *artImport) previewSelection(p image.Point) {
	if a.tool == "wand" && !a.selectionPreview.Empty() {
		return
	}
	a.selectionPreview = edit.GridRectangle(a.selectionAnchor, p, a.selectionStep())
	var matches func(image.Point) bool
	if a.tool == "wand" {
		ink := a.pixelIndex(a.selectionAnchor)
		matches = func(q image.Point) bool { return q.In(a.review.Grid.Bounds()) && a.pixelIndex(q) == ink }
	}
	a.previewCells = edit.SelectionShape(a.tool, a.selectionAnchor, p, a.selectionStep(), matches)
	if a.selectionToggle {
		edit.ToggleCells(a.previewCells, a.selection)
	}
}

func (a *artImport) commitSelection() {
	if a.rangeSelection {
		a.tool = "selectTiles"
		a.tileSelection = true
	}
	a.selection = a.previewCells
	a.cancelSelectionPreview()
}

func (a *artImport) fillCells(cells map[image.Point]bool, step int, index byte, outline bool) {
	if len(cells) == 0 {
		return
	}
	before := a.snapshot()
	contains := func(p image.Point) bool { return p.In(a.review.Grid.Bounds()) && cells[p.Div(step)] }
	paint := func(p image.Point) bool { return contains(p) && (!outline || edit.SelectionEdge(p, contains)) }
	a.edits = slices.DeleteFunc(a.edits, func(e artwork.Correction) bool { return paint(image.Pt(e.X, e.Y)) })
	// Stable sheet order keeps the recipe independent of drag order. Local
	// corrections leave other cells sharing a deduplicated pattern untouched.
	bounds := a.review.Grid.Bounds()
	for y := 0; y < bounds.Dy(); y += step {
		for x := 0; x < bounds.Dx(); x += step {
			if !cells[image.Pt(x, y).Div(step)] {
				continue
			}
			for j := range step {
				for i := range step {
					if outline && !paint(image.Pt(x+i, y+j)) {
						continue
					}
					a.edits = append(a.edits, artwork.Correction{Pixel: artwork.Pixel{X: x + i, Y: y + j, Index: index}, Scope: "local"})
				}
			}
		}
	}
	a.record(before)
}

// Compare the effective import settings, not the history length. Undo can
// restore the original preview and changing the grid clears local history.
type importSettings struct {
	crop                             image.Rectangle
	name, columns, rows, x, y, layer string
	slot                             byte
	sprite                           bool
	native, exact                    bool
}

func (a *artImport) settings() importSettings {
	return importSettings{
		crop: a.crop, name: a.fields["name"].value, columns: a.fields["columns"].value, rows: a.fields["rows"].value,
		x: a.fields["x"].value, y: a.fields["y"].value, layer: a.layer, slot: a.slot, sprite: a.sprite,
		native: a.native, exact: a.exact,
	}
}

func (a *artImport) changed() bool {
	return a != nil && a.path != "" && (len(a.edits) > 0 || a.settings() != a.initial)
}
