# Developing the Go pickup demo

The pickup demo is a small Master System program written in Go. A tile shows a cyan gem, the D-pad moves it, and the two action buttons change its form and start different chimes. The example starts with preparing assets and linking them into a cartridge, then shows how the program controls the console and how to test the result. Keep the [Go source](../../romkit/examples/gopickup/main.go) and [project manifest](../../romkit/examples/gopickup/project.json) open as you read. For the commands and controls, see the [build and play walkthrough](../guides/interactive-pickup-demo.md).

## From editable projects to a cartridge

1. Draw the gem in `smsengine tiles`. The [editable gem project](../../romkit/examples/mode4/pickup-gem.json) holds an 8×8 pattern and its 16-color palette. The editor exports `tiles.bin`, which encodes each pixel's palette index, and `palette.bin`, which supplies the actual colors. The gem uses index 0 for its background, 1 for its white highlight, 4 for its blue outline and facet, and 7 for its cyan body.
2. Compose the effects in `smsengine sound`. Each step specifies a duration in video frames and which PSG channel settings to update. The [pickup chime](../../romkit/examples/psg/pickup-chime.json) starts with a brief burst of noise and follows it with three rising notes over 25 frames. The [restore chime](../../romkit/examples/psg/pickup-restore.json) descends through three notes over 18 frames. The [combined pickup sound project](../../romkit/examples/psg/pickup-effects.json) contains both effects. **Export all PSG** writes them as separate files for the ROM player.
3. Put the exports alongside `project.json`. The example already bundles all four files, so you can build it immediately. When editing the art or sound, start with the editable projects and use the [custom export workflow](../guides/interactive-pickup-demo.md#build-with-your-own-editor-exports) to assemble a separate project.
4. Build the manifest with `smsengine build`. The normal Go toolchain builds and runs the host command. The command's own compiler translates the sample's supported Go subset into Z80 instructions, links the asset bytes into the cartridge as read-only data, and writes a 32 KiB `.sms` file. The emulator loads that file and runs the Z80 code. [From source code to an SMS ROM](13-from-source-to-sms-rom.md) · [Supported Go subset](../rom-development/20-go-rom-contract.md#accepted-language)

The manifest declares version 2 and lists `main.go` as the source. Its asset types tell the compiler which SMS operations accept each name. Paths are relative to the manifest.

| Name used in Go | Export in the example | Used for |
|---|---|---|
| `GemTiles` | `tiles.bin` | Copy the first exported pattern into video RAM |
| `GemColors` | `palette.bin` | Set or restore the background palette |
| `Chime` | `effect.psg` | Play the rising effect when the gem turns green |
| `Restore` | `restore.psg` | Play the descending effect when the gem turns cyan |

### Open the assets in the editors

![SMS Tile Editor showing the cyan pickup gem on the 8×8 canvas, in the preview, and beside its palette](../images/pickup-smstile.png)

*The gem project in `smsengine tiles`. The editor shows the colors from the exported starting palette.*

![SMS Sound Editor showing the four steps of the pickup chime, with the first noise step selected](../images/pickup-smssound-chime.png)

*The rising pickup chime in `smsengine sound`. Its first step uses noise, followed by three tone steps.*

![SMS Sound Editor showing the three steps of the descending restore chime, with the first tone step selected](../images/pickup-smssound-restore.png)

*The restore chime in `smsengine sound`. Its three steps use the same tone channel at successively lower pitches.*

The generated [manifest_assets.go](../../romkit/examples/gopickup/manifest_assets.go) gives the IDE definitions for these names. The ROM builder uses the manifest directly. [Editor setup](../../romkit/README.md#resolve-manifest-assets-in-your-editor)

## Read the Go program from top to bottom

### Build tag, import, and constants

The `//go:build smsrom` tag keeps the sample out of ordinary host Go builds and tests. The ROM builder reads the file because the manifest lists it explicitly. The `sms` import provides names such as `WaitVBlank` and `UploadTile` that the ROM compiler translates into console operations. The four asset names come from the manifest, so the source can pass them directly to those operations. [SMS API declarations](../../romkit/sms/sms.go)

The starting cell is row 11, column 12. The 256×192 screen fits 32 columns and 24 rows of 8×8 tiles. Since coordinates start at zero, the last visible column is 31 and the last row is 23. The demo reserves video pattern 0 for the blank cell and uses pattern 1 for the gem. `moveInterval` sets the repeat interval to six video frames.

### Set up the first frame

`FillScreen(0)` initializes Mode 4, clears the visible name table, and sets up a black background. After `WaitVBlank()`, the demo uploads the exported palette and calls `UploadTile(gemTile, GemTiles, 0)`. Here `0` selects the first pattern in the export and `gemTile` selects its destination slot in video RAM. `SetBackgroundTile(row, column, gemTile)` writes that slot number into a cell in the name table, the grid the video chip draws. One stored pattern can be placed in any cell. [Video and the VDP](08-video-and-vdp.md)

The position and movement delay are `uint8` values. The three `bool` variables start as `false`, so the gem starts cyan and neither action button has a previous press. The delay starts at zero, so the first movement can happen as soon as a direction is sampled.

### Move once, then repeat while held

Every loop begins with `WaitVBlank()`. VBlank is the interval between visible frames. It gives the program a regular point to poll input, update the display, and step the sound player. The four direction calls return the logical state of Player 1's D-pad. [Controllers](06-controllers.md) · [Machine timing](10-machine-timing-and-interrupts.md)

- If neither axis requests movement, `up == down && left == right` resets the delay. Opposite directions cancel on each axis.
- If a direction is held during the delay, the loop decrements `moveDelay`. Otherwise, it starts with the current position in `nextRow` and `nextColumn` and applies each requested axis independently. That allows diagonals.
- Each move checks the relevant screen edge before adding or subtracting one. These checks also prevent an unsigned coordinate from wrapping below zero.
- If the destination differs from the current cell, the code writes `blankTile` at the old location, updates the coordinates, and writes `gemTile` at the new cell. It sets the delay to five, so the next move can occur on the sixth VBlank after this one.

### Change form on a new button press

The action buttons use two kinds of state. `wasButton1` and `wasButton2` remember the last sample, so `button1 && !wasButton1` is true only on a new press. `green` records the gem's current form, so a new press can still have no effect if the requested form is already active.

| Current form | New Button 1 press | New Button 2 press |
|---|---|---|
| Cyan | Change to green and start the rising chime | Keep the current form |
| Green | Keep the current form | Restore cyan and start the descending chime |

The green branch calls `SetBackgroundColor` for entries 4 and 7. The video chip looks up those new colors when it draws the same pattern. The background and white highlight keep their palette entries. The restore branch calls `UploadPalette(GemColors)` to reload the original values from the cartridge. Both branches update `green` and call `StartEffect` with the corresponding asset. The `if/else if` allows one transition per frame. If both buttons are newly pressed together, the current form determines which transition is eligible.

The loop saves both sampled button states whether or not a transition occurred. It calls `StepEffect()` once each VBlank, including the frame that starts an effect. The player applies the stream's PSG changes at the scheduled frames and mutes at the end. If the player changes form again before a chime finishes, `StartEffect` starts the new effect immediately. [PSG and audio](09-psg-and-audio.md)

## See the demo in the emulator

![Animated emulator capture showing Right and Down moving the cyan gem, Z turning it green, Left and Up moving it again, and X restoring cyan](../images/pickup-demo-controls.gif)

*The key labels below the emulator window show the input sequence. Z triggers the rising chime, and X triggers the descending chime. The GIF is silent.*

## Verify the build and behavior

Run the focused integration test from the repository root:

```sh
go test -count=1 -v ./internal/romkit/rombuild -run '^TestGoPickupDemoROM$'
```

The test builds with an empty tool search path, compares the ROM built from bundled files with one built from fresh exports, and runs the ROM headlessly. It supplies logical input, compares completed frames pixel by pixel, and checks PSG output for both chimes and silence when another press leaves the form unchanged. To try a code change, copy the example into a local build directory, adjust `moveInterval`, rebuild its manifest, and hold a direction in the emulator to compare the repeat speed. [Integration test source](../../internal/romkit/rombuild/pickup_integration_test.go) · [M23 verification record](../process/milestones/23-go-pickup-demo.md#pickup-demo-follow-up)
