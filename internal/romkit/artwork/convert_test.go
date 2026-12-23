package artwork

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func encode(t *testing.T, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func checkReplay(t *testing.T, src, mask []byte, r Recipe, prior []byte) Result {
	t.Helper()
	a, err := Convert(src, mask, r, prior)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(a.Recipe)
	if err != nil {
		t.Fatal(err)
	}
	var replay Recipe
	if err = json.Unmarshal(data, &replay); err != nil {
		t.Fatal(err)
	}
	b, err := Convert(src, mask, replay, nil)
	if err != nil {
		t.Fatal(err)
	}
	if a.Usage != b.Usage || !reflect.DeepEqual(a.Patterns, b.Patterns) || !reflect.DeepEqual(a.Cells, b.Cells) || !reflect.DeepEqual(a.Recipe, b.Recipe) {
		t.Fatal("recipe changed indexed output or layout")
	}
	return a
}

func orientationSheet(t *testing.T) ([]byte, Recipe, string) {
	t.Helper()
	pixels := strings.ReplaceAll(string(read(t, "../tilemap/testdata/orientations.txt")), "\n", "")
	img := image.NewRGBA(image.Rect(0, 0, 66, 50))
	colors := []color.RGBA{{0, 0, 0, 255}, {255, 0, 0, 255}, {0, 255, 0, 255}, {0, 0, 255, 255}}
	// Only the centers of these 2x2 blocks are opaque.
	for i, v := range pixels {
		img.SetRGBA(2+i%32*2, 2+i/32*2, colors[v-'0'])
	}
	r := Recipe{Name: "Orientation", Columns: 4, Rows: 3, ExactGrid: true, Crop: image.Rect(1, 1, 65, 49), Palette: tile.NewProject().Palette}
	copy(r.Palette[:], []byte{0, 3, 12, 48})
	return encode(t, img), r, pixels
}

func TestSMSColorSource(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	for i := range 64 {
		rgb := channels(byte(i))
		img.SetNRGBA(i%8, i/8, color.NRGBA{byte(rgb[0]), byte(rgb[1]), byte(rgb[2]), 255})
	}
	r := Recipe{Name: "SMS colors", Columns: 1, Rows: 1, Palette: tile.NewProject().Palette}
	_, src, err := ConvertWithSource(encode(t, img), nil, r, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 64 {
		if src.Sampled.At(i%8, i/8) != img.At(i%8, i/8) {
			t.Fatal("changed SMS color", i)
		}
	}

	// Test both sides of each rounding boundary, including partial coverage.
	img.SetNRGBA(0, 0, color.NRGBA{42, 127, 212, 73})
	img.SetNRGBA(1, 0, color.NRGBA{43, 128, 213, 255})
	bg := byte(0)
	r.Background = &bg
	data := encode(t, img)
	review, src, err := ConvertWithSource(data, nil, r, nil)
	if err != nil {
		t.Fatal(err)
	}
	if src.Sampled.At(0, 0) != (color.NRGBA{0, 85, 170, 73}) || src.Sampled.At(1, 0) != (color.NRGBA{85, 170, 255, 255}) {
		t.Fatal(src.Sampled.At(0, 0), src.Sampled.At(1, 0))
	}
	if src.Original.At(0, 0) != img.At(0, 0) || src.Original.At(1, 0) != img.At(1, 0) {
		t.Fatal("review lost the original colors or alpha")
	}
	plain, err := Convert(data, nil, r, nil)
	if err != nil || !reflect.DeepEqual(plain, review) {
		t.Fatal("keeping the source changed the conversion", err)
	}
}

func TestSMSBeforeSampling(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 16, 8))
	for y := range 8 {
		for x := range 16 {
			// 42 and 130 average to 86, closer to 170 than black.
			// Rounding first gives 0 and 170, whose average ties at 85.
			img.SetNRGBA(x, y, color.NRGBA{R: 42 + 88*byte(x%2), A: 255})
		}
	}
	src := encode(t, img)
	r := Recipe{Name: "Before sampling", Columns: 1, Rows: 1}
	r.Palette[1] = 2
	got := checkReplay(t, src, nil, r, nil)
	if got.Recipe.Version != 2 || got.Patterns[0][0] != 0 || len(got.Ambiguities) != 64 {
		t.Fatal(got.Recipe.Version, got.Patterns[0], len(got.Ambiguities))
	}
	old := got.Recipe
	old.Version = 1
	prior := checkReplay(t, src, nil, old, nil)
	if prior.Patterns[0][0] != 1 || prior.Recipe.Version != 1 {
		t.Fatal("version 1 replay changed")
	}
}

func TestOrientationSheet(t *testing.T) {
	src, r, pixels := orientationSheet(t)
	a := checkReplay(t, src, nil, r, nil)
	if len(a.Patterns) != 10 || len(a.Cells) != 12 {
		t.Fatal("expected 10 patterns in 12 cells")
	}
	for i, v := range pixels {
		x, y := i%32, i/32
		cell := a.Cells[y/8*4+x/8]
		if a.Patterns[cell.Pattern][y%8*8+x%8] != byte(v-'0') {
			t.Fatalf("wrong pixel at %d,%d", x, y)
		}
	}
	for i, index := range []int{0, 1, 2, 3, 4, 5, 6, 7, 0, 8, 8, 9} {
		if a.Cells[i] != (Cell{Pattern: index}) {
			t.Fatalf("cell %d = %v", i, a.Cells[i])
		}
	}
}

func TestGrimoiresSheets(t *testing.T) {
	m, err := rombuild.ReadProject("../../../romkit/examples/grimoires/smsengine.json")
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
		var recipe Recipe
		if err := json.Unmarshal(read(t, dir+tc.recipeFile), &recipe); err != nil {
			t.Fatal(err)
		}
		final := checkReplay(t, read(t, dir+tc.source), nil, recipe, nil)
		if recipe.Palette != pair[tc.slot] || recipe.Slot != tc.slot || !reflect.DeepEqual(final.Patterns, m.Tiles.Tiles[tc.start:tc.end]) {
			t.Fatalf("game differs from %s recipe", recipe.Name)
		}
	}
}

func TestPillar(t *testing.T) {
	m, err := rombuild.ReadProject("../../../romkit/examples/grimoires/smsengine.json")
	if err != nil {
		t.Fatal(err)
	}
	_, pair, err := m.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	const subject = "../../../docs/games/grimoires/art/objects/pillar-fragment/"
	data := read(t, subject+"concept.webp")
	var recorded Recipe
	if err := json.Unmarshal(read(t, subject+"import.json"), &recorded); err != nil {
		t.Fatal(err)
	}
	var production Recipe
	if err := json.Unmarshal(read(t, subject+"recipe.json"), &production); err != nil {
		t.Fatal(err)
	}
	final := checkReplay(t, data, nil, production, nil)
	if final.Recipe.Palette != pair[1] || final.Recipe.Slot != 1 || !reflect.DeepEqual(final.Patterns, m.Tiles.Tiles[309:313]) {
		t.Fatal("game differs from production recipe")
	}
	// Keep the original version 1 sampling study reproducible.
	a := checkReplay(t, data, nil, recorded, nil)
	want := Recipe{Version: 1, Name: "Broken pillar", Columns: 2, Rows: 2, Palette: pair[1], Slot: 1,
		Crop: image.Rect(0, 0, 1254, 1254), SourceSHA256: fmt.Sprintf("%x", sha256.Sum256(data))}
	if !reflect.DeepEqual(a.Recipe, want) {
		t.Fatal("approved source or recorded conversion settings changed")
	}
	recorded.Optimize = true
	optimized, err := Convert(data, nil, recorded, nil)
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

func TestCoverageAndTies(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	mask := image.NewGray(img.Bounds())
	for y := range 8 {
		for x := range 8 {
			img.SetNRGBA(x, y, color.NRGBA{255, 255, 255, 255})
			mask.SetGray(x, y, color.Gray{255})
		}
	}
	mask.SetGray(0, 0, color.Gray{0})
	mask.SetGray(1, 0, color.Gray{85})
	img.SetNRGBA(2, 0, color.NRGBA{255, 255, 255, 170})
	src, m := encode(t, img), encode(t, mask)
	r := Recipe{Name: "Coverage", Columns: 1, Rows: 1, Palette: tile.NewProject().Palette, Overrides: []Pixel{{3, 0, 4}}}
	r.Palette[15] = 63
	if _, err := Convert(src, m, r, nil); err == nil {
		t.Fatal("missing backdrop accepted")
	}
	bg := byte(0)
	r.Background = &bg
	prior := make([]byte, 64)
	prior[4] = 15
	a := checkReplay(t, src, m, r, prior)
	if !bytes.Equal(a.Patterns[0][:6], []byte{0, 8, 9, 4, 15, 1}) || len(a.Ambiguities) != 60 || !bytes.Equal(a.Ambiguities[0].Candidates, []byte{1, 15}) {
		t.Fatal(a.Patterns, len(a.Ambiguities))
	}
	if _, err := Convert(src, nil, a.Recipe, nil); err == nil {
		t.Fatal("missing recorded mask")
	}
	if _, err := Convert(m, m, a.Recipe, nil); err == nil {
		t.Fatal("changed source")
	}
}

func TestArea(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 12, 8))
	for y := range 8 {
		img.SetGray(1, y, color.Gray{255})
	}
	a := checkReplay(t, encode(t, img), nil, Recipe{Name: "Fraction", Columns: 1, Rows: 1, Palette: tile.NewProject().Palette}, nil)
	if !bytes.Equal(a.Patterns[0][:3], []byte{8, 8, 0}) {
		t.Fatal(a.Patterns)
	}
}

func TestRejectInvalidInputs(t *testing.T) {
	src := encode(t, image.NewGray(image.Rect(0, 0, 8, 8)))
	base := Recipe{Name: "Test", Columns: 1, Rows: 1}
	cases := map[string]func(*Recipe){
		"version":    func(r *Recipe) { r.Version = Version + 1 },
		"dimensions": func(r *Recipe) { r.Columns = 0 },
		"overflow":   func(r *Recipe) { r.Rows = int(^uint(0) >> 1) },
		"outside":    func(r *Recipe) { r.Crop = image.Rect(-1, 0, 8, 8) },
		"empty":      func(r *Recipe) { r.Crop = image.Rect(1, 1, 1, 3) },
		"blocks":     func(r *Recipe) { r.Columns = 2; r.ExactGrid = true },
		"slot":       func(r *Recipe) { r.Slot = 2 },
		"palette":    func(r *Recipe) { r.Palette[2] = 64 },
		"override":   func(r *Recipe) { r.Overrides = []Pixel{{8, 0, 0}} },
		"duplicate":  func(r *Recipe) { r.Overrides = []Pixel{{0, 1, 0}, {0, 1, 1}} },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			r := base
			change(&r)
			if _, err := Convert(src, nil, r, nil); err == nil {
				t.Fatal("accepted invalid recipe")
			}
		})
	}
	bad := []byte("RIFF")
	for _, data := range [][]byte{bad, src[:len(src)-10], nil} {
		if _, err := Convert(data, nil, base, nil); err == nil {
			t.Fatal("accepted invalid image")
		}
	}
	tinted := image.NewRGBA(image.Rect(0, 0, 8, 8))
	tinted.SetRGBA(0, 0, color.RGBA{255, 0, 0, 255})
	for _, mask := range [][]byte{bad, {}, encode(t, tinted), encode(t, image.NewGray(image.Rect(0, 0, 7, 8)))} {
		if _, err := Convert(src, mask, base, nil); err == nil {
			t.Fatal("accepted invalid mask")
		}
	}
}

// Set-only import must survive a real workspace round trip. The sheet itself
// is editor metadata, so removing it must leave the cartridge unchanged.
func TestSheetBuild(t *testing.T) {
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("../../../romkit/examples/gotiles")); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "smsengine.json")
	m, err := rombuild.ReadProject(path)
	if err != nil {
		t.Fatal(err)
	}
	r := Recipe{Name: "Trial", Columns: 2, Rows: 1, Palette: tile.NewProject().Palette, PreviewPaletteID: "preview"}
	a := checkReplay(t, encode(t, image.NewGray(image.Rect(0, 0, 16, 8))), nil, r, nil)
	p, err := a.Project()
	if err != nil {
		t.Fatal(err)
	}
	if err = m.SetGraphics(p); err != nil {
		t.Fatal(err)
	}
	build := func() []byte {
		data, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(path, data, 0644); err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(root, "game.sms")
		if err = rombuild.Build(path, out); err != nil {
			t.Fatal(err)
		}
		return read(t, out)
	}
	with := build()
	reopened, err := rombuild.ReadProject(path)
	if err != nil {
		t.Fatal(err)
	}
	q, _, err := reopened.Graphics()
	if err != nil || !reflect.DeepEqual(q, p) || q.Catalog.Sets[0].PreviewPaletteIDs[0] != "preview" {
		t.Fatalf("workspace round trip: %v", err)
	}
	m.Tiles.Catalog.Sheets = nil
	if !bytes.Equal(with, build()) {
		t.Fatal("sheet changed cartridge")
	}
}

func TestNativeCropPadding(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 16, 8))
	img.SetGray(9, 2, color.Gray{Y: 255})
	img.SetGray(10, 2, color.Gray{Y: 255})
	bg := byte(2)
	recipe := Recipe{Name: "Partial", Native: true, Columns: 2, Rows: 1, Crop: image.Rect(1, 2, 10, 6), Palette: [tile.Colors]byte{0, 63, 3}, Background: &bg}
	r := checkReplay(t, encode(t, img), nil, recipe, nil)
	last := r.Patterns[r.Cells[1].Pattern]
	if last[0] != 1 || last[1] != bg || last[8] != 0 || last[32] != bg {
		t.Fatal(last)
	}
	recipe.Columns = 1
	if _, err := Convert(encode(t, img), nil, recipe, nil); err == nil {
		t.Fatal("accepted clipped grid")
	}
}

func TestReviewPixelOrigins(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 16, 8))
	img.SetNRGBA(1, 0, color.NRGBA{A: 255})
	img.SetNRGBA(2, 0, color.NRGBA{A: 128})
	bg := byte(0)
	recipe := Recipe{Name: "Origins", Columns: 1, Rows: 1, Native: true, Crop: image.Rect(1, 0, 4, 1), Background: &bg}
	data := encode(t, img)
	result, src, err := ConvertWithSource(data, nil, recipe, nil)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := Convert(data, nil, recipe, nil)
	if err != nil || !reflect.DeepEqual(result, plain) {
		t.Fatal("review changed conversion", err)
	}
	if len(src.Origins) != 64 || !reflect.DeepEqual(src.Origins[:4], []PixelOrigin{Opaque, PartialAlpha, Transparent, Padding}) || src.Origins[8] != Padding {
		t.Fatal(src.Origins)
	}
	recipe.Native = false
	recipe.Crop = img.Bounds()
	_, src, err = ConvertWithSource(data, nil, recipe, nil)
	if err != nil || src.Origins[0] != PartialAlpha || src.Origins[2] != Transparent {
		t.Fatal(src.Origins, err)
	}
	recipe.ExactGrid = true
	_, src, err = ConvertWithSource(data, nil, recipe, nil)
	if err != nil || src.Origins[0] != Opaque {
		t.Fatal(src.Origins, err)
	}
}

func TestSpriteConversionReservesZero(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 5, 1))
	src.Set(0, 0, color.Black)
	src.Set(1, 0, color.White)
	src.Set(2, 0, color.NRGBA{A: 128})
	src.Set(4, 0, color.Black)
	data := encode(t, src)
	recipe := Recipe{Name: "Sprite", Sprite: true, Native: true, Columns: 1, Rows: 1, Slot: 1, Palette: [16]byte{0, 1, 63, 0},
		Corrections: []Correction{{Pixel: Pixel{X: 4, Y: 0, Index: 0}, Scope: "local"}}}
	got := checkReplay(t, data, nil, recipe, make([]byte, 64))
	if got.Cells[0].Palette != 1 || got.Patterns[0] != (tile.Tile{3, 2, 3}) {
		t.Fatal("opaque, partial, transparent, erased and padded pixels", got.Patterns)
	}
	recipe.Slot = 0
	if _, err := Convert(data, nil, recipe, nil); err == nil {
		t.Fatal("accepted palette 0")
	}
	recipe.Slot = 1
	bg := byte(4)
	recipe.Background = &bg
	if _, err := Convert(data, nil, recipe, nil); err == nil {
		t.Fatal("accepted a nonzero transparent index")
	}
	recipe.Sprite = false
	recipe.Background = new(byte)
	normal := checkReplay(t, data, nil, recipe, nil)
	if normal.Patterns[0][0] != 0 || normal.Patterns[0][3] != 0 {
		t.Fatal("palette 1 backgrounds must still allow index zero")
	}
}
