package maps

import (
	"fmt"
	"slices"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/mapui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/project"
)

// Only the active room uses the workspace's rendering and input state.
type MapRoom struct {
	ID      string
	Stored  Room
	Created bool
	camera  camera
	thumb   thumbnail
}

type RoomList struct {
	Entries []MapRoom
	Active  int
	Browser actorview.Browser
	tabs    ui.TabStrip
	openIDs []string
	naming  mapPrompt
}

func (w *Editor) RoomCount() int { return max(1, len(w.Rooms.Entries)) }

func (w *Editor) RoomAt(i int) *Room {
	if i == w.Rooms.Active {
		return &w.Room
	}
	return &w.Rooms.Entries[i].Stored
}

func (w *Editor) RoomID(i int) string {
	if len(w.Rooms.Entries) > 0 && w.Rooms.Entries[i].ID != "" {
		return w.Rooms.Entries[i].ID
	}
	return "main"
}

func (w *Editor) RoomDirty(i int) bool {
	return w.RoomAt(i).Dirty || len(w.Rooms.Entries) > 0 && w.Rooms.Entries[i].Created
}

func (w *Editor) RoomsDirty() bool {
	for i := range w.RoomCount() {
		if w.RoomDirty(i) {
			return true
		}
	}
	return false
}

func (w *Editor) RoomName(i int) string {
	if name := w.RoomAt(i).Name; name != "" {
		return name
	}
	return w.RoomID(i)
}

func (w *Editor) SelectRoom(i int) {
	list, r := &w.Rooms, &w.Room
	if i < 0 || i >= len(list.Entries) {
		return
	}
	if !slices.Contains(list.openIDs, w.RoomID(i)) {
		list.openIDs = append(list.openIDs, w.RoomID(i))
	}
	list.tabs.Reveal, list.Browser.Reveal = true, true
	if i == list.Active {
		return
	}
	r.Placement.Release()
	r.History.StrokeRecorded = false
	current := &list.Entries[list.Active]
	current.Stored = Room{Name: r.Name, Layers: r.Layers, History: r.History, Dirty: r.Dirty}
	current.camera = camera{r.Fit, r.Zoom, r.Offset}
	next := &list.Entries[i]
	r.Name, r.Layers, r.History, r.Dirty = next.Stored.Name, next.Stored.Layers, next.Stored.History, next.Stored.Dirty
	next.Stored = Room{}
	list.Active = i
	r.ClearSelection()
	r.pin = nil
	r.Region = regionState{}
	if r.Tool == SelectCells {
		r.resetTargets()
	}
	r.hasInspected, r.MoveEntity, r.Env.Dragging = false, false, false
	r.SelectedEntity, r.Entities, r.Position = "", entityBrush{}, positionInput{}
	r.Redraw = true
	c := next.camera
	r.Viewport = Viewport{Fit: c.fit || c.zoom == 0, Zoom: c.zoom, Offset: c.offset}
	r.SetPanel(w.Layout().Canvas)
}

func (w *Editor) nextRoomID() string {
	if w.Room.Visual == nil {
		return w.RoomID(0)
	}
	for n := w.RoomCount() + 1; ; n++ {
		id := fmt.Sprintf("room%d", n)
		if !slices.ContainsFunc(w.Rooms.Entries, func(r MapRoom) bool { return r.ID == id }) {
			return id
		}
	}
}

func (w *Editor) CreateRoom() error { return w.createRoom("", false) }

func (w *Editor) createRoom(name string, duplicate bool) error {
	if w.Room.Visual == nil {
		w.Room.RecordEdit()
		w.Room.Name = name
		w.Room.Layers = tilemap.NewLayers()
		w.Rooms.openIDs = []string{w.RoomID(0)}
		w.Rooms.Browser.Reveal = true
		return nil
	}
	cfg, err := w.ReadConfig()
	if err != nil {
		return err
	}
	if len(w.Rooms.Entries) == 0 {
		return fmt.Errorf("create a primary map first")
	}
	layers := tilemap.NewLayers()
	if duplicate {
		layers = w.Room.Snapshot().Layers
	}
	entries := append(slices.Clone(w.Rooms.Entries), MapRoom{ID: w.nextRoomID(), Created: true, Stored: Room{Name: name, Layers: layers}})
	if entries[0].ID == "" {
		entries[0].ID = "main"
	}
	// Validate the complete candidate before changing IDs or opening a view.
	candidate := Editor{Rooms: RoomList{Entries: entries, Active: w.Rooms.Active}}
	candidate.Room.Layers, candidate.Room.Name = w.Room.Layers, w.Room.Name
	graphics := w.Graphics()
	cfg.ActorLibrary = &w.Actors.Library
	palettes := w.Palettes.Catalog.Clone()
	cfg.Palettes = &palettes
	if err := cfg.SetGraphics(graphics); err != nil {
		return err
	}
	if err := candidate.SaveRooms(&cfg, graphics); err != nil {
		return err
	}
	if err := cfg.ValidateWorkspace(); err != nil {
		return err
	}
	w.Rooms.Entries = entries
	w.SelectRoom(len(entries) - 1)
	return nil
}

// Keep existing export names stable when assigning the primary room ID.
func bindRooms(cfg *project.Config, entries []MapRoom) error {
	cfg.RoomID = entries[0].ID
	for i := range cfg.Assets {
		a := &cfg.Assets[i]
		switch a.Type {
		case "tilemap", "environment", "entities":
			if a.Room == "" {
				a.Room = cfg.RoomID
			}
		}
	}
	for i, r := range entries {
		for _, kind := range []string{"tilemap", "environment", "entities"} {
			count := 0
			for _, a := range cfg.Assets {
				if a.Type == kind && a.Room == r.ID {
					count++
				}
			}
			if count > 1 {
				return fmt.Errorf("room %q has multiple %s assets", r.ID, kind)
			}
			if count == 1 {
				continue
			}
			for n := i + 1; ; n++ {
				name := fmt.Sprintf("Room%d%s", n, strings.ToUpper(kind[:1])+kind[1:])
				path := "build/assets/" + strings.ToLower(name) + ".bin"
				if slices.ContainsFunc(cfg.Assets, func(a rombuild.Asset) bool { return a.Name == name || a.Path == path }) {
					continue
				}
				cfg.Assets = append(cfg.Assets, rombuild.Asset{Name: name, Path: path, Type: kind, Room: r.ID})
				break
			}
		}
	}
	return nil
}

func (w *Editor) draft(i int) project.MapDraft {
	r := w.RoomAt(i)
	return project.MapDraft{ID: w.RoomID(i), Name: r.Name, Layers: r.Layers}
}

func (w *Editor) SaveRooms(cfg *project.Config, graphics tile.Project) error {
	if w.RoomCount() > 1 {
		if err := bindRooms(cfg, w.Rooms.Entries); err != nil {
			return err
		}
		cfg.Rooms = nil
	}
	for i := range w.RoomCount() {
		if err := w.draft(i).Apply(cfg, graphics, i == 0); err != nil {
			return err
		}
	}
	return nil
}

func (w *Editor) saveActive() {
	i := w.Rooms.Active
	g := w.Graphics()
	if err := w.SaveMap(w.draft(i), g, w.Room.MapPalettes(g), w.Actors.Library); err != nil {
		if dependency, ok := err.(project.ProjectSaveRequired); ok {
			w.Rooms.naming = mapPrompt{command: mapui.Save, problem: dependency.Reason}
		} else {
			w.Warn(err)
		}
		return
	}
	w.markRoomSaved(i)
}

// PrepareRooms resolves all layers before replacing the active project.
func PrepareRooms(cfg project.Config, tiles tile.Project, pair tile.PalettePair) (RoomList, error) {
	layers, err := cfg.RoomLayers()
	if err != nil {
		return RoomList{}, err
	}
	rooms := RoomList{Entries: []MapRoom{{ID: cfg.RoomID}}}
	for _, extra := range cfg.Rooms {
		l, err := extra.Layers(tiles)
		if err != nil {
			return RoomList{}, fmt.Errorf("room %q: %w", extra.ID, err)
		}
		rooms.Entries = append(rooms.Entries, MapRoom{ID: extra.ID, Stored: Room{Name: extra.Name, Layers: l}})
	}

	if cfg.Tilemap != nil {
		rooms.Entries[0].Stored.Name = cfg.RoomName
		rooms.Entries[0].Stored.Layers = layers
	}
	if cfg.Palettes != nil && cfg.Palettes.Slots[0] != cfg.Palettes.Slots[1] {
		alternate := pair[1]
		rooms.Entries[0].Stored.AlternatePalette = &alternate
	}
	return rooms, nil
}

func (w *Editor) OpenRooms(rooms RoomList, tiles tile.Project) {
	w.Rooms = rooms
	visibilityToggle := w.Room.SectionToggles["visibility"]
	w.Room = Room{Env: EnvironmentBrush{Operation: "paint", Shape: "cell", Opacity: "medium"}, Overlays: [8]bool{ArtOverlay: true, NormalArtwork: true, HighArtwork: true}, Viewport: Viewport{Zoom: Workspace.DefaultZoom}}
	if visibilityToggle {
		w.Room.ToggleSection("visibility")
	}
	w.Room.Fit = true
	w.Room.Name = rooms.Entries[0].Stored.Name
	w.Rooms.openIDs = []string{w.RoomID(0)}
	w.Room.SetPanel(w.Layout().Canvas)
	w.Room.SyncPicker(tiles)
	w.Room.overridePalette = false
	w.Room.palette = 0
	w.Room.AlternatePalette = rooms.Entries[0].Stored.AlternatePalette
	w.Room.Layers = rooms.Entries[0].Stored.Layers
	w.Rooms.Entries[0].Stored = Room{}
}

func (w *Editor) MarkSaved() {
	for i := range w.RoomCount() {
		w.markRoomSaved(i)
	}
}

func (w *Editor) markRoomSaved(i int) {
	r := w.RoomAt(i)
	r.History.MarkSaved()
	r.History.StrokeRecorded = false
	r.Dirty = false
	if len(w.Rooms.Entries) > 0 {
		w.Rooms.Entries[i].Created = false
	}
}
