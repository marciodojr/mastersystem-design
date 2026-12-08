# Master System Emulator User Manual

**Version:** v1.3.0 development checkout

This guide covers building and running the emulator with a ROM file you are permitted to use. ROM images are supplied by the user; none are included with the project.

For the kit tools and examples, see [Build your own SMS ROM](#build-your-own-sms-rom).

## Prerequisites

- Go 1.24 or newer.
- A desktop session with working graphics and audio services for interactive use.
- On Linux, CGO enabled, a C compiler such as GCC or Clang, `pkg-config`, and X11/GLX and ALSA development headers. On Debian-like systems, the required development packages are:

  ```sh
  sudo apt install build-essential pkg-config libx11-dev libxcursor-dev libxrandr-dev libxinerama-dev libxi-dev libxrender-dev libxext-dev libxxf86vm-dev libgl-dev libasound2-dev
  ```

- On Linux at runtime, a configured PulseAudio-compatible server such as PulseAudio or PipeWire's `pipewire-pulse` is preferred. A configured ALSA device is the fallback.

The Linux package command above is for Debian-like systems; other distributions use their own package names. Other desktop platforms need their supported graphics and audio runtime services. They have not been validated as interactive targets for this project.

## Build And Test

Run these commands from the repository root:

```sh
go test -count=1 ./...
go vet ./...
go build ./cmd/mastersystem
```

These commands test and build the Go project. Passing them does not establish that a particular ROM works, that a desktop window opens, or that audio is audible.

## Choose A ROM

Use a raw Master System ROM image that you are permitted to use. If the terms ROM, cartridge, and ROM image are unfamiliar, see [ROM images and Master System cartridges](concepts/07-rom-images.md). ROMs are not bundled, downloaded, or redistributed by this project. For the project's recorded provenance and permission decisions, see [ROM acquisition decisions](rom-decisions/README.md).

The loader accepts raw images of 8, 16, 32, or 48 KiB, or power-of-two sizes from 64 KiB through 1 MiB. It does not validate header contents. Accepted size is only a file-format boundary: it does not establish that the image is intact, that its mapper is supported, or that its game is compatible. The current cartridge implementation supports the Sega mapper; other mapper behavior is not claimed.

ROM availability, your rights to use a file, mapper support, and game compatibility are separate questions. Keep personal ROM files out of version control. The local ROM records describe permissions for specific existing test fixtures only; they do not grant rights to other files.

### Free Homebrew Sources

There is no catalog whose entire contents can be assumed to have the same license. [SMS Power's Homebrew catalog](https://www.smspower.org/Homebrew/Index) is a place to discover titles, not a blanket grant of permission. Check the rights holder's terms for the specific title and ROM file; a free download or source-code license alone may not grant permission to use a compiled ROM.

Do not treat third-party ROM archives as legal-use sources unless the rights holder's permission for the specific binary is clear. For example, the reviewed ROMSFUN Sega Master System category page does not provide rights-holder permission evidence for its listed downloads, so this manual does not recommend it as a source. This describes the evidence available on that page, not the legal status of every individual listing; see the [source review](rom-decisions/2026-12-06-romsfun-source-review.md).

The author of [Cross-Lib](https://github.com/Fabrizio-Caruso/CROSS-LIB#license) explicitly permits noncommercial use and loading its games for personal use. Its official releases include these free-to-download Master System images:

- [Cross Horde 1.0 release](https://github.com/Fabrizio-Caruso/CROSS-LIB/releases/tag/XHorde1.0): [Master System ROM image](https://github.com/Fabrizio-Caruso/CROSS-LIB/releases/download/XHorde1.0/Xhorde_sms.sms).
- [Cross Snake 2.0 release](https://github.com/Fabrizio-Caruso/CROSS-LIB/releases/tag/XSnake2.0): [Master System ROM image](https://github.com/Fabrizio-Caruso/CROSS-LIB/releases/download/XSnake2.0/Xsnake_sms.sms).

These terms support personal, noncommercial use; they do not make the games public domain or grant general permission to rehost, redistribute, sell, or include the ROMs in preloaded products. Preserve the author's terms and attribution. These titles have not been tested with this emulator, so their availability is not a compatibility guarantee. See the [dated source review](rom-decisions/2026-12-06-user-manual-homebrew-sources.md) for the permission evidence and limits.

## Run One ROM

From the repository root, provide exactly one ROM path:

```sh
go run ./cmd/mastersystem /path/to/your-game.sms
```

Relative paths are also accepted, for example `go run ./cmd/mastersystem ./games/your-game.sms`. The command does not provide a ROM picker or accept additional options. Close the emulator using your desktop window's close control.

## Controls

Keyboard input is assigned to two emulated controller ports:

| Controller | Direction | Button 1 | Button 2 |
| --- | --- | --- | --- |
| Player 1 | Arrow keys | `Z` | `X` |
| Player 2 | `W` `A` `S` `D` | `F` | `G` |

Standard-layout gamepads are also supported. The first two connected gamepads with a standard layout are assigned to Player 1 and Player 2. Use the D-pad or left stick for directions, and the A and B face buttons for Button 1 and Button 2. The left stick has a dead zone. Keyboard and gamepad input can be combined.

The window must be focused for the emulator to read input. Pause, save states, controller remapping, and an in-app quit command are not implemented.

## Video, Audio, And Focus

The current target is a North American NTSC Sega Master System II profile using the 315-5246 VDP. Video output is 256 x 192 pixels in [Mode 4](concepts/18-master-system-video-modes.md). The frontend scales it with nearest-neighbor filtering and corrects for the documented 8:7 pixel aspect ratio. The emulator generates mono PSG audio.

### Example Gameplay

The following images show native emulator frames, without window decorations or display-aspect correction. These are individual observed scenes, not claims that the games or every feature are fully compatible. The ROMs are not included.

![Zig Saber SMS gameplay with a small ship flying above red canyon terrain](images/zig-saber-gameplay.png)

Zig Saber SMS 1.0, after a simulated Button 1 press (mapped to `Z` on the keyboard). Game by ABA Games; SMS port by the Zig Saber SMS contributors.

![Scorched SMS gameplay with tanks on green terrain beneath a blue sky](images/scorched-sms-gameplay.png)

Scorched SMS v1.1.0, after simulated Button 1 and directional input, then Button 2 at the equipment screen. Button 1 and 2 are mapped to `Z` and `X` respectively. Game by Haroldo de Oliveira Pinheiro.

See [screenshot sources and license notices](images/README.md) for attribution and permissions.

Emulation updates only while the window is focused. When the window becomes unfocused, updates pause. The audio reader returns silence if the host requests audio while unfocused; whether a host audio backend continues requesting reads, and how much audio it buffers, can vary. On the tested Ubuntu 26.04.1 host, the user confirmed sound stopped while unfocused and returned after refocus. Other host/audio-backend focus behavior has not been verified. On refocus, updates resume and controller state is resynchronized. There is no pause menu or separate audio control.

The CPU is instruction-stepped, not bus-cycle accurate. Support for PAL, other VDP models or display modes, specialty peripherals, YM2413/FM sound, and non-Sega cartridge mappers is not claimed. A supported file size, a successful startup, or diagnostic output is not proof of broad ROM compatibility. See [known compatibility limits and test evidence](compatibility/known-issues.md).

## Optional Diagnostics

Diagnostics are off by default. To enable them for one launch, set `MASTERSYSTEM_DIAGNOSTICS=1`:

```sh
MASTERSYSTEM_DIAGNOSTICS=1 go run ./cmd/mastersystem /path/to/your-game.sms
```

The program writes one startup event and then bounded frontend/machine snapshots about once per second to standard error. Snapshots include focus and frame state, CPU/VDP values, input changes, and audio sample/queue counters. Set the variable to `0` or unset it to disable diagnostics.

These values help investigate runtime behavior; they do not prove correct emulation, ROM compatibility, a visible or correct picture, or audible sound.

## Linux Runtime Guidance

Use the ordinary launch command first and leave graphics environment variables unchanged. The frontend's Linux backend uses X11/GLX; a Wayland desktop may provide XWayland for it. Linux display, graphics-driver, and audio-service configurations vary, and only the host described below has the documented interactive acceptance evidence.

**One-host workaround only:** On the inspected Ubuntu 26.04.1 GNOME Wayland/XWayland host with Intel HD Graphics 620 and NVIDIA GeForce 940MX (driver 580.196.07), the shell's inherited `EGL_PLATFORM=wayland` reproducibly crashes during window creation. On that exact host, `EGL_PLATFORM=x11` allowed the window to start through XWayland:

```sh
EGL_PLATFORM=x11 go run ./cmd/mastersystem /path/to/your-game.sms
```

This is not a general Ubuntu or Linux fix. Do not copy the override to another machine unless that system has independently reproduced the same startup failure. The detailed [Ubuntu desktop decision](platform-decisions/ubuntu-desktop.md) records the host and limits of its validation.

## Build your own SMS ROM

Use `smsbuild` to build original SMS ROMs from Go source, `smstile` to draw Mode 4 tiles, and `smssound` to make PSG effects. The interactive pickup demo shows how the tools work together.

Run the examples from the repository root. Generated ROMs and editor outputs under `romkit/build/` are ignored by Git.

For an introduction to Z80, SDCC, devkitSMS, and the new Go build workflow, see [From source code to an SMS ROM](concepts/13-from-source-to-sms-rom.md).

To install the kit and build a ROM from your own repository, follow [Developing SMS ROMs in your own Go project](concepts/15-developing-roms-in-your-own-project.md).

### Try the first Go ROM

The v1.3.0 development checkout includes a Go-only screen-fill example. Build it using Go 1.24 or newer, then launch it in the emulator:

```sh
go run ./cmd/smsbuild -o romkit/build/gofill.sms romkit/examples/gofill/project.json
go run ./cmd/mastersystem romkit/build/gofill.sms
```

You should see a solid green screen. The version 2 manifest lists the Go source files, and the sample calls `sms.FillScreen(0x0c)`. Only the emulator launch needs desktop prerequisites. See the [Go source subset](rom-development/20-go-rom-contract.md#accepted-language) for the target rules. To port a version 1 project, see [Migrate a version 1 project](../romkit/README.md#migrate-a-version-1-project).

### Use tile and sound exports in a Go ROM

Export the [pickup gem](#try-a-pickup-gem) and [pickup chime](#try-a-pickup-chime) from their editors. Set `tiles` to the exported tile directory and `effect` to the desired PSG file in the sound export directory.

```sh
tiles=romkit/build/tiles-1234567890
effect="romkit/build/effects-1234567890/01-Effect 1.psg"
mkdir -p romkit/build
demo=$(mktemp -d romkit/build/go-assets.XXXXXX)
cp romkit/examples/goassets/main.go romkit/examples/goassets/project.json "$demo/"
cp "$tiles/tiles.bin" "$tiles/palette.bin" "$demo/"
cp "$effect" "$demo/effect.psg"
go run ./cmd/smsbuild -o "$demo/goassets.sms" "$demo/project.json"
go run ./cmd/mastersystem "$demo/goassets.sms"
```

The screen starts black. Focus the emulator and press **Z** or Player 1 **Button 1** to show the gem and play the chime once. In the manifest, each asset's `name` becomes a constant in the Go source. Pass it to the matching tile, palette, or effect operation. The program uses `WaitVBlank` and advances the PSG player once per video frame.

The examples include a generated `manifest_assets.go` file so your editor can resolve those names. For a new project or after editing its asset declarations, follow the [IDE setup in the kit guide](../romkit/README.md#resolve-manifest-assets-in-your-editor).

For your own Go ROMs, use these functions to read the current button state. To act once per press, store the previous state and run the action when the value changes from `false` to `true`.

| Controller | Button 1 | Button 2 |
|---|---|---|
| Player 1 | `sms.Button1Pressed()` | `sms.Button2Pressed()` |
| Player 2 | `sms.Player2Button1Pressed()` | `sms.Player2Button2Pressed()` |

### Install the tools

Install Go as described in [Prerequisites](#prerequisites). Go is sufficient to build a ROM. The editors and emulator also use the documented Linux desktop prerequisites and an X11 or XWayland session.

The examples use `go run`. To install the executables instead, run `go install ./cmd/smsbuild ./cmd/smstile ./cmd/smssound`. Go places them in `GOBIN`, or in the `bin` directory under `go env GOPATH` when `GOBIN` is unset. Add that directory to `PATH` to invoke the commands directly.

### Build and run the starter ROM

```sh
go run ./cmd/smsbuild -o romkit/build/mode4.sms romkit/examples/mode4/project.json
go run ./cmd/mastersystem romkit/build/mode4.sms
```

The builder takes one project JSON file. Put the optional `-o` flag before the manifest path. The starter should show a repeating red and green pattern. For source ordering, asset entries, and cartridge limits, see the [ROM development kit guide](../romkit/README.md#create-a-project).

To check the build and starter graphics from the terminal, run `go test -count=1 -v ./internal/romkit/rombuild -run '^TestMode4Starter$'`.

### Draw and export a tile

For a closer look at palette indices, reusable tile patterns, and cartridge capacity, see [Tiles, palettes, and the SMS Tile Editor](concepts/16-tiles-palettes-and-the-smstile-editor.md).

```sh
go run ./cmd/smstile -project romkit/build/tile-project.json
```

1. Pick one of the 16 palette swatches. Use the R, G, and B controls to change its color.
2. Paint or drag with the left mouse button on the 8×8 grid. Right-click a pixel to pick its color index. The single-tile and tiled previews update as you edit.
3. Choose **Add tile** to extend the tile set. Select a tile and use **Move left** or **Move right** to change its export position. All tiles share the palette. Use **Save** to write the editable JSON and **Reopen** to reload it.
4. Use **Export** to write `tiles.bin` and `palette.bin`. The editor prints the new snapshot directory in the terminal. It creates snapshots next to the project by default. Pass `-export-dir` to choose another parent directory.

If the tile editor crashes during window creation on the Ubuntu hybrid graphics host described in [Linux Runtime Guidance](#linux-runtime-guidance), start it with the verified XWayland workaround.

```sh
EGL_PLATFORM=x11 go run ./cmd/smstile -project romkit/build/tile-project.json
```

#### Try a pickup gem

Draw an 8×8 gem using four colors from the editor's default palette. It has a blue outline, a cyan face, and two white highlight pixels. Start with a new tile and paint the rows from top to bottom, using one cell per digit.

```text
00444400
04717740
47177474
47777474
04774740
00477400
00044000
00000000
```

Use palette index **0** for the black background, **4** for the blue outline and facet, **7** for cyan, and **1** for white. On a blank tile, leave the zeros as they are. Check the single-tile preview for the silhouette and the tiled preview for the spacing around the gem.

You can also open a copy of the [finished gem project](../romkit/examples/mode4/pickup-gem.json) and try moving the white highlight or changing the cyan swatch.

```sh
mkdir -p romkit/build
cp -i romkit/examples/mode4/pickup-gem.json romkit/build/pickup-gem.json
go run ./cmd/smstile -project romkit/build/pickup-gem.json
```

Save your changes and choose **Export**. The ROM example below repeats the gem across the screen.

### Build a ROM from the tile export

Replace the value of `snapshot` below with the directory printed by **Export**. Copy the Go source and manifest there, then build and launch the ROM.

```sh
snapshot=romkit/build/tiles-1234567890
cp romkit/examples/gotiles/main.go romkit/examples/gotiles/project.json "$snapshot/"
go run ./cmd/smsbuild -o romkit/build/tiles.sms "$snapshot/project.json"
go run ./cmd/mastersystem romkit/build/tiles.sms
```

The ROM repeats the first exported tile across the screen using your palette. On the documented hybrid graphics host, prefix the emulator launch with `EGL_PLATFORM=x11` if it hits the same startup crash. The ROM build itself needs no graphics workaround.

### Make and use a PSG sound effect

For a closer look at steps, frame timing, channel combinations, and practice effects, see [Steps, frames, and the SMS Sound Editor](concepts/17-steps-frames-and-the-smssound-editor.md).

The sound editor uses the same desktop prerequisites as the tile editor. Preview also needs a configured audio output.

```sh
go run ./cmd/smssound -project romkit/build/sound-project.json
```

Use the **Effects** arrows to switch between named effects. Click the current effect name or its **Rename** label, type the new name, and press **Enter**. Press **Escape** to keep the previous name. Names must be unique and can use up to 24 letters, digits, spaces, hyphens, or underscores. **Add effect** creates a separate effect with its own steps. **Move left** and **Move right** change the order of the selected effect. To remove one, click **Remove effect** twice. The arrows next to the page count in **Steps** browse steps within the selected effect. Each page holds eight steps.

1. Select a step and set its duration in NTSC video frames. Drag the **Frames** slider or click the number and type an exact value. **Add step** copies the selected step and inserts the copy after it, including its duration and channel settings. Use **Move up** and **Move down** to reorder the steps.
2. Switch a channel from **Hold** to **Update** to change it at that step. Hold keeps its previous settings. Drag the tone period and attenuation sliders or click their numbers to type exact values. A larger tone period lowers the pitch. For noise, choose periodic or white noise and a rate. Attenuation runs from 0 (loudest) to 15 (mute).
3. Select **Preview** or press Space to play or stop the effect. Use **Save** and **Reopen** to manage the entire editable project. Older single-effect projects open with one effect and are saved in the named-effect format.
4. Select **Export all PSG** to write one `.psg` file per effect in a new snapshot directory. The filename prefixes reflect the effect order. The editor prints the snapshot directory path in the terminal. Exports go next to the project by default. Pass `-export-dir` to choose another directory.

Press **Enter** or click away to apply a typed value. Press **Escape** to cancel it. Valid ranges are 1–65,535 frames, 1–1,023 for tone period, and 0–15 for attenuation. The Frames slider gives more space to short durations. Preview again after reordering. A channel on **Hold** inherits its settings from the steps that now come before it.

If the editor hits the documented startup crash on the hybrid graphics Ubuntu host, prefix its launch with `EGL_PLATFORM=x11`. If the window opens but preview is silent, check the output device and its volume, then confirm at least one step sets a channel's attenuation below 15.

#### Try a pickup chime

The [pickup chime project](../romkit/examples/psg/pickup-chime.json) makes a short effect for collecting an item. A quick burst of white noise leads into three rising notes. Copy the example before editing it.

```sh
mkdir -p romkit/build
cp -i romkit/examples/psg/pickup-chime.json romkit/build/pickup-chime.json
go run ./cmd/smssound -project romkit/build/pickup-chime.json
```

Press Space to hear the 25-frame effect, about 0.42 seconds. Select each step to see what it changes. Leave Tone 2 and Tone 3 on **Hold** throughout.

| Step | Frames | Tone 1 | Noise |
|---|---:|---|---|
| 1 | 3 | Hold | Update to White, rate 16, attenuation 10 |
| 2 | 6 | Update to period 254, attenuation 4 | Update to attenuation 15 (mute) |
| 3 | 6 | Update to period 202, attenuation 5 | Hold |
| 4 | 10 | Update to period 170, attenuation 8 | Hold |

Try switching Noise to **Hold** in Step 2 and preview again. The noise continues under the notes because it keeps Step 1's settings. Switch Noise back to **Update**, set attenuation to **15** again, then choose **Save** or **Export all PSG**.

#### Play your export in a ROM

The ROM kit's sound example plays the effect once and then goes silent. Set `effect` to the exported file you want to play, inside the snapshot directory printed by the editor.

```sh
effect="romkit/build/effects-1234567890/01-Effect 1.psg"
mkdir -p romkit/build
demo=$(mktemp -d romkit/build/psg-demo.XXXXXX)
cp romkit/examples/psg/main.go romkit/examples/psg/project.json "$demo/"
cp "$effect" "$demo/effect.psg"
go run ./cmd/smsbuild -o "$demo/effect.sms" "$demo/project.json"
go run ./cmd/mastersystem "$demo/effect.sms"
```

The sound sample has a blank screen. Keep the emulator window focused during playback.

### Build the interactive pickup demo

The [Go pickup example](../romkit/examples/gopickup/project.json) includes the exported gem tile, palette, and both chimes. From the repository root, build and run it with Go 1.24 or newer.

```sh
mkdir -p romkit/build
go run ./cmd/smsbuild -o romkit/build/pickup.sms romkit/examples/gopickup/project.json
go run ./cmd/mastersystem romkit/build/pickup.sms
```

A cyan gem appears left of center. Use the **arrow keys** or Player 1’s **D-pad** to move it. Hold a direction to keep moving within the screen.

- **Z / Button 1** turns the cyan gem green and plays the rising chime. Further presses while it’s green leave its color unchanged and trigger no new sound.
- **X / Button 2** restores the cyan gem and plays the descending chime. Button 1 can then turn it green again.

On the documented hybrid graphics host, prefix the desktop launch commands with `EGL_PLATFORM=x11` if they hit the [known startup crash](#linux-runtime-guidance).

![The original cyan gem near the center of the pickup demo’s black screen](images/pickup-demo-original.png)

The gem after moving right, before pressing Button 1.

![A small green gem near the center of the pickup demo's black screen](images/pickup-demo.png)

The gem after moving right and pressing Button 1, captured at the emulator’s native 256×192 resolution.

#### Build with your own editor exports

Open the [pickup gem](#try-a-pickup-gem) in the tile editor and select **Export**. Open a copy of the [pickup sound project](../romkit/examples/psg/pickup-effects.json) and use the **Effects** arrows to preview **Pickup** and **Restore** in the same window. Click **Export all PSG** to export both sounds.

```sh
mkdir -p romkit/build
cp -i romkit/examples/psg/pickup-effects.json romkit/build/pickup-effects.json
go run ./cmd/smssound -project romkit/build/pickup-effects.json
```

Replace `tiles` and `sounds` with the export directories printed by the editors. If you reordered the effects, use their names in the exported filenames to identify which one to copy to each destination. From the repository root, assemble the source project and its exports in a fresh directory.

```sh
tiles=romkit/build/tiles-1234567890
sounds=romkit/build/effects-0987654321
demo=$(mktemp -d romkit/build/pickup-demo.XXXXXX)
cp romkit/examples/gopickup/main.go romkit/examples/gopickup/project.json "$demo/"
cp "$tiles/tiles.bin" "$tiles/palette.bin" "$demo/"
cp "$sounds/"*-Pickup.psg "$demo/effect.psg"
cp "$sounds/"*-Restore.psg "$demo/restore.psg"
go run ./cmd/smsbuild -o "$demo/pickup.sms" "$demo/project.json"
go run ./cmd/mastersystem "$demo/pickup.sms"
```

**Why does the editor show only the cyan gem?** The project stores one tile and its starting palette. Each pixel stores a palette index, so changing the color at an index recolors every pixel that uses it. In the demo, Button 1 changes palette entries **4** and **7** to dark and bright green. The black background and white highlight keep their colors. Button 2 reloads the exported palette, returning the same tile to blue and cyan. [Go pickup demo source](../romkit/examples/gopickup/main.go)

For a walkthrough of the asset pipeline and each part of the Go program, see [Developing the Go pickup demo](concepts/14-developing-the-go-pickup-demo.md).

## Troubleshooting

- **The command reports that exactly one ROM path is required:** pass one file path and no extra arguments.
- **The ROM cannot be read:** check that the path is correct and that your user can read the file.
- **The loader reports an unsupported image size:** check that the file is a raw image with one of the sizes listed above. Do not assume a renamed, wrapped, or otherwise modified file is supported.
- **No window appears or startup fails on Linux:** confirm that you are in a desktop session with working X11/GLX or XWayland and that the Linux build prerequisites are installed. The `EGL_PLATFORM=x11` override applies only to the exact host documented above.
- **Controls do not respond:** focus the emulator window and use the listed keys. For a gamepad, check that it is detected with a standard layout; arbitrary controller layouts and remapping are not supported.
- **There is no sound:** keep the window focused and check that the desktop has a configured PulseAudio-compatible service or ALSA device. Generated audio counters in diagnostics do not confirm sound at the speakers.
- **The screen is blank, graphics are wrong, or a game does not respond:** successful loading and startup do not guarantee compatibility. The current profile, supported hardware, and known accuracy boundaries are summarized in the [compatibility record](compatibility/known-issues.md).
