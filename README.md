# Master System Emulator

A Sega Master System II / NTSC emulator written in Go. The repository includes cartridge, system bus, instruction-stepped Z80, machine lifecycle, VDP, controller, PSG, and desktop frontend implementations. Timing is instruction-stepped rather than cycle-accurate, and ROM or game compatibility is not guaranteed.

For prerequisites, build steps, ROM handling, controls, diagnostics, and troubleshooting, see the [user manual](docs/user-manual.md).

New contributors can start with the [contribution guide](CONTRIBUTING.md), including a ROM-free first change.

The ROM kit builds Master System ROMs from Go source. It includes a Go-to-Z80 compiler, tile and PSG sound editors, and samples that exercise the editor exports. See the [ROM development kit guide](romkit/README.md).

## Project layout

```text
.
|-- cmd/
|   |-- mastersystem/       Emulator command
|   |-- smsasset/           Generate asset batches and install the starter library
|   |-- smsbuild/           Build an SMS ROM from a project manifest
|   |-- smssound/           Standalone PSG sound editor
|   `-- smstile/            Standalone Mode 4 tile editor
|-- internal/
|   |-- audio/              Deterministic mono PCM batches
|   |-- bus/                System bus and memory-mapped device access
|   |-- cartridge/          ROM loading and cartridge address mapping
|   |-- cpu/z80/             Z80 CPU state, instructions, and execution
|   |-- emulator/           Machine lifecycle and frame stepping
|   |-- frontend/           Ebitengine window, rendering, input, and playback
|   |-- input/              Controller state and input mapping
|   |-- memory/             RAM, address decoding, and memory banking
|   |-- psg/                Programmable sound generator
|   |-- romkit/
|   |   |-- rombuild/       Go ROM builder and integration tests
|   |   |-- sound/          PSG projects, exports, and preview audio
|   |   |-- soundeditor/    Ebitengine sound editor interface
|   |   |-- tile/           Mode 4 tile projects, palettes, and exports
|   |   `-- tileeditor/     Ebitengine tile editor interface
|   `-- vdp/                Video display processor and video memory
|-- romkit/
|   |-- README.md           ROM development kit guide
|   |-- examples/           Mode 4, PSG, and pickup demos and assets
|   |-- library/            Curated editable tile and sound assets
|   |-- sms/                Public Go ROM hardware API
|   `-- build/              Local editor exports and ROM builds (ignored)
|-- docs/                   User manual, architecture, roadmaps, and release notes
|-- testdata/
|   `-- roms/               ROM provenance ledger and ignored local ROMs
`-- .github/agents/         Repository specialist definitions
```

Keep emulator hardware and timing logic independent of the host frontend. Go tests live next to the packages they exercise. The ROM kit integration tests build from the sources under `romkit/examples/`; see the [contribution guide](CONTRIBUTING.md#roms-and-licenses) for the ROM integration test commands.

## Requirements

- Go 1.24 or newer
- Ebitengine v2.9.8 (pinned in `go.mod` and resolved through Go modules)
- Current Ubuntu acceptance host: Ubuntu 26.04.1 LTS Desktop (amd64), GNOME Wayland with XWayland (`DISPLAY=:0`), Intel HD Graphics 620 (`i915`) plus NVIDIA GeForce 940MX with driver 580.196.07. The pinned Ebitengine v2.9.8 Linux backend uses X11/GLX through XWayland; this evidence applies to this inspected host/session only, not all Ubuntu 26.04 systems. Its active GLX renderer/version was not measured.
- Linux builds require Cgo enabled, a C compiler such as GCC or Clang, `pkg-config`, and X11/GLX/ALSA development headers. On Debian-like systems install `build-essential pkg-config libx11-dev libxcursor-dev libxrandr-dev libxinerama-dev libxi-dev libxrender-dev libxext-dev libxxf86vm-dev libgl-dev libasound2-dev`.
- For Linux runtime audio, a PulseAudio-compatible server such as PulseAudio or PipeWire's `pipewire-pulse` is preferred. A configured ALSA device is the fallback.
- Other desktop platforms require their supported graphics and audio runtime services for interactive runs.

On this acceptance host, the shell's inherited `EGL_PLATFORM=wayland` reproducibly crashes during window creation in NVIDIA's Wayland EGL bridge. The ordinary launch command below does not set or unset `EGL_PLATFORM`; it inherits the caller's environment. For acceptance on this exact Ubuntu 26.04.1 hybrid Intel/NVIDIA host, first record the inherited-default failure, then use `EGL_PLATFORM=x11` to launch through XWayland. This is a host/hardware-specific workaround, not a universal Ubuntu 26.04 or Linux requirement. Other systems must be tested with their own default environment. PulseAudio-compatible audio such as PipeWire's `pipewire-pulse` is preferred; configured ALSA is a fallback.

## Build and test

```sh
go test -count=1 ./...
go vet ./...
go build ./cmd/mastersystem
go run ./cmd/mastersystem /path/to/your-rom.sms
```

The command accepts exactly one user-supplied raw ROM image. See [what a ROM image is](docs/concepts/07-rom-images.md) for the distinction between a cartridge, its ROM, and the file used by the emulator. No ROM files are included; use only ROMs you are legally permitted to use and keep personal ROM files out of version control. The current cartridge implementation does not imply support for every mapper or commercial game.

For sampled runtime diagnostics while investigating a failure, set `MASTERSYSTEM_DIAGNOSTICS=1` when launching. The application writes one startup event and then bounded frontend/machine snapshots about once per second to stderr. Diagnostics are disabled by default; unset the variable or set it to `0` to disable them. The EGL override above applies only as a local workaround on the inspected Ubuntu 26.04.1 host; it is not part of the ordinary launch command and must not be generalized to other Ubuntu systems.

For acceptance on the inspected host, after recording its inherited `EGL_PLATFORM=wayland` startup failure, launch with the required host-specific override:

```sh
EGL_PLATFORM=x11 go run ./cmd/mastersystem /path/to/your-rom.sms
```

M7 is **Complete for this exact Ubuntu 26.04.1 host**: Ubuntu 26.04.1 GNOME Wayland/XWayland with Intel HD Graphics 620 and NVIDIA GeForce 940MX (driver 580.196.07). Inherited `EGL_PLATFORM=wayland` failed at `glfwCreateWindow` with a cgo SIGSEGV (`go run` exit 1); the host-specific `EGL_PLATFORM=x11` workaround launched the SMS Test Suite v0.38 and reached its visible menu. With the window focused, Down moved selection to Audio Tests and Z opened that submenu. The user confirms PSG audio is audible while focused, stops when unfocused, and returns after refocus. Clean Alt+F4 window/process exit passed. Separately, the objective PipeWire sink-monitor diagnostic **failed**: idle 6.144 s RMS -40.42 dBFS; active PSG channel 0 8.192 s RMS -39.43 dBFS, peak -30.15 dBFS. The active level is 0.99 dB above idle, below the 20 dB threshold. This failed objective diagnostic is non-blocking under the approved human-audible acceptance mode; it is not a loopback pass. Other host configurations and platforms, full test-suite routines, and arbitrary-ROM compatibility remain unverified. Remote desktop was not used. For the ROM hash, detailed evidence, and repeatable procedure, see the authoritative [Ubuntu desktop platform decision and interactive validation checklist](docs/platform-decisions/ubuntu-desktop.md#m7-interactive-validation). Headless Go tests do not establish audible output or general desktop compatibility.

See [docs/architecture.md](docs/architecture.md), [docs/roadmap.md](docs/roadmap.md), hardware decisions, and the [platform decision records](docs/platform-decisions/README.md) for architecture, host targets, scope, and known timing limitations. ROM sourcing decisions are in [ROM acquisition decisions](docs/rom-decisions/README.md); runtime instrumentation decisions are in [runtime diagnostics decisions](docs/runtime-diagnostics/README.md).
