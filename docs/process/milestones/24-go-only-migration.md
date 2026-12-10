# M24 process record — Go-only workflow migration

The Roadmap Tracker confirmed M23 was complete. The Architecture Specialist recorded the fixed cartridge target and expected frames and PSG timing in the [hardware decision](../../hardware-decisions/24-go-only-migration.md). The Milestone Planner linked the [milestone plan](../../milestones/24-go-only-migration.md). The ROM Development Specialist wrote the [tooling plan](../../rom-development/24-go-only-migration.md) and ported the three remaining samples. The primary session wrote the [implementation plan](../../implementation-plans/24-go-only-migration.md), removed the legacy builder, and migrated and ran the integration tests. The User Manual Specialist updated the active instructions and preserved links to the historical source.

The ROM Development Specialist definition was updated during this milestone. The current Go-only workflow and reference tooling are documented in the [migration record](../../rom-development/24-go-only-migration.md).

## Build and behavior

- The [Mode 4 starter](https://github.com/marciodojr/mastersystem-design/blob/v1.4.0/romkit/examples/mode4/main.go) preserves all 49,152 red and green frame pixels. The [tile export sample](https://github.com/marciodojr/mastersystem-design/blob/v1.4.0/romkit/examples/gotiles/main.go) repeats the first exported pattern and uses its palette. The [PSG export sample](https://github.com/marciodojr/mastersystem-design/blob/v1.4.0/romkit/examples/psg/main.go) plays an effect once and returns to silence.
- The Go pickup demo replaces the C pickup. Its automated test still checks movement, screen bounds, both colors, both chimes, and silence after redundant button presses. The controller integration checks both action buttons on both ports.
- The builder accepts version 2 Go manifests. The external-tool invocation, C asset generation, and Intel HEX parser were removed. Tests exercise rejection of version 1 and of C or assembly sources in version 2, preservation of existing output after a failed build, and embedded assets.

## Clean source verification

Copied the working tree over `c96a470` into a fresh source directory, excluding ignored files and Git metadata. The directory contained no prebuilt ROM images or object files. Used Go 1.27.4 linux/amd64 on Ubuntu 26.04.1 LTS. Invoked Go by absolute path with an empty `PATH` and `CGO_ENABLED=0` for the builder and the ROM integration suite. Both build passes used that builder with an empty `PATH`, distinct source staging and output directories, and the original editor exports recorded in [M23](23-go-pickup-demo.md#pickup-demo-follow-up) where the sample required them.

Both passes produced identical bytes for all six samples. Verified 32 KiB images, Sega export headers, checksums, and padding. Each entry below is the SHA-256 of the local ROM from both runs.

| Sample | ROM SHA-256 |
|---|---|
| Solid green screen | `73b044f1d9f4096a5b4435957cea0ace1ba821afb2f6908487040d601042c07a` |
| Mode 4 starter | `cc3968f98de106249ebb982d8db3d3788ff376736697bd6b3d845bed4a27a5a0` |
| Tile export sample | `158f754ea49f91b96cd633aa5e17d431f9e36e11f805c9b72bd88e00731ac6e2` |
| Standalone PSG sample | `0bd1c05102b84f40eb84b300596ebcd70ed925aabe9c284b7beea4636b012125` |
| Go tile and sound sample | `e5d325b4d81b060d4350e6cb7b7619f1dccff0eeb1b70f74554af4eff80ed2a9` |
| Go pickup demo | `d44221514f6ca6ac72cdec03bf4fac89ca1bd1824927e9fb7e20fc837c8b4b2e` |

`go test -count=1 -v ./internal/romkit/rombuild/...` passed with an empty `PATH` and Cgo disabled. A second focused run used the actual saved projects and editor exports from M23 via the tile, sound, and restore flags. It checked every tile sample pixel, all 25 frames and final silence of the standalone chime, and both pickup forms and effects. All three ROM hashes matched their corresponding CLI builds.

`go test -count=1 ./...` passed under isolated Xvfb with software rendering. `go test -tags=smsrom ./romkit/examples/...`, `go vet ./...`, and the four command builds also passed. This milestone reused existing desktop exports and verified their ROM behavior headlessly. M25 owns the release-candidate desktop editor-to-ROM rerun and publication. ROM images remain outside the repository under the [provenance policy](../../../testdata/roms/README.md).
