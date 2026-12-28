package editor

import (
	"image"
	"reflect"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/history"
)

func entityTool(t *testing.T, w *workspace, action string) {
	t.Helper()
	_, click := navigationInput(t, w)
	l := w.actorLayout()
	for i, c := range l.View.Tools {
		if c.Action == action {
			click(l.EntityTool(i).Min.Add(image.Pt(8, 8)))
			return
		}
	}
	t.Fatal("missing entity tool", action)
}

func TestEntityPreviewAndHitbox(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := openGraphicsFixture(t, "gopickuproom")
		w.Layout(size.X, size.Y)
		w.selectTab(shell.EntitiesTab)
		e := &w.actors
		send, click := navigationInput(t, w)
		click(w.actorCards(w.actorLayout()).card(3).Min)
		l := w.actorLayout()
		for _, key := range []string{"graphic", "kind", "x", "y", "width", "height", "effect", "value"} {
			r := l.EntityControl(key)
			if r.Empty() || !r.In(l.Clip) {
				t.Fatalf("%s clipped at %v: %v", key, size, r)
			}
		}
		if l.Tabs.Empty() || !l.EntityControl("save_entity").In(l.Bottom) {
			t.Fatal("missing tabs or card save")
		}
		original := history.CloneActors(e.Library)
		pose, ok := e.Library.Graphic(*e.SelectedDefinition(), 0)
		if !ok || e.EntityPan != pose.Bounds().Min.Add(pose.Bounds().Max).Mul(e.EntityZoom).Div(2) {
			t.Fatal("first frame is not centered")
		}
		entityTool(t, w, "center")
		origin, _ := w.actorViewport(l.Canvas, e.EntityZoom)
		if origin != l.Canvas.Viewport.Min.Add(l.Canvas.Viewport.Size().Div(2)) || w.canRestore(false) {
			t.Fatal("center should move only the camera to the origin")
		}
		start := origin.Add(image.Pt(24, 24))
		down := interaction.Input{Left: interaction.Button{Clicked: true, Down: true}}
		held := interaction.Input{Left: interaction.Button{Down: true}}
		end := start.Add(image.Pt(-16, 8))
		send(start, down)
		send(end, held)
		send(end, interaction.Input{})
		entityTool(t, w, "next")
		if e.EntityTicks != 8 {
			t.Fatal("next frame", e.EntityTicks)
		}
		entityTool(t, w, "previous")
		entityTool(t, w, "play")
		for range 9 {
			send(start, interaction.Input{})
		}
		if !e.EntityPlaying || e.EntityTicks < 8 {
			t.Fatal("playback")
		}
		onScreen := e.EntityTicks
		entityTool(t, w, "hitbox")
		entityTool(t, w, "next")
		if !e.EditHitbox || e.EntityPlaying || e.EntityTicks != onScreen {
			t.Fatal("hitbox did not freeze the visible pose")
		}
		for _, cancel := range []string{"escape", "outside", "blur", "switch"} {
			send(start, down)
			send(end, held)
			if e.HitDrag == nil || e.HitDrag.Box.X != -2 || !reflect.DeepEqual(e.Library, original) {
				t.Fatal("preview changed the asset", cancel)
			}
			switch cancel {
			case "escape":
				send(end, interaction.Input{Keys: []string{"Escape"}})
			case "outside":
				send(l.Right.Min, interaction.Input{})
			case "blur":
				w.cancelActorNavigation()
			case "switch":
				w.selectTab(shell.MapTab)
				w.selectTab(shell.EntitiesTab)
			}
			if e.HitDrag != nil || w.hasProjectEdits() || w.canRestore(false) {
				t.Fatal("cancel left an edit", cancel)
			}
		}
		// Grabbing the visible stroke just outside the box should move it too.
		edge := origin.Add(image.Pt(-2, 24))
		send(edge, down)
		send(edge.Add(end.Sub(start)), held)
		send(edge.Add(end.Sub(start)), interaction.Input{})
		want := actor.Hitbox{X: -2, Y: 1, Width: 8, Height: 8}
		if e.SelectedDefinition().Hitbox != want || !w.canRestore(false) {
			t.Fatal("move did not commit", e.SelectedDefinition())
		}
		handle := origin.Add(image.Pt(6*8, 9*8))
		send(handle, down)
		send(handle.Add(image.Pt(16, -8)), interaction.Input{})
		if b := e.SelectedDefinition().Hitbox; b.Width != 10 || b.Height != 7 || b.X != -2 {
			t.Fatal("bad resize", b)
		}
		w.restore(false)
		if e.Entity != 3 || e.SelectedDefinition().Hitbox != want {
			t.Fatal("resize undo lost target")
		}
		w.restore(false)
		if w.hasProjectEdits() || w.canRestore(false) || !reflect.DeepEqual(e.Library, original) {
			t.Fatal("wrong history boundary")
		}
		w.restore(true)
		if e.SelectedDefinition().Hitbox != want {
			t.Fatal("move redo")
		}
	}
}

func TestEntityCardsPickerAndSaves(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := openGraphicsFixture(t, "gopickuproom")
		w.Layout(size.X, size.Y)
		w.selectTab(shell.SpritesTab)
		e := &w.actors
		e.AnimationMode = true
		e.FrameBrowser.Query = "gem"
		w.selectTab(shell.EntitiesTab)
		send, click := navigationInput(t, w)
		typeText := func(s string) { send(image.Point{}, interaction.Input{Text: []rune(s)}) }
		key := func(k string) { send(image.Point{}, interaction.Input{Keys: []string{k}}) }
		field := func(action, value string) {
			click(w.actorLayout().EntityControl(action).Min)
			typeText(value)
			key("Enter")
		}
		card := func(i int) { click(w.actorCards(w.actorLayout()).card(i).Min) }
		if !w.actorLayout().Tabs.Empty() {
			t.Fatal("unexpected tab strip")
		}
		click(w.actorCards(w.actorLayout()).search.Min)
		typeText("spinning")
		card(0)
		if e.Entity != 3 || e.FrameBrowser.Query != "gem" || len(w.entityTabs.ids) != 2 {
			t.Fatal("wrong filtered selection")
		}
		click(w.actorCards(w.actorLayout()).search.Min)
		key("Escape")
		click(w.actorLayout().EntityControl("graphic").Min)
		typeText("blue")
		key("Escape")
		if e.SelectedDefinition().Animation != "coin-spin" || w.canRestore(false) {
			t.Fatal("graphic escape edited the project")
		}
		click(w.actorLayout().EntityControl("graphic").Min)
		typeText("blue gem")
		key("Enter")
		if got := e.SelectedDefinition(); got.Sprite != "blue-gem" || got.Animation != "" {
			t.Fatal("filtered picker", got)
		}
		w.restore(false)
		if e.SelectedDefinition().Animation != "coin-spin" || w.hasProjectEdits() {
			t.Fatal("undo graphic")
		}
		field("x", "-129")
		if !w.hasTextFocus() || w.hasProjectEdits() {
			t.Fatal("bad offset accepted")
		}
		key("Escape")
		field("width", "0")
		key("Escape")
		field("value", "65536")
		key("Escape")
		if w.canRestore(false) {
			t.Fatal("rejected fields entered history")
		}
		field("value", "42")
		if e.SelectedDefinition().Pickup.Value != 42 {
			t.Fatal("edit value", e.Field, e.Input)
		}
		e.EntityZoom, e.EntityPan = 6, image.Pt(20, 30)
		l := w.actorLayout()
		click(l.Tabs.Min.Add(image.Pt(18, 12)))
		if e.Entity != 0 || e.EntityZoom != 8 {
			t.Fatal("player camera")
		}
		field("y", "-2")
		l = w.actorLayout()
		click(l.Tabs.Min.Add(image.Pt(132, 12)))
		if e.Entity != 3 || e.EntityZoom != 6 || e.EntityPan != image.Pt(20, 30) || !w.actorLayout().Tabs.Empty() {
			t.Fatal("close lost view state")
		}
		save := func() { click(w.actorLayout().BrowserButton(-1).Min.Add(image.Pt(10, 10))) }
		save()
		cfg, err := w.project.ReadConfig()
		if err != nil || cfg.ActorLibrary.Entities[0].Hitbox.Y != 0 || cfg.ActorLibrary.Entities[3].Pickup.Value != 42 || !w.hasProjectEdits() || w.entityDirty(*e.SelectedDefinition()) {
			t.Fatal("save scope", err, w.Logs.Latest.Footer)
		}
		card(0)
		if e.SelectedDefinition().Hitbox.Y != -2 {
			t.Fatal("close discarded the edit")
		}
		save()
		if w.hasProjectEdits() {
			t.Fatal("saving last definition left edits")
		}
		w.restore(false)
		if !w.hasProjectEdits() {
			t.Fatal("save point lost on undo")
		}
		w.restore(true)
		if w.hasProjectEdits() {
			t.Fatal("redo should match disk")
		}
		if err := w.open(w.project.Root); err != nil {
			t.Fatal(err)
		}
		if len(w.entityTabs.ids) != 1 || e.Library.Entities[3].Pickup.Value != 42 || e.Library.Entities[0].Hitbox.Y != -2 {
			t.Fatal("reload")
		}
	}
}

func TestEntityUsesAndKindHistory(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.Layout(848, 620)
	if err := w.Map.CreateRoom(); err != nil {
		t.Fatal(err)
	}
	w.selectTab(shell.EntitiesTab)
	e := &w.actors
	_, click := navigationInput(t, w)
	original := history.CloneActors(e.Library)
	if len(w.actorLayout().Uses) != 1 {
		t.Fatal("inactive room not counted")
	}
	click(w.actorLayout().EntityControl("kind").Max.Sub(image.Pt(5, 5)))
	clickSpriteCommand(t, w, "delete")
	if !reflect.DeepEqual(original, e.Library) || w.hasTextFocus() || w.canRestore(false) {
		t.Fatal("changed a definition in use")
	}
	clickSpriteCommand(t, w, "copy")
	copied := e.SelectedDefinition().ID
	if len(w.actorLayout().Uses) != 0 || copied == original.Entities[0].ID {
		t.Fatal("copy inherited placement")
	}
	click(w.actorLayout().EntityControl("kind").Max.Sub(image.Pt(5, 5)))
	if e.SelectedDefinition().Kind != actor.Pickup {
		t.Fatal("copy must permit kind edits")
	}
	room := w.Map.RoomAt(1)
	room.Placements = append(room.Placements, tilemap.Placement{ID: "new", DefinitionID: copied, Type: tilemap.Pickup, Column: 4, Row: 5})
	w.restore(false)
	if e.SelectedDefinition().Kind != actor.Pickup {
		t.Fatal("undo invalidated a live placement")
	}
	room.Placements = nil
	w.restore(false)
	if e.SelectedDefinition().Kind != actor.Player {
		t.Fatal("blocked undo after reference removed")
	}
	clickSpriteCommand(t, w, "delete")
	if slices.Contains(w.entityTabs.ids, copied) {
		t.Fatal("deleted tab still open")
	}
	w.restore(false)
	if w.entityTabs.active != copied {
		t.Fatal("undo did not restore the selected definition")
	}
}

func TestEntitySavePromptAndHiddenControls(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.Layout(848, 620)
	w.selectTab(shell.EntitiesTab)
	e := &w.actors
	send, click := navigationInput(t, w)
	click(w.actorCards(w.actorLayout()).card(3).Min)
	l := w.actorLayout()
	click(l.Panels[1].Header.Min)
	if r := w.actorLayout().EntityControl("width"); !r.Empty() {
		t.Fatal("hidden field has a target", r)
	}
	entityTool(t, w, "hitbox")
	l = w.actorLayout()
	if !l.EntityControl("width").In(l.Clip) {
		t.Fatal("Hitbox did not reveal the dimensions")
	}
	key := func(k string) { send(image.Point{}, interaction.Input{Keys: []string{k}}) }
	click(l.EntityControl("height").Min)
	send(image.Point{}, interaction.Input{Text: []rune("7")})
	key("Enter")
	e.Library.Animations[0].Frames[1].Ticks = 10
	e.Changed()
	save := func() { click(l.BrowserButton(-1).Min.Add(image.Pt(12, 12))) }
	save()
	if !w.entitySave.Open {
		t.Fatal("no save prompt", w.Logs.Latest.Footer)
	}
	key("Escape")
	disk, err := w.project.ReadConfig()
	if err != nil || disk.ActorLibrary.Entities[3].Hitbox.Height != 8 || !w.hasProjectEdits() || w.entitySave.Open {
		t.Fatal("cancel saved the project", err)
	}
	save()
	key("Enter")
	disk, err = w.project.ReadConfig()
	if err != nil || !reflect.DeepEqual(*disk.ActorLibrary, e.Library) || w.hasProjectEdits() || w.entitySave.Open {
		t.Fatal("whole-project save", err, w.Logs.Latest.Footer)
	}
}

func TestEntityEmptyAndOverflow(t *testing.T) {
	w := openGraphicsFixture(t, "gopickuproom")
	w.Layout(848, 620)
	w.actors.Library.Entities = nil
	w.Map.Room.Placements = nil
	w.syncEntityTabs()
	w.selectTab(shell.EntitiesTab)
	send, click := navigationInput(t, w)
	click(w.actorLayout().NewEntityButton().Min.Add(image.Pt(10, 12)))
	if len(w.entityTabs.ids) != 1 || w.actors.SelectedDefinition().Pickup == nil {
		t.Fatal("empty project creation")
	}
	// Use different positions so the rapid clicks are deliberate separate actions.
	for i := range 7 {
		l := w.actorLayout()
		click(l.BrowserButton(0).Min.Add(image.Pt(3+28*(i%2), 10)))
	}
	l := w.actorLayout()
	if len(w.entityTabs.ids) != 8 || len(w.actorCards(l).matches) != 8 {
		t.Fatal("new tabs", w.entityTabs.ids)
	}
	w.actorTabBar(nil, l, image.Point{})
	if w.entityTabs.strip.First == 0 {
		t.Fatal("active tab outside visible window")
	}
	before := w.actors.Entity
	send(l.Tabs.Min, interaction.Input{WheelY: 1})
	if w.actors.Entity != before {
		t.Fatal("scroll changed selection")
	}
	click(w.actorCards(l).search.Min)
	send(image.Point{}, interaction.Input{Text: []rune("missing")})
	click(w.actorCards(l).card(0).Min)
	if w.actors.Entity != before || len(w.actorCards(l).matches) != 0 {
		t.Fatal("empty search selected a card")
	}
}
