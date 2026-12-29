package project

import (
	"errors"
	"os"
	"path/filepath"
)

// GoSource returns the editable entry point to open alongside the project.
// Red Suns declares flight.go first, but the route lives in game.go.
func (p Project) GoSource() (string, error) {
	cfg, err := p.ReadConfig()
	if err != nil {
		return "", err
	}
	name := ""
	for _, src := range cfg.Sources {
		if filepath.Ext(src) != ".go" || filepath.Base(src) == "manifest_assets.go" {
			continue
		}
		if name == "" || filepath.ToSlash(src) == "cmd/main.go" {
			name = src
		}
		if filepath.ToSlash(src) == "cmd/game.go" {
			name = src
			break
		}
	}
	if !filepath.IsLocal(name) {
		return "", errors.New("no editable Go source in this project")
	}
	path := filepath.Join(p.Root, name)
	root, err := filepath.EvalSymlinks(p.Root)
	if err != nil {
		return "", err
	}
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	if real != filepath.Join(root, name) {
		return "", errors.New("choose a source inside this project without symbolic links")
	}
	info, err := os.Stat(real)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("Go source must be a regular file")
	}
	return path, nil
}
