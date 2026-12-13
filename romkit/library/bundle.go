// Package library provides the SMS asset catalog bundled with the kit.
package library

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
)

//go:embed palettes tile-sets sound-effects LICENSE
var catalog embed.FS

// Install writes the editable catalog into a new directory. An existing
// destination is preserved, including when two installations run concurrently.
func Install(destination string) error {
	destination = filepath.Clean(destination)
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return fmt.Errorf("create library parent: %w", err)
	}
	if err := os.Mkdir(destination, 0o755); err != nil {
		return fmt.Errorf("create library directory: %w", err)
	}
	if err := os.CopyFS(destination, catalog); err != nil {
		if cleanup := os.RemoveAll(destination); cleanup != nil {
			return fmt.Errorf("copy bundled library: %w (cleanup failed: %v)", err, cleanup)
		}
		return fmt.Errorf("copy bundled library: %w", err)
	}
	return nil
}
