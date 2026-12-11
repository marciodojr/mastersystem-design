# M29 process record — Library ROM integration and release readiness

[Milestone plan](../../milestones/29-library-rom-integration.md) · [Implementation plan](../../implementation-plans/29-library-room.md) · [v1.4.0 roadmap](../../roadmaps/v1.4.0.md)

## 2026-12-09 — First playable build

Built the original Library Room from the six approved tiles in the Stone-backed Gem project, five original room markers, the two selected music loops, the four selected event cues, and Melee Swing 01. The asset source test verifies the approved editable projects against the catalog. The ROM uses 11 exported patterns and a blank runtime pattern, one 16-entry background palette, and 1,022 embedded asset bytes in a fixed 32 KiB NTSC cartridge.

The ROM uses one PSG stream at a time. A cue interrupts music. The appropriate track starts from its first beat when the cue finishes. After map completion, the PSG stays silent until the room restarts. The timed headless test follows both loop boundaries and checks PCM against the expected channel levels, including silence for unused channels. It also checks the mixed terrain and wall caps, movement, gem, spike respawn, boss defeat, unlocked exit, room completion, and controller restart.

The local ROM built at `romkit/build/m29/library-room.sms` has SHA-256 `ea4225051fec55040c97b8b6a4b85aa8776ab361b354f9c3dd17d838cb861196`. With an empty tool search path, builds from the bundled assets and fresh headless exports were byte-identical. Passed `EGL_PLATFORM=x11 go test -count=1 ./...`, `go vet ./...`, and `go test -tags=smsrom ./romkit/examples/...`.

Opened the playable ROM on the supported XWayland desktop and inspected the initial frame. The source room projects were opened in both editors, but scripted input produced no desktop export snapshots. The integration test accepts both desktop snapshot paths for the next pass. Human listening during play and release authorization remain pending. [Build, play, and desktop export procedure](../../../romkit/examples/golibraryroom/README.md)

## Desktop feedback and release preparation

The pilot author reported that the playable room worked well on the desktop. The only tile snapshot found in the review directory predates desktop launch and came from the headless exporter. No paired desktop sound snapshot was found, so fresh desktop editor exports remain unverified. Drafted the v1.4.0 release notes from the tested source and bundled catalog. [Draft release notes](../../releases/v1.4.0.md)

## Desktop exports and clean candidate

Built and launched the clean-source editors on isolated Xvfb with software rendering. Triggered Export in both editor windows. The fresh tile snapshot is `romkit/build/m29/isolated-desktop/tiles/tiles-3903765173` and the fresh sound snapshot is `romkit/build/m29/isolated-desktop/sound/effects-221064057`. The snapshots contain eleven patterns, the sixteen-entry palette, and seven named PSG streams. `TestLibraryRoomROM` passed with both snapshot arguments and produced the exact bundled cartridge bytes.

Validated a clean source copy excluding Git metadata and ignored files. Passed the full Go suite, vet, all command builds, example type checking with the `smsrom` build tag, and module verification. Built the builder with Cgo disabled and ran the ROM kit integration suite with an empty tool search path. Built all seven release samples twice from independent staging directories using that builder. The tile-only, audio-only, and tile-and-sound samples used staged exports from the bundled pickup project, as in the earlier release checks. The six existing ROM hashes match M24. Both Library Room builds match the hash above. The candidate source contains no ROM images.

Local release validation is complete. The annotated release tag identifies the verified merge on `main`. [GitHub release](https://github.com/marciodojr/mastersystem-design/releases/tag/v1.4.0)

## Catalog folders

At v1.4.0, organized the bundled catalog into separate graphics and sound directories. The graphics catalog was replaced by the Go example Tile Sets in milestone 43. Verified all 413 moved entries byte for byte. IDs and project data are unchanged. The editors now use only the categorized folders. Removed 61 byte-identical entries from the old local catalog and moved its four local-only sound effects into its `sound/` directory.

## External project install and library reuse

Installed the published v1.3.0 editors in a separate Go repository and confirmed their command options predate the bundled catalog. Packaged the current source as `v1.4.0-verify.m29` in a local Go module proxy and used an isolated module cache to validate versioned `go install` for `smsbuild`, `smstile`, and `smssound`. The tag is only a local verification version. The module download included the catalog, and its project-local copy contained 240 visual entries and 173 sound entries.

Used the installed editors on an isolated Xvfb display to select a bundled Brick entry and Error 01 with the project-local library. Both desktop snapshots exported successfully. The installed builder linked the exports into a 32 KiB ROM with an empty tool search path. The desktop emulator displayed the Brick tile after Z. `TestGoROMAssets` with both external snapshots verified the frame, 15 PSG frames, and silence at the end. The separately built ROM and test build both had SHA-256 `b2cb6d637f07d3e753571d197410c5b6be9ef5ec56e428b1ddeeae5fd69cc767`. [External project guide](../../guides/developing-roms-in-your-own-project.md)

Validated `smsasset -install-library` with versioned `go run` through a local module proxy from a separate Git repository before initializing its Go module. All 240 visual entries, 173 sound entries, and the MIT license matched the source byte for byte. A second install to the same directory failed and preserved the existing files.
