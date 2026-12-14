# Asset pilot review room

This Mode 4 sample assembles a small room from alternating floor tiles, connected walls, and a pickup tile. It lets you inspect the artwork and audition the four PSG cues from the same cartridge.

## Run the example

From the repository root, copy the example to a writable project folder.

```sh
mkdir -p romkit/build
example=$(mktemp -d romkit/build/goassetpilot.XXXXXX)
cp -R romkit/examples/goassetpilot/. "$example/"
go run ./cmd/smsengine project open "$example"
```

Open **Emulator** in the workspace and choose **Build & Play**.

Press **Up** for Pickup, **Right** for Confirm, **Down** for Error, or **Left** for Damage. Release a direction before pressing it again to replay its cue. Edit the patterns in **Tiles** or the cues in **Sound**, then save and rebuild.

[Detailed walkthrough](../../../docs/guides/asset-pilot-room.md)
