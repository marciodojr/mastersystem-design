package smsengine

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

// Only the active room uses the workspace's rendering and input state.
type mapRoom struct {
	id      string
	stored  roomEditor
	created bool
}

type roomList struct {
	entries       []mapRoom
	active, first int
	open          bool
}

func (w *workspace) roomCount() int { return max(1, len(w.rooms.entries)) }

func (w *workspace) roomAt(i int) *roomEditor {
	if i == w.rooms.active {
		return &w.room
	}
	return &w.rooms.entries[i].stored
}

func (w *workspace) roomID(i int) string {
	if len(w.rooms.entries) > 0 && w.rooms.entries[i].id != "" {
		return w.rooms.entries[i].id
	}
	return "main"
}

func (w *workspace) roomDirty(i int) bool {
	return w.roomAt(i).dirty || len(w.rooms.entries) > 0 && w.rooms.entries[i].created
}

func (w *workspace) roomsDirty() bool {
	for i := range w.roomCount() {
		if w.roomDirty(i) {
			return true
		}
	}
	return false
}

func (w *workspace) selectRoom(i int) {
	list, r := &w.rooms, &w.room
	if i == list.active {
		return
	}
	r.placement.Release()
	r.history.strokeRecorded = false
	list.entries[list.active].stored = roomEditor{Layers: r.Layers, history: r.history, dirty: r.dirty}
	next := &list.entries[i].stored
	r.Layers, r.history, r.dirty = next.Layers, next.history, next.dirty
	*next = roomEditor{}
	list.active = i
	r.cancelSelectionMove()
	r.selection, r.selectionBefore, r.selectionDragging = nil, nil, false
	r.region = regionState{}
	r.hasInspected, r.moveEntity, r.env.dragging = false, false, false
	r.selectedEntity, r.entities, r.position = "", entityBrush{}, positionInput{}
	r.redraw = true
}

func (w *workspace) createRoom() error {
	cfg, err := w.project.readConfig()
	if err != nil {
		return err
	}
	if len(w.rooms.entries) == 0 {
		return fmt.Errorf("create a primary map first")
	}
	n := w.roomCount() + 1
	id := fmt.Sprintf("room%d", n)
	for slices.ContainsFunc(w.rooms.entries, func(r mapRoom) bool { return r.id == id }) {
		n++
		id = fmt.Sprintf("room%d", n)
	}
	entries := append(slices.Clone(w.rooms.entries), mapRoom{id: id, created: true, stored: roomEditor{Layers: tilemap.NewLayers()}})
	if entries[0].id == "" {
		entries[0].id = "main"
	}
	// A room cannot be discarded independently after creation. Check the
	// complete candidate against the asset budget before switching to it.
	candidate := workspace{rooms: roomList{entries: entries, active: w.rooms.active}}
	candidate.room.Layers = w.room.Layers
	graphics, _ := w.tiles.Snapshot()
	cfg.ActorLibrary = &w.actors.library
	palettes := w.palettes.catalog.Clone()
	cfg.Palettes = &palettes
	if err := cfg.SetGraphics(graphics); err != nil {
		return err
	}
	if err := candidate.saveRooms(&cfg, graphics); err != nil {
		return err
	}
	if err := cfg.ValidateWorkspace(); err != nil {
		return err
	}
	w.rooms.entries = entries
	w.selectRoom(len(entries) - 1)
	return nil
}

// Keep existing export names stable, including the primary map's legacy names.
func bindRooms(cfg *config, entries []mapRoom) error {
	cfg.RoomID = entries[0].id
	for i := range cfg.Assets {
		a := &cfg.Assets[i]
		switch a.Type {
		case "roomdata":
			return fmt.Errorf("split %s into environment and entities assets before adding rooms", a.Name)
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
				if a.Type == kind && a.Room == r.id {
					count++
				}
			}
			if count > 1 {
				return fmt.Errorf("room %q has multiple %s assets", r.id, kind)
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
				cfg.Assets = append(cfg.Assets, rombuild.Asset{Name: name, Path: path, Type: kind, Room: r.id})
				break
			}
		}
	}
	return nil
}

func (w *workspace) saveRooms(cfg *config, graphics tile.Project) error {
	if w.roomCount() > 1 {
		if err := bindRooms(cfg, w.rooms.entries); err != nil {
			return err
		}
		cfg.Rooms = nil
	}
	for i := range w.roomCount() {
		l, err := w.roomAt(i).Layers.WithTileIDs(graphics)
		if err != nil {
			return fmt.Errorf("room %q: %w", w.roomID(i), err)
		}
		if i == 0 {
			cfg.Tilemap = &l.Visual
			cfg.Environment, cfg.Scenery, cfg.Placements = l.Environment, l.Scenery, l.Placements
			cfg.Entities = nil
		} else {
			cfg.Rooms = append(cfg.Rooms, rombuild.Room{ID: w.roomID(i), Tilemap: l.Visual, Scenery: l.Scenery, Environment: l.Environment, Placements: l.Placements})
		}
	}
	return nil
}

func (w *workspace) roomDropdown() ui.Dropdown {
	toolbar, _ := ui.LayoutWorkspaceToolbar(w.contentBounds().Size())
	trigger := toolbar.Left(0)
	trigger.Max.X = trigger.Min.X + min(240, (toolbar.Bounds.Max.X-trigger.Min.X)/2-100)
	return ui.NewDropdown(trigger).WithRowLimit(9)
}

func (w *workspace) roomLabel(i int) string {
	id := w.roomID(i)
	if w.roomDirty(i) {
		return "* " + id
	}
	return id
}

func (w *workspace) roomMenu(screen *ebiten.Image, cursor image.Point, click bool) bool {
	if w.room.Visual == nil || !generatedMapWorkspace.regionEnabled("workspace_toolbar") {
		return false
	}
	menu, list := w.roomDropdown(), &w.rooms
	count := w.roomCount() + 1
	rows := menu.VisibleRows(count)
	if screen != nil {
		theme.DrawDropdown(screen, w.face.Source, menu, "Room · "+w.roomLabel(list.active), list.open)
		if list.open {
			for i := range rows {
				index := list.first + i - 1
				label := "+ New room"
				if index >= 0 {
					label = w.roomLabel(index)
				}
				theme.DrawDropdownOption(screen, w.face.Source, menu, i, label, index == list.active)
			}
		}
		return false
	}
	if click && cursor.In(menu.Trigger()) {
		list.open = !list.open
		list.first = max(0, list.active+2-rows)
		w.room.pickerFilter.Open = false
		w.room.searchField.Blur()
		w.palettes.menu = 0
		w.pointerClaimed = true
		return true
	}
	if !list.open {
		return false
	}
	_, wheel := ebiten.Wheel()
	list.first = max(0, min(count-rows, list.first-int(wheel)))
	if click {
		list.open = false
		w.pointerClaimed = true
		if row := menu.RowAt(cursor, rows); row >= 0 {
			if index := list.first + row - 1; index < 0 {
				if err := w.createRoom(); err != nil {
					w.warn(err)
				}
			} else {
				w.selectRoom(index)
			}
		}
	} else if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		list.open = false
	}
	return true
}
