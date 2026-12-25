# Pickup Room

Collect all seven pickups in a single-screen room. Some tree tiles hide overlapping sprites, and solid trunks block movement. The example uses separate artwork, collision, and entity layers, plus reusable sprite and pickup definitions.

## Run the example

From the repository root, copy the example to a writable project folder.

```sh
mkdir -p romkit/build
example=$(mktemp -d romkit/build/gopickuproom.XXXXXX)
cp -R romkit/examples/gopickuproom/. "$example/"
go run ./cmd/smsengine project open "$example"
```

Open **Emulator** in the workspace and choose **Build & Play**.

Move with the **arrow keys** or D-pad. Blue gems increase the score and coins increase the coin counter. **ROOM CLEAR** appears after the last pickup. Choose **Restart** to play again. To try a gameplay edit, use **Map → Entities** to move the spinning coin at row 10, column 13, then save and rebuild.

Try [making a coin turn in place](../../../docs/guides/smsengine-workspace.md#make-a-coin-turn-in-place). The sample tracks the current frame and remaining ticks for each animated actor that received sprite slots. Collected pickups stop updating. If you made an earlier copy, compare its `cmd/main.go` with [the current sample](cmd/main.go) before bringing the timing fix into your project.

[Detailed walkthrough](../../../docs/guides/smsengine-workspace.md#play-and-edit-pickup-room)
