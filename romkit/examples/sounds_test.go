package examples_test

import (
	"crypto/sha256"
	"fmt"
	"io"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/romkit/library"
	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

func TestExampleSoundsMatchBundledLibrary(t *testing.T) {
	// Exercise the installed catalog as seen by Sound → Library → Browse.
	dir := filepath.Join(t.TempDir(), "asset-library")
	if err := library.Install(dir); err != nil {
		t.Fatal(err)
	}
	catalog := assetlibrary.Library{Dir: dir}
	entries, err := catalog.Sounds()
	if err != nil {
		t.Fatal(err)
	}
	published := make(map[string]assetlibrary.Entry)
	for _, entry := range entries {
		if _, exists := published[entry.Name]; exists {
			t.Fatalf("duplicate sound publication %q", entry.Name)
		}
		published[entry.Name] = entry
	}

	paths, err := filepath.Glob(filepath.Join(".", "*", romtest.ManifestName))
	if err != nil || len(paths) == 0 {
		t.Fatalf("locate Go examples: %v", err)
	}
	for _, path := range paths {
		manifest, err := rombuild.ReadProject(path)
		if err != nil {
			t.Fatal(err)
		}
		if manifest.Sound == nil {
			continue
		}
		for _, effect := range manifest.Sound.Effects {
			name := manifest.Name
			if len(manifest.Sound.Effects) > 1 {
				// Short cue labels keep the full example name within 24 characters.
				label := effect.Name
				switch name {
				case "Bernadete's Adventures":
					name = "Bernadete"
				case "Grimoires of the Fallen Kingdom":
					name = "Grimoires"
				case "Interactive pickup":
					label = map[string]string{"Pickup": "Rise", "Restore": "Fall"}[effect.Name]
				case "Library room":
					label = map[string]string{
						"Ruins Echo 01": "Ambience", "Boss Encounter 01": "Boss battle",
						"Heroic Fanfare 01": "Victory", "Fading Fall 01": "Death",
						"Clear Cadence 01": "Complete", "Extra Life 01": "Power up",
						"Melee Swing 01": "Attack",
					}[effect.Name]
				}
				name += " " + label
			}
			t.Run(name, func(t *testing.T) {
				entry, ok := published[name]
				if !ok {
					t.Fatalf("missing publication for %s in %s", effect.Name, path)
				}
				got, err := catalog.LoadSound(entry)
				if err != nil {
					t.Fatal(err)
				}
				effect.Name = name
				if entry.Loop != effect.Loop || !reflect.DeepEqual(got, effect) {
					t.Fatalf("published sound differs from %s", path)
				}
				delete(published, name)
			})
		}
	}

	// Original themed publications have no Go example source. Verify their
	// exact inventory separately so unknown extras still fail this test.
	for _, theme := range []struct {
		name, interaction string
	}{
		{"Space", "Dock"},
		{"City", "Door"},
		{"Farms", "Harvest"},
	} {
		for _, role := range []string{"Title", "Explore", "Danger", "Confirm", "Pickup", "Error", "Damage", "Move", "Action", "Power up", "Success", "Failure", theme.interaction} {
			name := theme.name + " " + role
			t.Run(name, func(t *testing.T) {
				entry, ok := published[name]
				if !ok {
					t.Fatalf("missing themed sound publication %q", name)
				}
				delete(published, name)
				effect, err := catalog.LoadSound(entry)
				if err != nil {
					t.Fatal(err)
				}
				loop := role == "Title" || role == "Explore" || role == "Danger"
				expectedID := fmt.Sprintf("%x", sha256.Sum256([]byte("sound-effects\x00\x00\x00"+strings.ToLower(name))))
				if entry.ID != expectedID {
					t.Fatalf("unexpected named publication ID: %s", entry.ID)
				}
				if effect.Name != name || effect.Loop != loop || entry.Loop != loop {
					t.Fatalf("unexpected themed sound metadata: %+v, %+v", entry, effect)
				}
				encoded, err := effect.Project().Encode()
				if err != nil || len(encoded) < 4 {
					t.Fatalf("encode themed sound: %d bytes, %v", len(encoded), err)
				}
				reader, err := effect.Project().Preview()
				if err != nil {
					t.Fatal(err)
				}
				pcm, err := io.ReadAll(reader)
				if err != nil || len(pcm) == 0 {
					t.Fatalf("preview themed sound: %d bytes, %v", len(pcm), err)
				}
				audible := false
				for _, sample := range pcm {
					if sample != 0 {
						audible = true
						break
					}
				}
				if !audible {
					t.Fatal("themed sound preview is entirely silent")
				}
				// A music loop should exercise each PSG channel and include
				// both melodic movement and held channels.
				if loop {
					var pitches [3]map[int]bool
					for i := range pitches {
						pitches[i] = make(map[int]bool)
					}
					noise, hold := false, false
					for _, step := range effect.Steps {
						if len(step.Updates) < 4 {
							hold = true
						}
						for _, update := range step.Updates {
							if update.Attenuation == 15 {
								continue
							}
							if update.Channel == 3 {
								noise = true
							} else {
								pitches[update.Channel][update.Value] = true
							}
						}
					}
					if !noise || !hold || len(pitches[0]) < 3 || len(pitches[1]) < 2 || len(pitches[2]) < 2 {
						t.Fatal("music must exercise independent tone and noise parts")
					}
				}
			})
		}
	}
	for name := range published {
		t.Errorf("bundled sound %q has no matching example effect", name)
	}
}
