package rombuild_test

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/romkit/library"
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

	paths, err := filepath.Glob(filepath.Join(filepath.Dir(mode4Example), "*", workspaceFilename))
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
			if name == "Bernadete's Adventures" {
				name = "Bernadete " + effect.Name
			}
			if len(manifest.Sound.Effects) > 1 {
				// Short cue labels keep the full example name within 24 characters.
				label := effect.Name
				switch name {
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
	for name := range published {
		t.Errorf("bundled sound %q has no matching example effect", name)
	}
}
