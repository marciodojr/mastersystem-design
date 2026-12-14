# M17 process record — Ebitengine PSG sound editor

## Delivery

1. Used the ROM Development, Go Implementation, Ubuntu Desktop, and Roadmap Tracker guidance in the primary session. Applied the M14 profile and asset contract, then wrote the [milestone plan](../../milestones/17-ebitengine-psg-sound-editor.md) and [implementation plan](../../implementation-plans/17-ebitengine-psg-sound-editor.md).
2. Added the [sound project and PSG export](../../../internal/romkit/sound/project.go), [headless PCM preview](../../../internal/romkit/sound/preview.go), and [desktop editor](../../../internal/smsengine/gui/editor/sound/editor.go). Added the [SDCC frame player](https://github.com/marciodojr/mastersystem-design/blob/v1.2.0/romkit/examples/psg/player.c), [ROM playback test](../../../internal/romkit/rombuild/psg_integration_test.go), and the authoring and deployment instructions in the [user manual](../../guides/pickup-chime.md#make-and-use-a-psg-sound-effect).

## Desktop and audio evidence

The native Ubuntu 26.04.1 amd64 executable reproduced the known GLFW segmentation fault at window creation with the inherited graphics environment. With `EGL_PLATFORM=x11`, the editor window was viewable on the host's XWayland session.

The interaction test used Xvfb, software rendering, and X11 events. It created a three-step sequence with tone period 255 for 60 frames, tone period 121 for 30 frames, then 30 frames of white noise with tone muted. It checked the saved JSON, made and discarded an unsaved duration change with **Reopen**, exported the reopened project, previewed it, and closed the window normally. It captured only the application's playback on a temporary PipeWire sink using per-process ALSA routing. The 4.9-second capture measured PCM RMS 0.0 while idle, 813.5 during the loudest active window, and 0.0 after playback. This verifies preview output at the sink monitor. Human listening and physical speaker output were outside this check.

## Build and verification

- `go test ./internal/romkit/sound` covers project round trips, all record boundaries of a split step, hold behavior, noise transitions, and preview timing and mute.
- `go test -count=1 -v ./internal/romkit/rombuild -args -verify-starter` builds the sample ROMs. With the actual desktop export supplied via `-sound-project` and `-sound-export`, SDCC 4.5.0 #15242 built the 120-frame effect ROM. The emulator checks confirmed frame timing, tone transition rates, tone and noise amplitude, and silence after termination. The CLI built a ROM with the same hash.
- `go test -count=1 ./...` passed with local X11 access. `go vet ./...` and `go build ./cmd/mastersystem ./cmd/smsbuild ./cmd/smstile ./cmd/smssound` passed.

| Acceptance artifact | SHA-256 |
|---|---|
| Editor project JSON | `9a090149faac71fb39f19e9b258fd5deab71e0a0ea7623512e34a32f5e7243d8` |
| Editor PSG export | `b28e0b362b6baa454ec9afd67e10b10755259bf0899a91fc4e1aab9b8a4ade2f` |
| ROM | `f88ccea1cd43494e0d0aa630fbea53edad5bc1682af22aec3b2fcad23475c757` |

M17 meets its exit criteria. M18 can use the headless project codecs and source-only PSG player. Physical hardware, broader host support, and interactive playback through the integrated ROM remain outside this evidence.
