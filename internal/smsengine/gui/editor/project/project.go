// Package project opens, saves and builds editor projects without a display.
package project

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

const ManifestName = "smsengine.json"

type Config = rombuild.Manifest
type Project struct {
	Manifest string
	Root     string
	Output   string
}

func Open(dir string) (Project, error) {
	return open(dir, true)
}

// Existing never initializes an empty or missing folder.
func Existing(dir string) (Project, error) { return open(dir, false) }

func open(dir string, create bool) (Project, error) {
	if dir == "" {
		return Project{}, errors.New("project folder is empty. Pass a folder or use . for the current directory")
	}
	root, err := filepath.Abs(dir)
	if err != nil {
		return Project{}, err
	}
	p := Project{Root: root, Manifest: filepath.Join(root, ManifestName), Output: filepath.Join(root, "build", "game.sms")}
	info, err := os.Lstat(p.Manifest)
	if create && errors.Is(err, os.ErrNotExist) {
		return Create(root)
	}
	if err != nil {
		return Project{}, err
	}
	if !info.Mode().IsRegular() {
		return Project{}, fmt.Errorf("%s must be a regular file", p.Manifest)
	}
	if _, err := p.ReadConfig(); err != nil {
		return Project{}, err
	}
	return p, nil
}

// StarterPalettes returns a fresh pair for an empty project. Corresponding
// inks have similar roles, so the same tiles work with either color scheme.
func StarterPalettes() *projectassets.Palettes {
	return &projectassets.Palettes{
		Assets: []projectassets.Palette{
			{ID: 1, Name: "Fern", Colors: [tile.Colors]byte{
				0x00, 0x3f, 0x10, 0x14, 0x18, 0x1d, 0x2e, 0x02,
				0x07, 0x0b, 0x1f, 0x2f, 0x06, 0x15, 0x3e, 0x39,
			}},
			{ID: 2, Name: "Ember", Colors: [tile.Colors]byte{
				0x00, 0x3f, 0x10, 0x12, 0x07, 0x0b, 0x1f, 0x21,
				0x35, 0x39, 0x3d, 0x2f, 0x06, 0x11, 0x2b, 0x17,
			}},
		},
		Slots: []projectassets.PaletteID{1, 2},
	}
}

func Create(dir string) (Project, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return Project{}, err
	}
	for _, name := range []string{ManifestName, "project.json", "main.go"} {
		path := filepath.Join(dir, name)
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			if err != nil {
				return Project{}, err
			}
			return Project{}, fmt.Errorf("project creation would conflict with %s", path)
		}
	}
	command := filepath.Join(dir, "cmd")
	if err := os.Mkdir(command, 0755); err != nil && !errors.Is(err, os.ErrExist) {
		return Project{}, err
	}
	info, err := os.Lstat(command)
	if err != nil {
		return Project{}, err
	}
	if !info.IsDir() {
		return Project{}, fmt.Errorf("%s must be a directory", command)
	}
	source := filepath.Join(command, "main.go")
	if err := writeNew(source, []byte(`package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

func main() {
	sms.FillScreen(0x0c)
}
`)); err != nil {
		return Project{}, err
	}
	graphics, sounds := tile.NewProject(), sound.NewLibrary()
	palettes := StarterPalettes()
	graphics.Palette = palettes.Assets[0].Colors
	if err := graphics.EnsureSheets(); err != nil {
		return Project{}, err
	}
	actors := actor.Defaults(len(graphics.Tiles))
	cfg := Config{
		Palettes:     palettes,
		ActorLibrary: &actors,
		Version:      rombuild.ProjectVersion, Name: filepath.Base(dir), Sources: []string{"cmd/main.go"},
		Assets: []rombuild.Asset{
			{Name: "Tiles", Type: "tiles", Path: "build/assets/tiles.bin"},
			{Name: "Palette", Type: "palette", Path: "build/assets/palette.bin"},
			{Name: "SpriteColors", Type: "palette1", Path: "build/assets/sprite-palette.bin"},
			{Name: "Effect", Type: "psg", Path: "build/assets/effect.psg"},
		},
		Sound:   &sounds,
		Effects: map[string]string{"Effect": sounds.Effects[0].Name},
	}
	if err := cfg.SetGraphics(graphics); err != nil {
		return Project{}, err
	}
	data, err := configJSON(cfg)
	if err == nil {
		err = writeNew(filepath.Join(dir, ManifestName), data)
	}
	if err != nil {
		return Project{}, errors.Join(err, os.Remove(source))
	}
	return Open(dir)
}

func (p Project) ReadConfig() (Config, error) {
	cfg, err := rombuild.ReadProject(p.Manifest)
	if err != nil {
		return cfg, err
	}
	if err := cfg.ValidateArtwork(); err != nil {
		return cfg, fmt.Errorf("%s: %w", ManifestName, err)
	}
	return cfg, nil
}

func configJSON(cfg Config) ([]byte, error) {
	if err := cfg.ValidateArtwork(); err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	return append(data, '\n'), err
}

func (p Project) SaveConfig(cfg Config) error {
	data, err := configJSON(cfg)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(p.Root, ".smsengine-save-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(data)
	if err := errors.Join(err, file.Chmod(0644), file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), p.Manifest)
}

func (p Project) Build() (rombuild.Usage, error) {
	return rombuild.BuildWithUsage(p.Manifest, p.Output)
}

func writeNew(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	_, err = file.Write(data)
	if err := errors.Join(err, file.Close()); err != nil {
		return errors.Join(err, os.Remove(path))
	}
	return nil
}

func (p Project) CatalogPath() string {
	local := filepath.Join(p.Root, "asset-library")
	if info, err := os.Stat(local); err == nil && info.IsDir() {
		return local
	}
	return assetlibrary.DefaultDir
}
