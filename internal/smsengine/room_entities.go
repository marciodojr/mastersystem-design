package smsengine

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

type entityBrush struct {
	mode, query, filter                            string
	field                                          ui.TextInput
	visibilityChosen, hidePreview, names, hitboxes bool
	ghost                                          *ebiten.Image
}

func (r *roomEditor) instance() (tilemap.Placement, bool) {
	for _, p := range r.Placements {
		if p.ID == r.selectedEntity {
			return p, true
		}
	}
	return tilemap.Placement{}, false
}

func (w *workspace) chooseBrush() {
	r := &w.room
	for _, d := range w.actors.library.Entities {
		if (d.Kind == actor.Player) == (r.tool == placeSpawn) {
			if current, ok := w.actors.library.Entity(r.definition); !ok || current.Kind != d.Kind {
				r.definition = d.ID
			}
			return
		}
	}
	if len(w.actors.library.Entities) > 0 {
		r.tool = placePickup
		r.definition = w.actors.library.Entities[0].ID
	}
}

func (w *workspace) entityChoices() []actor.Definition {
	e := w.room.entities
	var defs []actor.Definition
	for _, d := range w.actors.library.Entities {
		if e.filter != "" && e.filter != "all" && d.Kind != e.filter {
			continue
		}
		if strings.Contains(strings.ToLower(d.Name), strings.ToLower(e.query)) {
			defs = append(defs, d)
		}
	}
	return defs
}

func (s toolBox) items() image.Rectangle {
	b := s.body
	b.Min.Y += 70
	return b
}

func (s toolBox) searchBox() image.Rectangle {
	b := s.body
	if !b.Empty() {
		b.Min.Y += 4
		b.Max.Y = b.Min.Y + 28
	}
	return b
}

const entityRow = 44

func (l mapLayout) entityRows() int { return max(1, l.section("definitions").items().Dy()/entityRow) }
func (l mapLayout) entityOption(i int) image.Rectangle {
	b := l.section("definitions").items()
	if b.Empty() || i < 0 || i >= l.entityRows() {
		return image.Rectangle{}
	}
	b.Min.Y += i * entityRow
	b.Max.Y = b.Min.Y + entityRow - 3
	return b
}

func (w *workspace) pickEntity(cursor image.Point, l mapLayout) {
	r := &w.room
	for i, d := range w.entityChoices() {
		if cursor.In(l.entityOption(i - r.definitionOffset)) {
			r.definition = d.ID
			r.tool = placePickup
			if d.Kind == actor.Player {
				r.tool = placeSpawn
			}
			w.entityAction("entity_brush", "place")
			return
		}
	}
}

func (w *workspace) entityAction(section, id string) {
	r := &w.room
	e := &r.entities
	switch section {
	case "entity_brush":
		e.mode = id
		r.moveEntity = id == "move" && r.selectedEntity != ""
		if r.moveEntity {
			e.mode = ""
		}
	case "instance":
		p, ok := r.instance()
		if !ok {
			return
		}
		switch id {
		case "move":
			w.entityAction("entity_brush", "move")
		case "duplicate":
			if p.Type == tilemap.Spawn {
				return
			}
			r.moveEntity = false
			e.mode = "duplicate"
		case "remove":
			r.removeSelectedEntity()
			e.mode = ""
		}
	case "placement":
		switch id {
		case "preview":
			e.hidePreview = !e.hidePreview
		case "names":
			e.names = !e.names
		case "hitboxes":
			e.hitboxes = !e.hitboxes
		}
	case "definitions":
		e.filter = id
		r.definitionOffset = 0
	}
}

func (w *workspace) entityPointer(pos image.Point) {
	r := &w.room
	e := &r.entities
	if r.moveEntity {
		w.placeEntity(pos)
		return
	}
	switch e.mode {
	case "remove", "move":
		for _, p := range r.Placements {
			if p.Row == pos.Y && p.Column == pos.X {
				r.selectedEntity = p.ID
				if e.mode == "remove" {
					r.removeSelectedEntity()
				} else {
					r.moveEntity = true
					e.mode = ""
				}
				return
			}
		}
	case "duplicate":
		p, ok := r.instance()
		if !ok || p.Type == tilemap.Spawn {
			return
		}
		for _, other := range r.Placements {
			if other.Type == p.Type && other.Row == pos.Y && other.Column == pos.X {
				w.warn(fmt.Errorf("this cell already contains a pickup"))
				return
			}
		}
		if r.Environment[pos.Y][pos.X].Properties&tilemap.Solid != 0 {
			w.warn(fmt.Errorf("cannot duplicate on Solid"))
			return
		}
		r.recordEdit()
		p.Column, p.Row = pos.X, pos.Y
		p.ID = placementID(r.Placements, p.Type, pos)
		r.Placements = append(r.Placements, p)
		r.selectedEntity = p.ID
		e.mode = ""
	default:
		w.placeEntity(pos)
	}
}

func (w *workspace) spriteParts(v *ebiten.Image, g tile.Project, s actor.Sprite, anchor image.Point, scale int) {
	palette := w.spritePalette(g)
	for i := len(s.Parts) - 1; i >= 0; i-- {
		p := s.Parts[i]
		if p.Tile >= 0 && p.Tile < len(g.Tiles) {
			tilepreview.Draw(v, anchor.Add(image.Pt(p.X-s.OriginX, p.Y-s.OriginY).Mul(scale)), scale, g.Tiles[p.Tile], palette, true)
		}
	}
}

func (w *workspace) entityThumb(v *ebiten.Image, g tile.Project, d actor.Definition, b image.Rectangle) actor.Sprite {
	sprite, _ := w.actors.library.Graphic(d, 0)
	bounds := sprite.Bounds()
	scale := max(1, min(b.Dx()/max(1, bounds.Dx()), b.Dy()/max(1, bounds.Dy())))
	ui.FillRect(v, b, theme.Background)
	if b.Overlaps(v.Bounds()) {
		w.spriteParts(v.SubImage(b).(*ebiten.Image), g, sprite, b.Min.Add(b.Size().Sub(bounds.Size().Mul(scale)).Div(2)).Sub(bounds.Min.Mul(scale)), scale)
	}
	return sprite
}

func (w *workspace) drawEntitySection(v *ebiten.Image, s toolBox, g tile.Project, l mapLayout) {
	r := &w.room
	e := &r.entities
	b := s.body
	switch s.ID {
	case "entity_brush":
		d, ok := w.actors.library.Entity(r.definition)
		if ok {
			sprite := w.entityThumb(v, g, d, image.Rect(0, 6, 64, 70).Add(b.Min))
			size := sprite.Bounds().Size()
			b.Min.X += 70
			w.toolLabel(v, b, 5, d.Name+" · "+d.Kind)
			w.toolLabel(v, b, 27, fmt.Sprintf("%d × %d px · %d sprites", size.X, size.Y, len(sprite.Parts)))
			if d.Pickup != nil {
				w.toolLabel(v, b, 49, fmt.Sprintf("%s +%d", d.Pickup.Effect, d.Pickup.Value))
			}
		} else {
			w.toolLabel(v, b, 10, "No entity definition")
		}
		mode := e.mode
		if r.moveEntity {
			mode = "move"
		} else if mode == "" {
			mode = "place"
		}
		w.toolButtons(v, s, mode, true)
	case "definitions":
		w.drawAssetSearch(v, "entity_search", s.searchBox(), e.field)
		filter := e.filter
		if filter == "" {
			filter = "all"
		}
		w.toolButtons(v, s, filter, true)
		choices := w.entityChoices()
		if len(choices) == 0 {
			w.toolLabel(v, s.items(), 5, "No matching entities")
		}
		start, end := assetWindow(r.definitionOffset, 1, l.entityRows(), len(choices))
		for i, d := range choices[start:end] {
			box := l.entityOption(i)
			ui.Pointer(v, box)
			if !box.Overlaps(v.Bounds()) {
				continue
			}
			fill := theme.Control
			if d.ID == r.definition {
				fill = theme.Accent
			} else if w.inspectorCursor().In(box) {
				fill = theme.Border
			}
			ui.FillRect(v, box, fill)
			w.entityThumb(v, g, d, image.Rect(4, 4, 36, 36).Add(box.Min))
			box.Min.X += 42
			w.toolLabel(v, box, 10, d.Name+" · "+d.Kind)
		}
	case "instance":
		p, ok := r.instance()
		if !ok {
			w.toolLabel(v, b, 6, "Right-click an instance to select.")
			return
		}
		d, _ := w.actors.library.Entity(placementDefinition(p))
		w.entityThumb(v, g, d, image.Rect(0, 4, 44, 48).Add(b.Min))
		label := b
		label.Min.X += 50
		w.toolLabel(v, label, 4, p.ID)
		w.toolLabel(v, label, 26, d.Name)
		w.drawPosition(v, b, image.Pt(p.Column, p.Row))
		for i, c := range s.Controls {
			w.inspectorButton(v, s.control(i), c.Label, c.ID == e.mode || c.ID == "move" && r.moveEntity, c.ID != "duplicate" || p.Type != tilemap.Spawn)
		}
	case "placement":
		w.toolLabel(v, b, 4, "Snap · 8 × 8 px tile grid")
		for i, c := range s.Controls {
			active := map[string]bool{"preview": !e.hidePreview, "names": e.names, "hitboxes": e.hitboxes}
			w.inspectorButton(v, s.control(i), c.Label, active[c.ID], true)
		}
	case "budget":
		for i, item := range []struct {
			name         string
			value, limit int
		}{{"Sprites", r.sceneSprites, 64}, {"Peak per scanline", r.peakScanline, 8}} {
			y := i * 40
			w.toolLabel(v, b, y+3, fmt.Sprintf("%s     %d / %d", item.name, item.value, item.limit))
			bar := image.Rect(2, y+27, b.Dx()-2, y+33).Add(b.Min)
			ui.FillRect(v, bar, theme.Control)
			bar.Max.X = bar.Min.X + bar.Dx()*min(item.value, item.limit)/item.limit
			tint := theme.Accent
			if item.value*5 >= item.limit*4 {
				tint = theme.Warning
			}
			ui.FillRect(v, bar, tint)
		}
	}
}

func placementDefinition(p tilemap.Placement) string {
	if p.DefinitionID != "" {
		return p.DefinitionID
	}
	if p.Type == tilemap.Spawn {
		return "default-player"
	}
	return "default-gem"
}

func (w *workspace) drawEntityEditing(v *ebiten.Image, g tile.Project, origin, cell image.Point, hover bool) {
	r := &w.room
	e := &r.entities
	for _, p := range r.Placements {
		at := origin.Add(image.Pt(p.Column, p.Row).Mul(r.cellSize()))
		if p.ID == r.selectedEntity {
			vector.StrokeRect(v, float32(at.X), float32(at.Y), float32(r.cellSize()), float32(r.cellSize()), 2, color.White, false)
		}
		if !r.overlays[entityOverlay] {
			continue
		}
		d, _ := w.actors.library.Entity(placementDefinition(p))
		if e.names {
			w.label(v, d.Name, at.X, at.Y-20, theme.Text)
		}
		if e.hitboxes {
			h := d.Hitbox
			vector.StrokeRect(v, float32(at.X+h.X*r.zoom), float32(at.Y+h.Y*r.zoom), float32(h.Width*r.zoom), float32(h.Height*r.zoom), 1, theme.Warning, false)
		}
	}
	if !hover || e.hidePreview || e.mode == "remove" || e.mode == "move" {
		return
	}
	id := r.definition
	if r.moveEntity || e.mode == "duplicate" {
		p, ok := r.instance()
		if !ok {
			return
		}
		id = placementDefinition(p)
	}
	d, _ := w.actors.library.Entity(id)
	sprite, ok := w.actors.library.Graphic(d, 0)
	if !ok {
		return
	}
	b := sprite.Bounds()
	if b.Empty() {
		return
	}
	if e.ghost == nil || e.ghost.Bounds().Size() != b.Size() {
		e.ghost = ebiten.NewImage(b.Dx(), b.Dy())
	}
	e.ghost.Clear()
	w.spriteParts(e.ghost, g, sprite, b.Min.Mul(-1), 1)
	op := &ebiten.DrawImageOptions{}
	op.ColorScale.ScaleAlpha(.6)
	op.GeoM.Scale(float64(r.zoom), float64(r.zoom))
	at := origin.Add(cell.Mul(r.cellSize())).Add(b.Min.Mul(r.zoom))
	op.GeoM.Translate(float64(at.X), float64(at.Y))
	v.DrawImage(e.ghost, op)
}

func (r *roomEditor) reconcileInstance() {
	if r.selectedEntity == "" {
		return
	}
	if _, ok := r.instance(); !ok {
		r.selectedEntity = ""
		r.moveEntity = false
		r.entities.mode = ""
	}
}
