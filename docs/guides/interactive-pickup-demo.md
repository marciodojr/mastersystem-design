# Build the interactive pickup demo

The [Go pickup workspace](../../romkit/examples/gopickup/) contains the editable gem, palette, and both chimes.

1. Copy the workspace to a writable directory and open it with `smsengine workspace <folder>`. [Copy and open an example](smsengine-workspace.md#open-a-working-copy-of-an-example)
2. Open **Emulator** and choose **Build & Play**.
3. Move the cyan gem with the **arrow keys** or the D-pad. Hold a direction to continue moving.
4. Press **Z / Button 1** to turn the gem green and play the rising chime. Press **X / Button 2** to restore cyan and play the descending chime.

On the documented hybrid graphics host, prefix the desktop launch commands with `EGL_PLATFORM=x11` if they hit the [known startup crash](../user-manual.md#linux-runtime-guidance).

![The original cyan gem near the center of the pickup demo’s black screen](../images/pickup-demo-original.png)

The gem after moving right, before pressing Button 1.

![A small green gem near the center of the pickup demo's black screen](../images/pickup-demo.png)

The gem after moving right and pressing Button 1, captured at the emulator’s native 256×192 resolution.

## Build with your own edits

Edit the gem in **Tiles** or choose **Pickup** or **Restore** in **Sound**. Choose **Save**, then open **Emulator** and choose **Build & Play**. Changes to palette indices or sound steps take effect in the new ROM.

**Why does the editor show only the cyan gem?** The project stores one tile and its starting palette. Each pixel stores a palette index, so changing the color at an index recolors every pixel that uses it. In the demo, Button 1 changes palette entries **4** and **7** to dark and bright green. The black background and white highlight keep their colors. Button 2 reloads the exported palette, returning the same tile to blue and cyan. [Go pickup demo source](../../romkit/examples/gopickup/cmd/main.go)

For a walkthrough of the asset pipeline and each part of the Go program, see [Developing the Go pickup demo](../concepts/14-developing-the-go-pickup-demo.md).

## Verify ROM behavior and editor exports

The integration test builds with an empty tool search path and checks movement, both colors, and one-shot playback.

```sh
go test -count=1 -v ./internal/romkit/rombuild -run '^TestGoPickupDemoROM$'
```

By default, this test builds the bundled example directly and checks that its ROM matches a build using fresh exports from the editable projects. To check actual editor exports, append `-args` followed by the matching pairs of flags. Use absolute paths because Go runs the test from the package directory.

| Asset | Project flag | Export flag |
|---|---|---|
| Gem | `-tile-project` | `-tile-export` (directory) |
| Rising chime | `-sound-project` | `-sound-export` (PSG file) |
| Descending chime | `-restore-project` | `-restore-export` (PSG file) |

For a project with multiple effects, also pass `-sound-effect` and/or `-restore-effect` with the exact effect names. The [pickup workspace](../../romkit/examples/gopickup/smsengine.json) contains `Pickup` and `Restore`.
