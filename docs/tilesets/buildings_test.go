package tilesets_test

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/project"
	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

func indoors(edit mapEdit) mapEdit {
	edit.interior = true
	return edit
}

func TestMansion(t *testing.T) {
	verifyPair(t, building(t, "mansion-drive", "mansion-hall"), "drive", "hall", 16, 135, 226,
		terrainStamp("Stone wall", 4, 4, 6), terrainStamp("Stone wall", 6, 4, 6), terrainStamp("Stone wall", 8, 4, 6),
		objectStamp("Gatepost", 18, 2), objectStamp("Topiary", 18, 6),
		indoors(terrainStamp("Walnut panels", 4, 4)), indoors(objectStamp("Count", 4, 0)))
}

func TestAsylum(t *testing.T) {
	verifyPair(t, building(t, "asylum-courtyard", "asylum-reception"), "courtyard", "reception", 16, 106, 214,
		terrainStamp("Brick wall", 2, 2, 4), terrainStamp("Brick wall", 4, 2, 4), terrainStamp("Brick wall", 6, 2, 4), terrainStamp("Brick wall", 8, 2, 4),
		terrainStamp("Courtyard paving", 12, 2, 4, 6), terrainStamp("Courtyard paving", 14, 2, 4, 6), objectStamp("Bench", 12, 6),
		indoors(terrainStamp("Corridor wall", 4, 4, 6, 8)), indoors(objectStamp("Ward A", 4, 0)))
}

func TestSkyscraper(t *testing.T) {
	verifyPair(t, building(t, "tower-plaza", "tower-lobby"), "plaza", "lobby", 16, 97, 215,
		terrainStamp("Glass wall", 4, 0), terrainStamp("Glass wall", 8, 0),
		terrainStamp("Paving", 16, 2, 4), terrainStamp("Paving", 18, 2, 4), terrainStamp("Paving", 20, 2, 4), terrainStamp("Paving", 22, 2, 4),
		objectStamp("Streetlight", 16, 4),
		indoors(terrainStamp("Lobby wall", 4, 2, 4, 6)), indoors(objectStamp("Elevator doors", 4, 4)),
		indoors(terrainStamp("Marble floor", 16, 2, 4, 6)), indoors(terrainStamp("Marble floor", 18, 2, 4, 6)),
		indoors(objectStamp("Turnstile", 16, 4)))
}

func building(t *testing.T, id, companion string) sheetRecord {
	t.Helper()
	record := loadSheet(t, id, companion, 16)
	if record.Interior != "interior.png" || len(record.Groups) == 0 {
		t.Fatal("missing interior or doorway")
	}
	door := record.Groups[0]
	if door.Name != "Doorway" || door.Width != 8 || door.Height != 8 || len(door.Places) != 1 ||
		door.Places[0] != [2]int{12, 4} || !slices.Equal(door.Places, door.InteriorPlaces) {
		t.Fatal("misaligned doorway")
	}
	return record
}

func (s sheetRecord) inside() sheetRecord {
	s.Scene = s.Interior
	s.Groups = slices.Clone(s.Groups)
	for i, g := range s.Groups {
		s.Groups[i].Places = g.InteriorPlaces
	}
	return s
}

// Build the second room from the same saved sheets. Only the tilemap changes
// when the player enters the building.
func verifyBuilding(t *testing.T, room project.Project, set, props tile.SetID, terrain, objects sheetRecord, name string, slots int, edits []mapEdit) {
	t.Helper()
	if objects.Interior != terrain.Interior {
		t.Fatal("missing second view of the props")
	}
	m, err := room.ReadConfig()
	check(t, err)
	g, pair, err := m.Graphics()
	check(t, err)
	layout := readLayout(t, terrain, "interior.txt")
	base := render(t, terrain.ID, terrain.Interior, 256, 192, layout.pixel)
	layers := layout.paint(t, terrain.inside(), &g, set)
	inside := paintObjects(t, &g, props, layers, base, objects.inside())
	outside, err := png.Decode(bytes.NewReader(read(t, objects.ID, objects.Scene)))
	check(t, err)
	check(t, m.SetGraphics(g))
	saved, err := layers.WithTileIDs(g)
	check(t, err)
	m.RoomID, m.RoomName = "exterior", "Exterior"
	m.Rooms = []rombuild.Room{{ID: "interior", Name: "Interior", Tilemap: saved.Visual}}
	m.Assets = slices.DeleteFunc(m.Assets, func(a rombuild.Asset) bool { return a.Type == "tilemap" })
	for _, view := range []string{"Exterior", "Interior"} {
		for _, kind := range []string{"Tilemap", "Environment", "Entities"} {
			asset := view + kind
			m.Assets = append(m.Assets, rombuild.Asset{Name: asset, Type: strings.ToLower(kind), Room: strings.ToLower(view), Path: "build/assets/" + asset + ".bin"})
		}
	}
	both := saveBuilding(t, room.Root+"-both", m, g, name+"-both", slots, outside, inside)

	// Move fixtures on each floor using the reopened project's saved groups.
	m, err = both.ReadConfig()
	check(t, err)
	g, after, err := m.Graphics()
	check(t, err)
	if after != pair || after[0] != terrain.colors || len(m.Rooms) != 1 {
		t.Fatal("changed palette or missing room")
	}
	exterior, err := m.RoomLayers()
	check(t, err)
	interior, err := m.Rooms[0].Layers(g)
	check(t, err)
	var outer, inner []mapEdit
	for _, edit := range edits {
		if edit.interior {
			inner = append(inner, edit)
		} else {
			outer = append(outer, edit)
		}
	}
	outside = applyEdits(t, &g, exterior, set, props, terrain, objects, outer)
	inside = applyEdits(t, &g, interior, set, props, terrain, objects.inside(), inner)
	check(t, m.SetGraphics(g))
	front, err := exterior.WithTileIDs(g)
	check(t, err)
	back, err := interior.WithTileIDs(g)
	check(t, err)
	m.Tilemap = &front.Visual
	m.Rooms[0].Tilemap = back.Visual
	saveBuilding(t, room.Root+"-moved", m, g, name+"-moved", slots, outside, inside)
}

func saveBuilding(t *testing.T, folder string, m project.Config, g tile.Project, name string, slots int, outside, inside image.Image) project.Project {
	t.Helper()
	p, err := project.Create(folder)
	check(t, err)
	check(t, os.WriteFile(filepath.Join(p.Root, "cmd/main.go"), []byte(displayBuilding), 0644))
	check(t, p.SaveConfig(m))
	machine := buildRoom(t, p, g, name, slots)
	advance := func(button input.Button, frames int, want image.Image) {
		if romtest.Advance(t, machine, button, frames) {
			t.Fatal("unexpected audio")
		}
		romtest.CheckFrame(t, machine, func(x, y int) [3]byte {
			r, g, b, _ := want.At(x, y).RGBA()
			return [3]byte{byte(r >> 8), byte(g >> 8), byte(b >> 8)}
		})
	}
	advance(0, 100, outside)
	advance(input.ButtonUp, 20, inside)
	advance(0, 20, inside)
	advance(input.ButtonDown, 20, outside)
	advance(0, 20, outside)
	machine.Reset()
	advance(0, 100, outside)
	reopened, err := project.Existing(folder)
	check(t, err)
	return reopened
}

const displayBuilding = displaySetup + `    sms.UploadTilemap(ExteriorTilemap)
    var inside bool
    for {
        sms.WaitVBlank()
        if !inside && sms.UpPressed() {
            sms.UploadTilemap(InteriorTilemap)
            inside = true
        } else if inside && sms.DownPressed() {
            sms.UploadTilemap(ExteriorTilemap)
            inside = false
        }
    }
}
`
