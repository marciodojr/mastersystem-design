package assetlibrary

import (
	"bytes"
	"io"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetgen"
)

func TestSoundApprovalDeduplicatesAndKeepsEditableProjects(t *testing.T) {
	library := Library{Dir: t.TempDir()}
	cues, err := assetgen.Cues("Error", 42, 1)
	if err != nil {
		t.Fatal(err)
	}
	effect := cues.Effects[0]
	soundEntry := Entry{Name: effect.Name, Role: "Error", Seed: 42, Candidate: 1}
	added, err := library.ApproveSound(soundEntry, effect)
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
