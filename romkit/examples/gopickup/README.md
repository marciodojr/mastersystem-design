# Interactive pickup demo

Move a gem around the screen and change its color using the background palette. The workspace includes the gem artwork and separate PSG cues for each color change.

## Run the example

From the repository root, copy the example to a writable workspace.

```sh
mkdir -p romkit/build
example=$(mktemp -d romkit/build/gopickup.XXXXXX)
cp -R romkit/examples/gopickup/. "$example/"
go run ./cmd/smsengine workspace "$example"
```

Open **Emulator** in the workspace and choose **Build & Play**.

Move with the **arrow keys** or D-pad. Press **Z / Button 1** to turn the cyan gem green and play the rising chime. Press **X / Button 2** to restore cyan and play the descending chime.

[Detailed walkthrough](../../../docs/guides/interactive-pickup-demo.md)
