// Package guides supplies the selected tutorial recordings to the offline editor.
package guides

import "embed"

//go:generate go run ./workspace-help/palette.go ./workspace-help/basics.go

// WorkspaceGIFs shares the original recordings with the written courses.
//
//go:embed red-suns/images/01-palettes/assign.gif
//go:embed red-suns/images/01-palettes/copy.gif
//go:embed red-suns/images/02-tiles/terrain-group.gif
//go:embed red-suns/images/02-tiles/terrain-import.gif
//go:embed red-suns/images/03-maps/cinder-map.gif
//go:embed red-suns/images/03-maps/rocket.gif
//go:embed red-suns/images/04-sprites-and-animations/crew.gif
//go:embed red-suns/images/04-sprites-and-animations/walk.gif
//go:embed red-suns/images/05-entities/define.gif
//go:embed red-suns/images/05-entities/hitbox.gif
//go:embed red-suns/images/05-entities/pickup.gif
//go:embed red-suns/images/05-entities/place.gif
//go:embed red-suns/images/06-sounds/audition.gif
//go:embed red-suns/images/06-sounds/import.gif
//go:embed red-suns/images/06-sounds/tone.gif
//go:embed workspace-help/build-error.gif
//go:embed workspace-help/build-play.gif
//go:embed workspace-help/controls.gif
//go:embed workspace-help/copy-logs.gif
//go:embed workspace-help/copy-pose.gif
//go:embed workspace-help/create-palette.gif
//go:embed workspace-help/draw-tile.gif
//go:embed workspace-help/emulator-intro.gif
//go:embed workspace-help/entity-intro.gif
//go:embed workspace-help/filter.gif
//go:embed workspace-help/log-intro.gif
//go:embed workspace-help/map-intro.gif
//go:embed workspace-help/palette-intro.gif
//go:embed workspace-help/pause.gif
//go:embed workspace-help/sound-intro.gif
//go:embed workspace-help/sprite-intro.gif
//go:embed workspace-help/tile-intro.gif
var WorkspaceGIFs embed.FS
