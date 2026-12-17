package projectassets

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// PaletteID is local to one project. Zero means an unset preview.
type PaletteID = tile.PaletteID

type Palette struct {
	ID     PaletteID         `json:"id"`
	Name   string            `json:"name"`
	Colors [tile.Colors]byte `json:"colors"`
}

// Decode through a slice because encoding/json pads or truncates fixed arrays.
func (p *Palette) UnmarshalJSON(data []byte) error {
	var raw struct {
		ID     PaletteID `json:"id"`
		Name   string    `json:"name"`
		Colors []*int    `json:"colors"`
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(&raw); err != nil {
		return err
	}
	if len(raw.Colors) != tile.Colors {
		return fmt.Errorf("palette %d expected %d colors, got %d", raw.ID, tile.Colors, len(raw.Colors))
	}
	next := Palette{ID: raw.ID, Name: raw.Name}
	for i, n := range raw.Colors {
		if n == nil {
			return fmt.Errorf("palette %d missing color %d", raw.ID, i)
		}
		if *n < 0 || *n > 63 {
			return fmt.Errorf("palette %d color %d has value %d outside 0–63", raw.ID, i, *n)
		}
		next.Colors[i] = byte(*n)
	}
	*p = next
	return nil
}

// Palettes keeps the map's selection separate from asset order.
// Both slots may refer to the same asset.
type Palettes struct {
	Assets []Palette   `json:"assets"`
	Slots  []PaletteID `json:"slots"`
}

// NewPalettes starts both slots on the same editable asset.
func NewPalettes(colors [tile.Colors]byte) *Palettes {
	return &Palettes{Assets: []Palette{{ID: 1, Name: "Primary", Colors: colors}}, Slots: []PaletteID{1, 1}}
}

// Resolve validates the whole catalog, including assets unused by this map.
func (p Palettes) Resolve() (tile.PalettePair, error) {
	var pair tile.PalettePair
	if len(p.Slots) != 2 {
		return pair, fmt.Errorf("map requires two palette slots, got %d", len(p.Slots))
	}
	byID := make(map[PaletteID][tile.Colors]byte, len(p.Assets))
	for i, a := range p.Assets {
		if a.ID == 0 || strings.TrimSpace(a.Name) == "" {
			return pair, fmt.Errorf("palette asset %d requires a positive ID and name", i)
		}
		if _, ok := byID[a.ID]; ok {
			return pair, fmt.Errorf("duplicate palette ID %d", a.ID)
		}
		for j, v := range a.Colors {
			if v > 63 {
				return pair, fmt.Errorf("palette %d color %d has value %d outside 0–63", a.ID, j, v)
			}
		}
		byID[a.ID] = a.Colors
	}
	for slot, id := range p.Slots {
		colors, ok := byID[id]
		if !ok {
			return tile.PalettePair{}, fmt.Errorf("map slot %d references missing palette %d", slot, id)
		}
		pair[slot] = colors
	}
	return pair, nil
}

// Clone isolates the two slices owned by a catalog snapshot.
func (p Palettes) Clone() Palettes {
	return Palettes{Assets: slices.Clone(p.Assets), Slots: slices.Clone(p.Slots)}
}

func (p Palettes) Index(id PaletteID) int {
	return slices.IndexFunc(p.Assets, func(a Palette) bool { return a.ID == id })
}

// Add copies colors and allocates a project identity independent of library IDs.
func (p *Palettes) Add(name string, colors [tile.Colors]byte) (PaletteID, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, fmt.Errorf("enter a palette name")
	}
	var last PaletteID
	for _, a := range p.Assets {
		if strings.EqualFold(a.Name, name) {
			return 0, fmt.Errorf("palette %q already exists", name)
		}
		last = max(last, a.ID)
	}
	if last == ^PaletteID(0) {
		return 0, fmt.Errorf("palette IDs exhausted")
	}
	for i, c := range colors {
		if c > 63 {
			return 0, fmt.Errorf("color %d has value %d outside 0–63", i, c)
		}
	}
	id := last + 1
	p.Assets = append(p.Assets, Palette{ID: id, Name: name, Colors: colors})
	return id, nil
}

func (p *Palettes) Rename(id PaletteID, name string) error {
	name = strings.TrimSpace(name)
	i := p.Index(id)
	if i < 0 || name == "" {
		return fmt.Errorf("choose a palette and enter a name")
	}
	for _, a := range p.Assets {
		if a.ID != id && strings.EqualFold(name, a.Name) {
			return fmt.Errorf("palette %q already exists", name)
		}
	}
	p.Assets[i].Name = name
	return nil
}

// Remove validates replacement before changing either slot.
func (p *Palettes) Remove(id, replacement PaletteID) error {
	i := p.Index(id)
	if i < 0 {
		return fmt.Errorf("missing palette %d", id)
	}
	if slices.Contains(p.Slots, id) && (replacement == id || p.Index(replacement) < 0) {
		return fmt.Errorf("select another palette for the active slots")
	}
	for slot, current := range p.Slots {
		if current == id {
			p.Slots[slot] = replacement
		}
	}
	p.Assets = slices.Delete(p.Assets, i, i+1)
	return nil
}
