package editor

import (
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"slices"

	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/history"
)

type patternReview struct {
	name     string
	cells    int
	revision uint64
	plan     rombuild.PatternPlan
}

func (r patternReview) added() int { return len(r.plan.After) - len(r.plan.Before) }
func (r patternReview) lines() []string {
	before, after := len(r.plan.Before), len(r.plan.After)
	change := "Already allocated. No extra slots needed."
	if r.added() > 0 {
		change = fmt.Sprintf("Add %d slots   ·   %d–%d", r.added(), before, after-1)
	}
	return []string{fmt.Sprintf("%s   ·   %d cells", r.name, r.cells), fmt.Sprintf("Current slots   %d     /     Proposed   %d", before, after), change, fmt.Sprintf("Sprite capacity   256   ·   %d remaining", max(0, 256-after))}
}

func (w *workspace) planPatterns() (*patternReview, error) {
	if w.hasUnsavedChanges() {
		return nil, errors.New("Save the project before reviewing sprite patterns.")
	}
	cfg, err := w.project.ReadConfig()
	if err != nil {
		return nil, err
	}
	// Use the saved sheet on both passes. Replacing it with the view's
	// snapshot here would hide an edit made on disk during the review.
	g, _, err := cfg.Graphics()
	if err != nil {
		return nil, err
	}
	if !reflect.DeepEqual(g, w.tiles.Snapshot()) {
		return nil, errors.New("Saved artwork differs from this view. Reopen the project to review its patterns.")
	}
	id := w.tiles.ActiveSheet()
	sheet, ok := g.SheetFor(id)
	if !ok {
		return nil, errors.New("Select a sheet in Tiles first.")
	}
	name := ""
	for _, set := range g.Catalog.Sets {
		if set.ID == id {
			name = set.Name
		}
	}
	plan, err := cfg.PlanPatterns(name, false, false)
	if err != nil {
		return nil, err
	}
	if len(plan.After) > 256 && len(plan.After) > len(plan.Before) {
		return nil, fmt.Errorf("%s needs %d slots. Sprite patterns must fit in slots 0–255.", name, len(plan.After))
	}
	for _, cell := range sheet.Cells {
		if i := slices.Index(plan.After, cell.TileID); i < 0 || i > 255 {
			return nil, fmt.Errorf("%s has a drawing outside sprite slots 0–255", name)
		}
	}
	return &patternReview{name, len(sheet.Cells), w.tiles.EditRevision(), plan}, nil
}

func (w *workspace) applyPatterns() error {
	r, err := w.planPatterns()
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(r, w.hub.review) {
		return errors.New("The sheet or allocation changed. Close and review again.")
	}
	if r.added() <= 0 {
		return nil
	}
	state := w.tiles.CaptureHistory()
	state.Project, _, err = r.plan.Project.Graphics()
	if err != nil {
		return err
	}
	commit, err := w.tiles.PrepareRestore(state)
	if err != nil {
		return err
	}
	before := w.History.Checkpoint(history.Tiles)
	commit(false)
	w.History.Record(history.Tiles, *before)
	w.hub = nil
	w.Logs.Event(slog.LevelInfo, "TILES", fmt.Sprintf("Added %d sprite patterns. Save to keep them.", r.added()))
	return nil
}
