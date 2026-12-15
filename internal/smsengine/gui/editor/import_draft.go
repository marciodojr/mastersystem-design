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
	draftHistory     edit.History[draftPixels]
	selection        map[image.Point]bool
	selectionAnchor  image.Point
	selectionPreview image.Rectangle
}

type draftPixels struct {
	background byte
	edits      []artwork.Correction
}

func (a *artImport) snapshot() draftPixels {
	return draftPixels{a.background, slices.Clone(a.edits)}
}

func (a *artImport) record(before draftPixels) {
	if before.background == a.background && slices.Equal(before.edits, a.edits) {
		return
	}
	a.draftHistory.Record(before)
}

func (w *workspace) restoreDraft(redo bool) {
	a := w.importer
	// Swapping two owned snapshots cannot fail. Preview errors remain visible
	// and the user can still reverse the swap.
	_ = a.draftHistory.Move(redo, func(state draftPixels) (draftPixels, func(), error) {
		return draftPixels{a.background, a.edits}, func() {
			a.background, a.edits = state.background, state.edits
			a.clearSelection()
			w.previewImport()
		}, nil
	})
}

func (a *artImport) selecting() bool { return a.tool == "selectPixels" || a.tool == "selectTiles" }
func (a *artImport) selectionStep() int {
	if a.tool == "selectTiles" {
		return 8
	}
	return 1
}
func (a *artImport) clearSelection() {
	a.selection = nil
	a.selectionPreview = image.Rectangle{}
}

// The anchor stays fixed while the opposite corner moves. Only release
// adds the rectangle to earlier selections, so shrinking leaves no trail.
func (a *artImport) previewSelection(p image.Point) {
	a.pixel = p
	step := a.selectionStep()
	start, end := a.selectionAnchor.Div(step), p.Div(step)
	r := image.Rect(start.X, start.Y, end.X, end.Y)
	r.Max = r.Max.Add(image.Pt(1, 1))
	a.selectionPreview = r
}

func (a *artImport) commitSelection() {
	if a.selection == nil {
		a.selection = make(map[image.Point]bool)
	}
	r := a.selectionPreview
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			a.selection[image.Pt(x, y)] = true
		}
	}
	a.selectionPreview = image.Rectangle{}
}

func (a *artImport) fillSelection() {
	before := a.snapshot()
	step := a.selectionStep()
	a.edits = slices.DeleteFunc(a.edits, func(e artwork.Correction) bool { return a.selection[image.Pt(e.X, e.Y).Div(step)] })
	// Stable sheet order keeps the recipe independent of drag order. Local
	// corrections leave other cells sharing a deduplicated pattern untouched.
	bounds := a.review.Grid.Bounds()
	for y := 0; y < bounds.Dy(); y += step {
		for x := 0; x < bounds.Dx(); x += step {
			if !a.selection[image.Pt(x, y).Div(step)] {
				continue
			}
			for j := range step {
				for i := range step {
					a.edits = append(a.edits, artwork.Correction{Pixel: artwork.Pixel{X: x + i, Y: y + j, Index: a.background}, Scope: "local"})
				}
			}
		}
	}
	a.clearSelection()
	a.record(before)
}
