package rombuild

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild/gocompile"
)

type project struct {
	Version int      `json:"version"`
	Sources []string `json:"sources"`
	Assets  []asset  `json:"assets"`
}

type asset struct {
	Name string `json:"name"`
	Type string `json:"type"`
	Path string `json:"path"`
}

// GoAssetDeclarations describes a version 2 project's assets without reading the exports.
func GoAssetDeclarations(manifestPath string) ([]byte, error) {
	manifest, err := readProject(manifestPath)
	if err != nil {
		return nil, err
	}
	if manifest.Version != 2 {
		return nil, fmt.Errorf("asset declarations require a version 2 Go project")
	}
	assets := make([]gocompile.Asset, 0, len(manifest.Assets))
	for _, entry := range manifest.Assets {
		assets = append(assets, gocompile.Asset{Name: entry.Name, Kind: entry.Type})
	}
	return gocompile.AssetDeclarations(assets)
}

func readProject(path string) (project, error) {
	var manifest project
	data, err := os.ReadFile(path)
	if err != nil {
		return manifest, err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&manifest); err != nil {
		return manifest, fmt.Errorf("read project manifest: %w", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return manifest, fmt.Errorf("unexpected data after project manifest")
	}
	if (manifest.Version != 1 && manifest.Version != 2) || len(manifest.Sources) == 0 {
		return manifest, fmt.Errorf("project must use version 1 or 2 and list at least one source")
	}
	return manifest, nil
}

func resolveSources(root string, names []string, version int) ([]string, error) {
	var sources []string
	seen := make(map[string]bool)
	for _, name := range names {
		extension := filepath.Ext(name)
		if version == 2 {
			if extension != ".go" {
				return nil, fmt.Errorf("version 2 projects require Go source files: %q", name)
			}
		} else if extension != ".c" && extension != ".s" && extension != ".asm" {
			return nil, fmt.Errorf("unsupported source extension for %q", name)
		}
		path, err := projectFile(root, name)
		if err != nil {
			return nil, err
		}
		if seen[path] {
			return nil, fmt.Errorf("duplicate source %q", name)
		}
		seen[path] = true
		sources = append(sources, path)
	}
	return sources, nil
}

func projectFile(root, name string) (string, error) {
	if !filepath.IsLocal(name) {
		return "", fmt.Errorf("expected a project-relative file path, got %q", name)
	}
	canonicalRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	path, err := filepath.EvalSymlinks(filepath.Join(canonicalRoot, name))
	if err != nil {
		return "", err
	}
	relative, err := filepath.Rel(canonicalRoot, path)
	if err != nil || !filepath.IsLocal(relative) {
		return "", fmt.Errorf("file %q resolves outside the project", name)
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%q must be a regular file", name)
	}
	return path, nil
}
