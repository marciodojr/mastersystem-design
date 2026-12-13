package assetlibrary

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

const palettes = "palettes"
const artworkVersion = 3

func (library Library) Palettes() ([]Entry, error) { return library.entries(palettes) }

func readArtwork(path string, dst any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(dst); err != nil {
		return err
	}
	if d.Decode(new(any)) != io.EOF {
		return fmt.Errorf("unexpected data after %s", path)
	}
	return nil
}

func writeArtwork(path string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0644)
}

// Preview publications share one immutable asset per ordered color sequence.
func paletteID(colors [tile.Colors]byte) string {
	hash := sha256.Sum256(colors[:])
	return hex.EncodeToString(hash[:])
}

func (library Library) PublishPalette(name string, colors [tile.Colors]byte) error {
	if library.Dir == "" || strings.TrimSpace(name) == "" {
		return fmt.Errorf("palette publication requires a library and name")
	}
	for i, c := range colors {
		if c > 63 {
			return fmt.Errorf("invalid palette color %d", i)
		}
	}
	entry := Entry{ID: paletteID(colors), Name: name, Kind: palettes}
	err := library.publish(entry, func(path string) error {
		return writeArtwork(path, struct {
			Version int               `json:"version"`
			Colors  [tile.Colors]byte `json:"colors"`
		}{artworkVersion, colors})
	})
	if err != nil {
		// A concurrent or earlier publication may already own this exact palette.
		if existing, e := library.LoadPalette(entry); e == nil && existing == colors {
			return nil
		}
	}
	return err
}

func (library Library) LoadPalette(entry Entry) ([tile.Colors]byte, error) {
	var colors [tile.Colors]byte
	if entry.Kind != palettes || validateID(entry.ID) != nil {
		return colors, fmt.Errorf("invalid palette entry")
	}
	var data struct {
		Version int    `json:"version"`
		Colors  []*int `json:"colors"`
	}
	if err := readArtwork(library.projectPath(palettes, entry.ID), &data); err != nil {
		return colors, err
	}
	if data.Version != artworkVersion || len(data.Colors) != tile.Colors {
		return colors, fmt.Errorf("expected version %d and 16 colors", artworkVersion)
	}
	for i, v := range data.Colors {
		if v == nil || *v < 0 || *v > 63 {
			return colors, fmt.Errorf("invalid preview color %d", i)
		}
		colors[i] = byte(*v)
	}
	if paletteID(colors) != entry.ID {
		return colors, fmt.Errorf("palette contents differ from publication %s", entry.ID)
	}
	return colors, nil
}
