# Build a Go ROM with a tile and a sound effect

1. Export the [pickup gem](pickup-gem.md#try-a-pickup-gem) from `smsengine tiles` and the [pickup chime](pickup-chime.md#try-a-pickup-chime) from `smsengine sound`. Keep the tile snapshot path and the path to the selected `.psg` file.
2. Replace the two paths below with your exports. From the repository root, stage the Go source, manifest, and exports together.

   ```sh
   tiles=romkit/build/tiles-1234567890
   effect="romkit/build/effects-1234567890/01-Effect 1.psg"
   mkdir -p romkit/build
   demo=$(mktemp -d romkit/build/go-assets.XXXXXX)
   cp romkit/examples/goassets/main.go romkit/examples/goassets/project.json "$demo/"
   cp "$tiles/tiles.bin" "$tiles/palette.bin" "$demo/"
   cp "$effect" "$demo/effect.psg"
   ```

3. Build and launch the staged ROM. Use the documented workaround if the launch hits the Wayland startup crash. [Linux runtime guidance](../user-manual.md#linux-runtime-guidance)

   ```sh
   ./scripts/go-desktop run ./cmd/smsengine build -o "$demo/goassets.sms" "$demo/project.json"
   ./scripts/go-desktop run ./cmd/smsengine play "$demo/goassets.sms"
   ```

4. Focus the emulator and press **Z** or Player 1 **Button 1**. The gem appears and the chime plays once.

   ![A cyan pickup gem appears on the black emulator screen after the button press](../images/tile-and-sound-rom.png)

Manifest names become typed Go asset constants. After changing the manifest's asset declarations, regenerate `manifest_assets.go` for your Go editor. [Editor setup for manifest assets](../../romkit/README.md#resolve-manifest-assets-in-your-editor)

The controller calls report button state. To act once per press, compare the current state with the previous state and act when it changes from `false` to `true`.

| Controller | Button 1 | Button 2 |
|---|---|---|
| Player 1 | `sms.Button1Pressed()` | `sms.Button2Pressed()` |
| Player 2 | `sms.Player2Button1Pressed()` | `sms.Player2Button2Pressed()` |
