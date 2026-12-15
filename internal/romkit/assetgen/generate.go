// Package assetgen produces editable Mode 4 and PSG candidates for review.
package assetgen

import (
	"fmt"
	"math/rand/v2"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

const RecipeVersion = 1

// TerrainLayout places the two floor variants, wall body, and wall caps.
func TerrainLayout() [][]int {
	return [][]int{
		{3, 2, 2, 2, 2, 2, 2, 4},
		{0, 1, 0, 1, 1, 0, 1, 0},
		{1, 0, 0, 1, 0, 1, 0, 1},
		{0, 1, 1, 0, 1, 0, 0, 1},
	}
}

// Grass produces candidate projects in floor A, floor B, wall, left cap,
// right cap order. All floor edges use the same palette index.
func Grass(seed uint64, count int) ([]tile.Project, error) {
	return Terrain("Grass", seed, count)
}

// TerrainPalette returns the ordered colors used by a terrain recipe.
func TerrainPalette(material string) ([tile.Colors]byte, error) {
	var palette [tile.Colors]byte
	switch material {
	case "Grass":
		palette = [tile.Colors]byte{0x00, 0x04, 0x08, 0x1d, 0x05, 0x16, 0x2b}
	case "Soil":
		palette = [tile.Colors]byte{0x00, 0x05, 0x16, 0x1b, 0x05, 0x0a, 0x1f}
	case "Concrete":
		palette = [tile.Colors]byte{0x00, 0x15, 0x2a, 0x3e, 0x15, 0x29, 0x3f}
	case "Brick":
		palette = [tile.Colors]byte{0x00, 0x05, 0x16, 0x2b, 0x05, 0x17, 0x2b}
	case "Stone":
		palette = [tile.Colors]byte{0x00, 0x15, 0x29, 0x3a, 0x15, 0x2a, 0x3a}
	default:
		return palette, fmt.Errorf("unknown terrain material %q", material)
	}
	return palette, nil
}

// Terrain generates compatible floor and wall variants for the selected material.
func Terrain(material string, seed uint64, count int) ([]tile.Project, error) {
	if err := checkCount(count); err != nil {
		return nil, err
	}
	random := rand.New(rand.NewPCG(seed, 1))
	palette, err := TerrainPalette(material)
	if err != nil {
		return nil, err
	}
	wall, left, right := terrainWall(material)
	seen := make(map[[2]tile.Tile]bool)
	var projects []tile.Project
	for attempts := 0; len(projects) < count && attempts < count*32; attempts++ {
		floors := [2]tile.Tile{terrainFloor(random, material), terrainFloor(random, material)}
		reverse := [2]tile.Tile{floors[1], floors[0]}
		if floors[0] == floors[1] || seen[floors] || seen[reverse] {
			continue
		}
		seen[floors] = true
		projects = append(projects, tile.Project{
			Palette: palette,
			Tiles:   []tile.Tile{floors[0], floors[1], wall, left, right},
		})
	}
	if len(projects) != count {
		return nil, fmt.Errorf("could not generate %d distinct terrain candidates", count)
	}
	return projects, nil
}

func terrainFloor(random *rand.Rand, material string) tile.Tile {
	switch material {
	case "Brick":
		return masonryFloor(random, [6]string{"...#..", "...#..", "######", ".#....", ".#....", "######"})
	case "Stone":
		return masonryFloor(random, [6]string{"..#...", "..#..#", "##...#", "..###.", ".#....", ".#..#."})
	}
	var floor tile.Tile
	for index := range floor {
		floor[index] = 2
	}
	for range 1 + random.IntN(4) {
		row, column := 1+random.IntN(5), 1+random.IntN(5)
		offset := row*tile.Side + column
		switch material {
		case "Soil":
			floor[offset] = 1
			floor[offset+1] = 3
		case "Concrete":
			floor[offset] = 1
			floor[offset+tile.Side+1] = 1
		default:
			floor[offset] = 3
			floor[offset+tile.Side] = 1
		}
	}
	return floor
}

func masonryFloor(random *rand.Rand, joints [6]string) tile.Tile {
	var floor tile.Tile
	for index := range floor {
		floor[index] = 2
	}
	var faces []int
	for row, pixels := range joints {
		for column, pixel := range pixels {
			index := (row+1)*tile.Side + column + 1
			if pixel == '#' {
				floor[index] = 1
			} else {
				faces = append(faces, index)
			}
		}
	}
	for range 1 + random.IntN(4) {
		floor[faces[random.IntN(len(faces))]] = 3
	}
	return floor
}

func terrainWall(material string) (tile.Tile, tile.Tile, tile.Tile) {
	var wall, left, right tile.Tile
	rows := [tile.Side]byte{2, 4, 6, 5, 5, 5, 4, 2}
	for row, color := range rows {
		for column := range tile.Side {
			index := row*tile.Side + column
			shade := color
			switch material {
			case "Brick":
				if row == 4 || (row == 2 || row == 3) && column == 4 || row == 5 && (column == 2 || column == 6) {
					shade = 4
				}
			case "Stone":
				if row == 3 || row == 4 {
					if column == 2 || column == 5 {
						shade = 4
					}
				} else if row == 5 && (column == 3 || column == 4 || column == 6) {
					shade = 4
				}
			}
			wall[index], left[index], right[index] = shade, shade, shade
			if column < 2 && row > 0 && row < tile.Side-1 {
				left[index] = 2
			}
			if column >= tile.Side-2 && row > 0 && row < tile.Side-1 {
				right[index] = 2
			}
		}
	}
	return wall, left, right
}

func checkCount(count int) error {
	if count < 1 || count > 32 {
		return fmt.Errorf("candidate count must be between 1 and 32")
	}
	return nil
}
