package animations

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
)

func setName(name string) string {
	if name == "" {
		return "Ungrouped"
	}
	return name
}

func (w Editor) Explore(screen *ebiten.Image, l actorview.Layout, p image.Point) bool {
	e := w.State
	t := &e.Track
	r := l.Explorer
	draw := screen != nil
	search := r.Inset(4)
	search.Max.Y = search.Min.Y + 30
	if draw {
		ui.FillRect(screen, r, theme.Panel)
		theme.DrawTextInput(screen, w.Face.Source, search, t.Filter.Field, t.Filter.Query, l.View.Search, true)
	} else {
		old := t.Filter.Query
		if w.Face != nil && t.Filter.Update(w.Face.Source, w.Events, p, search) {
			if old != t.Filter.Query {
				t.First = 0
			}
			return true
		}
		if !p.In(r) || !w.Events.Left.Clicked && w.Events.WheelY == 0 {
			return false
		}
		t.First -= int(w.Events.WheelY)
	}
	type row struct {
		key, label string
		index      int
	}
	var rows []row
	q := strings.ToLower(strings.TrimSpace(t.Filter.Query))
	for _, set := range append([]string{""}, e.Library.Sets...) {
		var children []row
		for i, a := range e.Library.Animations {
			if a.Set != set || !strings.Contains(strings.ToLower(set+" "+a.Name+" "+a.Direction), q) {
				continue
			}
			children = append(children, row{"", a.Name, i})
		}
		if len(children) == 0 && (set == "" || q != "") {
			continue
		}
		rows = append(rows, row{set, setName(set), -1})
		if t.Folded[set] && q == "" {
			continue
		}
		seen := map[string]bool{}
		for _, child := range children {
			a := e.Library.Animations[child.index]
			if a.Direction == "" {
				rows = append(rows, child)
				continue
			}
			key := strings.TrimSpace(strings.TrimSuffix(a.Name, a.Direction))
			if seen[key] {
				continue
			}
			seen[key] = true
			group := "action/" + set + "/" + key
			rows = append(rows, row{group, "  " + key, -1})
			if !t.Folded[group] || q != "" {
				for _, v := range children {
					other := e.Library.Animations[v.index]
					if other.Direction != "" && strings.TrimSpace(strings.TrimSuffix(other.Name, other.Direction)) == key {
						rows = append(rows, row{"", "   " + other.Direction, v.index})
					}
				}
			}
		}
	}
	n := max(1, (r.Max.Y-search.Max.Y-4)/29)
	t.First = min(max(0, len(rows)-n), max(0, t.First))
	for i := t.First; i < min(len(rows), t.First+n); i++ {
		item := rows[i]
		cell := search.Add(image.Pt(0, 34+(i-t.First)*29))
		cell.Max.Y = cell.Min.Y + 26
		if draw {
			label := item.label
			if item.index < 0 {
				mark := "− "
				if t.Folded[item.key] && q == "" {
					mark = "+ "
				}
				label = mark + label
			}
			w.DrawControl(screen, cell, w.Short(label, cell.Dx()-12), label, item.index == e.Animation, true)
		} else if w.Events.Left.Clicked && p.In(cell) {
			if item.index < 0 {
				if t.Folded == nil {
					t.Folded = map[string]bool{}
				}
				t.Folded[item.key] = !t.Folded[item.key]
			} else {
				e.Animation = item.index
				w.focus(0)
				e.Browsers[actorview.Animation].Reveal = true
			}
		}
	}
	return !draw
}

func (w Editor) templates() []actor.Template {
	return append(actor.Presets(), w.State.Library.Templates...)
}

func (w Editor) storeTemplate() {
	e := w.State
	d := &e.Track.Draft
	name := strings.TrimSpace(d.Config.Name)
	if w.Events.Shift {
		i := d.Template - len(actor.Presets()) - 1
		if i < 0 {
			d.Problem = "Choose a saved project template first"
			return
		}
		e.Library.Templates = slices.Delete(e.Library.Templates, i, i+1)
	} else {
		if name == "" || e.SelectedAnimation() == nil {
			d.Problem = "Enter a name and select a sequence first"
			return
		}
		for _, t := range w.templates() {
			if t.Name == name {
				d.Problem = "Choose a unique template name"
				return
			}
		}
		e.Library.Templates = append(e.Library.Templates, e.SelectedAnimation().Template(name))
	}
	e.Changed()
	*d = actorview.GenerationDraft{}
}

func (w Editor) openSets() {
	e := w.State
	d := actorview.GenerationDraft{Kind: "sets", Operation: "make_set"}
	if a := e.SelectedAnimation(); a != nil {
		d.Set = a.Set
	}
	e.Track.Draft = d
}

func (w Editor) setDialog(screen *ebiten.Image, size image.Point) {
	e := w.State
	d := &e.Track.Draft
	box := ui.LayoutDialog(size, 610, 232)
	if screen == nil && w.Events.Left.Clicked && w.Cursor.In(box.Cancel) {
		*d = actorview.GenerationDraft{}
		return
	}
	b := box.Body
	in := w.Events
	p := w.Cursor
	draw := screen != nil
	click := !draw && in.Left.Clicked
	if draw {
		theme.DrawDialog(screen, w.Face.Source, box, "Animation sets", "Apply")
	}
	r := dialogCell(b, 0, 0, 2)
	if draw {
		w.DrawControl(screen, r, w.Short("Set · "+setName(d.Set), r.Dx()-14), "Choose a set", false, true)
	} else if click && p.In(r) {
		d.Set = next(append([]string{""}, e.Library.Sets...), d.Set)
	}
	r = dialogCell(b, 0, 1, 2)
	if draw {
		theme.DrawTextInput(screen, w.Face.Source, r, d.Name, d.Config.Name, "New set name", true)
	} else if click && !p.In(r) {
		d.Name.Blur()
	} else if click || d.Name.Focused() {
		d.Config.Name, _ = ui.EditTextInput(w.Face.Source, &d.Name, in, r, p, click, d.Config.Name, 64, nil)
	}
	for i, c := range actorview.AnimationView.Collection {
		r := dialogCell(b, 2+i/3, i%3, 3)
		if draw {
			w.DrawControl(screen, r, c.Label, c.Hint, d.Operation == c.Action, true)
			if c.Action == d.Operation {
				w.Label(screen, c.Hint, b.Min.X, b.Min.Y+152, theme.Text)
			}
		} else if click && p.In(r) {
			d.Operation = c.Action
			d.Problem = ""
		}
	}
	if draw {
		w.Label(screen, w.Short(d.Problem, b.Dx()), b.Min.X, b.Min.Y+190, theme.Warning)
		return
	}
	if box.Action(in, p, click) != ui.DialogConfirm {
		return
	}
	if err := w.editSet(); err != nil {
		d.Problem = err.Error()
		return
	}
	*d = actorview.GenerationDraft{}
}

func (w Editor) editSet() error {
	e := w.State
	d := &e.Track.Draft
	a := e.SelectedAnimation()
	name := strings.TrimSpace(d.Config.Name)
	lib := e.Library.CloneCollections()
	i := slices.Index(lib.Sets, d.Set)
	if d.Operation != "make_set" && d.Operation != "move" && i < 0 {
		return fmt.Errorf("choose a set first")
	}
	if d.Operation == "make_set" || d.Operation == "rename_set" || d.Operation == "clone_set" {
		if name == "" || slices.Contains(lib.Sets, name) {
			return fmt.Errorf("enter a unique new set name")
		}
	}
	switch d.Operation {
	case "make_set":
		lib.Sets = append(lib.Sets, name)
	case "rename_set", "drop_set":
		if d.Operation == "drop_set" {
			lib.Sets = slices.Delete(lib.Sets, i, i+1)
			name = ""
		} else {
			lib.Sets[i] = name
		}
		for j := range lib.Animations {
			if lib.Animations[j].Set == d.Set {
				lib.Animations[j].Set = name
			}
		}
	case "move":
		if a == nil {
			return fmt.Errorf("choose an animation first")
		}
		if a.Set == d.Set {
			return nil
		}
		lib.Animations[e.Animation].Set = d.Set
	case "clone_set":
		lib.Sets = append(lib.Sets, name)
		for _, entry := range lib.Animations {
			if entry.Set == d.Set {
				b := entry.Clone()
				b.Set = name
				b.ID = actorview.NextID("animation", func(id string) bool { _, ok := lib.Animation(id); return ok })
				lib.Animations = append(lib.Animations, b)
			}
		}
	case "sync":
		if a == nil {
			return fmt.Errorf("choose an animation first")
		}
		n, err := lib.Sync(d.Set, *a)
		if err != nil || n == 0 {
			return fmt.Errorf("choose a member with compatible sequences and different holds")
		}
	default:
		return fmt.Errorf("choose an operation")
	}
	return w.install(lib)
}

func (w Editor) install(lib actor.Library) error {
	if err := lib.Validate(len(w.Graphics().Tiles)); err != nil {
		return err
	}
	w.State.Library = lib
	w.State.Changed()
	return nil
}

func (w Editor) detect() {
	d := &w.State.Track.Draft
	d.Variants = actor.Detect(d.Sources, d.Directions)
	d.Group = 0
	d.Correct = 0
	d.Correction.Blur()
}

func (w Editor) variantDialog(screen *ebiten.Image, size image.Point) {
	e := w.State
	d := &e.Track.Draft
	box := ui.LayoutDialog(size, 720, 346)
	if screen == nil && w.Events.Left.Clicked && w.Cursor.In(box.Cancel) {
		*d = actorview.GenerationDraft{}
		return
	}
	b := box.Body
	in := w.Events
	p := w.Cursor
	draw := screen != nil
	click := !draw && in.Left.Clicked
	if draw {
		theme.DrawDialog(screen, w.Face.Source, box, "Directional variants · Edit direction words and review groups", "Create variants")
	}
	r := dialogCell(b, 0, 0, 1)
	if draw {
		theme.DrawTextInput(screen, w.Face.Source, r, d.DirectionField, d.Directions, "Direction words", true)
	} else if click && !p.In(r) {
		d.DirectionField.Blur()
	} else if click || d.DirectionField.Focused() {
		old := d.Directions
		d.Directions, _ = ui.EditTextInput(w.Face.Source, &d.DirectionField, in, r, p, click, d.Directions, 96, nil)
		if old != d.Directions {
			w.detect()
		}
	}
	if !draw {
		d.Group = min(max(0, len(d.Variants)-6), max(0, d.Group-int(in.WheelY)))
	}
	var total int
	for i, v := range d.Variants {
		total += len(v.Sprites)
		if i < d.Group || i >= d.Group+6 {
			continue
		}
		r = dialogCell(b, 2+i-d.Group, 0, 1)
		label := fmt.Sprintf("%s / %s / %s · %d sprites", setName(v.Set), v.Action, v.Direction, len(v.Sprites))
		for _, sp := range v.Sprites {
			label += " · " + sp.Name
		}
		if draw {
			w.DrawControl(screen, r, w.Short(label, r.Dx()-12), label+" · Click to correct · Shift-click to exclude", d.Correct == i+1, true)
		} else if click && p.In(r) {
			if in.Shift {
				d.Variants = slices.Delete(d.Variants, i, i+1)
				d.Correct = 0
			} else {
				d.Correct = i + 1
				d.EditGroup = v.Set + "/" + v.Action + "/" + v.Direction
				d.Correction.SelectAll(d.EditGroup)
			}
			return
		}
	}
	if d.Correct > 0 {
		r = dialogCell(b, 8, 0, 1)
		if draw {
			theme.DrawTextInput(screen, w.Face.Source, r, d.Correction, d.EditGroup, "Set/Action/Direction", true)
		} else {
			if click && !p.In(r) {
				d.Correction.Blur()
			} else if click || d.Correction.Focused() {
				d.EditGroup, _ = ui.EditTextInput(w.Face.Source, &d.Correction, in, r, p, click, d.EditGroup, 96, nil)
			}
			parts := strings.Split(d.EditGroup, "/")
			if len(parts) != 3 || strings.TrimSpace(parts[1]) == "" || strings.TrimSpace(parts[2]) == "" {
				d.Problem = "Use Set/Action/Direction"
				return
			}
			d.Problem = ""
			v := &d.Variants[d.Correct-1]
			v.Set, v.Action, v.Direction = strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]), strings.TrimSpace(parts[2])
		}
	}
	if draw {
		w.Label(screen, fmt.Sprintf("%d/%d sources · Click to edit · Shift-click excludes · Wheel to scroll", total, len(d.Sources)), b.Min.X, b.Min.Y+40, theme.Text)
		w.Label(screen, w.Short(d.Problem, b.Dx()), b.Min.X, b.Min.Y+322, theme.Warning)
		return
	}
	if box.Action(in, p, click) != ui.DialogConfirm {
		return
	}
	if len(d.Variants) == 0 {
		d.Problem = "Select named poses such as Asta Walk South 0"
		return
	}
	lib := e.Library.CloneCollections()
	for _, v := range d.Variants {
		g := d.Config
		g.Name = v.Action + " " + v.Direction
		g.Order = "Natural"
		var a actor.Animation
		var err error
		if d.Template > 0 {
			a, err = w.templates()[d.Template-1].Build(g, v.Sprites)
			a.Loop = g.Loop
		} else {
			a, err = g.Build(v.Sprites)
		}
		if err != nil {
			d.Problem = g.Name + " · " + err.Error()
			return
		}
		a.Set = v.Set
		if d.Set != "" {
			a.Set = d.Set
		}
		if a.Set != "" && !slices.Contains(lib.Sets, a.Set) {
			lib.Sets = append(lib.Sets, a.Set)
		}
		a.Direction = v.Direction
		a.ID = actorview.NextID("animation", func(id string) bool { _, ok := lib.Animation(id); return ok })
		lib.Animations = append(lib.Animations, a)
	}
	first := len(e.Library.Animations)
	if err := w.install(lib); err != nil {
		d.Problem = err.Error()
		return
	}
	e.Animation = first
	w.focus(0)
	*d = actorview.GenerationDraft{}
}
