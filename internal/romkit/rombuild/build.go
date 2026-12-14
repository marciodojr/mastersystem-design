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
	_, err := BuildWithUsage(manifestPath, output)
	return err
}

// Usage reports the emitted cartridge payload before the reserved header.
type Usage = gocompile.Usage

// BuildWithUsage publishes the ROM and reports the space used by emitted code and assets.
func BuildWithUsage(manifestPath, output string) (Usage, error) {
	var usage Usage
	if filepath.Ext(output) != ".sms" {
		return usage, fmt.Errorf("output must have a .sms extension")
	}
	manifestPath, err := filepath.Abs(manifestPath)
	if err != nil {
		return usage, err
	}
	root := filepath.Dir(manifestPath)
	manifest, err := ReadProject(manifestPath)
	if err != nil {
		return usage, err
	}
	sources, err := resolveSources(root, manifest.Sources)
	if err != nil {
		return usage, err
	}
	assets, err := manifest.buildAssets(root)
	if err != nil {
		return usage, err
	}
	var payload, switched []byte
	if kib := bankedKiB[manifest.Cartridge]; kib != 0 {
		payload, switched, usage, err = gocompile.CompileBanked(sources, kib, assets...)
	} else {
		payload, usage, err = gocompile.CompileWithUsage(sources, assets...)
	}
	if err != nil {
		return usage, err
	}
	image, err := cartridgeWithBanks(payload, switched)
	if err != nil {
		return usage, err
	}
	work, err := buildDirectory(output)
	if err != nil {
		return usage, err
	}
	defer os.RemoveAll(work)
	if manifest.Name != "" {
		if err := writeWorkspaceAssets(root, manifest.Assets, assets); err != nil {
			return usage, err
		}
	}
	return usage, publishROM(work, output, image)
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
