# Tile and sound

This sample loads a gem tile, a palette, and a PSG chime from the project. It demonstrates how a Go ROM uses typed asset bindings from the manifest.

## Run the example

From the repository root, copy the example to a writable project folder.

```sh
mkdir -p romkit/build
example=$(mktemp -d romkit/build/goassets.XXXXXX)
cp -R romkit/examples/goassets/. "$example/"
go run ./cmd/smsengine project open "$example"
```

Open **Emulator** in the workspace and choose **Build & Play**.

The screen starts black. Press **Z** or Player 1 **Button 1** to display the gem and play its chime once. Restart to try the trigger again. You can edit the gem in **Tiles** and the chime in **Sound**.

[Detailed walkthrough](../../../docs/guides/tile-and-sound-rom.md)
