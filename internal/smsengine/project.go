package smsengine

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

const projectManifest = "smsengine.json"

type config = rombuild.Manifest

type project struct {
	manifest string
	root     string
	output   string
}

func openProject(dir string) (project, error) {
	if dir == "" {
		return project{}, errors.New("project folder is empty. Pass a folder or use . for the current directory")
	}
	root, err := filepath.Abs(dir)
	if err != nil {
		return project{}, err
	}
	p := project{root: root, manifest: filepath.Join(root, projectManifest), output: filepath.Join(root, "build", "game.sms")}
	info, err := os.Lstat(p.manifest)
	if errors.Is(err, os.ErrNotExist) {
		return createProject(root)
	}
	if err != nil {
		return project{}, err
	}
	if !info.Mode().IsRegular() {
		return project{}, fmt.Errorf("%s must be a regular file", p.manifest)
	}
	if _, err := p.readConfig(); err != nil {
		return project{}, err
	}
	return p, nil
}

func createProject(dir string) (project, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return project{}, err
	}
	for _, name := range []string{projectManifest, "project.json", "main.go"} {
		path := filepath.Join(dir, name)
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			if err != nil {
				return project{}, err
			}
			return project{}, fmt.Errorf("project creation would conflict with %s", path)
		}
	}
	command := filepath.Join(dir, "cmd")
	if err := os.Mkdir(command, 0755); err != nil && !errors.Is(err, os.ErrExist) {
		return project{}, err
	}
	info, err := os.Lstat(command)
	if err != nil {
		return project{}, err
	}
	if !info.IsDir() {
		return project{}, fmt.Errorf("%s must be a directory", command)
	}
	source := filepath.Join(command, "main.go")
	if err := writeNew(source, []byte(`package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

func main() {
	sms.FillScreen(0x0c)
}
`)); err != nil {
		return project{}, err
	}
	graphics, sounds := tile.NewProject(), sound.NewLibrary()
	actors := actor.Defaults(len(graphics.Tiles))
	cfg := config{
		ActorLibrary: &actors,
		Version:      rombuild.ProjectVersion, Name: filepath.Base(dir), Sources: []string{"cmd/main.go"},
		Assets: []rombuild.Asset{
			{Name: "Tiles", Type: "tiles", Path: "build/assets/tiles.bin"},
			{Name: "Palette", Type: "palette", Path: "build/assets/palette.bin"},
			{Name: "Effect", Type: "psg", Path: "build/assets/effect.psg"},
		},
		Sound:   &sounds,
		Effects: map[string]string{"Effect": sounds.Effects[0].Name},
	}
	if err := cfg.SetGraphics(graphics); err != nil {
		return project{}, err
	}
	data, err := configJSON(cfg)
	if err == nil {
		err = writeNew(filepath.Join(dir, projectManifest), data)
	}
	if err != nil {
		return project{}, errors.Join(err, os.Remove(source))
	}
	return openProject(dir)
}

func (p project) readConfig() (config, error) {
	cfg, err := rombuild.ReadProject(p.manifest)
	if err != nil {
		return cfg, err
	}
	if err := cfg.ValidateWorkspace(); err != nil {
		return cfg, fmt.Errorf("%s: %w", projectManifest, err)
	}
	return cfg, nil
}

func configJSON(cfg config) ([]byte, error) {
	if err := cfg.ValidateWorkspace(); err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	return append(data, '\n'), err
}

func (p project) saveConfig(cfg config) error {
	data, err := configJSON(cfg)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(p.root, ".smsengine-save-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(data)
	if err := errors.Join(err, file.Chmod(0644), file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), p.manifest)
}

func (p project) build() (rombuild.Usage, error) {
	return rombuild.BuildWithUsage(p.manifest, p.output)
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
