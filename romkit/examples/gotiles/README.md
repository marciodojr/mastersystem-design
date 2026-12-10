# Pickup gem tile

This sample repeats the first workspace tile, a cyan gem, across the Mode 4 background. It demonstrates how a tile and its palette become ROM assets.

## Run the example

From the repository root, copy the example to a writable workspace.

```sh
mkdir -p romkit/build
example=$(mktemp -d romkit/build/gotiles.XXXXXX)
cp -R romkit/examples/gotiles/. "$example/"
./scripts/go-desktop run ./cmd/smsengine workspace "$example"
```

Choose **Build & Play** in the workspace.

The repeated gem pattern appears on boot. Open **Tiles** to edit the first pattern or adjust a color swatch. Save and rebuild to see the change across the entire screen.

[Detailed walkthrough](../../../docs/guides/pickup-gem.md)
