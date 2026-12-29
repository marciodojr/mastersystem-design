package redsuns

import (
	"fmt"
	"os"
	"path/filepath"
)

var checkpoints = [...]string{
	"starter/smsengine.json",
	"checkpoints/01-palettes.json",
	"checkpoints/02-tiles.json",
	"checkpoints/03-maps.json",
	"checkpoints/04-sprites-and-animations.json",
	"checkpoints/05-entities.json",
	"checkpoints/06-sounds.json",
}

// Practice pairs a saved lesson with the starter program. Lesson zero starts
// from scratch. Nothing here depends on the optional finished game.
func Practice(dir string, lesson int) (err error) {
	if lesson < 0 || lesson >= len(checkpoints) {
		return fmt.Errorf("unknown lesson %d", lesson)
	}
	if err = os.Mkdir(dir, 0755); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			os.RemoveAll(dir)
		}
	}()
	if err = os.Mkdir(filepath.Join(dir, "cmd"), 0755); err != nil {
		return err
	}
	for _, name := range []string{"smsengine.json", "cmd/main.go", "cmd/manifest_assets.go"} {
		path := "starter/" + name
		if name == "smsengine.json" {
			path = checkpoints[lesson]
		}
		data, err := flight.ReadFile(path)
		if err != nil {
			return fmt.Errorf("Red Suns lesson %d resources: %w", lesson, err)
		}
		if err = os.WriteFile(filepath.Join(dir, name), data, 0644); err != nil {
			return err
		}
	}
	return nil
}

func Setup(root string) (err error) {
	if err = os.Mkdir(root, 0755); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			os.RemoveAll(root)
		}
	}()
	if err = os.Mkdir(filepath.Join(root, "Course library"), 0755); err != nil {
		return err
	}
	for _, name := range []string{"Practice", "Imports"} {
		if err = Practice(filepath.Join(root, name), 0); err != nil {
			return err
		}
	}
	return nil
}
