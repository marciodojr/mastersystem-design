package editor

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	mapeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/project"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	soundeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/sound"
	tileeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/tiles"
)

func TestGeneratedShellActionsDispatch(t *testing.T) {
	project, err := project.Create(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	w := &workspace{}
	w.project = project
	w.Size = image.Pt(initialWidth, initialHeight)
	w.Tab = shell.LogTab
	w.Map.Room = mapeditor.Room{Dirty: true}
	w.bindEditors()
	w.tiles, err = tileeditor.NewEmbedded(tile.NewProject(), nil, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	w.sound, err = soundeditor.NewEmbedded(sound.NewLibrary(), "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !w.click(shell.ActionRects(initialWidth)[0].Min) || w.Logs.Latest.Kind != ui.StatusError {
		t.Fatal("Save action did not route through the workspace save handler")
	}
	w.selectTab(shell.PlayTab)
	previous := w.Logs.Latest.Text
	if !w.click(w.EmulatorActionBounds(3).Min) {
		t.Fatal("Restart action was not handled")
	}
	if w.Logs.Latest.Text != previous {
		t.Fatal("disabled Restart changed the status")
	}
	w.selectTab(shell.LogTab)
	t.Setenv("PATH", t.TempDir()) // Exercise the built-in folder browser on every host.
	if !w.click(shell.ActionRects(initialWidth)[1].Min) || w.folderBrowser == nil {
		t.Fatal("Open folder action did not open the folder browser")
	}
}

func TestWorkspaceBuildFailureKeepsPlayingROM(t *testing.T) {
	p, err := project.Create(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	w := &workspace{}
	w.project = p
	w.bindEditors()
	if err := w.build(true); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := w.finish(nil); err != nil {
			t.Error(err)
		}
	})
	first := w.play
	image := bytes.Clone(w.playingROM)
	path := filepath.Join(p.Root, "cmd", "main.go")
	if err := os.WriteFile(path, []byte("invalid Go"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := w.build(true); err == nil {
		t.Fatal("invalid source built")
	}
	saved, err := os.ReadFile(p.Output)
	if err != nil || !bytes.Equal(saved, image) || w.play != first || !bytes.Equal(w.playingROM, image) {
		t.Fatalf("failed build replaced the last working session or output: %v", err)
	}
	if err := os.WriteFile(path, []byte("package main\nfunc main() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := w.build(false); err != nil {
		t.Fatal(err)
	}
	if w.play != first || !bytes.Equal(w.playingROM, image) {
		t.Fatal("Build interrupted playback")
	}
	if err := w.restart(); err != nil {
		t.Fatal(err)
	}
	if w.play == first || !bytes.Equal(w.playingROM, image) {
		t.Fatal("Restart did not reset the currently playing image")
	}
	if err := w.build(true); err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(w.playingROM, image) {
		t.Fatal("the repaired ROM did not replace the previous image")
	}
}

func TestWorkspaceBuildUsesSavedEmbeddedAssets(t *testing.T) {
	dir := t.TempDir()
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.open(dir); err != nil {
		t.Fatal(err)
	}
	if w.tiles == nil || w.sound == nil {
		t.Fatal("workspace did not load both editors")
	}
	cfg, err := w.project.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.Palettes.Assets[0].Colors[1] = 0x3f
	if err := w.project.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if err := w.build(false); err != nil {
		t.Fatal(err)
	}
	palette, err := os.ReadFile(filepath.Join(dir, "build", "assets", "palette.bin"))
	if err != nil || len(palette) != 16 || palette[1] != 0x3f {
		t.Fatalf("generated palette = %v: %v", palette, err)
	}
	names, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 3 || names[0].Name() != "build" || names[1].Name() != "cmd" || names[2].Name() != project.ManifestName {
		t.Fatalf("unexpected workspace layout: %v", names)
	}
}

func entityPoint(t *testing.T, w *workspace, l mapeditor.Layout, kind string) image.Point {
	t.Helper()
	for i, d := range w.Map.EntityChoices() {
		if d.Kind == kind {
			return l.EntityOption(i).Min
		}
	}
	t.Fatalf("no %s definition", kind)
	return image.Point{}
}

func mapBrushPoint(t *testing.T, layout mapeditor.Layout, attribute mapeditor.MapBrushAttribute, value int) image.Point {
	t.Helper()
	for row, control := range mapeditor.Inspector.BrushAttributes {
		if control.Attribute == attribute {
			return layout.BrushField(row, value).Min
		}
	}
	t.Fatalf("Brush attribute %v is missing", attribute)
	return image.Point{}
}

func TestWorkspaceRoomPaintSaveAndBuild(t *testing.T) {
	root := t.TempDir()
	example := filepath.Join("..", "..", "..", "..", "romkit", "examples", "gopickuproom")
	if err := os.CopyFS(root, os.DirFS(example)); err != nil {
		t.Fatal(err)
	}
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.open(root); err != nil {
		t.Fatal(err)
	}
	if err := w.build(true); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := w.finish(nil); err != nil {
			t.Error(err)
		}
	})
	initial := bytes.Clone(w.playingROM)

	w.selectTab(shell.MapTab)
	layout := w.Map.Layout()
	at := func(row, column int) image.Point {
		return w.Map.Room.ContentOrigin().Add(image.Pt(column*w.Map.Room.CellSize()+1, row*w.Map.Room.CellSize()+1))
	}
	click := func(point image.Point) { w.Map.UpdateRoom(point, true, true) }
	click(mapeditor.Toolbar.ControlBounds(layout.Toolbar, "grid").Min)
	if !w.Map.Room.HideGrid || w.Map.Room.Dirty {
		t.Fatal("hiding the map grid must only change viewport presentation")
	}
	click(mapeditor.Toolbar.ControlBounds(layout.Toolbar, "grid").Min)
	if w.Map.Room.HideGrid {
		t.Fatal("the grid should be visible after toggling it back on")
	}
	click(mapeditor.InspectorHeader(layout.Visibility).Min)
	layout = w.Map.Layout()
	for index := range mapeditor.PanelCheckboxChildren(mapeditor.Inspector.Children) {
		click(layout.OverlayOption(index).Min)
	}
	click(mapPriorityBounds(t, layout, false, false).Min)
	if w.Map.Room.Dirty || w.Map.Room.Tool != mapeditor.PaintTiles {
		t.Fatal("visibility changed the active tool or workspace data")
	}
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if err := w.build(true); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(w.playingROM, initial) {
		t.Fatal("visibility settings changed the ROM")
	}

	w.selectTab(shell.MapTab)
	w.Map.Room.Search = "Gold coin"
	w.Map.Room.FilterPicker()
	click(layout.Picker.Min)
	click(layout.TransformButton(3).Min)
	click(layout.TransformButton(2).Min)
	click(layout.TransformButton(0).Min)
	click(mapBrushPoint(t, layout, mapeditor.BrushPriority, 1))
	click(mapBrushPoint(t, layout, mapeditor.BrushPalette, 1))
	click(at(1, 1))
	painted := tilemap.Cell{Tile: 1, Transform: tilemap.FlipHorizontal, Palette: 1, Priority: true}

	click(mapToolPoint(t, layout, mapeditor.PaintSolid))
	layout = w.Map.Layout()
	click(at(1, 2))
	w.Map.UpdateRoom(at(1, 3), false, true)
	w.Map.UpdateRoom(at(1, 2), false, true)
	if w.Map.Room.Environment[1][2].Properties != tilemap.Solid || w.Map.Room.Environment[1][3].Properties != tilemap.Solid {
		t.Fatal("solid stroke did not toggle once per cell")
	}
	click(layout.ToolButton("environment_brush", "inspect").Min)
	click(at(1, 3))
	click(layout.ToolButton("cell_inspector", "clear").Min)
	if w.Map.Room.Environment[1][3].Properties != 0 {
		t.Fatal("inspect and clear did not remove the properties")
	}

	click(mapToolPoint(t, layout, mapeditor.PlaceSpawn))
	layout = w.Map.Layout()
	click(entityPoint(t, w, layout, "pickup"))
	count := len(w.Map.Room.Placements)
	click(at(1, 2))
	if len(w.Map.Room.Placements) != count || w.Map.Room.Environment[1][2].Properties != tilemap.Solid {
		t.Fatal("attempting to place on a solid cell changed the map")
	}
	click(at(1, 1))
	graphics, _ := w.tiles.Snapshot()
	w.Map.Room.RightClick(at(1, 1), graphics)
	selected := w.Map.Room.SelectedEntity
	w.Map.Room.MoveEntity = true
	click(at(1, 2))
	if w.Map.Room.Placements[len(w.Map.Room.Placements)-1].Column != 1 || !w.Map.Room.MoveEntity {
		t.Fatal("attempting to move to a solid cell changed the placement")
	}
	click(at(1, 3))
	moved := w.Map.Room.Placements[len(w.Map.Room.Placements)-1]
	if moved.ID != selected || moved.Column != 3 || moved.Row != 1 || moved.DefinitionID != "default-gem" {
		t.Fatalf("move should preserve instance and definition IDs: %+v", moved)
	}
	w.Map.Room.RemoveSelectedEntity()
	if len(w.Map.Room.Placements) != count || w.Map.Room.Visual[1][1] != painted {
		t.Fatal("removal changed the tile or an unrelated entity")
	}
	click(at(1, 1))
	click(entityPoint(t, w, layout, "player"))
	click(at(1, 1))
	w.selectTab(shell.SoundTab)
	w.selectTab(shell.MapTab)
	if !w.Map.Room.Dirty || w.Map.Room.Visual[1][1] != painted {
		t.Fatal("tab switching lost unsaved edits")
	}
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if err := w.open(root); err != nil {
		t.Fatal(err)
	}
	if w.Map.Room.Visual[1][1] != painted || w.Map.Room.Environment[1][2].Properties != tilemap.Solid {
		t.Fatal("reopening lost visual or collision data")
	}
	var spawn, pickup bool
	for _, entity := range w.Map.Room.Placements {
		if entity.Row == 1 && entity.Column == 1 {
			spawn = spawn || entity.Type == tilemap.Spawn
			pickup = pickup || entity.Type == tilemap.Pickup
		}
	}
	if !spawn || !pickup {
		t.Fatal("reopening lost the two co-located entities")
	}
	if err := w.build(true); err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(initial, w.playingROM) {
		t.Fatal("the saved edits did not change the loaded ROM")
	}
	nameTable, err := os.ReadFile(filepath.Join(root, "build", "assets", "room.bin"))
	if err != nil || len(nameTable) != tilemap.Size || binary.LittleEndian.Uint16(nameTable[(tilemap.Columns+1)*2:]) != 0x1a01 {
		t.Fatalf("name table did not contain the painted cell: %v", err)
	}
	playing := bytes.Clone(w.playingROM)
	playback := w.play
	source := filepath.Join(root, "cmd", "main.go")
	if err := os.WriteFile(source, []byte("invalid Go"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := w.build(true); err == nil {
		t.Fatal("invalid source built")
	}
	saved, err := os.ReadFile(w.project.Output)
	if err != nil || w.play != playback || !bytes.Equal(w.playingROM, playing) || !bytes.Equal(saved, playing) {
		t.Fatalf("failed mapped build changed the active ROM, session or cartridge: %v", err)
	}
}

func TestWorkspaceBuildDiagnosticsAndRecovery(t *testing.T) {
	root := t.TempDir()
	example := filepath.Join("..", "..", "..", "..", "romkit", "examples", "gopickuproom")
	if err := os.CopyFS(root, os.DirFS(example)); err != nil {
		t.Fatal(err)
	}
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.open(root); err != nil {
		t.Fatal(err)
	}
	defer w.finish(nil)
	build := func() {
		w.selectTab(shell.PlayTab)
		if w.play != nil && !w.play.Paused() {
			w.click(w.EmulatorActionBounds(1).Min)
		}
		w.click(w.EmulatorActionBounds(2).Min)
		if w.QueuedBuild != shell.BuildAndPlayROM {
			t.Fatal("Build & Play unavailable while idle or paused")
		}
		w.BuildStatusDrawn = true
		w.runQueuedBuild()
	}

	build()
	playing := w.play
	published := bytes.Clone(w.playingROM)
	if w.Logs.Latest.Level >= slog.LevelError || playing == nil {
		t.Fatalf("initial build failed: %s", w.Logs.Latest.Text)
	}
	var logText strings.Builder
	for _, line := range w.Logs.Lines {
		logText.WriteByte('\n')
		logText.WriteString(line.Text)
	}
	_, measurement, found := strings.Cut(logText.String(), "Cartridge payload measured ")
	var code, assets, free, limit int
	n, err := fmt.Sscanf(measurement, "code_bytes=%d asset_bytes=%d free_bytes=%d capacity_bytes=%d",
		&code, &assets, &free, &limit)
	if !found || err != nil || n != 4 || code <= 0 || assets <= 0 || free <= 0 || code+assets+free != limit || limit != 0x7ff0 {
		t.Fatalf("invalid workspace usage %q: %v", measurement, err)
	}
	if !strings.Contains(w.Logs.Latest.Text, "[EMU] Emulator started region=NTSC") {
		t.Fatalf("missing playback status: %s", w.Logs.Latest.Text)
	}
	if padding := published[code+assets : limit]; !bytes.Equal(padding, bytes.Repeat([]byte{0xff}, free)) {
		t.Fatal("reported free space does not match the cartridge padding")
	}

	assertFailure := func(terms ...string) {
		t.Helper()
		build()
		if w.Logs.Latest.Level < slog.LevelError {
			t.Fatal("invalid build succeeded")
		}
		for _, term := range terms {
			if !strings.Contains(w.Logs.Latest.Text, term) {
				t.Fatalf("build diagnostic %q is missing %q", w.Logs.Latest.Text, term)
			}
		}
		saved, err := os.ReadFile(w.project.Output)
		if err != nil || !bytes.Equal(saved, published) || w.play != playing || !bytes.Equal(w.playingROM, published) {
			t.Fatalf("failed build replaced the published ROM or play session: %v", err)
		}
	}

	config, err := w.project.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	// Simulate an external manifest edit, bypassing the workspace's save validation.
	writeManifest := func() {
		t.Helper()
		data, err := json.Marshal(config)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(w.project.Manifest, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cell := &(*config.Tilemap)[0][2]
	originalCell := *cell
	cell.TileID = 999
	writeManifest()
	assertFailure("tilemap cell (0, 2)", "unknown tile ID 999")
	*cell = originalCell

	effect := config.Effects["Chime"]
	config.Effects["Chime"] = "MissingPickupEffect"
	writeManifest()
	assertFailure("Chime", "MissingPickupEffect")
	config.Effects["Chime"] = effect
	writeManifest()

	source := filepath.Join(root, "cmd", "main.go")
	writeSource := func(body string) {
		t.Helper()
		if err := os.WriteFile(source, []byte("package main\nimport \"github.com/marciodojr/mastersystem-design/romkit/sms\"\nfunc main() {\n"+body+"}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeSource("sms.UploadTilemap(MissingRoom)\n")
	assertFailure("main.go", "undefined: MissingRoom")
	writeSource(strings.Repeat("sms.FillScreen(0)\n", 5000))
	assertFailure("ROM payload exceeds cartridge capacity by", "code", "assets", "32752 bytes available")

	writeSource("sms.FillScreen(21)\n")
	build()
	if w.Logs.Latest.Level >= slog.LevelError || w.play == playing || bytes.Equal(w.playingROM, published) ||
		!strings.Contains(w.Logs.Latest.Text, "[EMU] Emulator started") {
		t.Fatalf("Build & Play did not recover with the corrected project: %s", w.Logs.Latest.Text)
	}
}

func TestWorkspaceBuildThenPlayUsesPublishedROM(t *testing.T) {
	root := t.TempDir()
	w, err := newWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.open(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := w.finish(nil); err != nil {
			t.Error(err)
		}
	})
	index := func(action string) int {
		t.Helper()
		i := slices.IndexFunc(shell.EmulatorToolbar.Items, func(item shell.ToolbarItem) bool { return item.Action == action })
		if i < 0 {
			t.Fatalf("missing %s", action)
		}
		return i
	}
	click := func(action string) {
		w.selectTab(shell.PlayTab)
		w.click(w.EmulatorBounds()[index(action)].Min)
	}
	playItem := &shell.EmulatorToolbar.Items[index("emulator.play")]
	original := playItem.Reset
	defer func() { playItem.Reset = original }()
	playItem.Reset = false
	build := func() {
		click("project.build")
		w.BuildStatusDrawn = true
		w.runQueuedBuild()
	}
	toggle := func() { click("emulator.play") }
	checkControls := func(playing bool) {
		t.Helper()
		control, _ := w.EmulatorControl(*playItem)
		buildPlay, buildEnabled := w.EmulatorControl(shell.EmulatorToolbar.Items[index("project.build_and_play")])
		_, restartEnabled := w.EmulatorControl(shell.EmulatorToolbar.Items[index("emulator.restart")])
		if buildPlay.Variant != "secondary" || buildEnabled == playing || restartEnabled != playing {
			t.Fatalf("playing=%t: Build & Play %s enabled=%t, Restart enabled=%t", playing, buildPlay.Variant, buildEnabled, restartEnabled)
		}
		if playing && (control.Label != "Pause" || control.Icon != "Pause") || !playing && control != *playItem {
			t.Fatalf("playing=%t: unexpected toggle %+v", playing, control)
		}
	}
	checkControls(false)
	click("emulator.restart")
	if w.Logs.Latest.Level >= slog.LevelError {
		t.Fatal("disabled Restart dispatched before Play")
	}

	toggle()
	if w.play != nil || !strings.Contains(w.Logs.Latest.Text, "build a ROM first") {
		t.Fatalf("Play before Build should explain how to start: %s", w.Logs.Latest.Text)
	}
	build()
	if w.play != nil || w.Logs.Latest.Level >= slog.LevelError {
		t.Fatalf("Build should succeed without opening playback: %s", w.Logs.Latest.Text)
	}
	toggle()
	if w.Tab != shell.PlayTab || w.play == nil {
		t.Fatalf("Play did not boot the published ROM: %s", w.Logs.Latest.Text)
	}
	first := w.play
	firstROM := bytes.Clone(w.playingROM)
	checkControls(true)
	click("project.build_and_play")
	if w.QueuedBuild != shell.NoBuild {
		t.Fatal("disabled Build & Play queued a build")
	}
	toggle()
	checkControls(false)
	click("emulator.restart")
	w.selectTab(shell.TilesTab)
	w.selectTab(shell.PlayTab)
	if w.play != first || !w.play.Paused() {
		t.Fatal("manual pause lost on Restart or tab switch")
	}
	if err := w.play.Update(true); err != nil {
		t.Fatal(err)
	}
	checkControls(false)
	toggle()
	if w.Tab != shell.PlayTab || w.play != first || w.play.Paused() {
		t.Fatal("Play reset the unchanged ROM instead of resuming")
	}

	source := filepath.Join(root, "cmd", "main.go")
	if err := os.WriteFile(source, []byte("package main\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	build()
	if w.play != first {
		t.Fatal("Build interrupted the existing playback")
	}
	toggle() // Pause the old image.
	toggle() // Load the new build.
	published, err := os.ReadFile(w.project.Output)
	if err != nil || w.play == first || bytes.Equal(firstROM, w.playingROM) || !bytes.Equal(published, w.playingROM) {
		t.Fatalf("Play did not load the most recently built ROM: %v", err)
	}
	second := w.play
	click("emulator.restart")
	if w.play == second || w.play == nil {
		t.Fatal("Restart did not reset the running session")
	}
	checkControls(true)
	second = w.play
	toggle()
	click("project.build_and_play")
	w.BuildStatusDrawn = true
	w.runQueuedBuild()
	if w.play == second || w.play == nil || w.Tab != shell.PlayTab {
		t.Fatal("Build & Play did not launch a new session")
	}

	// A configured reset starts a new session even for an unchanged ROM.
	current := w.play
	toggle()
	playItem.Reset = true
	toggle()
	if w.play == nil || w.play == current {
		t.Fatal("Play ignored parameters.reset")
	}
}

func TestWorkspaceBankedBuild(t *testing.T) {
	p, err := project.Create(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := p.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.Root, "cmd", "main.go"), []byte("package main\nfunc main() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, kib := range []int{64, 128, 256, 512, 1024} {
		t.Run(fmt.Sprintf("%dKiB", kib), func(t *testing.T) {
			cfg.Cartridge = fmt.Sprintf("sega-%dk", kib)
			if err := p.SaveConfig(cfg); err != nil {
				t.Fatal(err)
			}
			w := &workspace{}
			w.project = p
			w.bindEditors()
			t.Cleanup(func() {
				if err := w.finish(nil); err != nil {
					t.Error(err)
				}
			})
			if err := w.build(true); err != nil {
				t.Fatal(err)
			}
			if len(w.playingROM) != kib*1024 {
				t.Fatalf("loaded %d bytes", len(w.playingROM))
			}
		})
	}
}
