package smsengine

import (
	"fmt"
	"image"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

type regionState struct {
	ghost                                                      *ebiten.Image
	noVisual, environment, entities, single, pending, geometry bool
	attributes                                                 [2]string
	clipboard                                                  regionData
}

type regionData struct {
	bounds         image.Rectangle
	cells          map[image.Point]regionCell
	placements     []tilemap.Placement
	scenery, cut   bool
	replaceArtwork bool // Allow visible artwork replacement for moves and artwork-only pastes.
}

type regionCell struct {
	artwork     *tilemap.Cell
	environment tilemap.Properties
}

func (r *roomEditor) included(p image.Point) bool {
	return r.region.environment || r.region.entities || r.selectionCell(p) != nil
}

func (r *roomEditor) regionBounds() image.Rectangle {
	var b image.Rectangle
	for p := range r.selection {
		if r.included(p) {
			b = b.Union(image.Rect(p.X, p.Y, p.X+1, p.Y+1))
		}
	}
	return b
}

func (r *roomEditor) captureRegion() regionData {
	data := regionData{bounds: r.regionBounds(), cells: make(map[image.Point]regionCell), scenery: r.selectionScenery}
	for p := range r.selection {
		if !r.included(p) {
			continue
		}
		var c regionCell
		if art := r.selectionCell(p); art != nil {
			copy := *art
			c.artwork = &copy
		}
		if r.region.environment {
			c.environment = r.Environment[p.Y][p.X].Properties
		}
		data.cells[p] = c
	}
	if r.region.entities {
		for _, entry := range r.Placements {
			if r.selection[image.Pt(entry.Column, entry.Row)] {
				data.placements = append(data.placements, entry)
			}
		}
	}
	return data
}

func (data regionData) erase(l *tilemap.Layers) {
	for p, c := range data.cells {
		if c.artwork != nil {
			if data.scenery {
				l.Scenery[p.Y][p.X] = nil
			} else {
				l.Visual[p.Y][p.X] = tilemap.Cell{}
			}
		}
		if c.environment != 0 {
			l.Environment[p.Y][p.X].Properties = 0
		}
	}
	if len(data.placements) > 0 {
		l.Placements = slices.DeleteFunc(l.Placements, func(e tilemap.Placement) bool { _, ok := data.cells[image.Pt(e.Column, e.Row)]; return ok })
	}
}

// Stage overlapping moves on a private map. Validate every destination before
// publishing the new layers and recording a single history entry.
func (r *roomEditor) transfer(data regionData, delta image.Point, moving bool, transform tilemap.Transform) error {
	if data.bounds.Empty() || moving && delta == (image.Point{}) && transform == tilemap.Identity {
		return nil
	}
	bounds := data.bounds
	if transform == tilemap.Rotate90 || transform == tilemap.Rotate270 {
		bounds.Max = bounds.Min.Add(image.Pt(bounds.Dy(), bounds.Dx()))
	}
	if !bounds.Add(delta).In(image.Rect(0, 0, tilemap.Columns, tilemap.Rows)) {
		return fmt.Errorf("the selection would extend outside the map")
	}
	next := r.snapshot().layers
	if moving {
		data.erase(&next)
	}
	selected := make(map[image.Point]bool, len(data.cells))
	for source, c := range data.cells {
		p := regionDestination(data.bounds, source, transform).Add(delta)
		selected[p] = true
		if c.artwork != nil {
			art := *c.artwork
			if transform != tilemap.Identity {
				art.Transform = art.Transform.Then(transform)
			}
			if data.scenery {
				existing := next.Scenery[p.Y][p.X]
				if existing != nil && (!data.replaceArtwork || !r.priorityArtworkVisible(existing.Priority)) {
					return fmt.Errorf("scenery at %v is occupied", p)
				}
				next.Scenery[p.Y][p.X] = &art
			} else {
				existing := next.Visual[p.Y][p.X]
				if existing != (tilemap.Cell{}) && (!data.replaceArtwork || !r.priorityArtworkVisible(existing.Priority)) {
					return fmt.Errorf("artwork at %v is occupied", p)
				}
				next.Visual[p.Y][p.X] = art
			}
		}
		if c.environment != 0 {
			target := &next.Environment[p.Y][p.X]
			if target.Properties != 0 {
				return fmt.Errorf("environment at %v is occupied", p)
			}
			target.Properties = c.environment
		}
	}
	// Reserve source IDs even if the originals were deleted after Copy.
	var reserved []tilemap.Placement
	if !moving && !data.cut && len(data.placements) > 0 {
		reserved = append(slices.Clone(next.Placements), data.placements...)
	}
	for _, entry := range data.placements {
		dest := regionDestination(data.bounds, image.Pt(entry.Column, entry.Row), transform).Add(delta)
		entry.Column, entry.Row = dest.X, dest.Y
		if !moving && !data.cut {
			entry.ID = placementID(reserved, entry.Type, dest)
			reserved = append(reserved, entry)
		}
		next.Placements = append(next.Placements, entry)
	}
	if err := next.ValidatePlacements(); err != nil {
		return err
	}
	r.recordEdit()
	r.Layers = next
	r.reconcileInstance()
	r.region.attributes = [2]string{}
	r.selection = selected
	return nil
}

func (r *roomEditor) moveSelectedTiles(delta image.Point) error {
	data := r.captureRegion()
	data.replaceArtwork = true
	return r.transfer(data, delta, true, tilemap.Identity)
}

func (r *roomEditor) pasteRegion(at image.Point) error {
	data := &r.region.clipboard
	if err := r.transfer(*data, at.Sub(data.bounds.Min), false, tilemap.Identity); err != nil {
		return err
	}
	data.cut = false
	r.region.pending = false
	return nil
}

func (w *workspace) regionAction(section, id string) {
	r := &w.room
	state := &r.region
	switch section {
	case "region":
		switch id {
		case "clear":
			r.clearSelection()
		case "all":
			r.clearSelection()
			r.selectionStart = image.Point{}
			r.selectRectangle(image.Pt(tilemap.Columns-1, tilemap.Rows-1))
		default:
			state.single = id == "cell"
			state.pending = false
		}
	case "tile_transforms":
		state.geometry = id == "geometry"
	case "layers":
		r.cancelSelectionMove()
		switch id {
		case "visual":
			r.region.attributes = [2]string{}
			state.noVisual = !state.noVisual
		case "environment":
			state.environment = !state.environment
		case "entities":
			state.entities = !state.entities
		}
	case "clipboard":
		if id == "paste" {
			data := &state.clipboard
			if data.bounds.Empty() {
				return
			}
			// Anchor a paste at the top left of the destination selection.
			// Paste with the source still selected keeps click-to-place mode.
			if data.replaceArtwork && r.selectionScenery == data.scenery {
				target := r.regionBounds()
				if !target.Empty() && target.Min != data.bounds.Min && r.selectionCell(target.Min) != nil {
					if err := r.pasteRegion(target.Min); err != nil {
						w.warn(err)
					}
					return
				}
			}
			state.pending = true
			return
		}
		if id == "clear" {
			r.clearSelection()
			return
		}
		data := r.captureRegion()
		if data.bounds.Empty() {
			return
		}
		state.pending = id == "duplicate"
		if id != "delete" {
			data.cut = id == "cut"
			data.replaceArtwork = id != "duplicate" && !state.noVisual && !state.environment && !state.entities
			state.clipboard = data
		}
		if id == "delete" || id == "cut" {
			r.recordEdit()
			data.erase(&r.Layers)
			r.reconcileInstance()
			r.clearSelection()
		}
	case "attributes":
		if id != "apply" || state.noVisual {
			return
		}
		r.editSelection(func(c *tilemap.Cell) {
			if a := state.attributes[brushPalette]; a != "" {
				c.Palette = 0
				if a == "1" {
					c.Palette = 1
				}
			}
			if a := state.attributes[brushPriority]; a != "" {
				c.Priority = a == "1"
			}
		})
		state.attributes = [2]string{}
	}
}

func (w *workspace) regionShortcut() bool {
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		return false
	}
	if ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta) {
		for _, shortcut := range []struct {
			key    ebiten.Key
			action string
		}{{ebiten.KeyC, "copy"}, {ebiten.KeyV, "paste"}, {ebiten.KeyX, "cut"}, {ebiten.KeyD, "duplicate"}, {ebiten.KeyA, "all"}} {
			if inpututil.IsKeyJustPressed(shortcut.key) {
				if shortcut.action == "all" {
					w.regionAction("region", "all")
				} else {
					w.regionAction("clipboard", shortcut.action)
				}
				return true
			}
		}
		return false
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyDelete) {
		w.regionAction("clipboard", "delete")
		return true
	}
	for i, key := range []ebiten.Key{ebiten.KeyLeft, ebiten.KeyRight, ebiten.KeyUp, ebiten.KeyDown} {
		if inpututil.IsKeyJustPressed(key) {
			if err := w.room.moveSelectedTiles([]image.Point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}[i]); err != nil {
				w.warn(err)
			}
			return true
		}
	}
	return false
}

// Keep the upper-left corner fixed. Entities move by their placement anchor.
func regionDestination(b image.Rectangle, p image.Point, t tilemap.Transform) image.Point {
	q := p.Sub(b.Min)
	switch t {
	case tilemap.FlipHorizontal:
		q.X = b.Dx() - 1 - q.X
	case tilemap.FlipVertical:
		q.Y = b.Dy() - 1 - q.Y
	case tilemap.Rotate90:
		q = image.Pt(b.Dy()-1-q.Y, q.X)
	case tilemap.Rotate270:
		q = image.Pt(q.Y, b.Dx()-1-q.X)
	}
	return q.Add(b.Min)
}
