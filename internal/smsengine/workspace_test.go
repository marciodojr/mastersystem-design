package smsengine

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
	"github.com/marciodojr/mastersystem-design/internal/romkit/soundeditor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileeditor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func TestGeneratedShellActionsDispatch(t *testing.T) {
	project, err := createProject(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	w := &workspace{project: project, size: image.Pt(initialWidth, initialHeight), tab: logTab, room: roomEditor{dirty: true}}
	w.tiles, err = tileeditor.NewEmbedded(tile.NewProject(), nil, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	w.sound, err = soundeditor.NewEmbedded(sound.NewLibrary(), "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !w.click(actionRects(initialWidth)[0].Min) || w.latest.kind != ui.StatusError {
		t.Fatal("Save action did not route through the workspace save handler")
	}
	w.selectTab(playTab)
	previous := w.latest.text
	if !w.click(w.emulatorActionBounds(3).Min) {
		t.Fatal("Restart action was not handled")
	}
	if w.latest.text != previous {
		t.Fatal("disabled Restart changed the status")
	}
	w.selectTab(logTab)
	if !w.click(actionRects(initialWidth)[1].Min) || w.dialog != folderDialog {
		t.Fatal("Open folder action did not open the folder dialog")
	}
}

func TestWorkspaceBuildFailureKeepsPlayingROM(t *testing.T) {
	p, err := createProject(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	w := &workspace{project: p}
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
	path := filepath.Join(p.root, "cmd", "main.go")
	if err := os.WriteFile(path, []byte("invalid Go"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := w.build(true); err == nil {
		t.Fatal("invalid source built")
	}
	saved, err := os.ReadFile(p.output)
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

func TestProjectCreationPreservesExistingSource(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "main.go")
	const original = "existing source"
	if err := os.WriteFile(path, []byte(original), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := createProject(dir); err == nil {
		t.Fatal("created a project over existing source")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != original {
		t.Fatalf("existing source changed: %q, %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(dir, workspaceManifest)); !os.IsNotExist(err) {
		t.Fatalf("creation left an incomplete manifest: %v", err)
	}
}

func TestOpenWorkspaceCreatesAndReopensInCurrentDirectory(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	first, err := openWorkspace(".")
	if err != nil {
		t.Fatal(err)
	}
	second, err := openWorkspace(dir)
	if err != nil {
		t.Fatal(err)
	}
	if first != second || filepath.Base(first.manifest) != workspaceManifest {
		t.Fatalf("created workspace %v, reopened %v", first, second)
	}
}

func TestOpenWorkspaceCreatesInNamedFolder(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	const folder = "named folder"
	if _, err := openWorkspace(folder); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, folder, workspaceManifest)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, workspaceManifest)); !os.IsNotExist(err) {
		t.Fatalf("unexpected manifest in caller's directory: %v", err)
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
	cfg, err := w.project.readConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.Palettes.Assets[0].Colors[1] = 0x3f
	if err := w.project.saveConfig(cfg); err != nil {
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
	if len(names) != 3 || names[0].Name() != "build" || names[1].Name() != "cmd" || names[2].Name() != workspaceManifest {
		t.Fatalf("unexpected workspace layout: %v", names)
	}
}

func entityPoint(t *testing.T, w *workspace, l mapLayout, kind string) image.Point {
	t.Helper()
	for i, d := range w.entityChoices() {
		if d.Kind == kind {
			return l.entityOption(i).Min
		}
	}
	t.Fatalf("no %s definition", kind)
	return image.Point{}
}
func mapBrushPoint(t *testing.T, layout mapLayout, attribute mapBrushAttribute, value int) image.Point {
	t.Helper()
	for row, control := range generatedMapInspector.BrushAttributes {
		if control.Attribute == attribute {
			return layout.brushField(row, value).Min
		}
	}
	t.Fatalf("Brush attribute %v is missing", attribute)
	return image.Point{}
}

func TestWorkspaceRoomPaintSaveAndBuild(t *testing.T) {
	root := t.TempDir()
	example := filepath.Join("..", "..", "romkit", "examples", "gopickuproom")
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

	w.selectTab(mapTab)
	layout := w.mapLayout()
	at := func(row, column int) image.Point {
		return w.room.contentOrigin().Add(image.Pt(column*w.room.cellSize()+1, row*w.room.cellSize()+1))
	}
	click := func(point image.Point) { w.updateRoom(point, true, true) }
	click(generatedMapToolbar.controlBounds(layout.toolbar, "grid").Min)
	if !w.room.hideGrid || w.room.dirty {
		t.Fatal("hiding the map grid must only change viewport presentation")
	}
	click(generatedMapToolbar.controlBounds(layout.toolbar, "grid").Min)
	if w.room.hideGrid {
		t.Fatal("the grid should be visible after toggling it back on")
	}
	click(inspectorHeader(layout.visibility).Min)
	layout = w.mapLayout()
	for index := range panelCheckboxChildren(generatedMapInspector.Children) {
		click(layout.overlayOption(index).Min)
	}
	click(mapPriorityBounds(t, layout, false, false).Min)
	if w.room.dirty || w.room.tool != paintTiles {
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

	w.selectTab(mapTab)
	click(layout.picker.Min.Add(image.Pt(layout.pickerCell, 0)))
	click(layout.transformButton(3).Min)
	click(layout.transformButton(2).Min)
	click(layout.transformButton(0).Min)
	click(mapBrushPoint(t, layout, brushPriority, 1))
	click(mapBrushPoint(t, layout, brushPalette, 1))
	click(at(1, 1))
	painted := tilemap.Cell{Tile: 1, Transform: tilemap.FlipHorizontal, Palette: 1, Priority: true}

	click(mapToolPoint(t, layout, paintSolid))
	layout = w.mapLayout()
	click(at(1, 2))
	w.updateRoom(at(1, 3), false, true)
	w.updateRoom(at(1, 2), false, true)
	if w.room.Environment[1][2].Properties != tilemap.Solid || w.room.Environment[1][3].Properties != tilemap.Solid {
		t.Fatal("solid stroke did not toggle once per cell")
	}
	click(layout.toolButton("environment_brush", "inspect").Min)
	click(at(1, 3))
	click(layout.toolButton("cell_inspector", "clear").Min)
	if w.room.Environment[1][3].Properties != 0 {
		t.Fatal("inspect and clear did not remove the properties")
	}

	click(mapToolPoint(t, layout, placeSpawn))
	layout = w.mapLayout()
	click(entityPoint(t, w, layout, "pickup"))
	count := len(w.room.Placements)
	click(at(1, 2))
	if len(w.room.Placements) != count || w.room.Environment[1][2].Properties != tilemap.Solid {
		t.Fatal("attempting to place on a solid cell changed the map")
	}
	click(at(1, 1))
	graphics, _ := w.tiles.Snapshot()
	w.room.rightClick(at(1, 1), graphics)
	selected := w.room.selectedEntity
	w.room.moveEntity = true
	click(at(1, 2))
	if w.room.Placements[len(w.room.Placements)-1].Column != 1 || !w.room.moveEntity {
		t.Fatal("attempting to move to a solid cell changed the placement")
	}
	click(at(1, 3))
	moved := w.room.Placements[len(w.room.Placements)-1]
	if moved.ID != selected || moved.Column != 3 || moved.Row != 1 || moved.DefinitionID != "default-gem" {
		t.Fatalf("move should preserve instance and definition IDs: %+v", moved)
	}
	w.room.removeSelectedEntity()
	if len(w.room.Placements) != count || w.room.Visual[1][1] != painted {
		t.Fatal("removal changed the tile or an unrelated entity")
	}
	click(at(1, 1))
	click(entityPoint(t, w, layout, "player"))
	click(at(1, 1))
	w.selectTab(soundTab)
	w.selectTab(mapTab)
	if !w.room.dirty || w.room.Visual[1][1] != painted {
		t.Fatal("tab switching lost unsaved edits")
	}
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	if err := w.open(root); err != nil {
		t.Fatal(err)
	}
	if w.room.Visual[1][1] != painted || w.room.Environment[1][2].Properties != tilemap.Solid {
		t.Fatal("reopening lost visual or collision data")
	}
	var spawn, pickup bool
	for _, entity := range w.room.Placements {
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
	saved, err := os.ReadFile(w.project.output)
	if err != nil || w.play != playback || !bytes.Equal(w.playingROM, playing) || !bytes.Equal(saved, playing) {
		t.Fatalf("failed mapped build changed the active ROM, session or cartridge: %v", err)
	}
}

func TestRoomSwapRemapsUsedTiles(t *testing.T) {
	room := roomEditor{Layers: tilemap.NewLayers()}
	copy(room.Visual[0], []tilemap.Cell{{Tile: 1, Transform: tilemap.Rotate90}, {}, {Tile: 1}, {Tile: 2}})
	room.Scenery[0][1] = &tilemap.Cell{Tile: 2}
	want := []tilemap.Cell{{Tile: 2, Transform: tilemap.Rotate90}, {}, {Tile: 2}, {Tile: 1}}
	if !room.swap(1, 2) || !slices.Equal(room.Visual[0][:len(want)], want) || room.Scenery[0][1].Tile != 1 || !room.dirty {
		t.Fatalf("swap failed to preserve the artwork: %+v", room)
	}
	if room.swap(2, tilemap.PatternLimit) || !slices.Equal(room.Visual[0][:len(want)], want) {
		t.Fatal("swap moved a used tile beyond the supported background patterns")
	}
}

func TestLegacyPlacementsAcquireStableDefaultDefinitions(t *testing.T) {
	root := t.TempDir()
	example := filepath.Join("..", "..", "romkit", "examples", "gopickuproom")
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
	cfg, err := w.project.readConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.ActorLibrary = nil
	legacy := slices.Clone(cfg.Placements)
	for i := range cfg.Placements {
		cfg.Placements[i].DefinitionID = ""
	}
	if err := w.project.saveConfig(cfg); err != nil {
		t.Fatal(err)
	}

	for range 2 {
		if err := w.open(root); err != nil {
			t.Fatal(err)
		}
		if len(w.actors.library.Entities) != 2 || len(w.actors.library.Sprites) != 2 || len(w.room.Placements) != len(legacy) {
			t.Fatal("migration lost placements or duplicated default assets")
		}
		for index, placement := range w.room.Placements {
			want := legacy[index]
			want.DefinitionID = "default-gem"
			if want.Type == tilemap.Spawn {
				want.DefinitionID = "default-player"
			}
			if placement != want {
				t.Fatalf("migrated placement = %+v, want %+v", placement, want)
			}
		}
		if err := w.save(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestWorkspaceBuildDiagnosticsAndRecovery(t *testing.T) {
	root := t.TempDir()
	example := filepath.Join("..", "..", "romkit", "examples", "gopickuproom")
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
		w.selectTab(playTab)
		if w.play != nil && !w.play.Paused() {
			w.click(w.emulatorActionBounds(1).Min)
		}
		w.click(w.emulatorActionBounds(2).Min)
		if w.queuedBuild != buildAndPlayROM {
			t.Fatal("Build & Play unavailable while idle or paused")
		}
		w.buildStatusDrawn = true
		w.runQueuedBuild()
	}

	build()
	playing := w.play
	published := bytes.Clone(w.playingROM)
	if w.latest.level >= slog.LevelError || playing == nil {
		t.Fatalf("initial build failed: %s", w.latest.text)
	}
	var logText strings.Builder
	for _, line := range w.log {
		logText.WriteByte('\n')
		logText.WriteString(line.text)
	}
	_, measurement, found := strings.Cut(logText.String(), "Cartridge payload measured ")
	var code, assets, free, limit int
	n, err := fmt.Sscanf(measurement, "code_bytes=%d asset_bytes=%d free_bytes=%d capacity_bytes=%d",
		&code, &assets, &free, &limit)
	if !found || err != nil || n != 4 || code <= 0 || assets <= 0 || free <= 0 || code+assets+free != limit || limit != 0x7ff0 {
		t.Fatalf("invalid workspace usage %q: %v", measurement, err)
	}
	if !strings.Contains(w.latest.text, "[EMU] Emulator started region=NTSC") {
		t.Fatalf("missing playback status: %s", w.latest.text)
	}
	if padding := published[code+assets : limit]; !bytes.Equal(padding, bytes.Repeat([]byte{0xff}, free)) {
		t.Fatal("reported free space does not match the cartridge padding")
	}

	assertFailure := func(terms ...string) {
		t.Helper()
		build()
		if w.latest.level < slog.LevelError {
			t.Fatal("invalid build succeeded")
		}
		for _, term := range terms {
			if !strings.Contains(w.latest.text, term) {
				t.Fatalf("build diagnostic %q is missing %q", w.latest.text, term)
			}
		}
		saved, err := os.ReadFile(w.project.output)
		if err != nil || !bytes.Equal(saved, published) || w.play != playing || !bytes.Equal(w.playingROM, published) {
			t.Fatalf("failed build replaced the published ROM or play session: %v", err)
		}
	}

	config, err := w.project.readConfig()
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
		if err := os.WriteFile(w.project.manifest, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cell := &(*config.Tilemap)[0][2]
	originalCell := *cell
	cell.Tile = 999
	writeManifest()
	assertFailure("tilemap cell (0, 2)", "tile 999")
	*cell = originalCell

	graphics, _, err := config.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	graphics.EnsureCatalog()
	config.Tiles.Catalog = graphics.Catalog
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
	if w.latest.level >= slog.LevelError || w.play == playing || bytes.Equal(w.playingROM, published) ||
		!strings.Contains(w.latest.text, "[EMU] Emulator started") {
		t.Fatalf("Build & Play did not recover with the corrected project: %s", w.latest.text)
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
		i := slices.IndexFunc(emulatorToolbar.Items, func(item toolbarItemConfig) bool { return item.Action == action })
		if i < 0 {
			t.Fatalf("missing %s", action)
		}
		return i
	}
	click := func(action string) {
		w.selectTab(playTab)
		w.click(w.emulatorBounds()[index(action)].Min)
	}
	playItem := &emulatorToolbar.Items[index("emulator.play")]
	original := playItem.Reset
	defer func() { playItem.Reset = original }()
	playItem.Reset = false
	build := func() {
		click("project.build")
		w.buildStatusDrawn = true
		w.runQueuedBuild()
	}
	toggle := func() { click("emulator.play") }
	checkControls := func(playing bool) {
		t.Helper()
		control, _ := w.emulatorControl(*playItem)
		buildPlay, buildEnabled := w.emulatorControl(emulatorToolbar.Items[index("project.build_and_play")])
		_, restartEnabled := w.emulatorControl(emulatorToolbar.Items[index("emulator.restart")])
		if buildPlay.Variant != "secondary" || buildEnabled == playing || restartEnabled != playing {
			t.Fatalf("playing=%t: Build & Play %s enabled=%t, Restart enabled=%t", playing, buildPlay.Variant, buildEnabled, restartEnabled)
		}
		if playing && (control.Label != "Pause" || control.Icon != "Pause") || !playing && control != *playItem {
			t.Fatalf("playing=%t: unexpected toggle %+v", playing, control)
		}
	}
	checkControls(false)
	click("emulator.restart")
	if w.latest.level >= slog.LevelError {
		t.Fatal("disabled Restart dispatched before Play")
	}

	toggle()
	if w.play != nil || !strings.Contains(w.latest.text, "build a ROM first") {
		t.Fatalf("Play before Build should explain how to start: %s", w.latest.text)
	}
	build()
	if w.play != nil || w.latest.level >= slog.LevelError {
		t.Fatalf("Build should succeed without opening playback: %s", w.latest.text)
	}
	toggle()
	if w.tab != playTab || w.play == nil {
		t.Fatalf("Play did not boot the published ROM: %s", w.latest.text)
	}
	first := w.play
	firstROM := bytes.Clone(w.playingROM)
	checkControls(true)
	click("project.build_and_play")
	if w.queuedBuild != noBuild {
		t.Fatal("disabled Build & Play queued a build")
	}
	toggle()
	checkControls(false)
	click("emulator.restart")
	w.selectTab(tilesTab)
	w.selectTab(playTab)
	if w.play != first || !w.play.Paused() {
		t.Fatal("manual pause lost on Restart or tab switch")
	}
	if err := w.play.Update(true); err != nil {
		t.Fatal(err)
	}
	checkControls(false)
	toggle()
	if w.tab != playTab || w.play != first || w.play.Paused() {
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
	published, err := os.ReadFile(w.project.output)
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
	w.buildStatusDrawn = true
	w.runQueuedBuild()
	if w.play == second || w.play == nil || w.tab != playTab {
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
	p, err := createProject(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := p.readConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.Cartridge = "sega-64k"
	if err := p.saveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.root, "cmd", "main.go"), []byte("package main\nfunc main() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	w := &workspace{project: p}
	t.Cleanup(func() {
		if err := w.finish(nil); err != nil {
			t.Error(err)
		}
	})
	if err := w.build(true); err != nil {
		t.Fatal(err)
	}
	if len(w.playingROM) != 65536 {
		t.Fatalf("loaded %d bytes", len(w.playingROM))
	}
}
