package rombuild

import (
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestWorkspaceGraphicsRequireNamedPalettes(t *testing.T) {
	g := tile.NewProject()
	m := Manifest{Name: "Example", Version: ProjectVersion, Tiles: &tile.Patterns{Tiles: g.Tiles}}
	if _, err := m.buildAssets(""); err == nil {
		t.Fatal("accepted missing palettes")
	}
	m.Palettes = projectassets.NewPalettes(g.Palette)
	if _, err := m.buildAssets(""); err == nil {
		t.Fatal("accepted missing catalog")
	}
	g.EnsureCatalog()
	m.Tiles.Catalog = g.Catalog
	m.Palettes.Assets = append(m.Palettes.Assets, projectassets.Palette{ID: 9, Name: "Winter"})
	m.Palettes.Slots[0] = 9
	graphics, pair, err := m.Graphics()
	if err != nil || graphics.Palette != pair[0] || pair[0] != [16]byte{} || pair[1] != g.Palette {
		t.Fatalf("wrong assignment: %v %v", pair, err)
	}
	m.Palettes.Slots[1] = 7
	if _, err := m.buildAssets(""); err == nil {
		t.Fatal("accepted missing reference")
	}
}
