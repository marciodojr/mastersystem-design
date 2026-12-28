package maps

import (
	"fmt"
	"image"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

type regionState struct {
	Ghost                                                      *ebiten.Image
	NoVisual, Environment, Entities, single, Pending, geometry bool
	Attributes                                                 [2]string
	Clipboard                                                  regionData
}

type regionData struct {
	targets        targets
	Bounds         image.Rectangle
	cells          map[image.Point]regionCell
	placements     []tilemap.Placement
	scenery, cut   bool
	replaceArtwork bool // Allow visible artwork replacement for moves and artwork-only pastes.
}

type regionCell struct {
	artwork     *tilemap.Cell
	environment tilemap.Properties
}

func (r *Room) included(p image.Point) bool {
	return r.Region.Environment || r.Region.Entities || r.SelectionCell(p) != nil
}

func (r *Room) regionBounds() image.Rectangle {
	var b image.Rectangle
	for p := range r.Selection {
		if r.included(p) {
			b = b.Union(image.Rect(p.X, p.Y, p.X+1, p.Y+1))
		}
	}
	return b
}

func (r *Room) CaptureRegion() regionData {
	data := regionData{targets: r.targets(), Bounds: r.regionBounds(), cells: make(map[image.Point]regionCell), scenery: r.SelectionScenery}
	for p := range r.Selection {
		if !r.included(p) {
			continue
		}
		var c regionCell
		if art := r.SelectionCell(p); art != nil {
			copy := *art
			c.artwork = &copy
		}
		if r.Region.Environment {
			c.environment = r.Environment[p.Y][p.X].Properties
		}
		data.cells[p] = c
	}
	if r.Region.Entities {
		for _, entry := range r.Placements {
			if r.Selection[image.Pt(entry.Column, entry.Row)] {
				data.placements = append(data.placements, entry)
			}
		}
	}
	if r.Region.NoVisual && len(data.placements) == 0 {
		for _, c := range data.cells {
			if c.environment != 0 {
				return data
			}
		}
		return regionData{}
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
func (r *Room) Transfer(data regionData, delta image.Point, moving bool, transform tilemap.Transform) error {
	if data.Bounds.Empty() || moving && delta == (image.Point{}) && transform == tilemap.Identity {
		return nil
	}
	bounds := data.Bounds
	if transform == tilemap.Rotate90 || transform == tilemap.Rotate270 {
		bounds.Max = bounds.Min.Add(image.Pt(bounds.Dy(), bounds.Dx()))
	}
	if !bounds.Add(delta).In(image.Rect(0, 0, tilemap.Columns, tilemap.Rows)) {
		return fmt.Errorf("the selection would extend outside the map")
	}
	next := r.Snapshot().Layers
	if moving {
		data.erase(&next)
	}
	selected := make(map[image.Point]bool, len(data.cells))
	for source, c := range data.cells {
		p := regionDestination(data.Bounds, source, transform).Add(delta)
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
		dest := regionDestination(data.Bounds, image.Pt(entry.Column, entry.Row), transform).Add(delta)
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
	r.RecordEdit()
	r.Layers = next
	r.reconcileInstance()
	r.Region.Attributes = [2]string{}
	r.Selection = selected
	return nil
}

func (r *Room) MoveSelectedTiles(delta image.Point) error {
	data := r.CaptureRegion()
	data.replaceArtwork = true
	return r.Transfer(data, delta, true, tilemap.Identity)
}

func (r *Room) PasteRegion(at image.Point) error {
	if reason := r.pasteProblem(); reason != "" {
		return fmt.Errorf("%s", reason)
	}
	data := &r.Region.Clipboard
	if err := r.Transfer(*data, at.Sub(data.Bounds.Min), false, tilemap.Identity); err != nil {
		return err
	}
	data.cut = false
	r.Region.Pending = false
	return nil
}

func (w *Editor) RegionAction(section, id string) {
	r := &w.Room
	state := &r.Region
	switch section {
	case "region":
		switch id {
		case "clear":
			r.ClearSelection()
		case "all":
			r.ClearSelection()
			r.SelectionStart = image.Point{}
			r.SelectRectangle(image.Pt(tilemap.Columns-1, tilemap.Rows-1))
		default:
			state.single = id == "cell"
			state.Pending = false
		}
	case "tile_transforms":
		state.geometry = state.NoVisual || id == "geometry"
	case "layers":
		if id == [...]string{"visual", "environment", "entities"}[r.activeTool().Layer()] {
			return
		}
		r.CancelSelectionMove()
		switch id {
		case "visual":
			r.Region.Attributes = [2]string{}
			state.NoVisual = !state.NoVisual
			if state.NoVisual {
				state.geometry = true
			}
		case "environment":
			state.Environment = !state.Environment
		case "entities":
			state.Entities = !state.Entities
		}
	case "clipboard":
		if id == "paste" {
			if reason := r.pasteProblem(); reason != "" {
				w.Warn(fmt.Errorf("%s", reason))
				return
			}
			data := &state.Clipboard
			if data.Bounds.Empty() {
				return
			}
			// Anchor a paste at the top left of the destination selection.
			// Paste with the source still selected keeps click-to-place mode.
			if data.replaceArtwork && r.SelectionScenery == data.scenery {
				target := r.regionBounds()
				if !target.Empty() && target.Min != data.Bounds.Min && r.SelectionCell(target.Min) != nil {
					if err := r.PasteRegion(target.Min); err != nil {
						w.Warn(err)
					}
					return
				}
			}
			state.Pending = true
			return
		}
		if id == "clear" {
			r.ClearSelection()
			return
		}
		data := r.CaptureRegion()
		if data.Bounds.Empty() {
			return
		}
		state.Pending = id == "duplicate"
		if id != "delete" {
			data.cut = id == "cut"
			data.replaceArtwork = id != "duplicate" && !state.NoVisual && !state.Environment && !state.Entities
			state.Clipboard = data
		}
		if id == "delete" || id == "cut" {
			r.RecordEdit()
			data.erase(&r.Layers)
			r.reconcileInstance()
			r.ClearSelection()
		}
	case "attributes":
		if id != "apply" || state.NoVisual {
			return
		}
		r.editSelection(func(c *tilemap.Cell) {
			if a := state.Attributes[BrushPalette]; a != "" {
				c.Palette = 0
				if a == "1" {
					c.Palette = 1
				}
			}
			if a := state.Attributes[BrushPriority]; a != "" {
				c.Priority = a == "1"
			}
		})
		state.Attributes = [2]string{}
	}
}

func (w *Editor) regionShortcut() bool {
	if w.Events.Left.Down {
		return false
	}
	for _, action := range []string{"copy", "paste", "cut", "duplicate", "all", "delete"} {
		if w.Events.Pressed(interaction.Shortcut("map." + action)) {
			if action == "all" {
				w.RegionAction("region", "all")
			} else {
				w.RegionAction("clipboard", action)
			}
			return true
		}
	}
	for i, key := range []interaction.Shortcut{"map.left", "map.right", "map.up", "map.down"} {
		if w.Events.Pressed(key) {
			if err := w.Room.MoveSelectedTiles([]image.Point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}[i]); err != nil {
				w.Warn(err)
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
