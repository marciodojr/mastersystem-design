package tiles

import (
	"image"
	"reflect"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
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
	strip    ui.TabStrip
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
	t.strip.Reveal = true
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
	t.strip.Reveal = true
}

func (e *editor) sheetTabBar(screen *ebiten.Image, l editorLayout, clicked bool) bool {
	t := &e.tabs
	if l.tabs.Empty() {
		return false
	}
	tabs := ui.DocumentTabs{
		Count: len(t.ids), Active: slices.Index(t.ids, e.activeSet().ID),
		ScrollHint: tileLabels["scroll_tabs"], CloseHint: tileLabels["close_tab"],
		Label: func(i int) (string, bool) {
			id := t.ids[i]
			for _, set := range e.project.Catalog.Sets {
				if set.ID == id {
					return set.Name, e.tabDirty(id)
				}
			}
			return "", false
		},
		Select: func(i int) { e.chooseSet(t.ids[i]) }, Close: e.closeTab,
	}
	return t.strip.Show(screen, theme, e.face, l.tabs, e.cursor, clicked, e.Events.WheelY, tabs)
}
