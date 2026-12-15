package editor

import (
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
	picker                *artworkPicker
	fields                map[string]*importField
	focus                 string
	pixel, placement      image.Point
	fileFocus             int
	suggestedName         string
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
	a := &artImport{optimize: true, ink: 1, fields: map[string]*importField{
		"path": {}, "name": {}, "columns": {value: "2"}, "rows": {value: "2"}, "x": {value: "0"}, "y": {value: "0"},
	}}
	a.focus = "path"
	a.fields["path"].Focus("")
	w.importer = a
}

func (w *workspace) closeImport() {
	if w.importer != nil {
		if w.importer.picker != nil {
			w.pollArtworkPicker(true)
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

func (w *workspace) importPath() string {
	path := w.importer.fields["path"].value
	if !filepath.IsAbs(path) {
		path = filepath.Join(w.project.Root, path)
	}
	return filepath.Clean(path)
}

// Follow the source filename until the user supplies a custom Tile Set name.
func (a *artImport) suggestName() {
	field := a.fields["name"]
	path := a.fields["path"].value
	ext := filepath.Ext(path)
	name := ""
	if strings.EqualFold(ext, ".png") || strings.EqualFold(ext, ".webp") {
		name = strings.TrimSuffix(filepath.Base(path), ext)
	}
	if strings.TrimSpace(field.value) == "" || field.value == a.suggestedName {
		field.value = name
	}
	a.suggestedName = name
}

func (w *workspace) previewImport() {
	a := w.importer
	a.invalidate()
	a.suggestName()
	r, err := w.planImport()
	a.review = r
	if err != nil {
		a.message = err.Error()
	}
}

// Plan against unsaved assets just as Save would, without committing any editor.
func (w *workspace) planImport() (*artReview, error) {
	a := w.importer
	path := w.importPath()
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
	recipe := artwork.Recipe{
		Name: name, Columns: a.number("columns"), Rows: a.number("rows"),
		Slot: a.slot, Palette: pair[a.slot], Background: &background,
		ExactGrid: a.exact, Optimize: a.optimize, Corrections: slices.Clone(a.edits),
	}
	result, source, err := artwork.ConvertWithSource(data, nil, recipe, nil)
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
	w.Logs.Notifier("TILES")(fmt.Sprintf("Imported %s · %d cells changed · %d slots free", plan.Name, len(plan.Changes), plan.Budget.Remaining), false)
	return nil
}
