package project

import (
	"fmt"
	"image"
	"reflect"
	"slices"

	"github.com/marciodojr/mastersystem-design/internal/romkit/artwork"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileset"
)

// ArtworkImport describes an edit against the current project snapshot.
// Room zero is the primary room. An empty layer creates just the set.
type ArtworkImport struct {
	Recipe artwork.Recipe
	Room   int
	Layer  string
	X, Y   int
}

// ArtworkReview holds the converted pixels and the assets for the room preview.
// Only a successful review has a plan that the workspace may commit.
type ArtworkReview struct {
	Result   artwork.Result
	Source   artwork.SourceImages
	Grid     *image.RGBA
	Plan     tileset.Plan
	Graphics tile.Project
	Palettes tile.PalettePair
	Layers   tilemap.Layers
}

// ReviewArtwork keeps the converted grid and the unmodified room available
// when placement fails. A conversion failure returns no review.
func ReviewArtwork(cfg Config, data []byte, request ArtworkImport) (*ArtworkReview, error) {
	if request.Room < 0 || request.Room > len(cfg.Rooms) {
		return nil, fmt.Errorf("unknown room index %d", request.Room)
	}
	recipe := request.Recipe
	if cfg.Palettes == nil || int(recipe.Slot) >= len(cfg.Palettes.Slots) {
		return nil, fmt.Errorf("unavailable palette slot %d", recipe.Slot)
	}
	pair, err := cfg.Palettes.Resolve()
	if err != nil {
		return nil, err
	}
	recipe.Palette = pair[recipe.Slot]
	recipe.Corrections = slices.Clone(recipe.Corrections)
	result, source, err := artwork.ConvertWithSource(data, nil, recipe, nil)
	if err != nil {
		return nil, err
	}
	set := tileset.Converted(result)
	grid, err := set.Preview()
	if err != nil {
		return nil, err
	}
	var where *tileset.Placement
	if request.Layer != "" {
		id := cfg.RoomID
		if request.Room > 0 {
			id = cfg.Rooms[request.Room-1].ID
		}
		where = &tileset.Placement{Room: id, Layer: request.Layer, X: request.X, Y: request.Y}
	}
	review := &ArtworkReview{Result: result, Source: source, Grid: grid}
	plan, validation := tileset.PlanImport(cfg, set, where)
	if validation == nil && plan.Added == 0 && len(plan.Changes) == 0 {
		validation = fmt.Errorf("This sheet already exists. Choose a placement or a new name.")
	}
	if validation == nil {
		review.Plan = plan
		cfg = plan.Manifest
	}
	review.Graphics, review.Palettes, err = cfg.Graphics()
	if err != nil {
		return nil, err
	}
	if request.Room == 0 {
		review.Layers, err = cfg.RoomLayers()
	} else {
		review.Layers, err = cfg.Rooms[request.Room-1].Layers(review.Graphics)
	}
	if err != nil {
		return nil, err
	}
	return review, validation
}

// Matches checks the source digest, conversion options and project plan again
// before the workspace applies the reviewed edit.
func (r *ArtworkReview) Matches(fresh *ArtworkReview) bool {
	return r != nil && fresh != nil && r.Plan.SetID != 0 &&
		reflect.DeepEqual(r.Result.Recipe, fresh.Result.Recipe) && reflect.DeepEqual(r.Plan, fresh.Plan)
}
