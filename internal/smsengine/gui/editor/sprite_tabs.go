package editor

import (
	"fmt"
	"image"
	"slices"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
)

type actorCamera struct {
	fit  bool
	zoom int
	pan  image.Point
}

// IDs survive renames, filtered views and index changes after deletion.
type actorTabs struct {
	strip   ui.TabStrip
	active  string
	ids     []string
	cameras map[string]actorCamera
}

func (w *workspace) spriteDirty(s actor.Sprite) bool {
	base, ok := w.actors.Saved.Sprite(s.ID)
	return !ok || base.Name != s.Name || base.OriginX != s.OriginX || base.OriginY != s.OriginY || !slices.Equal(base.Parts, s.Parts)
}

// Keep cameras out of asset history. A restored asset can reopen a closed tab.
func (t *actorTabs) sync(id string, camera actorCamera, exists func(string) bool) (actorCamera, bool) {
	if t.cameras == nil {
		t.cameras = make(map[string]actorCamera)
	}
	if t.active != "" {
		t.cameras[t.active] = camera
	}
	t.ids = slices.DeleteFunc(t.ids, func(old string) bool {
		if exists(old) {
			return false
		}
		delete(t.cameras, old)
		return true
	})
	t.active = id
	if id != "" && !slices.Contains(t.ids, id) {
		t.ids = append(t.ids, id)
	}
	t.strip.Reveal = true
	cam, ok := t.cameras[id]
	return cam, ok
}

func (w *workspace) syncSpriteTabs() {
	e := &w.actors
	id := ""
	if s := e.SelectedSprite(); s != nil {
		id = s.ID
	}
	cam, found := w.spriteTabs.sync(id, actorCamera{e.Fit, e.Zoom, e.SpritePan}, func(id string) bool {
		_, ok := e.Library.Sprite(id)
		return ok
	})
	if found {
		e.Fit, e.Zoom, e.SpritePan = cam.fit, cam.zoom, cam.pan
	} else if id != "" {
		e.SpritePan = image.Point{}
	}
}

func (w *workspace) selectSprite(index int) {
	e := &w.actors
	if index != e.Sprite {
		e.Sprite, e.Part, e.PartMask = index, -1, 0
	}
	e.Browsers[actorview.Sprite].Reveal = true
	w.syncSpriteTabs()
}

func (w *workspace) actorTabBar(screen *ebiten.Image, l actorview.Layout, cursor image.Point) bool {
	if l.Tabs.Empty() {
		return false
	}
	t, e := &w.spriteTabs, &w.actors
	hint := "Scroll open sprites"
	label := func(i int) (string, bool) {
		s, _ := e.Library.Sprite(t.ids[i])
		return s.Name, w.spriteDirty(s)
	}
	selectTab := func(i int) {
		index := slices.IndexFunc(e.Library.Sprites, func(s actor.Sprite) bool { return s.ID == t.ids[i] })
		if index >= 0 {
			w.selectSprite(index)
		}
	}
	if l.View.Kind == actorview.Entity {
		t = &w.entityTabs
		hint = "Scroll open entities"
		label = func(i int) (string, bool) {
			d, _ := e.Library.Entity(t.ids[i])
			return d.Name, w.entityDirty(d)
		}
		selectTab = func(i int) {
			index := slices.IndexFunc(e.Library.Entities, func(d actor.Definition) bool { return d.ID == t.ids[i] })
			if index >= 0 {
				w.selectEntity(index)
			}
		}
	}
	tabs := ui.DocumentTabs{
		Count: len(t.ids), Active: slices.Index(t.ids, t.active),
		ScrollHint: hint, CloseHint: "Close tab and keep project edits ·",
		Label:  label,
		Select: selectTab,
		Close: func(i int) {
			w.dismissClick.Start(time.Now(), w.Events.Cursor)
			id := t.ids[i]
			if id == t.active {
				next := i + 1
				if next == len(t.ids) {
					next = i - 1
				}
				selectTab(next)
			}
			t.ids = slices.Delete(t.ids, i, i+1)
			delete(t.cameras, id)
			t.strip.Reveal = true
		},
	}
	return t.strip.Show(screen, theme, w.Face.Source, l.Tabs, cursor, w.Events.Left.Clicked, w.Events.WheelY, tabs)
}

func (w *workspace) spriteSaveHint() string {
	e := &w.actors
	if e.Field != "" {
		return "Confirm or cancel the edit before saving"
	}
	if e.Dragging {
		return "Finish the drag before saving"
	}
	s := e.SelectedSprite()
	if s == nil {
		return "Select a sprite to save"
	}
	if !w.spriteDirty(*s) {
		return s.Name + " is already saved"
	}
	return ""
}

func (w *workspace) saveActiveSprite() {
	if w.spriteSaveHint() != "" {
		return
	}
	e := &w.actors
	saved, err := w.project.SaveSprite(e.Library.Sprites, e.Sprite, w.tiles.Snapshot())
	if err != nil {
		w.warnSprite(fmt.Errorf("Save sprite failed · %w", err))
		return
	}
	e.Saved = saved
	e.PartialSave = true
	e.UpdateDirty()
	w.Logs.Success("SPRITES", "Saved sprite · "+e.SelectedSprite().Name)
}
