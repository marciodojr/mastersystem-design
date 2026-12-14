package sound

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLibraryRejectsSingleEffectAndExportsNamedEffects(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sound.json")
	single := `{"version":1,"steps":[{"frames":30,"updates":[{"channel":0,"value":254,"attenuation":4}]}]}`
	if err := os.WriteFile(path, []byte(single), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadLibrary(path); err == nil {
		t.Fatal("accepted a version 1 effect as a library")
	}
	library := NewLibrary()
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
