# PSG pickup chime

This sound-only ROM demonstrates a one-shot Master System PSG effect. The pickup chime starts with a brief noise attack and plays three rising notes.

## Run the example

From the repository root, copy the example to a writable project folder.

```sh
mkdir -p romkit/build
example=$(mktemp -d romkit/build/psg.XXXXXX)
cp -R romkit/examples/psg/. "$example/"
go run ./cmd/smsengine project open "$example"
```

Open **Emulator** in the workspace and choose **Build & Play**.

The chime plays once on boot. Choose **Restart** to hear it again. In **Sound**, press **Space** to preview the effect and edit its steps before saving and rebuilding.

[Detailed walkthrough](../../../docs/guides/pickup-chime.md)
