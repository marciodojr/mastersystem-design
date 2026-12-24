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
	if e.AnimationMode {
		c.search.Min.X = l.BrowserTab(true).Max.X + ui.PanelButtonGap
		c.search.Max.X = c.search.Min.X + 190
	}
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
	if e.AnimationMode && !l.FramePicker {
		c.total = len(e.Library.Animations)
		c.selected = e.Animation
		for i, a := range e.Library.Animations {
			match(i, a.Name)
		}
	} else {
		if l.FramePicker {
			c.selected = e.FrameSourceIndex()
		}
		c.total = len(e.Library.Sprites)
		for i, s := range e.Library.Sprites {
			match(i, s.Name)
		}
	}
	limit := max(0, (len(c.matches)+c.cols-1)/c.cols-c.rows)
	if b.Reveal || b.LastSize != r.Size() {
		if i := slices.Index(c.matches, c.selected); i >= 0 {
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
	if !slices.Contains(c.matches, c.selected) {
		status += " · selection filtered"
	}
	return status
}

func (w *workspace) browserAction(button actorview.Control, c actorCards, b *actorview.Browser) (string, bool) {
	e := &w.actors
	action := button.Action
	noun := "sprite"
	if e.AnimationMode {
		noun = "animation"
	}
	if action == "create" || action == "copy" {
		if len(e.Library.Sprites)+len(e.Library.Animations) >= 255 {
			return "The library already has 255 sprites and animations", false
		}
		if e.AnimationMode && len(e.Library.Animations) >= 64 {
			return "The library already has 64 animations", false
		}
	}
	if action == "create" {
		if e.AnimationMode {
			entry, err := w.animationEditor().NewAnimation()
			if err != nil {
				return err.Error(), false
			}
			if n := len(entry.Frames); n > 1 {
				return fmt.Sprintf("Create animation from %d sprites in selection order", n), true
			}
			return "Create animation from " + e.FrameSource().Name, true
		}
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
		return c.status(w.actorView(), b), false
	}
	if !slices.Contains(c.visible(b), c.selected) {
		return "Select a visible " + noun + " first", false
	}
	if e.AnimationMode {
		return button.Label + " " + noun + " · " + e.SelectedAnimation().Name, true
	}
	return button.Label + " " + noun, true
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
		if e.AnimationMode {
			minHeight = 166
		}
		e.Browsers[l.View.Kind].Height = min(l.Bottom.Dy()+l.Right.Dy()-minHeight, max(100, l.Bottom.Max.Y-cursor.Y+b.Grab))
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
		w.clickActorLibrary(cursor, l)
	}
	return true
}

func (w *workspace) clickCards(point image.Point, l actorview.Layout) {
	e := &w.actors
	b := e.Browser(l.View.Kind)
	c := w.actorCards(l)
	if e.AnimationMode {
		for _, sprites := range []bool{false, true} {
			if point.In(l.BrowserTab(sprites)) {
				e.PickingFrame = sprites
				return
			}
		}
	}
	for i, index := range c.visible(b) {
		if !point.In(c.card(i)) {
			continue
		}
		if l.FramePicker {
			w.animationEditor().PickSprite(index, point)
		} else if e.AnimationMode {
			if index != e.Animation {
				e.Animation, e.Frame, e.PreviewTicks = index, 0, 0
				e.Track.Selection.Items = nil
				e.Track.Offset = 0
				e.Track.Event = 0
				e.Inspectors[actorview.Animation].ResetScroll()
			}
		} else {
			w.selectSprite(index)
		}
		return
	}
	if l.FramePicker {
		w.animationEditor().EditFrame(l.ActionAt(point), slices.Contains(c.visible(b), c.selected))
		return
	}
	if !e.AnimationMode && l.ActionAt(point) == "save_sprite" {
		w.saveActiveSprite()
		return
	}
	for i, button := range actorview.ActorLibrary {
		if !point.In(actorListAction(l, i)) {
			continue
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
				if next, ok := c.afterDeletion(); !ok {
					b.Query = ""
				} else if e.AnimationMode {
					e.Animation = next
				} else {
					e.Sprite = next
				}
			}
			if !e.AnimationMode {
				w.syncSpriteTabs()
				if button.Action == "create" && w.spriteSource.Groups {
					w.spriteEditor().EditCreated(w.actorLayout().Canvas)
				}
			}
			if button.Action == "copy" || button.Action == "create" {
				b.Query = ""
			}
			if e.AnimationMode {
				e.Inspectors[actorview.Animation].ResetScroll()
			}
		}
		return
	}
}

// afterDeletion uses the pre-delete matches. Only later library indices shift.
func (c actorCards) afterDeletion() (int, bool) {
	i := slices.Index(c.matches, c.selected)
	if i >= 0 && i+1 < len(c.matches) {
		return c.matches[i+1] - 1, true
	}
	if i > 0 {
		return c.matches[i-1], true
	}
	return 0, false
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
	view := l.View
	if e.AnimationMode {
		if l.FramePicker {
			view = &actorview.SpriteView
		}
		for _, tab := range []*actorview.Definition{&actorview.AnimationView, &actorview.SpriteView} {
			bounds := l.BrowserTab(tab.Kind == actorview.Sprite)
			theme.DrawButtonState(screen, face, bounds, tab.Title, ui.SelectionState(view == tab, ui.Hovered(screen, bounds)))
			ui.Hint(screen, bounds, "Browse project "+strings.ToLower(tab.Title))
		}
	} else {
		theme.DrawCaption(screen, face, image.Rect(9, 8, 153, 38).Add(r.Min), "Project "+strings.ToLower(l.View.Title))
	}
	theme.DrawTextInput(screen, face, c.search, b.Field, b.Query, view.Search, true)
	ui.Hint(screen, c.search, "Filter by name · Esc clears the search")
	items := c.visible(b)
	right := l.BrowserButton(0).Min.X
	if !e.AnimationMode {
		for i, button := range l.View.Controls {
			if button.Action != "save_sprite" {
				continue
			}
			bounds := l.ControlBounds(i)
			right = bounds.Min.X
			state := ui.ButtonDisabled
			hint := w.spriteSaveHint()
			if hint == "" {
				state = ui.SelectionState(false, ui.Hovered(screen, bounds))
				hint = button.Hint + " · " + e.SelectedSprite().Name
			}
			theme.DrawActionFormat(screen, face, bounds, ui.IconOnly, button.Label, button.Icon, state)
			ui.Hint(screen, bounds, hint)
		}
	}
	if l.FramePicker {
		right = l.FrameActions().Min.X
		w.animationEditor().DrawFrameActions(screen, l, slices.Contains(items, c.selected))
	} else {
		for i, button := range actorview.ActorLibrary {
			bounds := actorListAction(l, i)
			label, enabled := w.browserAction(button, c, b)
			state := ui.SelectionState(false, ui.Hovered(screen, bounds))
			if !enabled {
				state = ui.ButtonDisabled
			}
			theme.DrawActionFormat(screen, face, bounds, ui.IconOnly, label, button.Icon, state)
			ui.Hint(screen, bounds, label)
		}
	}
	status := image.Rect(c.search.Max.X+12, r.Min.Y+8, right-ui.ToolbarButtonGap, r.Min.Y+38)
	hint := c.status(view, b)
	label := hint
	if l.FramePicker && c.total > 0 {
		if len(items) == 0 {
			label = "No matches"
		} else if !slices.Contains(items, c.selected) {
			label = "Pick a sprite"
		}
	}
	theme.DrawCaption(screen, face, status, ui.ShortLabel(&text.GoTextFace{Source: face, Size: ui.DropdownFontSize}, label, status.Dx()))
	ui.Hint(screen, status, hint)
	theme.DrawScrollbar(screen, c.bar)
	graphics := w.tiles.Snapshot()
	palette := w.spritePalette(graphics)
	if !e.AnimationMode {
		palette = w.spritePreviewColors(graphics)
	}
	for i, index := range items {
		card := c.card(i)
		fill := theme.Control
		if index == c.selected || l.FramePicker && slices.Contains(e.Track.Sources, e.Library.Sprites[index].ID) {
			fill = theme.Accent
		} else if ui.Hovered(screen, card) {
			fill = theme.Border
		}
		ui.FillRect(screen, card, fill)
		if index == c.selected || l.FramePicker && slices.Contains(e.Track.Sources, e.Library.Sprites[index].ID) {
			vector.StrokeRect(screen, float32(card.Min.X)+.5, float32(card.Min.Y)+.5, float32(card.Dx()-1), float32(card.Dy()-1), 1, theme.Focus, false)
		}
		var sp actor.Sprite
		var name, meta, caption string
		if view.Kind == actorview.Animation {
			a := e.Library.Animations[index]
			name = a.Name
			caption, meta = animationCardCounts(a, face, card.Dx()-61)
			sp, _ = e.Library.Sprite(a.Frames[0].Sprite)
		} else {
			sp = e.Library.Sprites[index]
			size := sp.Bounds().Size()
			name, meta = sp.Name, fmt.Sprintf("%d × %d · %s", size.X, size.Y, actorview.Count(len(sp.Parts), "part"))
			caption = meta
			if l.FramePicker && len(e.Track.Sources) > 1 {
				if n := slices.Index(e.Track.Sources, sp.ID); n >= 0 {
					name = fmt.Sprintf("%d · %s", n+1, name)
				}
			}
		}
		thumb := image.Rect(6, 5, 52, 48).Add(card.Min)
		ui.FillRect(screen, thumb, theme.Canvas)
		e.Thumbnail(screen, thumb, sp, graphics, palette)
		theme.DrawCaption(screen, face, image.Rect(59, 3, card.Dx()-2, 25).Add(card.Min), w.Short(name, card.Dx()-61))
		theme.DrawCaption(screen, face, image.Rect(59, 26, card.Dx()-2, 48).Add(card.Min), caption)
		ui.Pointer(screen, card)
		ui.Hint(screen, card, "Select "+name+" · "+meta)
	}
}

// Keep both numbers on narrow cards. The hover label always spells out the units.
func animationCardCounts(a actor.Animation, source *text.GoTextFaceSource, width int) (caption, full string) {
	ticks := actorview.Count(int(a.Duration()), "tick")
	full = actorview.Count(len(a.Frames), "frame") + " · " + ticks
	face := &text.GoTextFace{Source: source, Size: ui.DropdownFontSize}
	if text.Advance(full, face) > float64(width) {
		return fmt.Sprintf("%df · %s", len(a.Frames), ticks), full
	}
	return full, full
}

func (w *workspace) animationCommand(c actorview.Control, l actorview.Layout) (string, bool) {
	e := &w.actors
	if c.Action == "create" || c.Action == "copy" && len(e.Library.Animations) >= min(64, 255-len(e.Library.Sprites)) {
		return w.browserAction(c, w.actorCards(l), e.Browser(actorview.Animation))
	}
	if a := e.SelectedAnimation(); a != nil {
		return c.Label + " animation · " + a.Name, true
	}
	return "Create an animation first", false
}
func (w *workspace) animationLibraryAction(i int) {
	c := actorview.ActorLibrary[i]
	if _, ok := w.animationCommand(c, w.actorLayout()); !ok {
		return
	}
	e := &w.actors
	before := e.EditRevision
	w.animationEditor().EditLibrary(c.Action)
	if e.Field != "" {
		e.InputField.SelectAll(e.Input)
	}
	if e.EditRevision != before {
		b := &e.Browsers[actorview.Animation]
		b.Query = ""
		b.Reveal = true
		w.dismissClick.Start(time.Now(), w.Events.Cursor)
	}
}
