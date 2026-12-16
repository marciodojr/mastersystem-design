package maps

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/project"
)

// Only the active room uses the workspace's rendering and input state.
type MapRoom struct {
	ID      string
	Stored  Room
	Created bool
}

type RoomList struct {
	Entries       []MapRoom
	Active, first int
	Open          bool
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

func (w *Editor) SelectRoom(i int) {
	list, r := &w.Rooms, &w.Room
	if i == list.Active {
		return
	}
	r.Placement.Release()
	r.History.StrokeRecorded = false
	list.Entries[list.Active].Stored = Room{Layers: r.Layers, History: r.History, Dirty: r.Dirty}
	next := &list.Entries[i].Stored
	r.Layers, r.History, r.Dirty = next.Layers, next.History, next.Dirty
	*next = Room{}
	list.Active = i
	r.CancelSelectionMove()
	r.Selection, r.selectionBefore, r.selectionDragging = nil, nil, false
	r.Region = regionState{}
	r.hasInspected, r.MoveEntity, r.Env.Dragging = false, false, false
	r.SelectedEntity, r.Entities, r.Position = "", entityBrush{}, positionInput{}
	r.Redraw = true
}

func (w *Editor) CreateRoom() error {
	cfg, err := w.ReadConfig()
	if err != nil {
		return err
	}
	if len(w.Rooms.Entries) == 0 {
		return fmt.Errorf("create a primary map first")
	}
	n := w.RoomCount() + 1
	id := fmt.Sprintf("room%d", n)
	for slices.ContainsFunc(w.Rooms.Entries, func(r MapRoom) bool { return r.ID == id }) {
		n++
		id = fmt.Sprintf("room%d", n)
	}
	entries := append(slices.Clone(w.Rooms.Entries), MapRoom{ID: id, Created: true, Stored: Room{Layers: tilemap.NewLayers()}})
	if entries[0].ID == "" {
		entries[0].ID = "main"
	}
	// A room cannot be discarded independently after creation. Check the
	// complete candidate against the asset budget before switching to it.
	candidate := Editor{Rooms: RoomList{Entries: entries, Active: w.Rooms.Active}}
	candidate.Room.Layers = w.Room.Layers
	graphics, _ := w.Graphics()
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

func (w *Editor) SaveRooms(cfg *project.Config, graphics tile.Project) error {
	if w.RoomCount() > 1 {
		if err := bindRooms(cfg, w.Rooms.Entries); err != nil {
			return err
		}
		cfg.Rooms = nil
	}
	for i := range w.RoomCount() {
		l, err := w.RoomAt(i).Layers.WithTileIDs(graphics)
		if err != nil {
			return fmt.Errorf("room %q: %w", w.RoomID(i), err)
		}
		if i == 0 {
			cfg.Tilemap = &l.Visual
			if cfg.Environment != nil || hasLayerData(l.Environment) {
				cfg.Environment = l.Environment
			}
			if cfg.Scenery != nil || hasLayerData(l.Scenery) {
				cfg.Scenery = l.Scenery
			}
			cfg.Placements = l.Placements
		} else {
			cfg.Rooms = append(cfg.Rooms, rombuild.Room{ID: w.RoomID(i), Tilemap: l.Visual, Scenery: l.Scenery, Environment: l.Environment, Placements: l.Placements})
		}
	}
	return nil
}

func hasLayerData[T comparable](rows [][]T) bool {
	var zero T
	for _, row := range rows {
		for _, cell := range row {
			if cell != zero {
				return true
			}
		}
	}
	return false
}

func (w *Editor) RoomDropdown() ui.Dropdown {
	toolbar, _ := ui.LayoutWorkspaceToolbar(w.ContentBounds().Size())
	trigger := toolbar.Left(0)
	trigger.Max.X = trigger.Min.X + min(240, (toolbar.Bounds.Max.X-trigger.Min.X)/2-100)
	return ui.NewDropdown(trigger).WithRowLimit(9)
}

func (w *Editor) roomLabel(i int) string {
	id := w.RoomID(i)
	if w.RoomDirty(i) {
		return "* " + id
	}
	return id
}

func (w *Editor) roomMenu(screen *ebiten.Image, cursor image.Point, click bool) bool {
	if w.Room.Visual == nil || !Workspace.RegionEnabled("workspace_toolbar") {
		return false
	}
	menu, list := w.RoomDropdown(), &w.Rooms
	count := w.RoomCount() + 1
	rows := menu.VisibleRows(count)
	if screen != nil {
		theme.DrawDropdown(screen, w.Face.Source, menu, "Room · "+w.roomLabel(list.Active), list.Open)
		if list.Open {
			for i := range rows {
				index := list.first + i - 1
				label := "+ New room"
				if index >= 0 {
					label = w.roomLabel(index)
				}
				theme.DrawDropdownOption(screen, w.Face.Source, menu, i, label, index == list.Active)
			}
		}
		return false
	}
	if click && cursor.In(menu.Trigger()) {
		list.Open = !list.Open
		list.first = max(0, list.Active+2-rows)
		w.Room.PickerFilter.Open = false
		w.Room.SearchField.Blur()
		w.Palettes.Menu = 0
		w.PointerClaimed = true
		return true
	}
	if !list.Open {
		return false
	}
	wheel := w.Events.WheelY
	list.first = max(0, min(count-rows, list.first-int(wheel)))
	if click {
		list.Open = false
		w.PointerClaimed = true
		if row := menu.RowAt(cursor, rows); row >= 0 {
			if index := list.first + row - 1; index < 0 {
				if err := w.CreateRoom(); err != nil {
					w.Warn(err)
				}
			} else {
				w.SelectRoom(index)
			}
		}
	} else if w.Events.Pressed("cancel") || w.Events.Right.Clicked {
		list.Open = false
	}
	return true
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
		rooms.Entries = append(rooms.Entries, MapRoom{ID: extra.ID, Stored: Room{Layers: l}})
	}

	if cfg.Tilemap != nil {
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
	w.Room.SetPanel(w.Layout().Canvas)
	w.Room.SyncPicker(tiles)
	// A newly opened project starts with bank 0. Later group choices use their source palettes.
	w.Room.overridePalette = true
	w.Room.palette = 0
	w.Room.AlternatePalette = rooms.Entries[0].Stored.AlternatePalette
	w.Room.Layers = rooms.Entries[0].Stored.Layers
	w.Rooms.Entries[0].Stored = Room{}
}

func (w *Editor) MarkSaved() {
	for i := range w.RoomCount() {
		r := w.RoomAt(i)
		r.History.MarkSaved()
		r.History.StrokeRecorded = false
		r.Dirty = false
		if len(w.Rooms.Entries) > 0 {
			w.Rooms.Entries[i].Created = false
		}
	}
}
