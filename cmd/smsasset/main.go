// Command smsasset generates editable candidate batches and installs the SMS asset library.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetgen"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/romkit/library"
)

type candidate struct {
	ID      string `json:"id"`
	Project string `json:"project"`
	Effect  string `json:"effect,omitempty"`
	Preview string `json:"preview,omitempty"`
}

type batch struct {
	Recipe        string      `json:"recipe"`
	RecipeVersion int         `json:"recipeVersion"`
	Seed          uint64      `json:"seed"`
	Count         int         `json:"count"`
	TileRoles     []string    `json:"tileRoles,omitempty"`
	Layout        [][]int     `json:"layout,omitempty"`
	Candidates    []candidate `json:"candidates"`
}

func main() {
	theme := flag.String("theme", "grass", "candidate theme: grass or error")
	seed := flag.Uint64("seed", 1, "seed for repeatable candidates")
	count := flag.Int("count", 8, "number of candidates (1–32)")
	out := flag.String("out", "romkit/build/assets", "parent directory for new batches")
	installLibrary := flag.String("install-library", "", "copy the bundled catalog to a new directory")
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if *installLibrary != "" {
		if err := library.Install(*installLibrary); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(filepath.Clean(*installLibrary))
		return
	}
	dir, err := generateBatch(*out, *theme, *seed, *count)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(dir)
}

func generateBatch(parent, theme string, seed uint64, count int) (string, error) {
	if theme != "grass" && theme != "error" {
		return "", fmt.Errorf("unknown theme %q: choose grass or error", theme)
	}
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp(parent, theme+"-")
	if err != nil {
		return "", err
	}
	if err := writeBatch(dir, theme, seed, count); err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	return dir, nil
}

func writeBatch(dir, theme string, seed uint64, count int) error {
	manifest := batch{Recipe: theme, RecipeVersion: assetgen.RecipeVersion, Seed: seed, Count: count}
	if theme == "grass" {
		projects, err := assetgen.Grass(seed, count)
		if err != nil {
			return err
		}
		manifest.TileRoles = []string{"floor A", "floor B", "wall", "left wall cap", "right wall cap"}
		manifest.Layout = assetgen.TerrainLayout()
		for index, project := range projects {
			id := fmt.Sprintf("grass-%02d", index+1)
			entry := candidate{ID: id, Project: id + ".json", Preview: id + ".png"}
			if err := project.Save(filepath.Join(dir, entry.Project)); err != nil {
				return err
			}
			if err := writePreview(filepath.Join(dir, entry.Preview), project, manifest.Layout); err != nil {
				return err
			}
			manifest.Candidates = append(manifest.Candidates, entry)
		}
	} else {
		library, err := assetgen.ErrorCues(seed, count)
		if err != nil {
			return err
		}
		const project = "error-effects.json"
		if err := library.Save(filepath.Join(dir, project)); err != nil {
			return err
		}
		for index, effect := range library.Effects {
			manifest.Candidates = append(manifest.Candidates, candidate{
				ID: fmt.Sprintf("error-%02d", index+1), Project: project, Effect: effect.Name,
			})
		}
	}
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "batch.json"), append(data, '\n'), 0o644)
}

func writePreview(path string, project tile.Project, layout [][]int) error {
	const scale = 4
	frame := image.NewRGBA(image.Rect(0, 0, len(layout[0])*tile.Side*scale, len(layout)*tile.Side*scale))
	for row, patterns := range layout {
		for column, pattern := range patterns {
			for index, paletteIndex := range project.Tiles[pattern] {
				value := project.Palette[paletteIndex]
				pixel := color.RGBA{R: (value & 3) * 85, G: (value >> 2 & 3) * 85, B: (value >> 4 & 3) * 85, A: 255}
				x := (column*tile.Side + index%tile.Side) * scale
				y := (row*tile.Side + index/tile.Side) * scale
				for dy := range scale {
					for dx := range scale {
						frame.SetRGBA(x+dx, y+dy, pixel)
					}
				}
			}
		}
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(file, frame); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}
