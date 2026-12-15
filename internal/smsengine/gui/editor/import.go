package editor

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/artwork"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileset"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/history"
)

type importField struct {
	interaction.TextInput
	value string
}

type artImport struct {
	collapsed     map[string]bool
	tool          string
	hideGrid      bool
	original      image.Image
	crop          image.Rectangle
	cropping      *cropSelection
	uncroppedSize image.Point

	replace               ui.ConfirmDialog
	cancelFocused         bool
	panel                 ui.PanelState
	hidden                bool
	picker                *artworkPicker
	fields                map[string]*importField
	focus                 string
	pixel, placement      image.Point
	fileFocus             int
	path                  string
	sourceSize            image.Point
	lockRatio             bool
	sliding               string
	layer                 string
	slot, ink, background byte
	exact, optimize       bool
	edits                 []artwork.Correction
	folder, browseMessage string
	files                 []os.DirEntry
	first                 int
	message               string
	zoom                  int
	pan, drag             image.Point
	panning               bool
	review                *artReview
	images                [3]*ebiten.Image
	gridRegion            image.Rectangle
}

type artReview struct {
	source      image.Image
	grid, scene *image.RGBA
	result      artwork.Result
	plan        tileset.Plan
	layers      tilemap.Layers
}

func (w *workspace) startImport() {
	w.History.Finish(history.Tiles)
	if w.importer != nil {
		w.importer.hidden = false
		w.previewImport()
		return
	}
	w.importer = &artImport{}
	w.importer.chooseArtwork(w.project.Root)
}

// A review has one fixed source. Start with fresh settings and no picker state.
func (w *workspace) selectArtwork(path string) {
	a := &artImport{tool: "pencil", collapsed: map[string]bool{"info": true}, path: path, lockRatio: true, focus: "name", optimize: true, ink: 1, fields: map[string]*importField{
		"name": {}, "columns": {}, "rows": {}, "x": {value: "0"}, "y": {value: "0"},
	}}
	previous := w.importer
	w.importer = a
	w.previewImport()
	if previous != nil && previous.path != "" {
		if a.review == nil {
			w.importer = previous
			w.cancelArtworkPicker()
			w.Logs.Notifier("TILES")("Kept current import. "+a.message, true)
			return
		}
		previous.invalidate()
	}
	if a.review != nil {
		size := image.Pt(a.number("columns"), a.number("rows"))
		message := fmt.Sprintf("Opened %s for import · %d × %d tiles", filepath.Base(path), size.X, size.Y)
		if size != fitArtwork(a.sourceSize, roomSize) {
			message += fmt.Sprintf(" · reduced for %d-pattern limit", tile.MaxTiles)
		}
		w.Logs.Success("TILES", message)
	}
	a.fields["name"].Focus(a.fields["name"].value)
}

func (w *workspace) closeImport() {
	if w.importer != nil {
		if w.importer.picker != nil {
			w.importer.picker.cancel()
		}
		w.importer.invalidate()
	}
	w.importer = nil
	w.PointerClaimed = true
}

func (a *artImport) invalidate() {
	for i, img := range a.images {
		if img != nil {
			img.Dispose()
			a.images[i] = nil
		}
	}
	a.review = nil
	a.message = ""
}

func (a *artImport) number(id string) int {
	n, err := strconv.Atoi(a.fields[id].value)
	if err != nil {
		return -1
	}
	return n
}

func (w *workspace) previewImport() {
	a := w.importer
	a.invalidate()
	if name := a.fields["name"]; strings.TrimSpace(name.value) == "" {
		name.value = strings.TrimSuffix(filepath.Base(a.path), filepath.Ext(a.path))
	}
	r, err := w.planImport()
	a.review = r
	if r != nil {
		a.original = r.source
	}
	if err != nil {
		a.message = err.Error()
	}
}

// Plan against unsaved assets just as Save would, without committing any editor.
func (w *workspace) planImport() (*artReview, error) {
	a := w.importer
	path := a.path
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("Select a PNG or WebP file")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	initial := a.sourceSize == (image.Point{})
	if initial {
		config, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("source: %w", err)
		}
		if config.Width <= 0 || config.Height <= 0 {
			return nil, fmt.Errorf("invalid artwork dimensions")
		}
		a.sourceSize = image.Pt(config.Width, config.Height)
		a.crop = image.Rectangle{Max: a.sourceSize}
		a.setSize(fitArtwork(a.sourceSize, roomSize))
	}
	cfg, err := w.project.ReadConfig()
	if err != nil {
		return nil, err
	}
	g, layout := w.tiles.Snapshot()
	palettes := w.palettes.Catalog.Clone()
	cfg.Palettes = &palettes
	cfg.TileLayout = layout
	cfg.ActorLibrary = &w.actors.Library
	if err = cfg.SetGraphics(g); err != nil {
		return nil, err
	}
	if w.Map.Room.Visual != nil {
		if err = w.Map.SaveRooms(&cfg, g); err != nil {
			return nil, err
		}
	}
	pair, err := palettes.Resolve()
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(a.fields["name"].value)
	background := a.background
	recipe := artwork.Recipe{Crop: a.crop,
		Name: name, Columns: a.number("columns"), Rows: a.number("rows"),
		Slot: a.slot, Palette: pair[a.slot], Background: &background,
		ExactGrid: a.exact, Optimize: a.optimize, Corrections: slices.Clone(a.edits),
	}
	result, source, err := artwork.ConvertWithSource(data, nil, recipe, nil)
	// Try the full room first so sheets with repeated cells keep their resolution.
	// Only adjust the initial suggestion, never a user edit or an Apply replay.
	if initial && errors.Is(err, artwork.ErrPatternLimit) {
		size := image.Pt(recipe.Columns, recipe.Rows)
		for size.X*size.Y > tilemap.PatternLimit {
			size = fitArtwork(a.sourceSize, image.Pt(size.X-1, size.Y))
		}
		a.setSize(size)
		recipe.Columns, recipe.Rows = size.X, size.Y
		result, source, err = artwork.ConvertWithSource(data, nil, recipe, nil)
	}
	if errors.Is(err, artwork.ErrPatternLimit) {
		return nil, fmt.Errorf("Over %d patterns. Crop or reduce columns or rows.", tile.MaxTiles)
	}
	if err != nil {
		return nil, err
	}
	var where *tileset.Placement
	i := w.Map.Rooms.Active
	if a.layer != "" {
		id := cfg.RoomID
		if i > 0 {
			id = cfg.Rooms[i-1].ID
		}
		where = &tileset.Placement{Room: id, Layer: a.layer, X: a.number("x"), Y: a.number("y")}
	}
	set := tileset.Converted(result)
	r := &artReview{result: result, source: source}
	r.grid, err = set.Preview()
	if err != nil {
		return nil, err
	}

	// Retain the editable pixels and original room when placement is invalid.
	// The artist can still correct the sheet or click another destination.
	plan, validation := tileset.PlanImport(cfg, set, where)
	if validation == nil && plan.Added == 0 && len(plan.Changes) == 0 {
		validation = fmt.Errorf("This sheet already exists. Choose a placement or a new name.")
	}
	graphics := g
	if validation != nil {
		r.layers = w.Map.Room.Snapshot().Layers
	} else {
		r.plan = plan
		graphics, pair, err = plan.Manifest.Graphics()
		if err != nil {
			return nil, err
		}
		if i == 0 {
			r.layers, err = plan.Manifest.RoomLayers()
		} else {
			r.layers, err = plan.Manifest.Rooms[i-1].Layers(graphics)
		}
		if err != nil {
			return nil, err
		}
	}
	if r.layers.Visual != nil {
		var preview maps.Preview
		scene, sprites := preview.Raster(r.layers, graphics, w.actors.Library, pair, func(bool) bool { return true })
		draw.Draw(scene, scene.Bounds(), sprites, image.Point{}, draw.Over)
		r.scene = scene
	}
	return r, validation
}

func (a *artImport) canApply() bool {
	return a.review != nil && a.review.plan.SetID != 0 && a.message == ""
}

func (w *workspace) applyImport() error {
	a := w.importer
	if !a.canApply() {
		return fmt.Errorf("Preview the artwork first.")
	}
	// Reopen the file and revalidate the complete plan before changing either editor.
	fresh, err := w.planImport()
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(fresh.result.Recipe, a.review.result.Recipe) || !reflect.DeepEqual(fresh.plan, a.review.plan) {
		return fmt.Errorf("Inputs changed. Preview again before applying.")
	}
	plan := fresh.plan
	project, _, err := plan.Manifest.Graphics()
	if err != nil {
		return err
	}
	selected := slices.IndexFunc(project.Catalog.Slots, func(s tile.TileSlot) bool { return s.Set == plan.SetID })
	if selected < 0 {
		return fmt.Errorf("Imported set has no tiles")
	}
	_, layout := w.tiles.Snapshot()
	commit, err := w.tiles.PrepareRestore(history.TileState{Project: project, Layout: layout, Selected: selected})
	if err != nil {
		return err
	}
	before := w.History.Checkpoint(history.Tiles)
	if len(plan.Changes) > 0 {
		room := &w.Map.Room
		room.ClearHistory()
		room.Layers = fresh.layers
		room.NewRevision()
	}
	commit(false)
	w.tiles.RevealImportedSet(plan.SetID)
	w.History.Record(history.Tiles, *before)
	w.closeImport()
	w.Logs.Success("TILES", fmt.Sprintf("Imported %s · %d cells changed · %d slots free", plan.Name, len(plan.Changes), plan.Budget.Remaining))
	return nil
}
