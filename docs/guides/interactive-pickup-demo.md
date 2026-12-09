# Build the interactive pickup demo

The [Go pickup example](../../romkit/examples/gopickup/project.json) includes the exported gem tile, palette, and both chimes. From the repository root, follow these steps with Go 1.24 or newer.

1. Build the bundled ROM. The last argument is the example manifest.

   ```sh
   ./scripts/go-desktop run ./cmd/smsengine build -o romkit/build/pickup.sms romkit/examples/gopickup/project.json
   ```

2. Launch the emulator.

   ```sh
   ./scripts/go-desktop run ./cmd/smsengine play romkit/build/pickup.sms
   ```

3. Move the cyan gem with the **arrow keys** or the D-pad. Hold a direction to continue moving.
4. Press **Z / Button 1** to turn the gem green and play the rising chime. Press **X / Button 2** to restore cyan and play the descending chime.

On the documented hybrid graphics host, prefix the desktop launch commands with `EGL_PLATFORM=x11` if they hit the [known startup crash](../user-manual.md#linux-runtime-guidance).

![The original cyan gem near the center of the pickup demo’s black screen](../images/pickup-demo-original.png)

The gem after moving right, before pressing Button 1.

![A small green gem near the center of the pickup demo's black screen](../images/pickup-demo.png)

The gem after moving right and pressing Button 1, captured at the emulator’s native 256×192 resolution.

## Build with your own editor exports

Open the [pickup gem](pickup-gem.md#try-a-pickup-gem) in the tile editor and select **Export**. Open a copy of the [pickup sound project](../../romkit/examples/psg/pickup-effects.json) and use the **Effects** arrows to preview **Pickup** and **Restore** in the same window. Click **Export all PSG** to export both sounds.

```sh
mkdir -p romkit/build
cp -i romkit/examples/psg/pickup-effects.json romkit/build/pickup-effects.json
./scripts/go-desktop run ./cmd/smsengine sound -project romkit/build/pickup-effects.json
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
./scripts/go-desktop run ./cmd/smsengine build -o "$demo/pickup.sms" "$demo/project.json"
./scripts/go-desktop run ./cmd/smsengine play "$demo/pickup.sms"
```

**Why does the editor show only the cyan gem?** The project stores one tile and its starting palette. Each pixel stores a palette index, so changing the color at an index recolors every pixel that uses it. In the demo, Button 1 changes palette entries **4** and **7** to dark and bright green. The black background and white highlight keep their colors. Button 2 reloads the exported palette, returning the same tile to blue and cyan. [Go pickup demo source](../../romkit/examples/gopickup/main.go)

For a walkthrough of the asset pipeline and each part of the Go program, see [Developing the Go pickup demo](../concepts/14-developing-the-go-pickup-demo.md).
