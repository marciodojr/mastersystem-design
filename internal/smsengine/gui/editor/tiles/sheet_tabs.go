package tiles

import (
	"image"
	"reflect"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// Tabs own only navigation. All edits stay in the shared project and history.
type sheetCamera struct {
	zoom           int
	offset, shift  image.Point
	panned, sprite bool
}
type sheetTabs struct {
	ids      []tile.SetID
	cameras  map[tile.SetID]sheetCamera
	first    int
	reveal   bool
	saved    tile.Project
	revision uint64
	dirty    map[tile.SetID]bool
}

func (t *sheetTabs) markSaved(p tile.Project) {
	t.saved = p.Clone()
	t.dirty = nil
}

// Ignore project-wide palette colors and the next ID allocated by other sets.
func tabSnapshot(p tile.Project, id tile.SetID) tile.Project {
	s := p.CopySetWithSheet(id)
	s.Palette = [tile.Colors]byte{}
	if s.Catalog != nil {
		s.Catalog.NextID = 0
	}
	return s
}

// SheetChanged uses the same per-set comparison for the tab marker and save report.
func (v *View) SheetChanged(id tile.SetID) bool { return v.tabDirty(id) }

func (e *editor) tabDirty(id tile.SetID) bool {
	t := &e.tabs
	if t.dirty == nil || t.revision != e.editRevision {
		t.dirty = make(map[tile.SetID]bool)
		t.revision = e.editRevision
	}
	if dirty, ok := t.dirty[id]; ok {
		return dirty
	}
	dirty := !reflect.DeepEqual(tabSnapshot(t.saved, id), tabSnapshot(e.project, id))
	t.dirty[id] = dirty
	return dirty
}

func (t *sheetTabs) prune(p tile.Project) {
	t.ids = slices.DeleteFunc(t.ids, func(id tile.SetID) bool {
		_, ok := p.SheetFor(id)
		if !ok {
			delete(t.cameras, id)
		}
		return !ok
	})
}

func (e *editor) switchTab(id tile.SetID) sheetCamera {
	t := &e.tabs
	t.prune(e.project)
	if t.cameras == nil {
		t.cameras = make(map[tile.SetID]sheetCamera)
	}
	if e.sheet != nil {
		old := e.sheet.layout.Set
		if old == id {
			return sheetCamera{sprite: e.sheet.sprite}
		}
		t.cameras[old] = sheetCamera{e.zoomStep, e.pixelOffset, e.zoomShift, e.panned, e.sheet.sprite}
	}
	if !slices.Contains(t.ids, id) {
		t.ids = append(t.ids, id)
	}
	t.reveal = true
	return t.cameras[id]
}

func (e *editor) closeTab(i int) {
	t := &e.tabs
	if len(t.ids) < 2 {
		return
	}
	id := t.ids[i]
	if id == e.activeSet().ID {
		next := i + 1
		if next == len(t.ids) {
			next = i - 1
		}
		if !e.openSheet(t.ids[next]) {
			return
		}
	}
	t.ids = slices.Delete(t.ids, i, i+1)
	delete(t.cameras, id)
	t.reveal = true
}

func (e *editor) sheetTabBar(screen *ebiten.Image, l editorLayout, clicked bool) bool {
	bar := l.tabs
	if bar.Empty() {
		return false
	}
	t := &e.tabs
	active := e.activeSet().ID
	over := e.cursor.In(bar)
	count := min(len(t.ids), max(1, bar.Dx()/136))
	if count < len(t.ids) {
		count = max(1, (bar.Dx()-60)/136)
		bar.Max.X -= 60
		if screen == nil && over {
			t.first -= wheelStep(e.Events.WheelY)
		}
		for i, arrow := range []string{"‹", "›"} {
			r := box(bar.Max.X+i*30, bar.Min.Y, 28, bar.Dy()-2)
			if screen != nil {
				e.button(screen, r, arrow, false)
				ui.Pointer(screen, r)
				ui.Hint(screen, r, tileLabels["scroll_tabs"])
			} else if clicked && e.cursor.In(r) {
				t.first += 2*i - 1
			}
		}
	}
	if t.reveal {
		i := slices.Index(t.ids, active)
		t.first = max(i-count+1, min(i, t.first))
		t.reveal = false
	}
	t.first = max(0, min(t.first, len(t.ids)-count))
	width := min(148, bar.Dx()/count)
	for j, id := range t.ids[t.first : t.first+count] {
		r := box(bar.Min.X+j*width, bar.Min.Y, width-2, bar.Dy()-2)
		closeBox := box(r.Max.X-27, r.Min.Y, 27, r.Dy())
		hover := e.cursor.In(r)
		if screen == nil {
			if clicked && hover {
				if e.cursor.In(closeBox) {
					e.closeTab(t.first + j)
				} else if id != active || e.showRoom {
					e.chooseSet(id)
				}
				return true
			}
			continue
		}
		var name string
		for _, set := range e.project.Catalog.Sets {
			if set.ID == id {
				name = set.Name
				break
			}
		}
		fill := theme.Control
		if id == active {
			fill = theme.Accent
		} else if hover {
			fill = theme.Hover
		}
		rect(screen, r, fill)
		if id == active {
			rect(screen, box(r.Min.X, r.Min.Y, r.Dx(), 2), theme.Focus)
		}
		e.caption(screen, box(r.Min.X+8, r.Min.Y, r.Dx()-35, r.Dy()), name)
		hint := name
		center := closeBox.Min.Add(closeBox.Size().Div(2))
		x, y := float32(center.X), float32(center.Y)
		const radius = 6
		if hover {
			// Inset the diagonals so their stroke fits the dot's diameter.
			const arm = radius - 0.75
			vector.StrokeLine(screen, x-arm, y-arm, x+arm, y+arm, 2, theme.Text, true)
			vector.StrokeLine(screen, x-arm, y+arm, x+arm, y-arm, 2, theme.Text, true)
			if e.cursor.In(closeBox) {
				hint = tileLabels["close_tab"] + " " + name
			}
		} else if e.tabDirty(id) {
			vector.FillCircle(screen, x, y, radius, theme.Text, true)
		}
		ui.Pointer(screen, r)
		ui.Hint(screen, r, hint)
	}
	return over
}
