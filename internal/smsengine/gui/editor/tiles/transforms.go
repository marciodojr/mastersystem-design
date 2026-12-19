package tiles

import "github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"

type tileTransformPanel struct {
	Visible  bool
	Label    string
	Controls []tileAction
}

var tileTransforms = map[string]tilemap.Transform{
	"flip_horizontal": tilemap.FlipHorizontal,
	"flip_vertical":   tilemap.FlipVertical,
	"rotate_left":     tilemap.Rotate270,
	"rotate_right":    tilemap.Rotate90,
}
