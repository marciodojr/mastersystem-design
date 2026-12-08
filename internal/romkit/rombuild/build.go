// Package rombuild builds original Sega Master System programs using SDCC.
package rombuild

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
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
	sources, err := resolveSources(root, manifest.Sources)
	if err != nil {
		return err
	}
	header, definitions, err := generateAssets(root, manifest.Assets)
	if err != nil {
		return err
	}
	assemblerPath, err := findAssembler()
	if err != nil {
		return err
	}

	destination := filepath.Dir(output)
	if err := os.MkdirAll(destination, 0o755); err != nil {
		return err
	}
	work, err := os.MkdirTemp(destination, "smsbuild-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	work, err = filepath.Abs(work)
	if err != nil {
		return err
	}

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
	finished := filepath.Join(work, "game.sms")
	if err := os.WriteFile(finished, image, 0o644); err != nil {
		return err
	}
	return os.Rename(finished, output)
}
