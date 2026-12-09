package assetlibrary

import (
	"bytes"
	"io"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetgen"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestApprovalDeduplicatesRoomBackdropsAndKeepsEditableProjects(t *testing.T) {
	library := Library{Dir: t.TempDir()}
	entry := Entry{Name: "Lava 01", Role: "Hazard", AssetType: "Lava", Seed: 42, Candidate: 1}
	grass, layout, err := assetgen.VisualCandidates("Hazard", "Lava", "Grass", 42, 42, 1)
	if err != nil {
		t.Fatal(err)
	}
	entry.Layout = layout
	entry.RoomMaterial = "Grass"
	added, err := library.ApproveTile(entry, grass[0])
	if err != nil || !added {
		t.Fatalf("first approval failed: %v", err)
	}
	concrete, _, err := assetgen.VisualCandidates("Hazard", "Lava", "Concrete", 42, 42, 1)
	if err != nil {
		t.Fatal(err)
	}
	entry.RoomMaterial = "Concrete"
	added, err = library.ApproveTile(entry, concrete[0])
	if err != nil || added {
		t.Fatalf("another backdrop should not count as a new approval: %v", err)
	}
	tiles, err := library.Entries("tiles")
	if err != nil || len(tiles) != 1 {
		t.Fatalf("expected one visual entry: %v, %v", tiles, err)
	}
	project, err := library.LoadTile(tiles[0])
	if err != nil || !reflect.DeepEqual(project, grass[0]) || tiles[0].RoomMaterial != "Grass" {
		t.Fatalf("first approved project was not preserved: %v", err)
	}

	cues, err := assetgen.Cues("Error", 42, 1)
	if err != nil {
		t.Fatal(err)
	}
	effect := cues.Effects[0]
	soundEntry := Entry{Name: effect.Name, Role: "Error", Seed: 42, Candidate: 1}
	added, err = library.ApproveSound(soundEntry, effect)
	if err != nil || !added {
		t.Fatalf("cue approval failed: %v", err)
	}
	effect.Name = "Rename only"
	added, err = library.ApproveSound(soundEntry, effect)
	if err != nil || added {
		t.Fatalf("a renamed cue should not count as a new approval: %v", err)
	}
	sounds, err := library.Entries("sound")
	if err != nil || len(sounds) != 1 {
		t.Fatalf("expected one sound entry: %v, %v", sounds, err)
	}
	loaded, err := library.LoadSound(sounds[0])
	if err != nil || !reflect.DeepEqual(loaded, cues.Effects[0]) {
		t.Fatalf("first approved cue was not preserved: %v", err)
	}
}

func TestBundledLibraryHasEditableProjects(t *testing.T) {
	library := Library{Dir: filepath.Join("..", "..", "..", DefaultDir)}
	tiles, err := library.Entries("tiles")
	if err != nil || len(tiles) < 240 {
		t.Fatalf("bundled library has %d visual entries, want at least 240: %v", len(tiles), err)
	}
	output := t.TempDir()
	for _, entry := range tiles {
		project, err := library.LoadTile(entry)
		if err != nil {
			t.Fatalf("%s: %v", entry.Name, err)
		}
		checkRoomPreview(t, entry, project)
		if _, err := project.Export(output); err != nil {
			t.Fatalf("%s: %v", entry.Name, err)
		}
	}
	effects, err := library.Entries("sound")
	if err != nil {
		t.Fatal(err)
	}
	var oneShots int
	for _, entry := range effects {
		effect, err := library.LoadSound(entry)
		if err != nil {
			t.Fatalf("%s: %v", entry.Name, err)
		}
		if _, err := effect.Project().Encode(); err != nil {
			t.Fatalf("%s: %v", entry.Name, err)
		}
		switch entry.Role {
		case "Error", "Pickup", "Confirm", "Damage", "Attack", "Jump", "Landing":
			if !effect.Loop {
				oneShots++
			}
		}
	}
	if oneShots < 160 {
		t.Fatalf("bundled library has %d core one-shots, want at least 160", oneShots)
	}
}

func checkRoomPreview(t *testing.T, entry Entry, project tile.Project) {
	t.Helper()
	layout := entry.Layout
	if len(layout) == 0 || len(layout[0]) == 0 {
		t.Fatalf("%s: missing room layout", entry.Name)
	}
	for _, row := range layout {
		if len(row) != len(layout[0]) {
			t.Fatalf("%s: room layout is not rectangular", entry.Name)
		}
		for _, index := range row {
			if index < 0 || index >= len(project.Tiles) {
				t.Fatalf("%s: room layout refers to invalid tile %d", entry.Name, index)
			}
		}
	}
	color := func(index, pixel int) byte { return project.Palette[project.Tiles[index][pixel]] }
	for y, row := range layout {
		for x, index := range row {
			for offset := range tile.Side {
				if x+1 < len(row) && color(index, offset*tile.Side+tile.Side-1) != color(row[x+1], offset*tile.Side) {
					t.Fatalf("%s: horizontal seam at room column %d, row %d", entry.Name, x+1, y+1)
				}
				if y+1 < len(layout) && color(index, (tile.Side-1)*tile.Side+offset) != color(layout[y+1][x], offset) {
					t.Fatalf("%s: vertical seam at room column %d, row %d", entry.Name, x+1, y+1)
				}
			}
		}
	}
}

func TestStarterMusicLoopsRepeatInPreview(t *testing.T) {
	library := Library{Dir: filepath.Join("..", "..", "..", DefaultDir)}
	entries, err := library.Entries("sound")
	if err != nil {
		t.Fatal(err)
	}
	picks := map[string]string{
		"Ambience":    "Ruins Echo 01 · 42",
		"Boss Battle": "Boss Encounter 01 · 42",
	}
	for _, entry := range entries {
		if picks[entry.Role] != entry.Name {
			continue
		}
		t.Run(entry.Role, func(t *testing.T) {
			effect, err := library.LoadSound(entry)
			if err != nil || !effect.Loop {
				t.Fatalf("could not open starter loop: %v", err)
			}
			pass, err := effect.Project().Preview()
			if err != nil {
				t.Fatal(err)
			}
			cycle, err := io.ReadAll(pass)
			if err != nil || len(cycle) == 0 {
				t.Fatalf("could not render one cycle: %v", err)
			}
			repeat, err := effect.Preview()
			if err != nil {
				t.Fatal(err)
			}
			preview := make([]byte, len(cycle))
			for index := range 3 {
				if _, err := io.ReadFull(repeat, preview); err != nil || !bytes.Equal(preview, cycle) {
					t.Fatalf("repeat %d differs from the first cycle: %v", index+1, err)
				}
			}
		})
		delete(picks, entry.Role)
	}
	if len(picks) != 0 {
		t.Fatalf("missing starter loops: %v", picks)
	}
}
