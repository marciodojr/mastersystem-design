package editor

import (
	"fmt"
	"image"
	"slices"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
)

const cardStride = 58

type actorCards struct {
	area, search, grip image.Rectangle
	cols, rows, step   int
	bar                ui.Scrollbar
	matches            []int
	selected, total    int
}

func (c actorCards) card(index int) image.Rectangle {
	at := c.area.Min.Add(image.Pt(index%c.cols*c.step, index/c.cols*cardStride))
	return image.Rectangle{Min: at, Max: at.Add(image.Pt(c.step-5, 53))}
}

func actorNameFilter(query string) func(string) bool {
	query = strings.ToLower(strings.TrimSpace(query))
	return func(name string) bool {
		return query == "" || strings.Contains(strings.ToLower(name), query)
	}
}

func (w *workspace) actorCards(l actorview.Layout) actorCards {
	e := &w.actors
	b := e.Browser(l.View.Kind)
	r := l.Bottom
	c := actorCards{area: image.Rect(r.Min.X+9, r.Min.Y+43, r.Max.X-12, r.Max.Y-4),
		search: image.Rect(157, 8, 347, 38).Add(r.Min),
		grip:   image.Rect(-36, -4, 36, 6).Add(image.Pt(r.Min.X+r.Dx()/2, r.Min.Y))}
	c.cols = max(1, c.area.Dx()/178)
	c.rows = max(1, (c.area.Dy()+5)/cardStride)
	c.step = c.area.Dx() / c.cols
	c.selected = e.Sprite
	matches := actorNameFilter(b.Query)
	match := func(i int, name string) {
		if matches(name) {
			c.matches = append(c.matches, i)
		}
	}
	if l.View.Kind == actorview.Entity {
		c.selected = e.Entity
		c.total = len(e.Library.Entities)
		for i, d := range e.Library.Entities {
			match(i, d.Name)
		}
	} else {
		if l.View.Kind == actorview.Animation {
			c.selected = e.FrameSourceIndex()
		}
		c.total = len(e.Library.Sprites)
		for i, s := range e.Library.Sprites {
			match(i, s.Name)
		}
	}
	limit := max(0, (len(c.matches)+c.cols-1)/c.cols-c.rows)
	if b.Reveal || b.LastSize != r.Size() {
		reveal := c.selected
		if reveal < 0 {
			reveal = e.Sprite
		} // Show the open pose without selecting it.
		if i := slices.Index(c.matches, reveal); i >= 0 {
			row := i / c.cols
			b.First = min(row, max(b.First, row-c.rows+1))
		}
		b.LastSize = r.Size()
		b.Reveal = false
	}
	b.First = min(limit, max(0, b.First))
	c.bar = ui.LayoutScrollbar(image.Rect(r.Max.X-12, c.area.Min.Y, r.Max.X-4, c.area.Max.Y), true, c.rows, limit, b.First)
	return c
}

func (c actorCards) visible(b *actorview.Browser) []int {
	start := min(len(c.matches), b.First*c.cols)
	return c.matches[start:min(len(c.matches), start+c.cols*c.rows)]
}

func (c actorCards) status(view *actorview.Definition, b *actorview.Browser) string {
	if c.total == 0 {
		return view.EmptyLibrary
	}
	if len(c.matches) == 0 {
		return view.NoMatches
	}
	start := b.First * c.cols
	status := fmt.Sprintf("%d–%d of %d", start+1, start+len(c.visible(b)), len(c.matches))
	if c.selected >= 0 && !slices.Contains(c.matches, c.selected) {
		status += " · selection filtered"
	}
	return status
}

func (w *workspace) browserAction(button actorview.Control, c actorCards, b *actorview.Browser) (string, bool) {
	e := &w.actors
	action := button.Action
	if w.actorView().Kind == actorview.Entity {
		if (action == "create" || action == "copy") && len(e.Library.Entities) >= 255 {
			return "The library already has 255 entities", false
		}
		if action == "create" {
			return "New entity", true
		}
		d := e.SelectedDefinition()
		if d == nil || !slices.Contains(c.visible(b), c.selected) {
			return "Select a visible entity first", false
		}
		if action == "delete" {
			if uses := w.entityUses(d.ID); len(uses) > 0 {
				return "In use · Remove or reassign placement " + uses[0].ID + " in " + uses[0].Room + " first", false
			}
		}
		if action == "copy" {
			return "Duplicate entity", true
		}
		return button.Label + " entity", true
	}
	if action == "create" || action == "copy" {
		if len(e.Library.Sprites)+len(e.Library.Animations) >= 255 {
			return "The library already has 255 sprites and animations", false
		}
	}
	if action == "create" {
		if !w.spriteSource.Groups {
			if err := w.spriteEditor().TileAvailability(); err != nil {
				return err.Error(), false
			}
			return fmt.Sprintf("Create sprite from tile %d", e.Pattern), true
		}
		if err := w.spriteSource.Availability(); err != nil {
			return err.Error(), false
		}
		return "Create sprite from " + w.spriteSource.Name(), true
	}
	if len(c.matches) == 0 {
		return c.status(&actorview.SpriteView, b), false
	}
	if !slices.Contains(c.visible(b), c.selected) {
		return "Select a visible sprite first", false
	}
	return button.Label + " sprite", true
}

func (w *workspace) handleActorBrowser(cursor image.Point, l actorview.Layout) bool {
	e := &w.actors
	b := e.Browser(l.View.Kind)
	c := w.actorCards(l)
	in := w.Events
	query := b.Query
	if w.Face != nil && b.Search.Update(w.Face.Source, in, cursor, c.search) {
		if query != b.Query {
			b.First, b.Wheel = 0, 0
			b.Reveal = strings.TrimSpace(b.Query) == ""
		}
		return true
	}
	if !in.Left.Down {
		b.Resizing = false
	}
	if in.Left.Clicked && cursor.In(c.grip) {
		b.Resizing = true
		b.Grab = cursor.Y - l.Bottom.Min.Y
	}
	if b.Resizing {
		minHeight := 240
		if !l.Strip.Empty() {
			minHeight = 166
		}
		b.Height = min(l.Bottom.Dy()+l.Right.Dy()-minHeight, max(100, l.Bottom.Max.Y-cursor.Y+b.Grab))
		return true
	}
	offset := image.Pt(0, b.First)
	if b.Scroll.Update([2]ui.Scrollbar{{}, c.bar}, &offset, cursor, in.Left.Clicked, in.Left.Down) {
		b.First = offset.Y
		return true
	}
	if !cursor.In(l.Bottom) || in.Pressed("cancel") || w.spriteSource.GroupSearch.Field.Focused() && in.WheelY == 0 {
		return false
	}
	b.Wheel -= in.WheelY
	b.First += int(b.Wheel)
	b.Wheel -= float64(int(b.Wheel))
	if in.Left.Clicked {
		w.clickCards(cursor, l)
	}
	return true
}

func (w *workspace) clickCards(point image.Point, l actorview.Layout) {
	e := &w.actors
	b := e.Browser(l.View.Kind)
	c := w.actorCards(l)
	for i, index := range c.visible(b) {
		if !point.In(c.card(i)) {
			continue
		}
		if l.View.Kind == actorview.Entity {
			w.selectEntity(index)
		} else if l.View.Kind == actorview.Animation {
			w.animationEditor().PickSprite(index, point)
		} else {
			w.selectSprite(index)
		}
		return
	}
	switch l.ActionAt(point) {
	case "generate":
		w.animationEditor().Handle(point, l, true)
		return
	case "save_entity":
		w.saveActiveEntity()
		return
	case "save_sprite":
		w.saveActiveSprite()
		return
	}
	for i, button := range actorview.ActorLibrary {
		if !point.In(l.BrowserButton(i)) {
			continue
		}
		if l.View.Kind == actorview.Animation {
			w.animationLibraryAction(i, l)
			return
		}
		if _, ok := w.browserAction(button, c, b); !ok {
			return
		}
		before := e.EditRevision
		w.actorTool().EditLibrary(button.Action)
		if e.Field != "" {
			e.InputField.SelectAll(e.Input)
		}
		if e.EditRevision != before {
			b.Reveal = true
			// A second click must not act on the newly selected card.
			w.dismissClick.Start(time.Now(), w.Events.Cursor)
			if button.Action == "delete" && b.Query != "" {
				if next, ok := afterDeletion(c.matches, c.selected); !ok {
					b.Query = ""
				} else if l.View.Kind == actorview.Entity {
					e.Entity = next
				} else {
					e.Sprite = next
				}
			}
			if l.View.Kind == actorview.Entity {
				w.syncEntityTabs()
			} else {
				w.syncSpriteTabs()
				if button.Action == "create" && w.spriteSource.Groups {
					w.spriteEditor().EditCreated(w.actorLayout().Canvas)
				}
			}
			if button.Action == "copy" || button.Action == "create" {
				b.Query = ""
			}
		}
		return
	}
}

// afterDeletion uses the pre-delete matches. Only later library indices shift.
func afterDeletion(matches []int, selected int) (int, bool) {
	i := slices.Index(matches, selected)
	if i < 0 || len(matches) < 2 {
		return 0, false
	}
	if i+1 < len(matches) {
		i++
	} else {
		i--
	}
	next := matches[i]
	if next > selected {
		next--
	}
	return next, true
}

func (w *workspace) drawActorBrowser(screen *ebiten.Image, l actorview.Layout) {
	e := &w.actors
	b := e.Browser(l.View.Kind)
	c := w.actorCards(l)
	r := l.Bottom
	face := w.Face.Source
	ui.FillRect(screen, r, theme.Panel)
	ui.FillRect(screen, image.Rect(-25, 2, 25, 5).Add(image.Pt(r.Min.X+r.Dx()/2, r.Min.Y)), theme.Border)
	ui.CursorTarget(screen, c.grip, ebiten.CursorShapeNSResize)
	ui.Hint(screen, c.grip, "Drag to resize the project browser")
	view := &actorview.SpriteView
	title := "Project sprites"
	if l.View.Kind == actorview.Entity {
		view = l.View
		title = "Project entities"
	}
	theme.DrawCaption(screen, face, image.Rect(9, 8, 153, 38).Add(r.Min), title)
	theme.DrawTextInput(screen, face, c.search, b.Field, b.Query, view.Search, true)
	ui.Hint(screen, c.search, "Filter by name · Esc clears the search")
	items := c.visible(b)
	right := r.Max.X
	if l.View.Kind != actorview.Animation {
		for i, button := range l.View.Controls {
			if button.Action != "save_sprite" && button.Action != "save_entity" {
				continue
			}
			bounds := l.ControlBounds(i)
			right = bounds.Min.X
			state := ui.ButtonDisabled
			var hint, name string
			if l.View.Kind == actorview.Entity {
				hint = w.entitySaveHint()
				if d := e.SelectedDefinition(); d != nil {
					name = d.Name
				}
			} else {
				hint = w.spriteSaveHint()
				if d := e.SelectedSprite(); d != nil {
					name = d.Name
				}
			}
			if hint == "" {
				state = ui.SelectionState(false, ui.Hovered(screen, bounds))
				hint = button.Hint + " · " + name
			}
			theme.DrawActionFormat(screen, face, bounds, ui.IconOnly, button.Label, button.Icon, state)
			ui.Hint(screen, bounds, hint)
		}
	}
	for i, button := range actorview.ActorLibrary {
		bounds := l.BrowserButton(i)
		if !bounds.In(r) {
			continue
		}
		right = min(right, bounds.Min.X)
		var label string
		var enabled bool
		if l.View.Kind == actorview.Animation {
			label, enabled = w.animationCommand(button, l)
		} else {
			label, enabled = w.browserAction(button, c, b)
		}
		state := ui.SelectionState(false, ui.Hovered(screen, bounds))
		if !enabled {
			state = ui.ButtonDisabled
		}
		theme.DrawActionFormat(screen, face, bounds, ui.IconOnly, label, button.Icon, state)
		ui.Hint(screen, bounds, label)
	}
	status := image.Rect(c.search.Max.X+12, r.Min.Y+8, right-ui.ToolbarButtonGap, r.Min.Y+38)
	hint := c.status(view, b)
	if l.View.Kind == actorview.Entity {
		dirty := 0
		for _, d := range e.Library.Entities {
			if w.entityDirty(d) {
				dirty++
			}
		}
		if dirty > 0 {
			hint += fmt.Sprintf(" · %d unsaved", dirty)
		}
	}
	label := hint
	if l.View.Kind == actorview.Animation && c.total > 0 {
		if len(items) == 0 {
			label = "No matches"
		} else {
			label = w.animationEditor().PickerStatus(l, label)
			hint = label
		}
	}
	theme.DrawCaption(screen, face, status, ui.ShortLabel(&text.GoTextFace{Source: face, Size: ui.DropdownFontSize}, label, status.Dx()))
	ui.Hint(screen, status, hint)
	theme.DrawScrollbar(screen, c.bar)
	graphics := w.tiles.Snapshot()
	palette := w.spritePalette(graphics)
	if l.View.Kind == actorview.Sprite {
		palette = w.spritePreviewColors(graphics)
	}
	for i, index := range items {
		card := c.card(i)
		fill := theme.Control
		selected := index == c.selected || l.View.Kind == actorview.Animation && slices.Contains(e.Track.Sources, e.Library.Sprites[index].ID)
		if selected {
			fill = theme.Accent
		} else if ui.Hovered(screen, card) {
			fill = theme.Border
		}
		ui.FillRect(screen, card, fill)
		if selected {
			vector.StrokeRect(screen, float32(card.Min.X)+.5, float32(card.Min.Y)+.5, float32(card.Dx()-1), float32(card.Dy()-1), 1, theme.Focus, false)
		}
		var name, meta string
		var sp actor.Sprite
		if l.View.Kind == actorview.Entity {
			d := e.Library.Entities[index]
			name = d.Name
			if w.entityDirty(d) {
				name = "● " + name
			}
			sp, _ = e.Library.Graphic(d, 0)
			kind := "Player"
			if d.Kind == actor.Pickup {
				kind = "Pickup"
			}
			meta = kind + " · " + e.GraphicName(d)
		} else {
			sp = e.Library.Sprites[index]
			size := sp.Bounds().Size()
			name, meta = sp.Name, fmt.Sprintf("%d × %d · %s", size.X, size.Y, actorview.Count(len(sp.Parts), "part"))
			if l.View.Kind == actorview.Animation && len(e.Track.Sources) > 1 {
				if n := slices.Index(e.Track.Sources, sp.ID); n >= 0 {
					name = fmt.Sprintf("%d · %s", n+1, name)
				}
			}
		}
		thumb := image.Rect(6, 5, 52, 48).Add(card.Min)
		ui.FillRect(screen, thumb, theme.Canvas)
		if l.View.Kind == actorview.Entity {
			e.DrawThumbnail(screen, thumb, sp, graphics, palette, 4)
		} else {
			e.Thumbnail(screen, thumb, sp, graphics, palette)
		}
		theme.DrawCaption(screen, face, image.Rect(59, 3, card.Dx()-2, 25).Add(card.Min), w.Short(name, card.Dx()-61))
		metaBounds := image.Rect(59, 26, card.Dx()-2, 48).Add(card.Min)
		theme.DrawCaption(screen, face, metaBounds, ui.ShortLabel(&text.GoTextFace{Source: face, Size: ui.DropdownFontSize}, meta, metaBounds.Dx()))
		ui.Pointer(screen, card)
		ui.Hint(screen, card, "Select "+name+" · "+meta)
	}
}

func (w *workspace) animationCommand(c actorview.Control, l actorview.Layout) (string, bool) {
	e := &w.actors
	if c.Action == "create" || c.Action == "copy" {
		if len(e.Library.Animations) >= 64 {
			return "The library already has 64 animations", false
		}
		if len(e.Library.Sprites)+len(e.Library.Animations) >= 255 {
			return "The library already has 255 sprites and animations", false
		}
	}
	if c.Action == "create" {
		if _, err := w.animationEditor().NewAnimation(); err != nil {
			return c.Label + " animation · " + err.Error(), false
		}
		return c.Label + " animation", true
	}
	if a := e.SelectedAnimation(); a != nil {
		if e.Browsers[actorview.Animation].Query != "" && !slices.ContainsFunc(l.Rows, func(r actorview.AnimationRow) bool { return r.Index == e.Animation }) {
			return "Select a matching animation first", false
		}
		return c.Label + " animation · " + a.Name, true
	}
	return "Open or create an animation first", false
}

func (w *workspace) animationLibraryAction(i int, l actorview.Layout) {
	c := actorview.ActorLibrary[i]
	if _, ok := w.animationCommand(c, l); !ok {
		return
	}
	e := &w.actors
	before := e.EditRevision
	var filtered []int
	selected := e.Animation
	if c.Action == "delete" && e.Browsers[actorview.Animation].Query != "" {
		for _, row := range l.Rows {
			if row.Index >= 0 {
				filtered = append(filtered, row.Index)
			}
		}
	}
	w.animationEditor().EditLibrary(c.Action)
	if e.Field != "" {
		e.InputField.SelectAll(e.Input)
	}
	if e.EditRevision != before {
		b := &e.Browsers[actorview.Animation]
		if next, ok := afterDeletion(filtered, selected); ok {
			e.Animation = next
		} else {
			b.Query = ""
		}
		b.Reveal = true
		w.dismissClick.Start(time.Now(), w.Events.Cursor)
	}
}
