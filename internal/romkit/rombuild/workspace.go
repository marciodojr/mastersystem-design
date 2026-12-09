package rombuild

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild/gocompile"
)

// ValidateWorkspace checks the single-file workspace format and editable assets.
func (m Manifest) ValidateWorkspace() error {
	if strings.TrimSpace(m.Name) == "" {
		return errors.New("workspace manifest requires a name")
	}
	for _, source := range m.Sources {
		path := filepath.ToSlash(filepath.Clean(source))
		if !strings.HasPrefix(path, "cmd/") && !strings.HasPrefix(path, "internal/") {
			return fmt.Errorf("workspace source %q must be under cmd/ or internal/", source)
		}
	}
	if m.Tiles != nil {
		if _, _, err := m.Tiles.Encode(); err != nil {
			return fmt.Errorf("workspace tiles: %w", err)
		}
	}
	if m.Sound != nil {
		if err := m.Sound.Validate(); err != nil {
			return fmt.Errorf("workspace sound: %w", err)
		}
	}
	_, err := m.buildAssets("")
	return err
}

func (m Manifest) buildAssets(root string) ([]gocompile.Asset, error) {
	if m.Name == "" {
		return loadAssets(root, m.Assets)
	}
	var tiles, palette []byte
	if m.Tiles != nil {
		var err error
		tiles, palette, err = m.Tiles.Encode()
		if err != nil {
			return nil, err
		}
	}
	paths := make(map[string]bool)
	return collectAssets(m.Assets, func(asset Asset, _ int) ([]byte, error) {
		path := filepath.Clean(asset.Path)
		if filepath.Dir(path) != filepath.Join("build", "assets") || paths[path] {
			return nil, fmt.Errorf("workspace asset %q requires a unique file under build/assets", asset.Name)
		}
		paths[path] = true
		switch asset.Type {
		case "tiles":
			return tiles, nil
		case "palette":
			return palette, nil
		case "psg":
			name := m.Effects[asset.Name]
			if m.Sound != nil && name != "" {
				for _, effect := range m.Sound.Effects {
					if effect.Name == name {
						return effect.Project().Encode()
					}
				}
			}
			return nil, fmt.Errorf("PSG asset %q requires an existing named effect (got %q)", asset.Name, name)
		default:
			return nil, fmt.Errorf("unsupported asset type %q", asset.Type)
		}
	})
}

func writeWorkspaceAssets(root string, exports []Asset, assets []gocompile.Asset) error {
	if len(exports) == 0 {
		return nil
	}
	dir := root
	for _, part := range []string{"build", "assets"} {
		dir = filepath.Join(dir, part)
		if err := os.Mkdir(dir, 0755); err != nil && !errors.Is(err, os.ErrExist) {
			return err
		}
		info, err := os.Lstat(dir)
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return fmt.Errorf("workspace output path %q must be a directory", dir)
		}
	}
	staging, err := os.MkdirTemp(dir, ".smsengine-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	for i, export := range exports {
		if err := os.WriteFile(filepath.Join(staging, filepath.Base(export.Path)), assets[i].Data, 0644); err != nil {
			return err
		}
	}
	for _, export := range exports {
		name := filepath.Base(export.Path)
		if err := os.Rename(filepath.Join(staging, name), filepath.Join(dir, name)); err != nil {
			return err
		}
	}
	return nil
}
