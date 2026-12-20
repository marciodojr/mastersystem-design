package editor

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/artwork"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/project"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/history"
)

type importField struct {
	interaction.TextInput
	value string
}

const (
	importSampledImage = iota
	importGridImage
	importSceneImage
	importOriginalImage
	importImageCount
)

type artImport struct {
	initial importSettings
	fileBrowser
	importDraft
	collapsed       map[string]bool
	tool            string
	hideGrid        bool
	showOrigins     bool
	gridOverlayZoom int
	gridOrigins     bool
	showOriginal    bool
	sampledSource   image.Image
	crop            image.Rectangle
	cropping        *cropSelection
	uncroppedSize   image.Point

	replace                  ui.ConfirmDialog
	cancelFocused            bool
	panel                    ui.PanelState
	hidden                   bool
	picker                   *desktopPicker
	fields                   map[string]*importField
	focus                    string
	pixel, placement         image.Point
	path                     string
	sourceSize               image.Point
	lockRatio                bool
	sliding                  string
	layer                    string
	slot, ink                byte
	sprite                   bool
	native                   bool
	resized                  image.Point
	edits                    []artwork.Correction
	message                  string
	zoom                     int
	pan, drag                image.Point
	panning                  bool
	review                   *artReview
	images                   [importImageCount]*ebiten.Image
	gridRegion               image.Rectangle
	sourceBounds, sourceClip image.Rectangle
}

type artReview struct {
	*project.ArtworkReview
	scene *image.RGBA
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
	// The built-in picker can expose a file row under the opening click.
	if w.importer.folder != "" && w.Events.Left.Clicked {
		w.dismissClick.Start(time.Now(), w.Events.Cursor)
	}
}

// A review has one fixed source. Start with fresh settings and no picker state.
func (w *workspace) selectArtwork(path string) {
	a := &artImport{tool: "pencil", collapsed: map[string]bool{"info": true}, path: path, lockRatio: true, focus: "name", ink: 1, fields: map[string]*importField{
		"name": {}, "columns": {}, "rows": {}, "x": {value: "0"}, "y": {value: "0"},
	}}
	previous := w.importer
	w.importer = a
	w.previewImport()
	if previous != nil && previous.path == "" && previous.folder != "" && a.sourceSize == (image.Point{}) {
		w.importer = previous
		previous.browseMessage = fmt.Sprintf("Could not open %s. Choose another PNG or WebP. %s", filepath.Base(path), a.message)
		w.Logs.Notifier("TILES")(previous.browseMessage, true)
		return
	}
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
		w.Logs.Success("TILES", message)
	}
	a.initial = a.settings()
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
	w.PointerClaimed = w.Events.Left.Down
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
	review, err := w.planImport()
	if err != nil {
		a.message = err.Error()
	}
	if review == nil {
		return
	}
	a.sampledSource = review.Source.Sampled
	a.review = &artReview{ArtworkReview: review}
	if review.Layers.Visual != nil {
		var preview maps.Preview
		scene, sprites := preview.Raster(review.Layers, review.Graphics, w.actors.Library, review.Palettes, func(bool) bool { return true })
		draw.Draw(scene, scene.Bounds(), sprites, image.Point{}, draw.Over)
		a.review.scene = scene
	}
}

// Plan against unsaved assets just as Save would, without committing any editor.
func (w *workspace) planImport() (*project.ArtworkReview, error) {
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
	g := w.tiles.Snapshot()
	cfg, err := w.sheetConfig(g)
	if err != nil {
		return nil, err
	}
	return project.ReviewArtwork(cfg, data, project.ArtworkImport{
		Recipe: artwork.Recipe{
			Crop: a.crop, Name: a.fields["name"].value, Columns: a.number("columns"), Rows: a.number("rows"),
			Slot: a.paletteSlot(), Sprite: a.sprite, Background: new(byte), Native: a.native,
			Corrections: a.edits,
		},
		Room: w.Map.Rooms.Active, Layer: a.layer, X: a.number("x"), Y: a.number("y"),
	})
}

// Keep the background palette choice while sprite conversion is active.
func (a *artImport) paletteSlot() byte {
	if a.sprite {
		return 1
	}
	return a.slot
}

func (a *artImport) canApply() bool {
	return a.review != nil && a.review.Plan.SetID != 0 && a.message == ""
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
	if !a.review.Matches(fresh) {
		return fmt.Errorf("Inputs changed. Preview again before applying.")
	}
	plan := fresh.Plan
	graphics := fresh.Graphics
	selected := slices.IndexFunc(graphics.Catalog.Slots, func(s tile.TileSlot) bool { return s.Set == plan.SetID })
	if selected < 0 {
		selected = w.tiles.SelectedTile()
	}
	commit, err := w.tiles.PrepareRestore(history.TileState{Project: graphics, Selected: selected})
	if err != nil {
		return err
	}
	before := w.History.Checkpoint(history.Tiles)
	before.ImportQuery = w.tiles.SheetQuery()
	if len(plan.Changes) > 0 {
		room := &w.Map.Room
		room.ClearHistory()
		room.Layers = fresh.Layers
		room.NewRevision()
	}
	commit(false)
	w.tiles.RevealImportedSet(plan.SetID)
	w.tiles.SetSpritePreview(a.sprite)
	w.History.RecordImport(*before, plan.SetID)
	w.closeImport()
	w.Logs.Success("TILES", fmt.Sprintf("Imported %s · %d cells changed · %d slots free", plan.Name, len(plan.Changes), plan.Budget.Remaining))
	return nil
}
