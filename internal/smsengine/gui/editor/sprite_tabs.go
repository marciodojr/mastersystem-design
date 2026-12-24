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

type spriteCamera struct {
	fit  bool
	zoom int
	pan  image.Point
}

// IDs survive renames, filtered views and index changes after deletion.
type spriteTabs struct {
	strip   ui.TabStrip
	active  string
	ids     []string
	cameras map[string]spriteCamera
}

func (w *workspace) spriteDirty(s actor.Sprite) bool {
	base, ok := w.actors.Saved.Sprite(s.ID)
	return !ok || base.Name != s.Name || base.OriginX != s.OriginX || base.OriginY != s.OriginY || !slices.Equal(base.Parts, s.Parts)
}

// Keep cameras out of asset history. A restored sprite can reopen a closed tab.
func (w *workspace) syncSpriteTabs() {
	t, e := &w.spriteTabs, &w.actors
	if t.cameras == nil {
		t.cameras = make(map[string]spriteCamera)
	}
	if t.active != "" {
		t.cameras[t.active] = spriteCamera{e.Fit, e.Zoom, e.SpritePan}
	}
	t.ids = slices.DeleteFunc(t.ids, func(id string) bool {
		_, ok := e.Library.Sprite(id)
		if !ok {
			delete(t.cameras, id)
		}
		return !ok
	})
	s := e.SelectedSprite()
	if s == nil {
		t.active = ""
		return
	}
	if !slices.Contains(t.ids, s.ID) {
		t.ids = append(t.ids, s.ID)
	}
	if s.ID != t.active {
		if camera, ok := t.cameras[s.ID]; ok {
			e.Fit, e.Zoom, e.SpritePan = camera.fit, camera.zoom, camera.pan
		} else {
			e.SpritePan = image.Point{}
		}
	}
	t.active = s.ID
	t.strip.Reveal = true
}

func (w *workspace) selectSprite(index int) {
	e := &w.actors
	if index != e.Sprite {
		e.Sprite, e.Part, e.PartMask = index, -1, 0
	}
	e.Browsers[actorview.Sprite].Reveal = true
	w.syncSpriteTabs()
}

func (w *workspace) spriteTabBar(screen *ebiten.Image, l actorview.Layout, cursor image.Point) bool {
	if l.Tabs.Empty() {
		return false
	}
	t, e := &w.spriteTabs, &w.actors
	selectTab := func(i int) {
		index := slices.IndexFunc(e.Library.Sprites, func(s actor.Sprite) bool { return s.ID == t.ids[i] })
		if index >= 0 {
			w.selectSprite(index)
		}
	}
	tabs := ui.DocumentTabs{
		Count: len(t.ids), Active: slices.Index(t.ids, t.active),
		ScrollHint: "Scroll open sprites", CloseHint: "Close tab and keep project edits ·",
		Label: func(i int) (string, bool) {
			s, _ := e.Library.Sprite(t.ids[i])
			return s.Name, w.spriteDirty(s)
		},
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
