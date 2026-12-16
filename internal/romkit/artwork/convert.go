// Package artwork converts static images to editable Mode 4 tile sheets.
package artwork

import (
	"crypto/sha256"
	"fmt"
	"image"
	"math"
	"slices"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// Version 2 reduces source RGB to the SMS gamut before sampling.
const Version = 2

// Recipe is also the replay record. Zero digests and version are filled on
// first conversion. Crop uses exclusive upper bounds, in source pixels.
type Recipe struct {
	Version          int               `json:"version"`
	Name             string            `json:"name"`
	SourceSHA256     string            `json:"sourceSHA256"`
	MaskSHA256       string            `json:"maskSHA256,omitempty"`
	Crop             image.Rectangle   `json:"crop"`
	Columns          int               `json:"columns"`
	Rows             int               `json:"rows"`
	Optimize         bool              `json:"optimize,omitempty"`
	Native           bool              `json:"native,omitempty"`
	ExactGrid        bool              `json:"exactGrid"`
	Palette          [tile.Colors]byte `json:"palette"`
	Slot             byte              `json:"slot"`
	PreviewPaletteID string            `json:"previewPaletteId,omitempty"`
	Sprite           bool              `json:"sprite,omitempty"` // reserve zero for transparent samples in palette 1
	Background       *byte             `json:"background,omitempty"`
	Corrections      []Correction      `json:"corrections,omitempty"`
	Overrides        []Pixel           `json:"overrides,omitempty"`
}

type Pixel struct {
	X     int  `json:"x"`
	Y     int  `json:"y"`
	Index byte `json:"index"`
}

type Ambiguity struct {
	Pixel
	Candidates []byte
}

type Cell struct {
	Pattern   int            `json:"pattern"` // zero-based within this set
	Transform tile.Transform `json:"transform,omitempty"`
	Palette   byte           `json:"palette"`
}

type Result struct {
	ColorRMSE   float64
	Usage       Usage
	Recipe      Recipe
	Patterns    []tile.Tile
	Cells       []Cell
	Ambiguities []Ambiguity
}

// Project resolves portable pattern numbers to local IDs for a standalone
// editable set. Its sheet lives in the project catalog, outside CopySet.
func (r Result) Project() (tile.Project, error) {
	p := tile.Project{Palette: r.Recipe.Palette, Tiles: slices.Clone(r.Patterns)}
	p.EnsureCatalog()
	set := &p.Catalog.Sets[0]
	set.Name = r.Recipe.Name
	if r.Recipe.Slot > 1 {
		return tile.Project{}, fmt.Errorf("invalid palette slot")
	}
	set.PreviewPaletteIDs[r.Recipe.Slot] = r.Recipe.PreviewPaletteID
	sheet := tile.Sheet{Optimize: r.Recipe.Optimize, Set: set.ID, Columns: r.Recipe.Columns, Rows: r.Recipe.Rows}
	for _, c := range r.Cells {
		if c.Pattern < 0 || c.Pattern >= len(p.Tiles) {
			return tile.Project{}, fmt.Errorf("invalid sheet pattern %d", c.Pattern)
		}
		sheet.Cells = append(sheet.Cells, tile.SheetCell{TileID: p.Catalog.Slots[c.Pattern].ID, Transform: c.Transform, Palette: c.Palette})
	}
	p.Catalog.Sheets = []tile.Sheet{sheet}
	if err := p.Validate(); err != nil {
		return tile.Project{}, err
	}
	return p, nil
}

// Convert accepts a source-sized grayscale coverage mask. Optional original
// indices are in displayed pixel order, including repeated cells. Preserved
// tie choices become explicit overrides so replay needs no previous project.
func Convert(source, mask []byte, recipe Recipe, original []byte) (Result, error) {
	return convert(source, mask, recipe, original, nil)
}

// PixelOrigin describes coverage before blending, palette mapping and corrections.
type PixelOrigin uint8

const (
	Opaque PixelOrigin = iota
	Transparent
	PartialAlpha
	Padding
)

// SourceImages retains full source images and the row-major output origins for review.
type SourceImages struct {
	Original, Sampled image.Image
	Origins           []PixelOrigin
}

// ImportSheet plans a new editable sheet. ROMKit chooses pattern reuse for
// imports. Explicit conversions and recipe replay retain their own settings.
func ImportSheet(source []byte, recipe Recipe) (Result, SourceImages, error) {
	recipe.Optimize = true
	return ConvertWithSource(source, nil, recipe, nil)
}

// ConvertWithSource retains both images from the same decode for review.
func ConvertWithSource(source, mask []byte, recipe Recipe, original []byte) (Result, SourceImages, error) {
	var images SourceImages
	result, err := convert(source, mask, recipe, original, &images)
	if err != nil {
		return Result{}, SourceImages{}, err
	}
	return result, images, nil
}

func convert(source, mask []byte, recipe Recipe, original []byte, images *SourceImages) (Result, error) {
	in, edits, err := recipe.prepare(source, mask, original)
	if err != nil {
		return Result{}, err
	}
	decoded := in.src
	if recipe.Version >= 2 {
		in.src = smsSource(in.src, images != nil)
	}
	if images != nil {
		*images = SourceImages{Original: decoded, Sampled: in.src, Origins: make([]PixelOrigin, in.width*in.height)}
	}
	w := in.width
	result := Result{Recipe: recipe}
	samples := make([][3]byte, w*in.height)
	index := newPatternIndex(recipe.Optimize)
	for row := range recipe.Rows {
		for col := range recipe.Columns {
			var pattern tile.Tile
			for i := range pattern {
				x, y := col*tile.Side+i%tile.Side, row*tile.Side+i/tile.Side
				if recipe.Native && (x >= in.crop.Dx() || y >= in.crop.Dy()) {
					if images != nil {
						images.Origins[y*w+x] = Padding
					}
					var bg byte
					if recipe.Background != nil {
						bg = *recipe.Background
					}
					if v, ok := edits[image.Pt(x, y)]; ok {
						bg = v
					}
					pattern[i] = bg
					for k, v := range channels(recipe.Palette[bg]) {
						samples[y*w+x][k] = byte(v)
					}
					continue
				}
				rgb, origin, err := in.sample(x, y)
				if images != nil {
					images.Origins[y*w+x] = origin
				}
				if err != nil {
					return Result{}, err
				}
				samples[y*w+x] = [3]byte{byte(rgb[0]), byte(rgb[1]), byte(rgb[2])}
				if v, ok := edits[image.Pt(x, y)]; ok {
					pattern[i] = v
					continue
				}
				if recipe.Sprite && origin == Transparent {
					pattern[i] = 0
					continue
				}
				candidates := nearest(rgb, recipe.Palette, recipe.Sprite)
				chosen := candidates[0]
				if len(candidates) > 1 {
					if original != nil && slices.Contains(candidates, original[y*w+x]) {
						chosen = original[y*w+x]
						if chosen != candidates[0] {
							result.Recipe.Overrides = append(result.Recipe.Overrides, Pixel{x, y, chosen})
						}
					}
					result.Ambiguities = append(result.Ambiguities, Ambiguity{Pixel{x, y, chosen}, candidates})
				}
				pattern[i] = chosen
			}
			cell, added := index.lookup(pattern, len(result.Patterns))
			if added {

				result.Patterns = append(result.Patterns, pattern)
			}
			cell.Palette = recipe.Slot
			result.Cells = append(result.Cells, cell)
		}
	}
	result.Usage = index.usage(len(result.Cells), len(result.Patterns))
	if err := result.correct(); err != nil {
		return Result{}, err
	}
	var squared int64
	for i, c := range result.Cells {
		pattern := c.Transform.Apply(result.Patterns[c.Pattern])
		for j, id := range pattern {
			x, y := i%recipe.Columns*8+j%8, i/recipe.Columns*8+j/8
			for k, v := range channels(recipe.Palette[id]) {
				delta := v - int(samples[y*w+x][k])
				squared += int64(delta * delta)
			}
		}
	}
	result.ColorRMSE = math.Sqrt(float64(squared) / float64(3*len(samples)))
	return result, nil
}

func (recipe *Recipe) prepare(source, mask, original []byte) (sampler, map[image.Point]byte, error) {
	if recipe.Version < 0 || recipe.Version > Version {
		return sampler{}, nil, fmt.Errorf("unknown recipe version %d", recipe.Version)
	}
	replay := recipe.Version != 0
	if !replay {
		recipe.Version = Version
	}
	recipe.Name = strings.TrimSpace(recipe.Name)
	if recipe.Name == "" || recipe.Slot > 1 || recipe.Background != nil && *recipe.Background >= tile.Colors {
		return sampler{}, nil, fmt.Errorf("invalid set name, palette slot or background index")
	}
	if recipe.Sprite {
		if recipe.Slot != 1 || recipe.Background != nil && *recipe.Background != 0 {
			return sampler{}, nil, fmt.Errorf("sprite artwork requires palette 1 and transparent index 0")
		}
		recipe.Background = new(byte)
	}
	for i, c := range recipe.Palette {
		if c > 63 {
			return sampler{}, nil, fmt.Errorf("palette index %d exceeds six bits", i)
		}
	}
	if recipe.Columns <= 0 || recipe.Rows <= 0 || recipe.Columns > 65536/recipe.Rows {
		return sampler{}, nil, fmt.Errorf("target must contain 1–65536 cells")
	}
	w, h := recipe.Columns*tile.Side, recipe.Rows*tile.Side
	if original != nil && len(original) != w*h {
		return sampler{}, nil, fmt.Errorf("original indices must cover %d × %d pixels", w, h)
	}
	for _, v := range original {
		if v >= tile.Colors {
			return sampler{}, nil, fmt.Errorf("invalid original index %d", v)
		}
	}
	edits := make(map[image.Point]byte, len(recipe.Overrides))
	for _, p := range recipe.Overrides {
		at := image.Pt(p.X, p.Y)
		if _, exists := edits[at]; exists || !at.In(image.Rect(0, 0, w, h)) || p.Index >= tile.Colors {
			return sampler{}, nil, fmt.Errorf("invalid or duplicate override at %v", at)
		}
		edits[at] = p.Index
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(source))
	var maskDigest string
	if mask != nil {
		maskDigest = fmt.Sprintf("%x", sha256.Sum256(mask))
	}
	if (replay || recipe.SourceSHA256 != "") && recipe.SourceSHA256 != digest {
		return sampler{}, nil, fmt.Errorf("source digest mismatch")
	}
	if (replay || recipe.MaskSHA256 != "") && recipe.MaskSHA256 != maskDigest {
		return sampler{}, nil, fmt.Errorf("mask digest mismatch")
	}
	recipe.SourceSHA256, recipe.MaskSHA256 = digest, maskDigest
	in, err := load(source, mask, *recipe, w, h)
	if err != nil {
		return sampler{}, nil, err
	}
	recipe.Crop = in.crop
	recipe.Overrides = slices.Clone(recipe.Overrides)
	if recipe.Background != nil {
		v := *recipe.Background
		recipe.Background = &v
	}
	return in, edits, nil
}
