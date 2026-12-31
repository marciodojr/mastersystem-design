// Package tidewatch supplies the offline Lantern Pier project to SMS Engine.
package tidewatch

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

//go:embed starter/smsengine.json starter/cmd/*.go checkpoints/*.json checkpoints/07-opening.go.txt
var resources embed.FS

// A course can be moved or renamed. The marker has no paths or user settings.
const marker = ".tidewatch"

func IsCourse(root string) bool {
	info, err := os.Stat(filepath.Join(root, marker))
	return err == nil && info.Mode().IsRegular()
}

var checkpoints = [...]struct{ manifest, opening string }{
	{},
	{"01-pier", ""},
	{"02-towers", ""},
	{"03-enemies", ""},
	{"04-upgrades", ""},
	{"05-items", ""},
	{"06-fleet", ""},
	{"06-fleet", "07-opening.go.txt"}, // Lesson 7 changes only the rules.
}

// LessonCount excludes the unedited starter at index zero.
const LessonCount = len(checkpoints) - 1

// Practice pairs the selected lesson map with its editable game code.
func Practice(dir string, lesson int) (err error) {
	if lesson < 0 || lesson >= len(checkpoints) {
		return fmt.Errorf("unknown Tidewatch checkpoint %d", lesson)
	}
	if err = os.Mkdir(dir, 0755); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			os.RemoveAll(dir)
		}
	}()
	starter, err := fs.Sub(resources, "starter")
	if err != nil {
		return err
	}
	if err = os.CopyFS(dir, starter); err != nil || lesson == 0 {
		return err
	}
	restore := func(src, dst string) error {
		data, err := resources.ReadFile("checkpoints/" + src)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dir, dst), data, 0644)
	}
	c := checkpoints[lesson]
	if c.opening != "" {
		if err = restore(c.opening, "cmd/opening.go"); err != nil {
			return err
		}
	}
	return restore(c.manifest+".json", "smsengine.json")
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
	if err = os.WriteFile(filepath.Join(root, marker), nil, 0644); err != nil {
		return err
	}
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
