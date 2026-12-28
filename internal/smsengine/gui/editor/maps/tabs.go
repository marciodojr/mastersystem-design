package maps

import (
	"fmt"
	"image"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

// Cameras are session data. A closed view leaves the room's history intact.
type camera struct {
	fit    bool
	zoom   int
	offset image.Point
}

func (w *Editor) tabRoom(index int) int {
	id := w.Rooms.openIDs[index]
	for i := range w.RoomCount() {
		if w.RoomID(i) == id {
			return i
		}
	}
	panic("open map has no project room")
}

func (w *Editor) closeTab(index int) {
	list := &w.Rooms
	if len(list.openIDs) < 2 {
		return
	}
	closing := w.tabRoom(index)
	if closing == list.Active {
		next := index + 1
		if next == len(list.openIDs) {
			next = index - 1
		}
		w.SelectRoom(w.tabRoom(next))
	}
	list.Entries[closing].camera = camera{}
	list.openIDs = slices.Delete(list.openIDs, index, index+1)
	list.tabs.Reveal = true
	w.Room.SetPanel(w.Layout().Canvas)
	if w.DismissClick != nil {
		w.DismissClick()
	}
}

func (w *Editor) mapTabs(screen *ebiten.Image, l Layout, cursor image.Point, clicked bool) bool {
	if l.Tabs.Empty() {
		return false
	}
	list := &w.Rooms
	tabs := ui.DocumentTabs{
		Count: len(list.openIDs), Active: slices.Index(list.openIDs, w.RoomID(list.Active)),
		ScrollHint: "Scroll open maps", CloseHint: "Close tab and keep project edits ·",
		Label:  func(i int) (string, bool) { j := w.tabRoom(i); return w.RoomName(j), w.RoomDirty(j) },
		Select: func(i int) { w.SelectRoom(w.tabRoom(i)) }, Close: w.closeTab,
	}
	return list.tabs.Show(screen, theme, w.Face.Source, l.Tabs, cursor, clicked, w.Events.WheelY, tabs)
}

func (l Layout) CameraButton(fit bool) image.Rectangle {
	h := l.Canvas.Header
	p := image.Pt(h.Max.X-ui.IconOnlyButtonSize, h.Min.Y+(h.Dy()-ui.IconOnlyButtonSize)/2)
	if fit {
		p.X -= ui.IconOnlyButtonSize + ui.ToolbarButtonGap
	}
	return image.Rectangle{Min: p, Max: p.Add(ui.IconOnly.Size())}
}

func (w *Editor) setFit(fit bool) {
	r := &w.Room
	if r.Fit == fit {
		return
	}
	r.Fit = fit
	if !fit {
		r.Zoom = max(r.Zoom, Workspace.DefaultZoom)
	}
	r.SetPanel(w.Layout().Canvas)
}

func (w *Editor) drawMapHeader(screen *ebiten.Image, l Layout) {
	r := &w.Room
	p := w.DrawCursor(screen)
	w.mapTabs(screen, l, p, false)
	for i, action := range []struct{ label, icon string }{{"Fit map", "Fit"}, {"Edit at full zoom", "Pencil"}} {
		box := l.CameraButton(i == 0)
		theme.DrawActionFormat(screen, w.Face.Source, box, ui.IconOnly, action.label, action.icon, ui.SelectionState(r.Fit == (i == 0), p.In(box)))
	}
	title := l.Canvas.Header
	title.Max.X = l.CameraButton(true).Min.X - ui.ToolbarButtonGap
	name := w.RoomName(w.Rooms.Active)
	if w.RoomDirty(w.Rooms.Active) {
		name += " *"
	}
	theme.DrawCaption(screen, w.Face.Source, title, fmt.Sprintf("%s  ·  32 × 24  ·  %d×", name, r.Zoom))
	ui.Hint(screen, title, name+" · "+w.RoomID(w.Rooms.Active))
}
