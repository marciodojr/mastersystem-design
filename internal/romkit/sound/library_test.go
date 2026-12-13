package sound

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLibraryOpensLegacyAndExportsNamedEffects(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sound.json")
	legacy := NewProject()
	if err := legacy.Save(path); err != nil {
		t.Fatal(err)
	}
	library, err := LoadLibrary(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(library.Effects) != 1 || !reflect.DeepEqual(library.Effects[0].Project(), legacy) {
		t.Fatal("loading version 1 changed the effect")
	}
	library.Effects[0].Name = "Pickup"
	library.Effects = append(library.Effects, Effect{
		Name:  "Restore",
		Steps: []Step{{Frames: 9, Updates: []Update{{Channel: 3, Value: 4, Attenuation: 9}}}},
	})
	if err := library.Save(path); err != nil {
		t.Fatal(err)
	}
	saved, err := LoadLibrary(path)
	if err != nil || !reflect.DeepEqual(saved, library) {
		t.Fatalf("library round trip changed the project: %v", err)
	}

	output, err := saved.Export(dir)
	if err != nil {
		t.Fatal(err)
	}
	for index, name := range []string{"01-Pickup.psg", "02-Restore.psg"} {
		want, err := library.Effects[index].Project().Encode()
		if err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join(output, name))
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("%s differs from an individual effect export: %v", name, err)
		}
	}
}

func TestLibraryRejectsUnsafeOrDuplicateNames(t *testing.T) {
	for _, name := range []string{"", "../escape", "effect 1"} {
		t.Run(name, func(t *testing.T) {
			library := NewLibrary()
			library.Effects = append(library.Effects, Effect{Name: name, Steps: NewProject().Steps})
			dir := t.TempDir()
			if _, err := library.Export(dir); err == nil {
				t.Fatal("exported invalid library")
			}
			files, err := os.ReadDir(dir)
			if err != nil || len(files) != 0 {
				t.Fatalf("invalid export left files: %v, %v", files, err)
			}
		})
	}
}

func TestInsertStepAfter(t *testing.T) {
	effect := NewLibrary().Effects[0]
	first := effect.Steps[0]
	if err := effect.InsertStepAfter(0, true); err != nil {
		t.Fatal(err)
	}
	if effect.Steps[1].Frames != first.Frames || effect.Steps[1].Updates[0] != first.Updates[0] {
		t.Fatal("duplicate lost PSG events")
	}
	effect.Steps[1].Updates[0].Attenuation ^= 1
	if effect.Steps[1].Updates[0] == first.Updates[0] {
		t.Fatal("duplicate shares channel storage")
	}
	if err := effect.InsertStepAfter(0, false); err != nil || effect.Steps[1].Frames != first.Frames || len(effect.Steps[1].Updates) != 0 {
		t.Fatal("blank step must hold channel state", err)
	}
	if err := effect.InsertStepAfter(3, true); err == nil || len(effect.Steps) != 3 {
		t.Fatal("invalid insertion")
	}
}
