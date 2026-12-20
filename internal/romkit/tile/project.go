// Package tile edits and exports Sega Master System Mode 4 tile projects.
package tile

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	Side     = 8
	Colors   = 16
	MaxTiles = 512
	// Logical sheet positions can exceed VRAM. Only the exporter assigns
	// hardware slots, after removing unused and matching artwork.
	maxArtworkSlots = MaxSheetCells
)

// PalettePair holds the resolved Mode 4 banks in CRAM order.
// Sprites always read the second bank, even on maps using only the first.
type PalettePair [2][Colors]byte

// CRAM packs both banks for export. Entries already use the SMS 00BBGGRR format.
func (p PalettePair) CRAM() [2 * Colors]byte {
	var data [2 * Colors]byte
	copy(data[:Colors], p[0][:])
	copy(data[Colors:], p[1][:])
	return data
}

// Tile stores color indices in left-to-right, top-to-bottom order.
type Tile [Side * Side]byte

// Patterns stores workspace artwork independently of the map's palettes.
type Patterns struct {
	Tiles   []Tile   `json:"tiles"`
	Catalog *Catalog `json:"catalog"`
}

// UnmarshalJSON rejects missing and excess pixels before array conversion.
func (t *Tile) UnmarshalJSON(data []byte) error {
	var pixels []*int
	if err := json.Unmarshal(data, &pixels); err != nil {
		return err
	}
	if len(pixels) != len(t) {
		return fmt.Errorf("expected 64 pixels, got %d", len(pixels))
	}
	var next Tile
	for i, v := range pixels {
		if v == nil {
			return fmt.Errorf("missing pixel %d", i)
		}
		if *v < 0 || *v >= Colors {
			return fmt.Errorf("pixel %d has index %d outside 0–15", i, *v)
		}
		next[i] = byte(*v)
	}
	*t = next
	return nil
}

// Project stores an ordered tile set and one shared SMS palette.
type Project struct {
	Palette [Colors]byte
	Tiles   []Tile
	Catalog *Catalog
}

// Clone returns an independent editable snapshot, including the catalog.
func (project Project) Clone() Project {
	project.Tiles = slices.Clone(project.Tiles)
	if project.Catalog != nil {
		catalog := *project.Catalog
		catalog.Sheets = slices.Clone(catalog.Sheets)
		for i, s := range catalog.Sheets {
			catalog.Sheets[i] = s.clone()
		}
		catalog.Sets = slices.Clone(catalog.Sets)
		catalog.Slots = slices.Clone(catalog.Slots)
		project.Catalog = &catalog
	}
	return project
}

func NewProject() Project {
	return Project{
		Palette: [Colors]byte{0x00, 0x3f, 0x03, 0x0c, 0x30, 0x0f, 0x33, 0x3c, 0x15, 0x2a, 0x07, 0x1c, 0x31, 0x1b, 0x2d, 0x3a},
		Tiles:   []Tile{{}},
	}
}

// Load reads a version 1 tile project with exact array sizes.
func Load(path string) (Project, error) {
	file, err := os.Open(path)
	if err != nil {
		return Project{}, err
	}
	defer file.Close()
	return decodeProject(file)
}

// UnmarshalJSON reads the version 1 editable project embedded in a workspace.
func (project *Project) UnmarshalJSON(data []byte) error {
	decoded, err := decodeProject(bytes.NewReader(data))
	if err == nil {
		*project = decoded
	}
	return err
}

func decodeProject(reader io.Reader) (Project, error) {
	var input struct {
		Version int      `json:"version"`
		Palette []*int   `json:"palette"`
		Tiles   []Tile   `json:"tiles"`
		Catalog *Catalog `json:"catalog"`
	}
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		return Project{}, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return Project{}, fmt.Errorf("unexpected data after tile project")
	}
	if input.Version != 1 || len(input.Palette) != Colors || len(input.Tiles) < 1 || len(input.Tiles) > maxArtworkSlots {
		return Project{}, fmt.Errorf("expected version 1, %d palette colors, and 1–%d tiles", Colors, maxArtworkSlots)
	}

	if input.Catalog == nil {
		return Project{}, fmt.Errorf("tile project requires a catalog")
	}
	if err := input.Catalog.validate(len(input.Tiles)); err != nil {
		return Project{}, err
	}
	project := Project{Tiles: input.Tiles, Catalog: input.Catalog}
	for index, value := range input.Palette {
		if value == nil || *value < 0 || *value > 0x3f {
			return Project{}, fmt.Errorf("palette entry %d is outside 0–63", index)
		}
		project.Palette[index] = byte(*value)
	}
	return project, project.validate()
}

// Validate checks the editable project including any catalog metadata.
func (project Project) Validate() error {
	if err := project.validate(); err != nil {
		return err
	}
	return project.Catalog.validate(len(project.Tiles))
}

// MarshalJSON writes the editable project in its version 1 format.
func (project Project) MarshalJSON() ([]byte, error) {
	project.EnsureCatalog()
	if err := project.Validate(); err != nil {
		return nil, err
	}
	return json.Marshal(struct {
		Version int          `json:"version"`
		Palette [Colors]byte `json:"palette"`
		Tiles   []Tile       `json:"tiles"`
		Catalog *Catalog     `json:"catalog"`
	}{1, project.Palette, project.Tiles, project.Catalog})
}

// Save writes a complete project before replacing the previous file.
func (project Project) Save(path string) error {
	if err := project.validate(); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".tile-project-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encoder := json.NewEncoder(file)
	if err := encoder.Encode(project); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

// Encode returns the packed tiles and palette used by snapshot exports.
func (project Project) Encode() ([]byte, []byte, error) {
	if len(project.Tiles) > MaxTiles {
		return nil, nil, fmt.Errorf("export exceeds %d pattern slots", MaxTiles)
	}
	if err := project.validate(); err != nil {
		return nil, nil, err
	}
	return encodeTiles(project.Tiles), project.Palette[:], nil
}

// Export writes tiles.bin and palette.bin to a new snapshot directory.
func (project Project) Export(dir string) (string, error) {
	tiles, palette, err := project.Encode()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	scratch, err := os.MkdirTemp(dir, ".tile-export-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(scratch)
	if err := os.WriteFile(filepath.Join(scratch, "tiles.bin"), tiles, 0o644); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(scratch, "palette.bin"), palette, 0o644); err != nil {
		return "", err
	}
	destination := filepath.Join(dir, "tiles-"+strings.TrimPrefix(filepath.Base(scratch), ".tile-export-"))
	if err := os.Rename(scratch, destination); err != nil {
		return "", err
	}
	return destination, nil
}

func (project Project) validate() error {
	if len(project.Tiles) < 1 || len(project.Tiles) > maxArtworkSlots {
		return fmt.Errorf("expected 1–%d artwork positions", maxArtworkSlots)
	}
	if len(project.Tiles) > MaxTiles {
		if project.Catalog == nil || len(project.Catalog.Slots) != len(project.Tiles) {
			return fmt.Errorf("expected 1–%d tiles", MaxTiles)
		}
		for _, slot := range project.Catalog.Slots[MaxTiles:] {
			if !slot.SheetOnly {
				return fmt.Errorf("fixed tile exceeds %d pattern slots", MaxTiles)
			}
		}
	}
	for index, value := range project.Palette {
		if value > 0x3f {
			return fmt.Errorf("palette entry %d is outside 0–63", index)
		}
	}
	for index, pattern := range project.Tiles {
		for _, value := range pattern {
			if value >= Colors {
				return fmt.Errorf("tile %d contains a color index above 15", index+1)
			}
		}
	}
	return nil
}

func encodeTiles(tiles []Tile) []byte {
	encoded := make([]byte, 0, len(tiles)*32)
	for _, pattern := range tiles {
		for row := 0; row < Side; row++ {
			var planes [4]byte
			for x := 0; x < Side; x++ {
				value := pattern[row*Side+x]
				for plane := range planes {
					planes[plane] |= ((value >> plane) & 1) << (7 - x)
				}
			}
			encoded = append(encoded, planes[:]...)
		}
	}
	return encoded
}
