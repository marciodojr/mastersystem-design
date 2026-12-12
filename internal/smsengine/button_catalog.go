package smsengine

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
	"github.com/marciodojr/mastersystem-design/internal/romkit/soundeditor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileeditor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

// ButtonCatalog samples production chrome using in-memory example data. It
// must be called from Draw, where Ebitengine can render the sample images.
func ButtonCatalog() ([]ui.ButtonGroup, error) {
	w, err := newWorkspace()
	if err != nil {
		return nil, err
	}
	graphics := tile.NewProject()
	graphics.Tiles = append(graphics.Tiles, tile.Tile{}, tile.Tile{}, tile.Tile{})
	w.tiles, err = tileeditor.NewEmbedded(graphics, nil, "", nil)
	if err != nil {
		return nil, err
	}
	w.sound, err = soundeditor.NewEmbedded(sound.NewLibrary(), "", "", nil)
	if err != nil {
		return nil, err
	}
	w.actors = actorEditor{library: actor.Defaults(len(graphics.Tiles)), zoom: 4, part: -1, snap: true}
	w.actors.library.Animations = []actor.Animation{
		{ID: "sample-animation", Name: "Sample animation", Frames: []actor.Frame{{Sprite: w.actors.library.Sprites[0].ID, Ticks: 8}}},
	}
	w.actors.library.Entities[0].Animation = "sample-animation"
	w.room = roomEditor{tileCount: len(graphics.Tiles), roomViewport: roomViewport{zoom: generatedMapWorkspace.DefaultZoom}}
	w.room.syncPicker(graphics)
	w.Layout(1100, 820)

	screen := ebiten.NewImage(w.size.X, w.size.Y)
	defer screen.Dispose()
	size := w.contentBounds().Size()
	content := ebiten.NewImage(size.X, size.Y)
	defer content.Dispose()
	var groups []ui.ButtonGroup
	add := func(name string, draw func()) {
		screen.Fill(theme.Background)
		content.Fill(theme.Background)
		groups = append(groups, ui.ButtonGroup{Name: name, Samples: ui.CaptureButtons(draw)})
	}
	add("Application", func() { w.drawShell(screen) })
	w.tab = playTab
	add("Emulator actions", func() { w.drawWorkspaceToolbar(screen) })
	w.tab = tilesTab
	groups = append(groups, w.tiles.ButtonCatalog(content)...)
	add("Map · Create", func() { w.drawRoom(content) })
	w.room.Layers = tilemap.NewLayers()
	for _, section := range []struct {
		name string
		tool roomTool
	}{
		{"Map · Visual", paintTiles},
		{"Map · Environment", paintSolid},
		{"Map · Entities", placeSpawn},
		{"Map · Select", selectCells},
	} {
		w.room.tool = section.tool
		add(section.name, func() { w.drawRoom(content) })
	}
	for _, preview := range []*ebiten.Image{w.room.preview, w.room.picker, w.room.brush, w.room.gameplayPreview} {
		if preview != nil {
			preview.Dispose()
		}
	}
	w.tab = spritesTab
	add(generatedSpriteView.Title, func() { w.drawActors(content) })
	w.actors.animationMode = true
	add(generatedAnimationView.Title, func() { w.drawActors(content) })
	w.tab = entitiesTab
	add(generatedEntityView.Title, func() { w.drawActors(content) })
	w.actors.entity = 1
	add(generatedEntityView.Title+" · Pickup", func() { w.drawActors(content) })
	groups = append(groups, w.sound.ButtonCatalog()...)
	w.tab = playTab
	add("Emulator", func() {
		w.drawWorkspaceToolbar(screen)
		w.drawWorkspaceHistory(screen)
	})
	w.tab = logTab
	add("Log", func() {
		w.drawWorkspaceToolbar(screen)
		w.drawWorkspaceHistory(screen)
		w.drawLogFilter(screen)
	})
	add("Workspace dialogs", func() {
		w.showDialog(folderDialog)
		w.drawDialog(screen)
		w.dialog = replaceDialog
		w.drawDialog(screen)
		w.dialog = closeDialog
		w.drawDialog(screen)
	})
	return groups, nil
}
