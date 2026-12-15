# Build a Go ROM with a tile and a sound effect

1. Copy the [tile-and-sound project](../../romkit/examples/goassets/) to a writable directory and open it with `smsengine project open <folder>`. The gem and chime load from `smsengine.json`. [Copy and open an example](smsengine-workspace.md#open-a-working-copy-of-an-example)
2. Edit either asset if you like, then choose **Save**, then open **Emulator** and choose **Build & Play**.
3. Focus the emulator and press **Z** or Player 1 **Button 1**. The gem appears and the chime plays once.

   ![A cyan pickup gem appears on the black emulator screen after the button press](../images/tile-and-sound-rom.png)

Manifest names become typed Go asset constants. After changing the manifest's asset declarations, regenerate `manifest_assets.go` for your Go editor. [Editor setup for manifest assets](smsengine-workspace.md#resolve-manifest-assets-in-your-editor)

The controller calls report button state. To act once per press, compare the current state with the previous state and act when it changes from `false` to `true`.

| Controller | Button 1 | Button 2 |
|---|---|---|
| Player 1 | `sms.Button1Pressed()` | `sms.Button2Pressed()` |
| Player 2 | `sms.Player2Button1Pressed()` | `sms.Player2Button2Pressed()` |
