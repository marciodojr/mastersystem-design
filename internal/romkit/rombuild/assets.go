package rombuild

import (
	"fmt"
	"io"
	"os"
	"regexp"

	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild/gocompile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

var identifier = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*$`)

func loadAssets(root string, assets []Asset, capacity int) ([]gocompile.Asset, error) {
	return collectAssets(assets, capacity, false, func(export Asset, remaining int) ([]byte, error) {
		path, err := projectFile(root, export.Path)
		if err != nil {
			return nil, err
		}
		return readAsset(path, remaining)
	})
}

func collectAssets(assets []Asset, capacity int, deferGraphics bool, dataFor func(Asset, int) ([]byte, error)) ([]gocompile.Asset, error) {
	seen := make(map[string]bool)
	rawSize, savings := 0, 0
	var loaded []gocompile.Asset
	for _, export := range assets {
		label := fmt.Sprintf("asset %q", export.Name)
		if export.Room != "" {
			label = fmt.Sprintf("room %q: %s", export.Room, label)
		}
		if !identifier.MatchString(export.Name) || seen[export.Name] {
			return nil, fmt.Errorf("invalid or duplicate asset name %q", export.Name)
		}
		seen[export.Name] = true
		// Environment exports are words even when the linker can store bytes.
		// Bound raw reads here and let the linker check the final image size.
		limit := capacity - (rawSize - savings)
		if export.Type == "environment" {
			limit = min(tilemap.EnvironmentSize, 2*limit)
		}
		data, err := dataFor(export, limit)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", label, err)
		}
		// Over-budget editor snapshots have already validated every source
		// cell and asset binding. No hardware bytes exist for these two kinds.
		if deferGraphics && (export.Type == "tiles" || export.Type == "tilemap") {
			continue
		}
		if len(data) > limit {
			return nil, fmt.Errorf("%s exceeds remaining cartridge capacity", label)
		}
		if err := validateAsset(export.Type, data); err != nil {
			return nil, fmt.Errorf("%s: %w", label, err)
		}
		rawSize += len(data)
		if export.Type == "environment" {
			savings += len(data) / 2
		}
		loaded = append(loaded, gocompile.Asset{Name: export.Name, Kind: export.Type, Data: data})
	}
	if rawSize > capacity && !gocompile.CanPackEnvironments(loaded) {
		return nil, fmt.Errorf("asset data exceeds remaining cartridge capacity with 16-bit environment flags")
	}
	return loaded, nil
}

func readAsset(path string, remaining int) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, int64(remaining)+1))
	if err != nil {
		return nil, err
	}
	if len(data) > remaining {
		return nil, fmt.Errorf("asset %q exceeds remaining cartridge capacity", path)
	}
	return data, nil
}

func validateAsset(kind string, data []byte) error {
	switch kind {
	case "tilemap":
		return tilemap.Validate(data)
	case "environment":
		return tilemap.ValidateEnvironment(data)
	case "actorlib":
		return actor.ValidateEncoding(data)
	case "entities":
		return tilemap.ValidateEntities(data)
	case "tiles":
		if len(data) > 0 && len(data)%32 == 0 {
			return nil
		}
		return fmt.Errorf("tiles must contain whole, nonempty 32-byte patterns")
	case "palette", "palette1":
		if len(data) == 16 {
			for _, color := range data {
				if color > 0x3f {
					return fmt.Errorf("palette color %#02x exceeds six bits", color)
				}
			}
			return nil
		}
		return fmt.Errorf("palette must have exactly 16 colors")
	case "psg":
		for len(data) > 0 {
			if data[0] == 0 {
				if len(data) == 1 {
					return nil
				}
				return fmt.Errorf("extra data after PSG terminator")
			}
			if len(data) < 2 || int(data[1])+2 > len(data) {
				return fmt.Errorf("truncated PSG record")
			}
			data = data[int(data[1])+2:]
		}
		return fmt.Errorf("missing PSG terminator")
	default:
		return fmt.Errorf("unsupported asset type %q", kind)
	}
}
