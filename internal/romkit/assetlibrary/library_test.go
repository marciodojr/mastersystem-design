package assetlibrary

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetgen"
)

func TestPublishedSoundKeepsNameIdentityAndSnapshot(t *testing.T) {
	library := Library{Dir: t.TempDir()}
	cues, err := assetgen.Cues("Error", 42, 1)
	if err != nil {
		t.Fatal(err)
	}
	effect := cues.Effects[0]
	if err := library.PublishSound("Pickup chime", effect); err != nil {
		t.Fatal(err)
	}
	if err := library.PublishSound(" PICKUP CHIME ", effect); err == nil {
		t.Fatal("duplicate publication replaced an effect")
	}
	entries, err := library.Sounds()
	if err != nil || len(entries) != 1 {
		t.Fatalf("entries: %v, %v", entries, err)
	}
	// This ID is also used by the bundled Pickup chime publication.
	if entries[0].Kind != "sound-effects" || entries[0].ID != "e4678245767fe7c45df76465ed5437073085713a0b2ac34101f0bbfca5a6e121" {
		t.Fatal(entries[0])
	}
	loaded, err := library.LoadSound(entries[0])
	effect.Name = "Pickup chime"
	if err != nil || !reflect.DeepEqual(loaded, effect) {
		t.Fatalf("unexpected published effect: %v, %v", loaded, err)
	}
}

func TestSoundsIgnoreLegacyDirectory(t *testing.T) {
	library := Library{Dir: t.TempDir()}
	// An older installation may still have this directory alongside newer publications.
	if err := os.WriteFile(filepath.Join(library.Dir, "sound"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if entries, err := library.Sounds(); err != nil || len(entries) != 0 {
		t.Fatalf("unexpected legacy lookup: %v, %v", entries, err)
	}
}

func TestBundledLibraryHasEditableProjects(t *testing.T) {
	library := Library{Dir: filepath.Join("..", "..", "..", DefaultDir)}
	effects, err := library.Sounds()
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range effects {
		effect, err := library.LoadSound(entry)
		if err != nil {
			t.Fatalf("%s: %v", entry.Name, err)
		}
		if _, err := effect.Project().Encode(); err != nil {
			t.Fatalf("%s: %v", entry.Name, err)
		}
	}
}

func TestStarterMusicLoopsRepeatInPreview(t *testing.T) {
	library := Library{Dir: filepath.Join("..", "..", "..", DefaultDir)}
	entries, err := library.Sounds()
	if err != nil {
		t.Fatal(err)
	}
	picks := map[string]bool{"Library room Ambience": true, "Library room Boss battle": true}
	for _, entry := range entries {
		if !picks[entry.Name] {
			continue
		}
		t.Run(entry.Name, func(t *testing.T) {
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
		delete(picks, entry.Name)
	}
	if len(picks) != 0 {
		t.Fatalf("missing starter loops: %v", picks)
	}
}
