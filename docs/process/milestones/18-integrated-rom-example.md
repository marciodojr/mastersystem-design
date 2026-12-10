# M18 process record — Integrated ROM example and emulator validation

## Work completed

1. Used the Architecture, ROM Development, Go Implementation, Ubuntu Desktop, and Roadmap Tracker guidance in the primary session. Wrote the [hardware decision](../../hardware-decisions/18-pickup-demo.md), [milestone plan](../../milestones/18-integrated-rom-example.md), and [implementation plan](../../implementation-plans/18-integrated-rom-example.md).
2. Added the original [pickup cartridge](https://github.com/marciodojr/mastersystem-design/blob/v1.2.0/romkit/examples/pickup/main.c) and [project manifest](https://github.com/marciodojr/mastersystem-design/blob/v1.2.0/romkit/examples/pickup/project.json). It uses the existing startup and PSG player, and accepts the first exported tile, palette, and effect from the two editors.
3. Added a [headless pickup integration test](../../../internal/romkit/rombuild/pickup_integration_test.go) using the existing logical controller, frame, and PCM APIs. Updated the [user walkthrough](../../guides/interactive-pickup-demo.md), [contribution guide](../../../CONTRIBUTING.md#roms-and-licenses), and [kit guide](https://github.com/marciodojr/mastersystem-design/blob/v1.4.0/romkit/README.md#combine-tiles-and-sound-in-a-rom).

## Desktop validation

Built both editors, the builder, and the emulator from a fresh copy of the working tree over `5d7f016` with ignored outputs excluded and VCS stamping disabled for the source copy. Used Ubuntu 26.04.1 amd64, SDCC 4.5.0 #15242, Xvfb, Mesa software rendering, and a temporary PipeWire sink routed through a per-process ALSA config.

Opened the included gem and chime projects in the actual editors. Captured the tile preview, captured the chime preview through the sink monitor, and exported both projects through their buttons. Built the pickup ROM with the exported files and the documented sample sources. The desktop emulator showed the gem at horizontal center 299.5 pixels in a 768-pixel window. Pressing and holding Z moved it to 467.5 pixels. A second press after release returned it to 299.5 pixels. Bounded diagnostics confirmed focus, frame presentation, logical Player 1 Button 1, and audio delivery. The capture needed to wait for the first rendered frame after window creation.

The isolated monitor measured PCM RMS 0.0 idle, 768.7 at the loudest preview window, and 0.0 afterward. The ROM playback capture measured 0.0 idle, 760.6 at the loudest active window, and 0.0 afterward. These are monitor measurements. Human listening and physical hardware were outside this check.

| Artifact | SHA-256 |
|---|---|
| Tile export | `1c6df3def964c3ae25393102858b3372aa991913217a50d356c7e28658bceb32` |
| Palette export | `bf0d1b835817b93c18173bd130e195852bf1e22efcfa44c32774cece9c990279` |
| Chime export | `5629b57f597050ad6bdddd55c5752ab903c9b1e52ba96b7bd5b9d4dab250d` |
| Pickup ROM | `2652b96250655b8c389047fed933bf257d2fab8de81f87334e05eccb3ba39b3c` |

## Headless and repository validation

- `go test -count=1 -v ./internal/romkit/rombuild -args -verify-starter` passed. The pickup test started with a silent idle frame, checked both full-frame gem positions and both 25-frame PSG effects, and verified that holding and releasing Button 1 caused neither looping nor an extra trigger. The test also passed in the fresh source copy with the actual desktop exports supplied through `-tile-project`, `-tile-export`, `-sound-project`, and `-sound-export`. The ROM hash matched the CLI build.
- `go test -count=1 ./...` passed with local display access. `go vet ./...`, `go build ./cmd/mastersystem ./cmd/smsbuild ./cmd/smstile ./cmd/smssound`, and documentation link and whitespace checks passed.
- The kit sample and integration tests use the existing emulator without changing its runtime source. Generated ROMs, editor outputs, and captures remained local. Neither the regular suite nor the opt-in kit test needs downloaded ROMs.

M18 meets its exit criteria. M19 owns release readiness and publication.
