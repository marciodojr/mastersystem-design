package tile

import "slices"

type Transform string

const (
	Identity         Transform = ""
	FlipHorizontal   Transform = "flip-horizontal"
	FlipVertical     Transform = "flip-vertical"
	Rotate90         Transform = "rotate-90"
	Rotate180        Transform = "rotate-180"
	Rotate270        Transform = "rotate-270"
	FlipDiagonal     Transform = "flip-diagonal"
	FlipAntidiagonal Transform = "flip-antidiagonal"
)

// Orientations are ordered by clockwise quarter turns, first without a
// reflection and then with a horizontal reflection applied before rotation.
var orientations = [...]Transform{
	Identity, Rotate90, Rotate180, Rotate270,
	FlipHorizontal, FlipAntidiagonal, FlipVertical, FlipDiagonal,
}

// Then applies next to the already transformed tile.
func (transform Transform) Then(next Transform) Transform {
	current := slices.Index(orientations[:], transform)
	operation := slices.Index(orientations[:], next)
	turns := current % 4
	if operation >= 4 {
		turns = -turns
	}
	reflection := (current ^ operation) & 4
	rotation := (operation%4 + turns + 4) % 4
	return orientations[reflection+rotation]
}

// Apply returns the pattern as drawn with the transform.
func (transform Transform) Apply(pattern Tile) Tile {
	if transform == Identity {
		return pattern
	}
	const edge = Side - 1
	var result Tile
	for y := range Side {
		for x := range Side {
			sx, sy := x, y
			switch transform {
			case FlipHorizontal:
				sx = edge - x
			case FlipVertical:
				sy = edge - y
			case Rotate90:
				sx, sy = y, edge-x
			case Rotate180:
				sx, sy = edge-x, edge-y
			case Rotate270:
				sx, sy = edge-y, x
			case FlipDiagonal:
				sx, sy = y, x
			case FlipAntidiagonal:
				sx, sy = edge-y, edge-x
			}
			result[y*Side+x] = pattern[sy*Side+sx]
		}
	}
	return result
}

// Orientations returns the eight square symmetries in composition order.
func Orientations() [8]Transform { return orientations }

// MatchFlips finds a stored pattern that the VDP can display as target.
// Each hardware flip is its own inverse.
func MatchFlips(slots map[Tile]int, target Tile) (int, Transform, bool) {
	for _, t := range [...]Transform{Identity, FlipHorizontal, FlipVertical, Rotate180} {
		if slot, ok := slots[t.Apply(target)]; ok {
			return slot, t, true
		}
	}
	return 0, Identity, false
}
