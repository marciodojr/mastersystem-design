package assetgen

import (
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestVisualTypesUseCompatibleRepeatableRoom(t *testing.T) {
	materials := VisualTypes("Terrain")
	if len(materials) < 3 {
		t.Fatal("expected at least three terrain materials")
	}
	for _, material := range materials {
		projects, _, err := VisualCandidates("Terrain", material, "", 42, 42, 8)
		if err != nil || len(projects) != 8 {
			t.Fatalf("could not generate Terrain/%s: %v", material, err)
		}
	}
	for _, role := range []string{"Prop", "Pickup", "Hazard"} {
		types := VisualTypes(role)
		if len(types) < 3 {
			t.Fatalf("expected at least three %s types", role)
		}
		for _, assetType := range types {
			for materialIndex, material := range materials {
				projects, layout, err := VisualCandidates(role, assetType, material, 42, 42, 8)
				if err != nil {
					t.Fatal(err)
				}
				repeated, repeatedLayout, err := VisualCandidates(role, assetType, material, 42, 42, 8)
				if err != nil || !reflect.DeepEqual(projects, repeated) || !reflect.DeepEqual(layout, repeatedLayout) {
					t.Fatalf("%s/%s/%s did not repeat: %v", role, assetType, material, err)
				}
				slot := layout[2][3]
				for _, project := range projects {
					if slot != len(project.Tiles)-1 || !reflect.DeepEqual(project.Tiles[:slot], projects[0].Tiles[:slot]) {
						t.Fatalf("%s/%s candidates do not share a room backdrop", assetType, material)
					}
					for index, pixel := range project.Tiles[slot] {
						row, column := index/tile.Side, index%tile.Side
						if (row == 0 || row == tile.Side-1 || column == 0 || column == tile.Side-1) && pixel != 2 {
							t.Fatalf("%s/%s object does not match the floor border", assetType, material)
						}
					}
				}
				otherMaterial := materials[(materialIndex+1)%len(materials)]
				otherRooms, _, err := VisualCandidates(role, assetType, otherMaterial, 42, 42, 8)
				if err != nil {
					t.Fatal(err)
				}
				for index, project := range projects {
					if project.Tiles[slot] != otherRooms[index].Tiles[slot] ||
						!reflect.DeepEqual(project.Palette[7:], otherRooms[index].Palette[7:]) {
						t.Fatalf("changing room material changed the %s asset", assetType)
					}
				}
			}
		}
	}
}

func TestMasonryKeepsFloorEdgesAndWallJoins(t *testing.T) {
	for _, material := range []string{"Brick", "Stone"} {
		t.Run(material, func(t *testing.T) {
			projects, err := Terrain(material, 42, 32)
			if err != nil {
				t.Fatal(err)
			}
			for _, project := range projects {
				for _, floor := range project.Tiles[:2] {
					for index, pixel := range floor {
						row, column := index/tile.Side, index%tile.Side
						if (row == 0 || row == tile.Side-1 || column == 0 || column == tile.Side-1) && pixel != 2 {
							t.Fatal("masonry texture changed a floor edge")
						}
					}
				}
				wall, left, right := project.Tiles[2], project.Tiles[3], project.Tiles[4]
				for row := range tile.Side {
					first, last := row*tile.Side, (row+1)*tile.Side-1
					if wall[first] != wall[last] || left[last] != wall[first] || wall[last] != right[first] {
						t.Fatalf("wall or cap seam on row %d", row)
					}
				}
			}
		})
	}
}
