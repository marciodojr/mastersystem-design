package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/romkit/examples/redsuns"
)

const checkpoint = "../checkpoints/05-entities.json"

func TestCrewRequirements(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "play")
	if err := redsuns.Prepare("../checkpoints/04-sprites-and-animations.json", dir, redsuns.Entities); err == nil {
		t.Fatal("started without placements")
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("rejected copy created a folder")
	}
	for _, edit := range []func(rombuild.Manifest){
		func(m rombuild.Manifest) { m.ActorLibrary.Entities[1].Hitbox.X = 2 },
		func(m rombuild.Manifest) { m.ActorLibrary.Sprites[0].Parts[0].X++ },
		func(m rombuild.Manifest) { m.ActorLibrary.Entities[2].Pickup.Value = 0 },
		func(m rombuild.Manifest) { m.ActorLibrary.Animations[1].Frames[0].Ticks = 8 },
		func(m rombuild.Manifest) {
			m.Rooms[1].Placements[1].DefinitionID = m.Rooms[1].Placements[2].DefinitionID
		},
	} {
		m, err := rombuild.ReadProject(checkpoint)
		if err != nil {
			t.Fatal(err)
		}
		edit(m)
		if redsuns.CheckCrew(m) == nil {
			t.Fatal("accepted a layout the cartridge cannot read")
		}
	}
}

func buildCrew(t *testing.T, source string, mode redsuns.Mode) ([]byte, rombuild.Manifest) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "play")
	if err := redsuns.Prepare(source, dir, mode); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "smsengine.json")
	m, err := rombuild.ReadProject(path)
	if err != nil {
		t.Fatal(err)
	}
	decl, err := rombuild.GoAssetDeclarations(path)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "cmd", "manifest_assets.go"))
	if err != nil || !bytes.Equal(got, decl) {
		t.Fatal("incorrect declarations", err)
	}
	if mode == redsuns.Sounds {
		checkedIn, err := os.ReadFile("cmd/manifest_assets.go")
		if err != nil || !bytes.Equal(checkedIn, decl) {
			t.Fatal("regenerate cmd/manifest_assets.go from the playable Lesson 6 project")
		}
	}
	out := filepath.Join(dir, "game.sms")
	usage, err := rombuild.BuildWithUsage(path, out)
	if err != nil {
		t.Fatal(err)
	}
	rom, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%x, %s, %d B static RAM, %d B stack", sha256.Sum256(rom), usage.String(), usage.StaticRAMBytes, usage.StackBudgetBytes)
	return rom, m
}

// Compare every pixel of a visible prompt with its named World group.
// Walk lengths are in map cells. All other input lengths are in frames.
func TestEntityFlight(t *testing.T) {
	rom, m := buildCrew(t, checkpoint, redsuns.Entities)
	g, pal, err := m.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	sheet, ok := g.SheetFor(g.SetForSlot(49).ID)
	if !ok {
		t.Fatal("no World")
	}
	tiles, err := g.SheetPixels(sheet.Set)
	if err != nil {
		t.Fatal(err)
	}
	var machine *emulator.Machine
	hold := func(key input.Button, frames int) {
		t.Helper()
		machine.SetState(input.Port1, input.ControllerState{Buttons: input.Buttons(key)})
		stop := machine.FrameNumber() + uint64(frames)
		for machine.FrameNumber() < stop {
			if _, err := machine.Step(); err != nil {
				t.Fatal(err)
			}
		}
		for _, sample := range machine.DrainAudio().Samples {
			if sample != 0 {
				t.Fatal("unexpected sound in the Lesson 5 game")
			}
		}
	}
	check := func(name string, x, y int) {
		t.Helper()
		f := machine.CompletedFrame()
		for _, group := range sheet.Groups {
			if group.Name != name {
				continue
			}
			for col := range group.Width {
				for i, ink := range tiles[group.Y*sheet.Columns+group.X+col] {
					v := pal[0][ink]
					if (name == "HOME" || name == "1 AGAIN" || name == "1 START") && ink == 0 {
						v = 16 // space() replaces the black backdrop with dark blue.
					}
					p := ((8*y+i/8)*int(f.Width) + 8*(x+col) + i%8) * 3
					if [3]byte(f.Pixels[p:p+3]) != [3]byte{(v & 3) * 85, (v >> 2 & 3) * 85, (v >> 4 & 3) * 85} {
						t.Fatalf("frame %d: missing %q at %d,%d (tile %d pixel %d, got %v for color %d)", machine.FrameNumber(), name, x, y, col, i, f.Pixels[p:p+3], v)
					}
				}
			}
			return
		}
		t.Fatalf("unknown group %s", name)
	}
	prompt := func(name string) { t.Helper(); check(name, 22, 1) }
	press := func(delay int) { hold(input.Button1, 4); hold(0, delay) }
	start := func(image []byte) {
		t.Helper()
		machine, err = emulator.NewROMMachine(emulator.DefaultConfig(), image)
		if err != nil {
			t.Fatal(err)
		}
		hold(0, 100)
		press(140)
		press(4)
		check("CINDER", 9, 1)
		prompt("GET BOTH")
	}
	up := func(n int) { hold(input.ButtonUp, 8*n) }
	down := func(n int) { hold(input.ButtonDown, 8*n) }
	left := func(n int) { hold(input.ButtonLeft, 8*n) }
	right := func(n int) { hold(input.ButtonRight, 8*n) }
	edit := func(change func(*rombuild.Manifest)) []byte {
		t.Helper()
		project, err := rombuild.ReadProject(checkpoint)
		if err != nil {
			t.Fatal(err)
		}
		change(&project)
		data, err := json.Marshal(project)
		if err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(t.TempDir(), "smsengine.json")
		if err := os.WriteFile(file, data, 0644); err != nil {
			t.Fatal(err)
		}
		image, _ := buildCrew(t, file, redsuns.Entities)
		return image
	}
	moved := edit(func(p *rombuild.Manifest) { p.Placements[1].Column = 10 })
	start(moved)
	right(4)
	up(5)
	hold(0, 8)
	prompt("GET BOTH")
	right(2)
	hold(0, 8)
	prompt("GET AIR")
	start(rom)
	right(4)
	up(5)
	hold(0, 8)
	prompt("GET AIR")
	if testing.Short() {
		return
	}

	wall := edit(func(p *rombuild.Manifest) {
		p.Environment[10][15].Properties &^= tilemap.Solid
		p.Environment[9][17].Properties |= tilemap.Solid
	})
	start(wall)
	right(4)
	up(5)
	right(17)
	hold(0, 12)
	prompt("GET AIR")
	start(rom)
	right(4)
	up(5)
	down(5)
	left(4)
	hold(0, 8)
	press(16)
	prompt("GET AIR")
	start(rom)
	down(5)
	right(21)
	up(10)
	down(10)
	left(21)
	up(5)
	hold(0, 8)
	press(16)
	prompt("GET FOOD")
	start(rom)
	right(4)
	up(5)
	right(10)
	down(4)
	hold(0, 160)
	prompt("CAUGHT")
	check("1 RETRY", 22, 2)
	press(50)
	prompt("GET BOTH")
	check("Light", 14, 2)
	start(rom)
	hold(0, 1800)
	prompt("TOO LATE")
	press(50)
	prompt("GET BOTH")

	// The crossing windows differ on the return trip. Verify both orders
	// on every planet and require a fresh pair of pickups at each landing.
	for _, reverse := range []bool{false, true} {
		start(rom)
		if reverse {
			down(5)
			right(21)
			up(10)
			left(17)
			down(5)
			left(4)
		} else {
			right(4)
			up(5)
			right(17)
			down(10)
			left(21)
			up(5)
		}
		hold(0, 10)
		prompt("1 LAUNCH")
		if reverse {
			press(196)
		} else {
			press(160)
		}
		check("SHOAL", 9, 1)
		prompt("GET BOTH")
		check("Light", 14, 2)
		if reverse {
			right(23)
			up(2)
			left(3)
			up(11)
			left(17)
			down(13)
			left(3)
		} else {
			right(3)
			up(13)
			right(17)
			down(7)
			hold(0, 64)
			down(4)
			right(3)
			down(2)
			left(23)
		}
		hold(0, 10)
		prompt("1 LAUNCH")
		if reverse {
			press(244)
		} else {
			press(160)
		}
		check("SHARD", 9, 1)
		prompt("GET BOTH")
		check("Light", 14, 2)
		if reverse {
			right(4)
			up(6)
			right(7)
			down(2)
			right(12)
			up(2)
			down(12)
			left(12)
			up(2)
			left(11)
			up(4)
		} else {
			down(4)
			right(11)
			down(2)
			hold(0, 108)
			right(12)
			up(12)
			down(2)
			left(12)
			up(2)
			left(7)
			down(6)
			left(4)
		}
		hold(0, 10)
		prompt("1 LAUNCH")
		press(300)
		check("HOME", 12, 21)
		check("1 AGAIN", 12, 22)

		// Holding Again must not also start the next journey.
		hold(input.Button1, 24)
		check("1 START", 12, 22)
		hold(0, 80)
		check("1 START", 12, 22)
		press(180)
		check("CINDER", 9, 1)
		prompt("GET BOTH")
		check("Light", 14, 2)
	}
}
