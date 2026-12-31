package grimoires_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/artwork"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func read(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func checkRecipe(t *testing.T, src []byte, r artwork.Recipe) artwork.Result {
	t.Helper()
	a, err := artwork.Convert(src, nil, r, nil)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(a.Recipe)
	if err != nil {
		t.Fatal(err)
	}
	var replay artwork.Recipe
	if err = json.Unmarshal(data, &replay); err != nil {
		t.Fatal(err)
	}
	b, err := artwork.Convert(src, nil, replay, nil)
	if err != nil {
		t.Fatal(err)
	}
	if a.Usage != b.Usage || !reflect.DeepEqual(a.Patterns, b.Patterns) || !reflect.DeepEqual(a.Cells, b.Cells) || !reflect.DeepEqual(a.Recipe, b.Recipe) {
		t.Fatal("recipe changed indexed output or layout")
	}
	return a
}

func TestGrimoiresSheets(t *testing.T) {
	m, err := rombuild.ReadProject("smsengine.json")
	if err != nil {
		t.Fatal(err)
	}
	_, pair, err := m.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	usage, err := m.BackgroundUsage()
	if err != nil || usage != (rombuild.BackgroundUsage{Editable: 431, Generated: 17, Slots: 448, PatternBytes: 14336, Remaining: 0}) {
		t.Fatal(usage, err)
	}
	for _, tc := range []struct {
		subject, source, recipeFile string
		start, end                  int
		slot                        uint8
	}{
		{"objects/signal-bell/", "concept.webp", "recipe.json", 313, 319, 0},
		{"characters/bellringer/", "front.webp", "recipe.json", 319, 321, 0},
		{"effects/wind/", "concept.webp", "recipe.json", 321, 322, 1},
		{"characters/lady/", "front.webp", "recipe.json", 322, 326, 1},
		{"creatures/lesser-shadow/", "concept.webp", "recipe.json", 326, 327, 1},
		{"characters/lady/animations/possession/", "turn.webp", "turn.json", 327, 333, 1},
		{"characters/lady/animations/possession/", "possessed.webp", "possessed.json", 333, 345, 1},
		{"environments/curtain/", "concept.webp", "recipe.json", 345, 386, 1},
		{"effects/shadow-orb/", "concept.webp", "recipe.json", 386, 387, 1},
		{"characters/lady/animations/attack/", "whip-02.webp", "whip-02.json", 387, 399, 1},
		{"environments/winter-city/", "concept.webp", "recipe.json", 399, 427, 1},
		{"characters/scribe/", "front.webp", "recipe.json", 427, 429, 0},
		{"objects/ivy/", "concept.webp", "recipe.json", 429, 430, 0},
		{"objects/brazier/", "concept.webp", "recipe.json", 430, 431, 1},
	} {
		dir := "../../../docs/games/grimoires/art/" + tc.subject
		var recipe artwork.Recipe
		if err := json.Unmarshal(read(t, dir+tc.recipeFile), &recipe); err != nil {
			t.Fatal(err)
		}
		final := checkRecipe(t, read(t, dir+tc.source), recipe)
		if recipe.Palette != pair[tc.slot] || recipe.Slot != tc.slot || !reflect.DeepEqual(final.Patterns, m.Tiles.Tiles[tc.start:tc.end]) {
			t.Fatalf("game differs from %s recipe", recipe.Name)
		}
	}
}

func TestPillar(t *testing.T) {
	m, err := rombuild.ReadProject("smsengine.json")
	if err != nil {
		t.Fatal(err)
	}
	_, pair, err := m.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	const subject = "../../../docs/games/grimoires/art/objects/pillar-fragment/"
	data := read(t, subject+"concept.webp")
	var recorded artwork.Recipe
	if err := json.Unmarshal(read(t, subject+"import.json"), &recorded); err != nil {
		t.Fatal(err)
	}
	var production artwork.Recipe
	if err := json.Unmarshal(read(t, subject+"recipe.json"), &production); err != nil {
		t.Fatal(err)
	}
	final := checkRecipe(t, data, production)
	if final.Recipe.Palette != pair[1] || final.Recipe.Slot != 1 || !reflect.DeepEqual(final.Patterns, m.Tiles.Tiles[309:313]) {
		t.Fatal("game differs from production recipe")
	}
	// Keep the original version 1 sampling study reproducible.
	a := checkRecipe(t, data, recorded)
	want := artwork.Recipe{Version: 1, Name: "Broken pillar", Columns: 2, Rows: 2, Palette: pair[1], Slot: 1,
		Crop: image.Rect(0, 0, 1254, 1254), SourceSHA256: fmt.Sprintf("%x", sha256.Sum256(data))}
	if !reflect.DeepEqual(a.Recipe, want) {
		t.Fatal("approved source or recorded conversion settings changed")
	}
	recorded.Optimize = true
	optimized, err := artwork.Convert(data, nil, recorded, nil)
	if err != nil || optimized.Usage != a.Usage || optimized.Usage.SavedBytes != 0 || optimized.Usage.Slots != 4 {
		t.Fatal(optimized.Usage, err)
	}
	if len(a.Patterns) != 4 || len(a.Cells) != 4 {
		t.Fatal("expected four patterns")
	}
	p, err := a.Project()
	if err != nil {
		t.Fatal(err)
	}
	patterns, _, err := p.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if digest := fmt.Sprintf("%x", sha256.Sum256(patterns)); digest != "96bc320896860d7b7f7c38acf1062eeec21bbde59a6db22d94d16240725f1dd5" {
		t.Fatalf("pillar pattern digest %s", digest)
	}
	for y := range 16 {
		var row strings.Builder
		for x := range 16 {
			row.WriteByte("0123456789abcdef"[a.Patterns[a.Cells[y/8*2+x/8].Pattern][y%8*8+x%8]])
		}
		t.Log(row.String())
	}
	path := filepath.Join(t.TempDir(), "pillar.json")
	if err := p.Save(path); err != nil {
		t.Fatal(err)
	}
	q, err := tile.Load(path)
	if err != nil || !reflect.DeepEqual(p, q) {
		t.Fatalf("standalone round trip: %v", err)
	}
}
