package redsuns

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
)

func TestPracticeAndShortRoute(t *testing.T) {
	course := filepath.Join(t.TempDir(), "Órbita local")
	if err := Setup(course); err != nil {
		t.Fatal(err)
	}
	if err := Setup(course); !os.IsExist(err) {
		t.Fatal("course replaced", err)
	}
	for i, path := range checkpoints {
		dir := filepath.Join(course, filepath.Base(path))
		if err := Practice(dir, i); err != nil {
			t.Fatal(err)
		}
		if err := Practice(dir, i); !os.IsExist(err) {
			t.Fatal("overwrote practice", err)
		}
		manifest := filepath.Join(dir, "smsengine.json")
		cfg, err := rombuild.ReadProject(manifest)
		if err != nil {
			t.Fatal(err)
		}
		if err := cfg.ValidateArtwork(); err != nil {
			t.Fatal(i, err)
		}
		for _, file := range append(cfg.Sources, "cmd/manifest_assets.go") {
			if _, err := os.Stat(filepath.Join(dir, file)); err != nil {
				t.Fatal(i, err)
			}
		}
		if i != 6 {
			continue
		}
		out := filepath.Join(course, "My game")
		if err := Prepare(manifest, out, ShortRoute); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join(out, "cmd/game.go"))
		if err != nil {
			t.Fatal(err)
		}
		full, err := os.ReadFile("complete-game/cmd/game.go")
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, bytes.Replace(full, []byte("\t\tvisit(shoal)\n\t\tvisit(shard)\n"), nil, 1)) {
			t.Fatal("Lesson 7 must differ by exactly two visits")
		}
	}
}
