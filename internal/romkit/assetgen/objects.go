package assetgen

import (
	"fmt"
	"math/rand/v2"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

type objectTemplate [6]string
type objectColors [3]byte

type objectRecipe struct {
	name     string
	template objectTemplate
	colors   []objectColors
}

var (
	propColors = []objectColors{
		{0x01, 0x16, 0x2b}, {0x00, 0x15, 0x2a}, {0x01, 0x1a, 0x2f}, {0x00, 0x25, 0x3a},
	}
	pickupColors = []objectColors{
		{0x00, 0x0f, 0x3f}, {0x00, 0x33, 0x3f}, {0x00, 0x3c, 0x3f}, {0x00, 0x03, 0x2b},
	}
	objectRecipes = map[string][]objectRecipe{
		"Prop": {
			{"Crate", objectTemplate{".####.", "#++++#", "#o##o#", "#oo#o#", "#oooo#", ".####."}, propColors},
			{"Boulder", objectTemplate{"..##..", ".#+o#.", "#+ooo#", "#oooo#", ".#ooo#", "..###."}, propColors},
			{"Column", objectTemplate{".####.", ".#+o#.", "..#o..", "..#o..", ".#oo#.", ".####."}, propColors},
		},
		"Pickup": {
			{"Gem", objectTemplate{"..##..", ".#++#.", "#+ooo#", ".#oo#.", "..##..", "......"}, pickupColors},
			{"Heart", objectTemplate{"......", ".#..#.", "#+##+#", "#oooo#", ".#oo#.", "..##.."}, []objectColors{
				{0x00, 0x03, 0x2b}, {0x00, 0x13, 0x3b}, {0x00, 0x23, 0x3f}, {0x00, 0x07, 0x1f},
			}},
			{"Coin", objectTemplate{"..##..", ".#++#.", "#+o#o#", "#oo#o#", ".#oo#.", "..##.."}, []objectColors{
				{0x00, 0x0f, 0x3f}, {0x00, 0x0b, 0x2f}, {0x00, 0x07, 0x1f}, {0x00, 0x1b, 0x3f},
			}},
		},
		"Hazard": {
			{"Spikes", objectTemplate{"......", ".#..#.", ".#+.#o", "#oo#oo", "######", "......"}, []objectColors{
				{0x00, 0x03, 0x1f}, {0x00, 0x15, 0x3f}, {0x00, 0x25, 0x3a}, {0x00, 0x07, 0x2f},
			}},
			{"Lava", objectTemplate{".####.", "##o+o#", "#oo+o#", "#+oo##", "#++oo#", ".####."}, []objectColors{
				{0x01, 0x03, 0x0f}, {0x02, 0x07, 0x1f}, {0x11, 0x0b, 0x2f}, {0x12, 0x03, 0x1b},
			}},
			{"Deep Water", objectTemplate{".####.", "#oo++#", "#++oo#", "#oo++#", "#++oo#", ".####."}, []objectColors{
				{0x10, 0x30, 0x3c}, {0x20, 0x34, 0x3d}, {0x10, 0x28, 0x3f}, {0x10, 0x38, 0x3c},
			}},
			{"Quicksand", objectTemplate{".####.", "#+ooo#", "#o##o#", "#o#oo#", "#ooo+#", ".####."}, []objectColors{
				{0x05, 0x0a, 0x1f}, {0x06, 0x0b, 0x2b}, {0x05, 0x16, 0x1b}, {0x09, 0x1a, 0x2f},
			}},
		},
	}
)

// VisualTypes returns the terrain materials or object types for a role.
func VisualTypes(role string) []string {
	if role == "Terrain" {
		return []string{"Grass", "Soil", "Concrete", "Brick", "Stone"}
	}
	recipes := objectRecipes[role]
	names := make([]string, len(recipes))
	for index, recipe := range recipes {
		names[index] = recipe.name
	}
	return names
}

// VisualCandidates assembles a terrain material or places variations of an
// object type in a shared room. The room seed and material only determine the object backdrop.
func VisualCandidates(role, assetType, roomMaterial string, assetSeed, roomSeed uint64, count int) ([]tile.Project, [][]int, error) {
	layout := TerrainLayout()
	if role == "Terrain" {
		projects, err := Terrain(assetType, assetSeed, count)
		return projects, layout, err
	}
	if err := checkCount(count); err != nil {
		return nil, nil, err
	}
	for _, recipe := range objectRecipes[role] {
		if recipe.name == assetType {
			return objectCandidates(recipe, roomMaterial, layout, assetSeed, roomSeed, count)
		}
	}
	return nil, nil, fmt.Errorf("unknown %s type %q", role, assetType)
}

func objectCandidates(recipe objectRecipe, roomMaterial string, layout [][]int, assetSeed, roomSeed uint64, count int) ([]tile.Project, [][]int, error) {
	terrain, err := Terrain(roomMaterial, roomSeed, 1)
	if err != nil {
		return nil, nil, err
	}
	layout[2][3] = len(terrain[0].Tiles)
	pattern, accents := objectTile(recipe.template)
	variants := len(recipe.colors) * (len(accents) + 1)
	if count > variants {
		return nil, nil, fmt.Errorf("%s has %d variants, fewer than the requested %d", recipe.name, variants, count)
	}
	random := rand.New(rand.NewPCG(assetSeed, 3))
	choices := random.Perm(variants)
	projects := make([]tile.Project, count)
	for index, choice := range choices[:count] {
		variant := pattern
		if accent := choice / len(recipe.colors); accent > 0 {
			variant[accents[accent-1]] = 9
		}
		project := terrain[0]
		project.Tiles = append(append([]tile.Tile(nil), project.Tiles...), variant)
		copy(project.Palette[7:], recipe.colors[choice%len(recipe.colors)][:])
		projects[index] = project
	}
	return projects, layout, nil
}

func objectTile(template objectTemplate) (tile.Tile, []int) {
	var pattern tile.Tile
	var accents []int
	for index := range pattern {
		pattern[index] = 2
	}
	for row, pixels := range template {
		for column, symbol := range pixels {
			index := (row+1)*tile.Side + column + 1
			switch symbol {
			case '#':
				pattern[index] = 7
			case 'o':
				pattern[index] = 8
				accents = append(accents, index)
			case '+':
				pattern[index] = 9
			}
		}
	}
	return pattern, accents
}
