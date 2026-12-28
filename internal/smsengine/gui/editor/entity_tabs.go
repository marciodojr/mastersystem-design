package editor

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/project"
)

func (w *workspace) syncEntityTabs() {
	e := &w.actors
	id := ""
	if d := e.SelectedDefinition(); d != nil {
		id = d.ID
	}
	if id != w.entityTabs.active {
		e.EntityPlaying, e.EntityTicks = false, 0
		e.Inspectors[actorview.Entity].ResetScroll()
	}
	if id == "" {
		e.EditHitbox = false
	}
	cam, found := w.entityTabs.sync(id, actorCamera{zoom: e.EntityPreviewZoom(), pan: e.EntityPan}, func(id string) bool {
		_, ok := e.Library.Entity(id)
		return ok
	})
	if found {
		e.EntityZoom, e.EntityPan = cam.zoom, cam.pan
	} else {
		e.EntityZoom = ui.ZoomSteps
		e.CenterEntityGraphic()
	}
}

func (w *workspace) selectEntity(index int) {
	w.actors.Entity = max(0, min(index, len(w.actors.Library.Entities)-1))
	w.actors.Browsers[actorview.Entity].Reveal = true
	w.syncEntityTabs()
}

// Drawing the inspector or a disabled button must never invalidate map history.
func (w *workspace) entityUses(id string) []actorview.EntityUse {
	var uses []actorview.EntityUse
	for i := range w.Map.RoomCount() {
		for _, p := range w.Map.RoomAt(i).Placements {
			if p.DefinitionID == id {
				uses = append(uses, actorview.EntityUse{Room: w.Map.RoomName(i), RoomID: w.Map.RoomID(i), ID: p.ID, Column: p.Column, Row: p.Row})
			}
		}
	}
	return uses
}

func (w *workspace) entityDirty(d actor.Definition) bool {
	saved, ok := w.actors.Saved.Entity(d.ID)
	return !ok || !reflect.DeepEqual(saved, d)
}

func (w *workspace) entitySaveHint() string {
	e := &w.actors
	if e.Field != "" || e.HitDrag != nil || e.GraphicPicker.Open {
		return "Finish the current edit before saving"
	}
	if d := e.SelectedDefinition(); d == nil {
		return "Select an entity to save"
	} else if !w.entityDirty(*d) {
		return d.Name + " is already saved"
	}
	return ""
}

func (w *workspace) saveActiveEntity() {
	if w.entitySaveHint() != "" {
		return
	}
	e := &w.actors
	g := w.tiles.Snapshot()
	saved, err := w.project.SaveEntity(e.Library, e.Entity, g, w.Map.Room.MapPalettes(g))
	if err != nil {
		var required project.ProjectSaveRequired
		if errors.As(err, &required) {
			w.entitySave.ShowWrapped(ui.DialogPrompt{Title: "Save the whole project?", Message: required.Reason + ". Include all project changes?", Confirm: "Save project"}, w.Face.Source, w.Size)
		} else {
			w.warnSprite(fmt.Errorf("Save entity failed · %w", err))
		}
		return
	}
	e.Saved, e.PartialSave = saved, true
	e.UpdateDirty()
	w.Logs.Success("ENTITY", "Saved entity · "+e.SelectedDefinition().Name)
}
