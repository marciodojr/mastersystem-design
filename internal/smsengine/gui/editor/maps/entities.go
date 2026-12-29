package maps

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

type entityBrush struct {
	mode, Query, Filter                            string
	Field                                          interaction.TextInput
	visibilityChosen, hidePreview, names, hitboxes bool
	ghost                                          *ebiten.Image
}

func (r *Room) Instance() (tilemap.Placement, bool) {
	for _, p := range r.Placements {
		if p.ID == r.SelectedEntity {
			return p, true
		}
	}
	return tilemap.Placement{}, false
}

func (w *Editor) chooseBrush() {
	r := &w.Room
	for _, d := range w.Actors.Library.Entities {
		if (d.Kind == actor.Player) == (r.Tool == PlaceSpawn) {
			if current, ok := w.Actors.Library.Entity(r.definition); !ok || current.Kind != d.Kind {
				r.definition = d.ID
			}
			return
		}
	}
	if len(w.Actors.Library.Entities) > 0 {
		r.Tool = placePickup
		r.definition = w.Actors.Library.Entities[0].ID
	}
}

func (w *Editor) EntityChoices() []actor.Definition {
	e := w.Room.Entities
	var defs []actor.Definition
	for _, d := range w.Actors.Library.Entities {
		if e.Filter != "" && e.Filter != "all" && d.Kind != e.Filter {
			continue
		}
		if strings.Contains(strings.ToLower(d.Name), strings.ToLower(e.Query)) {
			defs = append(defs, d)
		}
	}
	return defs
}

func (s toolBox) items() image.Rectangle {
	b := s.Body
	b.Min.Y += 70
	return b
}

func (s toolBox) searchBox() image.Rectangle {
	b := s.Body
	if !b.Empty() {
		b.Min.Y += 4
		b.Max.Y = b.Min.Y + 28
	}
	return b
}

const entityRow = 44

func (l Layout) entityRows() int { return max(1, l.Section("definitions").items().Dy()/entityRow) }
func (l Layout) EntityOption(i int) image.Rectangle {
	b := l.Section("definitions").items()
	if b.Empty() || i < 0 || i >= l.entityRows() {
		return image.Rectangle{}
	}
	b.Min.Y += i * entityRow
	b.Max.Y = b.Min.Y + entityRow - 3
	return b
}

func (w *Editor) PickEntity(cursor image.Point, l Layout) {
	r := &w.Room
	for i, d := range w.EntityChoices() {
		if cursor.In(l.EntityOption(i - r.definitionOffset)) {
			r.definition = d.ID
			r.Tool = placePickup
			if d.Kind == actor.Player {
				r.Tool = PlaceSpawn
			}
			w.EntityAction("entity_brush", "place")
			return
		}
	}
}

func (w *Editor) EntityAction(section, id string) {
	r := &w.Room
	e := &r.Entities
	switch section {
	case "entity_brush":
		e.mode = id
		r.MoveEntity = id == "move" && r.SelectedEntity != ""
		if r.MoveEntity {
			e.mode = ""
		}
	case "instance":
		p, ok := r.Instance()
		if !ok {
			return
		}
		switch id {
		case "move":
			w.EntityAction("entity_brush", "move")
		case "duplicate":
			if p.Type == tilemap.Spawn {
				return
			}
			r.MoveEntity = false
			e.mode = "duplicate"
		case "remove":
			r.RemoveSelectedEntity()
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
		e.Filter = id
		r.definitionOffset = 0
	}
}

func (w *Editor) EntityPointer(pos image.Point) {
	r := &w.Room
	e := &r.Entities
	if r.MoveEntity {
		w.placeEntity(pos)
		return
	}
	switch e.mode {
	case "remove", "move":
		for _, p := range r.Placements {
			if p.Row == pos.Y && p.Column == pos.X {
				r.SelectedEntity = p.ID
				if e.mode == "remove" {
					r.RemoveSelectedEntity()
				} else {
					r.MoveEntity = true
					e.mode = ""
				}
				return
			}
		}
	case "duplicate":
		p, ok := r.Instance()
		if !ok || p.Type == tilemap.Spawn {
			return
		}
		for _, other := range r.Placements {
			if other.Type == p.Type && other.Row == pos.Y && other.Column == pos.X {
				w.Warn(fmt.Errorf("this cell already contains a pickup"))
				return
			}
		}
		if r.Environment[pos.Y][pos.X].Properties&tilemap.Solid != 0 {
			w.Warn(fmt.Errorf("cannot duplicate on Solid"))
			return
		}
		r.RecordEdit()
		p.Column, p.Row = pos.X, pos.Y
		p.ID = placementID(r.Placements, p.Type, pos)
		r.Placements = append(r.Placements, p)
		r.SelectedEntity = p.ID
		e.mode = ""
	default:
		w.placeEntity(pos)
	}
}

func (w *Editor) spriteParts(v *ebiten.Image, g tile.Project, s actor.Sprite, anchor image.Point, scale int) {
	palette := w.Room.MapPalettes(g)[1]
	for i := len(s.Parts) - 1; i >= 0; i-- {
		p := s.Parts[i]
		if p.Tile >= 0 && p.Tile < len(g.Tiles) {
			tilepreview.Draw(v, anchor.Add(image.Pt(p.X-s.OriginX, p.Y-s.OriginY).Mul(scale)), scale, g.Tiles[p.Tile], palette, true)
		}
	}
}

func (w *Editor) entityThumb(v *ebiten.Image, g tile.Project, d actor.Definition, b image.Rectangle) actor.Sprite {
	sprite, _ := w.Actors.Library.Graphic(d, 0)
	bounds := sprite.Bounds()
	scale := max(1, min(b.Dx()/max(1, bounds.Dx()), b.Dy()/max(1, bounds.Dy())))
	ui.FillRect(v, b, theme.Background)
	if b.Overlaps(v.Bounds()) {
		w.spriteParts(v.SubImage(b).(*ebiten.Image), g, sprite, b.Min.Add(b.Size().Sub(bounds.Size().Mul(scale)).Div(2)).Sub(bounds.Min.Mul(scale)), scale)
	}
	return sprite
}

func (w *Editor) drawEntitySection(v *ebiten.Image, s toolBox, g tile.Project, l Layout) {
	r := &w.Room
	e := &r.Entities
	b := s.Body
	switch s.ID {
	case "entity_brush":
		d, ok := w.Actors.Library.Entity(r.definition)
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
		if r.MoveEntity {
			mode = "move"
		} else if mode == "" {
			mode = "place"
		}
		w.toolButtons(v, s, mode, true)
	case "definitions":
		w.drawAssetSearch(v, "entity_search", s.searchBox(), e.Field)
		filter := e.Filter
		if filter == "" {
			filter = "all"
		}
		w.toolButtons(v, s, filter, true)
		choices := w.EntityChoices()
		if len(choices) == 0 {
			w.toolLabel(v, s.items(), 5, "No matching entities")
		}
		start, end := assetWindow(r.definitionOffset, 1, l.entityRows(), len(choices))
		for i, d := range choices[start:end] {
			box := l.EntityOption(i)
			ui.Pointer(v, box)
			ui.Hint(v, box, "Select entity · "+d.Name)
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
		p, ok := r.Instance()
		if !ok {
			w.toolLabel(v, b, 6, "Right-click an instance to select.")
			return
		}
		d, _ := w.Actors.Library.Entity(p.DefinitionID)
		w.entityThumb(v, g, d, image.Rect(0, 4, 44, 48).Add(b.Min))
		label := b
		label.Min.X += 50
		w.toolLabel(v, label, 4, p.ID)
		w.toolLabel(v, label, 26, d.Name)
		w.drawPosition(v, b, image.Pt(p.Column, p.Row))
		for i, c := range s.Controls {
			w.inspectorButton(v, s.Control(i), c.ID, c.Label, c.ID == e.mode || c.ID == "move" && r.MoveEntity, c.ID != "duplicate" || p.Type != tilemap.Spawn)
			ui.Hint(v, s.Control(i), c.Label+" the selected entity instance")
		}
	case "placement":
		w.toolLabel(v, b, 4, "Snap · 8 × 8 px tile grid")
		for i, c := range s.Controls {
			active := map[string]bool{"preview": !e.hidePreview, "names": e.names, "hitboxes": e.hitboxes}
			w.inspectorButton(v, s.Control(i), c.ID, c.Label, active[c.ID], true)
			ui.Hint(v, s.Control(i), "Toggle "+c.Label+" for entity placement")
		}
	case "budget":
		for i, item := range []struct {
			name         string
			value, limit int
		}{{"Sprites", r.SceneSprites, 64}, {"Peak per scanline", r.PeakScanline, 8}} {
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

func (w *Editor) drawEntityEditing(v *ebiten.Image, g tile.Project, origin, cell image.Point, hover bool) {
	r := &w.Room
	e := &r.Entities
	for _, p := range r.Placements {
		at := origin.Add(image.Pt(p.Column, p.Row).Mul(r.CellSize()))
		if p.ID == r.SelectedEntity {
			vector.StrokeRect(v, float32(at.X), float32(at.Y), float32(r.CellSize()), float32(r.CellSize()), 2, color.White, false)
		}
		if !r.Overlays[EntityOverlay] {
			continue
		}
		d, _ := w.Actors.Library.Entity(p.DefinitionID)
		if e.names {
			w.Label(v, d.Name, at.X, at.Y-20, theme.Text)
		}
		if e.hitboxes {
			h := d.Hitbox
			vector.StrokeRect(v, float32(at.X+h.X*r.Zoom), float32(at.Y+h.Y*r.Zoom), float32(h.Width*r.Zoom), float32(h.Height*r.Zoom), 1, theme.Warning, false)
		}
	}
	if !hover || e.hidePreview || e.mode == "remove" || e.mode == "move" {
		return
	}
	id := r.definition
	if r.MoveEntity || e.mode == "duplicate" {
		p, ok := r.Instance()
		if !ok {
			return
		}
		id = p.DefinitionID
	}
	d, _ := w.Actors.Library.Entity(id)
	sprite, ok := w.Actors.Library.Graphic(d, 0)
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
	op.GeoM.Scale(float64(r.Zoom), float64(r.Zoom))
	at := origin.Add(cell.Mul(r.CellSize())).Add(b.Min.Mul(r.Zoom))
	op.GeoM.Translate(float64(at.X), float64(at.Y))
	v.DrawImage(e.ghost, op)
}

func (r *Room) reconcileInstance() {
	if r.SelectedEntity == "" {
		return
	}
	if _, ok := r.Instance(); !ok {
		r.SelectedEntity = ""
		r.MoveEntity = false
		r.Entities.mode = ""
	}
}
