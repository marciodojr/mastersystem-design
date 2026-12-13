package library

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestInstallCopiesCatalogAndPreservesExistingDestination(t *testing.T) {
	destination := filepath.Join(t.TempDir(), "project", "asset-library")
	if err := Install(destination); err != nil {
		t.Fatal(err)
	}
	if err := fs.WalkDir(catalog, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		installed, err := os.ReadFile(filepath.Join(destination, filepath.FromSlash(path)))
		if err != nil {
			return err
		}
		original, err := catalog.ReadFile(path)
		if err != nil {
			return err
		}
		if !bytes.Equal(installed, original) {
			t.Errorf("installed file differs: %s", path)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	license, err := os.ReadFile("../../LICENSE")
	if err != nil {
		t.Fatal(err)
	}
	if embedded, err := catalog.ReadFile("LICENSE"); err != nil || !bytes.Equal(license, embedded) {
		t.Fatal("bundled license must match the repository license")
	}
	if _, err := os.Stat(filepath.Join(destination, "sound")); !os.IsNotExist(err) {
		t.Fatalf("unexpected legacy sound directory: %v", err)
	}
	const marker = "local publication"
	path := filepath.Join(destination, "local.txt")
	if err := os.WriteFile(path, []byte(marker), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Install(destination); err == nil {
		t.Fatal("repeat installation should reject an existing catalog")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != marker {
		t.Fatalf("repeat installation did not preserve local data: %q, %v", data, err)
	}
}
