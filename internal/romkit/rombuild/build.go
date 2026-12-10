// Package rombuild builds original Sega Master System cartridges.
package rombuild

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild/gocompile"
)

// Build compiles the given manifest and publishes the finished ROM at output.
func Build(manifestPath, output string) error {
	if filepath.Ext(output) != ".sms" {
		return fmt.Errorf("output must have a .sms extension")
	}
	manifestPath, err := filepath.Abs(manifestPath)
	if err != nil {
		return err
	}
	root := filepath.Dir(manifestPath)
	manifest, err := ReadProject(manifestPath)
	if err != nil {
		return err
	}
	sources, err := resolveSources(root, manifest.Sources)
	if err != nil {
		return err
	}
	assets, err := manifest.buildAssets(root)
	if err != nil {
		return err
	}
	payload, err := gocompile.Compile(sources, assets...)
	if err != nil {
		return err
	}
	image, err := cartridge(payload)
	if err != nil {
		return err
	}
	work, err := buildDirectory(output)
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	if manifest.Name != "" {
		if err := writeWorkspaceAssets(root, manifest.Assets, assets); err != nil {
			return err
		}
	}
	return publishROM(work, output, image)
}

func buildDirectory(output string) (string, error) {
	destination, err := filepath.Abs(filepath.Dir(output))
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(destination, 0o755); err != nil {
		return "", err
	}
	return os.MkdirTemp(destination, "smsbuild-")
}

func publishROM(work, output string, image []byte) error {
	finished := filepath.Join(work, "game.sms")
	if err := os.WriteFile(finished, image, 0o644); err != nil {
		return err
	}
	return os.Rename(finished, output)
}
