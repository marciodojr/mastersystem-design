# Green-screen Go ROM

A minimal first cartridge. The Go source calls `sms.FillScreen(0x0c)` to display a solid green screen.

## Run the example

From the repository root, copy the example to a writable project folder.

```sh
mkdir -p romkit/build
example=$(mktemp -d romkit/build/gofill.XXXXXX)
cp -R romkit/examples/gofill/. "$example/"
go run ./cmd/smsengine project open "$example"
```

Open **Emulator** in the workspace and choose **Build & Play**.

The screen turns green on boot. This example has no controls or external assets. Change the color passed to `FillScreen` in [cmd/main.go](cmd/main.go) and rebuild to try another background color.

[Detailed walkthrough](../../../docs/guides/first-go-rom.md)
