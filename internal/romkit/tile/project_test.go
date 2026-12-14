package tile

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestProjectRoundTripAndExport(t *testing.T) {
	project := NewProject()
	project.Tiles = append(project.Tiles, Tile{8})
	copy(project.Tiles[0][:], []byte{1, 2, 4, 8, 15})
	project.Tiles[0][63] = 2
	project.Palette[15] = 0x25
	project.EnsureCatalog()

	dir := t.TempDir()
	file := filepath.Join(dir, "tiles.json")
	if err := project.Save(file); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(file)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(loaded, project) {
		t.Fatalf("round trip changed project: got %+v, want %+v", loaded, project)
	}
	export, err := loaded.Export(dir)
	if err != nil {
		t.Fatal(err)
	}
	pattern, err := os.ReadFile(filepath.Join(export, "tiles.bin"))
	if err != nil {
		t.Fatal(err)
	}
	want := make([]byte, 64)
	copy(want, []byte{0x88, 0x48, 0x28, 0x18})
	want[29] = 1
	want[35] = 0x80
	if !bytes.Equal(pattern, want) {
		t.Fatalf("planar export = %x, want %x", pattern, want)
	}
	palette, err := os.ReadFile(filepath.Join(export, "palette.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(palette, project.Palette[:]) {
		t.Fatalf("palette export = %x, want %x", palette, project.Palette)
	}

	if err := os.WriteFile(file, []byte(`{"version":1,"palette":[0],"tiles":[[0]]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(file); err == nil {
		t.Fatal("project with short arrays was accepted")
	}
}

func TestSavedTilesRequireCatalog(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tiles.json")
	if err := NewProject().Save(path); err != nil {
		t.Fatal(err)
	}
	if loaded, err := Load(path); err != nil || loaded.Catalog == nil {
		t.Fatalf("new project missing catalog: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	delete(fields, "catalog")
	data, err = json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decodeProject(bytes.NewReader(data)); err == nil || !strings.Contains(err.Error(), "catalog") {
		t.Fatalf("missing catalog: %v", err)
	}
}
