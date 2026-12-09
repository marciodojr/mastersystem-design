# M23 process record — Go pickup demo and emulator verification

## Handoffs

The Roadmap Tracker confirmed that M22 was complete. The Architecture Specialist set the observable behavior and cartridge target in the [hardware decision](../../hardware-decisions/23-go-pickup-demo.md). The Milestone Planner linked the [milestone plan](../../milestones/23-go-pickup-demo.md) to the roadmap. The Ubuntu Desktop Specialist chose the isolated validation environment and exercised the desktop workflow. The primary session applied the ROM Development and Go Implementation guidance, wrote the [tooling plan](../../rom-development/23-go-pickup-demo.md) and [implementation plan](../../implementation-plans/23-go-pickup-demo.md), and ported the game loop to the [Go sample](https://github.com/marciodojr/mastersystem-design/blob/v1.4.0/romkit/examples/gopickup/main.go) and its [version 2 manifest](https://github.com/marciodojr/mastersystem-design/blob/v1.4.0/romkit/examples/gopickup/project.json).

The Go port uses the existing [gem project](https://github.com/marciodojr/mastersystem-design/blob/v1.4.0/romkit/examples/mode4/pickup-gem.json) and [chime project](https://github.com/marciodojr/mastersystem-design/blob/v1.4.0/romkit/examples/psg/pickup-chime.json). It uses the current compiler, SMS APIs, and emulator. The manual and kit guide now lead readers through the Go build, and the contributor guide points to the default headless integration test. M24 retains responsibility for retiring version 1 projects and SDCC.

## Build evidence

Used the working tree over `97db254`, Go 1.27.4 linux/amd64, and the Ebitengine v2.9.8 module pin for desktop tools. Exported the tile, palette, and effect through the editors’ buttons. Built `smsbuild` with `CGO_ENABLED=0 go build -o "$work/smsbuild" ./cmd/smsbuild`. Staged the source, manifest, and actual exports in two fresh directories. Ran the resulting builder by absolute path with `PATH` set to an empty directory. Both ROMs were byte identical. The 32 KiB ROM had a valid export header at `$7FF0`, fixed slot padding, and a matching `$0B1F` checksum.

| Artifact | SHA-256 |
|---|---|
| Go source | `5733532efe222595348f4ab42367f0debd31eb2129e55cbfd524554c52c18aa0` |
| Manifest | `4a838f686b6e9c0548d8db7f7d5153738b0149d9e0f9a4e5ebeb8902700d7f1c` |
| Tile export | `1c6df3def964c3ae25393102858b3372aa991913217a50d356c7e28658bceb32` |
| Palette export | `bf0d1b835817b93c18173bd130e195852bf1e22efcfa44c32774cece9c990279` |
| Chime export | `5629b57f597050ad6bdddd55c5752ab903c9b1e52ba96b7bd5b9d4dab250d` |
| Go pickup ROM | `698c889b5f9c12e781f147fe8594af21689f1a55468a6bda39dda9eb97cb3b5e` |

The ROM was built from repository-owned source and assets. Generated ROMs, captures, and exports remained local under the [ROM provenance policy](../../../testdata/roms/README.md).

## Headless verification

`go test -count=1 -v ./internal/romkit/rombuild -run '^TestGoPickupDemoROM$'` verified the codec-generated inputs. The test builds twice with an empty tool search path, checks each pixel in the completed 256×192 frames at both gem positions, and checks each of the 25 frames of both chimes. It also checks idle and terminal silence, no repeat while Button 1 is held, release without a trigger, and replay on the next press.

Both `TestGoPickupDemoROM` and the legacy `TestPickupDemoROM` passed with `-args -verify-starter -tile-project … -tile-export … -sound-project … -sound-export …` pointing at the actual desktop projects and exports. Both passed the same frame and PSG checks. The Go test produced the same ROM hash as the CLI build. The legacy comparison used SDCC 4.5.0 #15242.

`go test -count=1 ./...` passed under an isolated Xvfb display with Mesa software rendering. An earlier sandboxed run could not connect to the inherited X11 display. `go vet ./...` and `go build ./cmd/mastersystem ./cmd/smsbuild ./cmd/smstile ./cmd/smssound` also passed.

The full opt-in ROM kit suite also passed with `go test -count=1 ./internal/romkit/rombuild -args -verify-starter`.

## Desktop verification

Followed the [desktop decision](../../platform-decisions/23-go-pickup-validation.md) on Ubuntu 26.04.1 LTS amd64 with isolated Xvfb 21.1.22 and Mesa software rendering. The click-generated editor exports matched the M18 hashes. The desktop emulator ran the Go ROM from the build evidence above. On a focused window, synthetic Z input reached logical Player 1 Button 1 (mask `0x10` in bounded diagnostics). The first press was held for about 2.2 seconds. In 768×504 captures, the gem’s horizontal center was 299.5 px at idle, 467.5 px while held, 467.5 px after release, and 299.5 px after the next press.

Routed only the emulator’s playback to a temporary PipeWire sink using a per-process ALSA configuration and the numeric `PIPEWIRE_NODE`. An 8.15-second monitor capture at 48 kHz stereo contained two PCM bursts, with silent windows before, between, and after them. Peak RMS in 50 ms windows was 716.2 and 813.7 in signed 16-bit sample units. The host audio capture confirms playback and replay through the desktop path. Exact effect timing is verified by the headless checks. Physical hardware, gamepad input, and human listening were outside this run.

## Pickup demo follow-up

The checks above describe the original M23 port. The updated Go sample moves the gem one tile in each held direction every six VBlanks and clamps movement to the 32×24 screen. A new Button 1 press changes the original gem to green and plays the existing rising chime. A new Button 2 press restores the exported palette and plays the [descending chime](https://github.com/marciodojr/mastersystem-design/blob/v1.4.0/romkit/examples/psg/pickup-restore.json). Holding a button or pressing it again in the same form triggers no new effect. The legacy C sample retains its original workflow.

Reused the original desktop gem and rising chime exports and exported the descending effect through the sound editor on isolated Xvfb. Its PSG SHA-256 was `f0a02a33779e27d71457f7dd22e492b6c844bfcaa68313d8dc8c137268cfe0b5`. The CLI build with an empty `PATH` and the repeated headless builds produced ROM SHA-256 `d44221514f6ca6ac72cdec03bf4fac89ca1bd1824927e9fb7e20fc837c8b4b2e`.

`TestGoPickupDemoROM` verified every pixel at the sampled positions, all four directions, both screen corners, both palettes, and both PSG sequences with silent windows after each effect and after redundant presses. An Xvfb keyboard run confirmed Right, Z, redundant Z, X, and renewed Z visually with a null audio device. PCM evidence for the updated effects comes from the headless integration. The full Go suite, legacy opt-in ROM kit suite, vet, and all four command builds passed. The [walkthrough](../../guides/interactive-pickup-demo.md) shows the updated export steps and a native emulator frame.
