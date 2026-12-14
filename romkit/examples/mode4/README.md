# Mode 4 starter

A small Mode 4 example that fills the screen with a repeating red and green pattern. The source uploads the project palette and replaces pattern zero, which every background cell references.

## Run the example

From the repository root, copy the example to a writable project folder.

```sh
mkdir -p romkit/build
example=$(mktemp -d romkit/build/mode4.XXXXXX)
cp -R romkit/examples/mode4/. "$example/"
go run ./cmd/smsengine project open "$example"
```

Open **Emulator** in the workspace and choose **Build & Play**.

The pattern appears on boot. Edit the first tile or its palette in **Tiles**, then save and rebuild to compare the result.

[Detailed walkthrough](../../../docs/guides/mode4-starter.md)
