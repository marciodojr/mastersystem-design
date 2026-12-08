// Package rombuild builds original Sega Master System cartridges.
package rombuild

import (
	"bytes"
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
	manifest, err := readProject(manifestPath)
	if err != nil {
		return err
	}
	sources, err := resolveSources(root, manifest.Sources, manifest.Version)
	if err != nil {
		return err
	}
	if manifest.Version == 2 {
		if len(manifest.Assets) > 0 {
			return fmt.Errorf("asset linking is not yet supported in version 2 projects")
		}
		return buildGo(sources, output)
	}
	header, definitions, err := generateAssets(root, manifest.Assets)
	if err != nil {
		return err
	}
	assemblerPath, err := findAssembler()
	if err != nil {
		return err
	}

	work, err := buildDirectory(output)
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)

	if len(manifest.Assets) != 0 {
		if err := os.WriteFile(filepath.Join(work, "sms_assets.h"), header, 0o644); err != nil {
			return err
		}
		assetSource := filepath.Join(work, "sms_assets.c")
		if err := os.WriteFile(assetSource, definitions, 0o644); err != nil {
			return err
		}
		sources = append(sources, assetSource)
	}
	if err := compileAndLink(work, assemblerPath, sources); err != nil {
		return err
	}
	linked, err := os.ReadFile(filepath.Join(work, "game.ihx"))
	if err != nil {
		return err
	}
	image, err := cartridge(bytes.NewReader(linked))
	if err != nil {
		return err
	}
	return publishROM(work, output, image)
}

func buildGo(sources []string, output string) error {
	payload, err := gocompile.Compile(sources)
	if err != nil {
		return err
	}
	image, err := cartridgeFromGo(payload)
	if err != nil {
		return err
	}
	work, err := buildDirectory(output)
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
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
