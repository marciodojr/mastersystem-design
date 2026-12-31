# 86. Playtest the three-room journey

[Roadmap](../roadmaps/v1.14.0.md#86-playtest-the-three-room-journey) · [Player route](../../romkit/examples/grimoires/README.md#play-the-three-room-journey) · [Both discovery orders](85-tablet.md)

## First-time player feedback

The playtest organizer reported that players found the entrance, revealed the stones, read the tablet and returned to the keeper without hints. They enjoyed working it out themselves. No missed cue or assistance was reported. Keep the existing clues for this chapter.

Players asked about **collectibles, player health, enemies and hazards**. These are [ideas for the next prototype](../games/grimoires/game-design.md#feedback-from-the-first-dungeon). This feedback covers the dungeon journey. The [separate opening observation](74-opening-playtest.md) has its own criteria.

## Scripted replay

The reference build at `91a560e` uses the tablet-first route. The controller visits the keeper and pedestal, clears the forest, enters the chamber, crosses the stones and reads the tablet twice. After the return trip, the keeper suggests visiting the gate. The traveler reveals the inscription and returns for the explanation. Reset returns to the starting village.

Run from the repository root with the [Ubuntu core installed](../contributor-setup.md#install-genesis-plus-gx-for-rom-validation). The Go replay tests the game in the project emulator. The Python helper runs the same cartridge independently. Frame numbers count from one.

```sh
go test -count=1 -v ./romkit/examples/grimoires -run '^TestGrimoires'
work=$(mktemp -d)
go run ./cmd/smsengine-cli build -o "$work/game.sms" romkit/examples/grimoires/smsengine.json
route='wait:100 up:32 wait:6 left:8 wait:6 up:40 wait:6 right:16 wait:6 up:8 wait:6 1:8 wait:28 1:8
wait:28 1:8 wait:28 left:16 wait:6 down:24 wait:6 left:48 wait:6 up:8 wait:6 1:8 wait:28 1:8
wait:28 1:8 wait:28 down:16 wait:6 right:184 wait:6 right:24 wait:28 right:112 wait:6 2:8
wait:28 right:136 wait:6 up:16 wait:6 up:24 wait:28 right:104 wait:6 2:8 wait:28 right:88
wait:6 up:56 wait:6 1:8 wait:28 1:8 wait:28 1:8 wait:28 1:8 wait:28 down:48 wait:6 left:192
wait:6 left:24 wait:28 down:16 wait:6 left:224 wait:6 left:24 wait:28 left:32 wait:6 up:40
wait:6 left:88 wait:6 up:8 wait:6 1:8 wait:28 1:8 wait:28 1:8 wait:28 right:88 wait:6 down:24
wait:6 2:8 wait:28 1:8 wait:28 up:24 wait:6 left:88 wait:6 up:8 wait:6 1:8 wait:28 1:8 wait:28
1:8 wait:28 reset:100'
python3 .agents/skills/validate-rom/scripts/check.py --kit "$work/game.sms" \
  --out "$work/replay" --route "$route" \
  --capture 95 783 784 785 1153 1154 1155 1348 1440 1540 1903 1904 1905 \
            2207 2208 2209 2484 2520 2716 2962 2998 3095
```

Genesis Plus GX v1.7.4 20221128 ran 3,100 frames in NTSC mode, including 100 after reset. The four solid-color frames were 784, 1154, 1904 and 2208. The audio capture contained nonzero samples in every frame-length window from the first movement through the last dialogue. This measures signal continuity. The [PSG replay](../../romkit/examples/grimoires/audio_test.go) checks the Light cue, the ruins loop and the outdoor score on exit.

## Workspace and obstacle check

On MARCIO-DIAS, the SMS Engine workspace ran under Xvfb with `EGL_PLATFORM=x11`. A temporary Go test overlay supplied controller input and recorded completed frames and audio batches. The workspace showed a single uniform frame at each crossing, numbered 785, 1155, 1905 and 2209. Its frame counter placed the blanks one frame later than the independent replay. Both measured the same duration. Every workspace audio batch after startup contained nonzero samples until restart. This check did not measure speaker output. The workspace and CLI images matched byte for byte. Restart showed the village spawn in the workspace. Genesis Plus GX frames 95 and 3095 were pixel-identical.

In a disposable copy, the probe selected the dungeon in Map, set (20, 16) to stone pattern 152 and marked the cell Solid through the workspace model. It saved, reopened, checked both layers and used Build & Play. This tested persistence and gameplay without exercising the brush gesture.

![Identical input reaches the tablet column in the original room on the left and stops before a new block in the copy on the right](../images/grimoires-obstacle-check.png)

To repeat, use the [example copy instructions](../../romkit/examples/grimoires/README.md#open-the-village). Copy the base tile from (21, 9) to (20, 16) and enable Solid there. Save and reopen the copy before building. Stop the route after the first `right:88 wait:6` following the Light cast at the broken floor. In Genesis Plus GX compare frame 1440. The original reaches (24, 16). The edited cartridge stops at (19, 16) in both emulators. The edited image has SHA-256 `1aa144789eca3a4c56fe3bce588f97ab91b66a3fa9389c32d06bcaed05b90c0c`. The obstacle is absent from the bundled example.

## Cartridge and combat budget

The fixed 32 KiB cartridge contains 15,055 bytes of code, 16,569 bytes of assets and a 16-byte header. Static RAM uses 735 bytes and the stack budget is 92 bytes. The build uses 182 of 448 background pattern slots.

**1,128 bytes remain** for all new code and data combined. For example, eight new 8 × 8 patterns at 32 bytes each would leave 872 bytes for logic, animation tables, sound and other data. Measure one encounter using existing art before choosing a larger cartridge. No combat implementation has been measured yet.

The original image has SHA-256 `e50142af2c1d0f63085a1e21d387286877854e8139731234a4a18c9a93b2fd51`. Physical cartridge and console behavior remain untested.
