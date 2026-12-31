package tidewatch

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func TestPierCheckpoint(t *testing.T) {
	root := filepath.Join(t.TempDir(), "Renamed course")
	if err := Setup(root); err != nil {
		t.Fatal(err)
	}
	if !IsCourse(root) {
		t.Fatal("missing course identity")
	}
	if err := Setup(root); !errors.Is(err, os.ErrExist) {
		t.Fatal("overwrote a course")
	}
	lesson := filepath.Join(root, "Practice 01")
	if err := Practice(lesson, 1); err != nil {
		t.Fatal(err)
	}
	if err := Practice(lesson, 0); !errors.Is(err, os.ErrExist) {
		t.Fatal("overwrote a checkpoint")
	}
	read := func(dir string) rombuild.Manifest {
		t.Helper()
		path := filepath.Join(dir, "smsengine.json")
		m, err := rombuild.ReadProject(path)
		if err != nil {
			t.Fatal(err)
		}
		if err = m.ValidateWorkspace(); err != nil {
			t.Fatal(err)
		}
		if _, err = rombuild.BuildWithUsage(path, filepath.Join(dir, "build", "game.sms")); err != nil {
			t.Fatal(err)
		}
		return m
	}
	starter := read(filepath.Join(root, "Practice"))
	m := read(lesson)
	for y, row := range starter.Environment {
		for x, c := range row {
			if x == 24 && y == 13 {
				c.Properties = tilemap.Solid
			}
			if x == 25 && y == 14 {
				c.Properties = 0
			}
			if c != m.Environment[y][x] {
				t.Fatalf("unexpected route cell %d,%d", x, y)
			}
		}
	}
	art, pair, err := m.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	if pair[0][3] != 0x35 {
		t.Fatal("missing dusk sky")
	}
	towers := filepath.Join(root, "Practice 02")
	if err := Practice(towers, 2); err != nil {
		t.Fatal(err)
	}
	next := read(towers)
	painted, inks, err := next.Graphics()
	if err != nil || inks != pair || !reflect.DeepEqual(next.Environment, m.Environment) {
		t.Fatal("tower checkpoint lost the pier edits", err)
	}
	// Lesson 2 draws the Mortar barrel and band on the top four tiles
	// of Towers and colors the center of the last star on Tide pool.
	want := slices.Clone(art.Tiles)
	for x := 9; x <= 11; x++ {
		want[319][3*8+x-8] = 7
		want[319][4*8+x-8] = 8
	}
	for x := 3; x <= 12; x++ {
		want[320+x/8][4*8+x%8] = 8
		if x >= 6 && x <= 9 {
			want[320+x/8][4*8+x%8] = 7
		}
	}
	for _, i := range []int{27, 28, 35, 36} {
		want[49][i] = 10
	}
	if !slices.Equal(painted.Tiles, want) {
		t.Fatal("unexpected changes to the tower or range marker")
	}
	walk := filepath.Join(root, "Practice 03")
	if err := Practice(walk, 3); err != nil {
		t.Fatal(err)
	}
	changed := read(walk)
	if !reflect.DeepEqual(changed.Environment, next.Environment) || !reflect.DeepEqual(changed.Tiles, next.Tiles) || !reflect.DeepEqual(changed.Placements, next.Placements) {
		t.Fatal("editing the walk changed the pier")
	}
	actors := changed.ActorLibrary
	if actors == nil || len(actors.Entities) != 1 || len(actors.Animations) != 2 || len(actors.Sprites) != 4 {
		t.Fatal("missing poses or animations")
	}
	for tick, want := range []int{61, 62, 61} {
		sprite, ok := actors.Graphic(actors.Entities[0], uint32(8*tick))
		if !ok || len(sprite.Parts) != 1 || sprite.Parts[0].Tile != want {
			t.Fatalf("unexpected pose at tick %d: %+v", 8*tick, sprite)
		}
	}
	badges := filepath.Join(root, "Practice 04")
	if err := Practice(badges, 4); err != nil {
		t.Fatal(err)
	}
	refit := read(badges)
	if refit.Cartridge != "sega-64k" || !reflect.DeepEqual(refit.Environment, changed.Environment) || !reflect.DeepEqual(refit.ActorLibrary, changed.ActorLibrary) {
		t.Fatal("upgrading lost the route or Skitter")
	}
	// Only the tail and glint on the arrow and the white edge of the
	// chisel should differ from the last saved sheet.
	want = slices.Clone(changed.Tiles.Tiles)
	for y := 2; y <= 4; y++ {
		want[338][y*8+1] = 8
		want[338][y*8+2] = 8
	}
	want[338][3*8+4] = 6
	for y := 1; y <= 4; y++ {
		want[339][y*8+6-y] = 6
	}
	if !slices.Equal(want, refit.Tiles.Tiles) {
		t.Fatal("unexpected badge edits")
	}
	market := filepath.Join(root, "Practice 05")
	if err := Practice(market, 5); err != nil {
		t.Fatal(err)
	}
	pack := read(market)
	if !reflect.DeepEqual(pack.Environment, refit.Environment) || !reflect.DeepEqual(pack.ActorLibrary, refit.ActorLibrary) {
		t.Fatal("packing changed the route or Skitter")
	}
	for i := 1; i <= 6; i++ {
		want[350][8*i+2], want[350][8*i+5] = 6, 6
	}
	for i := 1; i <= 6; i++ {
		want[350][8*2+i], want[350][8*5+i] = 7, 7
	}
	if !slices.Equal(want, pack.Tiles.Tiles) {
		t.Fatal("unexpected Market edits")
	}
	cast := sound.Effect{Name: "Net cast", Steps: []sound.Step{
		{Frames: 6, Updates: []sound.Update{{Channel: 3, Value: 4, Attenuation: 8}}},
		{Frames: 9, Updates: []sound.Update{{Channel: 3, Value: 6, Attenuation: 6}}},
		{Frames: 12, Updates: []sound.Update{{Channel: 3, Value: 6, Attenuation: 12}}},
	}}
	if pack.Sound == nil || len(pack.Sound.Effects) != 11 || !reflect.DeepEqual(pack.Sound.Effects[0], cast) || pack.Effects["Cast"] != cast.Name {
		t.Fatal("unexpected Net cast sound")
	}
	for _, key := range []string{"BeaconBell", "PadClick", "TowerBuilt", "WaveHorn", "TowerShot", "HeartLost", "WaveClear"} {
		if starter.Effects[key] == "" || pack.Effects[key] != starter.Effects[key] {
			t.Fatal("missing common sound", key)
		}
	}
	fleet := filepath.Join(root, "Practice 06")
	if err := Practice(fleet, 6); err != nil {
		t.Fatal(err)
	}
	final := read(fleet)
	if !reflect.DeepEqual(final.Environment, pack.Environment) || !reflect.DeepEqual(final.ActorLibrary, pack.ActorLibrary) ||
		!reflect.DeepEqual(final.Rooms, pack.Rooms) || !reflect.DeepEqual(final.Sound, pack.Sound) {
		t.Fatal("painting the fleet changed the course")
	}
	for _, i := range []int{5, 6, 7, 13, 14} {
		want[368][i] = 9
	}
	for _, i := range []int{25, 26, 27} {
		want[368][i] = 8
	}
	if !slices.Equal(want, final.Tiles.Tiles) {
		t.Fatal("unexpected pennant or sail")
	}
	if len(final.Rooms) != 3 || final.Rooms[0].Name != "Twin Locks" || final.Rooms[1].Name != "Storm Steps" || final.Rooms[2].Name != "Homecoming" {
		t.Fatal("missing campaign maps or rescue scene")
	}
	for i, name := range []string{"Claw", "Ink", "Shock"} {
		alarm := final.Sound.Effects[i+1]
		if final.Effects[name] != alarm.Name || len(alarm.Steps) < 2 {
			t.Fatal("missing boss cue", name)
		}
		for j := 0; j <= i; j++ {
			if reflect.DeepEqual(final.Sound.Effects[j].Steps, alarm.Steps) {
				t.Fatal("repeated boss cue", name)
			}
		}
	}
	lib := assetlibrary.Library{Dir: filepath.Join(root, "Course library")}
	if err = lib.PublishPalette("Dusk coast", pair[0]); err != nil {
		t.Fatal(err)
	}
	if err = lib.PublishTileSetWithPalettes("Pier lights", art.CopySetWithSheet(5), pair); err != nil {
		t.Fatal(err)
	}
	browse, err := lib.TileSets()
	if err != nil || len(browse) != 1 {
		t.Fatal(browse, err)
	}
	drawing, err := lib.LoadTileSet(browse[0])
	if err != nil {
		t.Fatal(err)
	}
	if len(drawing.Catalog.Sheets[0].Groups) != 3 || !slices.Equal(drawing.Tiles, art.Tiles[302:318]) {
		t.Fatal("changed sheet or groups")
	}
	imports, _, err := read(filepath.Join(root, "Imports")).Graphics()
	if err != nil {
		t.Fatal(err)
	}
	if err = imports.ImportSet("Pier lights", browse[0].ID, drawing); err != nil {
		t.Fatal(err)
	}
	drawing.Tiles[0][0] ^= 1
	again, err := lib.LoadTileSet(browse[0])
	if err != nil || !slices.Equal(again.Tiles, art.Tiles[302:318]) {
		t.Fatal("editing a copy changed the published patterns", err)
	}
	first, err := os.ReadFile(filepath.Join(root, "Practice", "build", "game.sms"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(filepath.Join(root, "Imports", "build", "game.sms"))
	if err != nil || !bytes.Equal(first, second) {
		t.Fatal("the two starting projects differ", err)
	}
}
