# 159. Bring both supplies back to the rocket

[Roadmap](../roadmaps/v1.24.0.md#159-entities) · [Lesson 5](../guides/red-suns/05-entities.md) · [Sprites prerequisite](158-sprites-and-animations.md) · [Entities checkpoint](../../romkit/examples/redsuns/checkpoints/05-entities.json)

**Complete.** The [playable copy](../../romkit/examples/redsuns/README.md#escape-all-three-planets) reads three definitions and nine placements from the lesson project. Both collection orders worked on every planet in SMS Engine and Genesis Plus GX. The flight ends at **HOME**. [Sounds](../roadmaps/v1.24.0.md#160-sounds) come next.

## Editor and recordings

Used the editor at `04907ffa` with the Lesson 5 example changes below, Go 1.27.4 on Linux amd64, Xvfb, software rendering, `EGL_PLATFORM=x11` and a private library. Started from the [Lesson 4 checkpoint](../../romkit/examples/redsuns/checkpoints/04-sprites-and-animations.json) and the starter’s `cmd/`.

- Created Astronaut with Walk. Stepped the pose, dragged the hitbox two pixels right and reset X to 0. Saved the 8 × 8 boot box. Set Food to Ration with Score 1 and Oxygen to Cylinder with Coin 1.
- Placed all three on each map. Checked markers, **Sprite preview** and **Used in maps**. Moved Food from (8,9) to (10,9) with **M**, saved and reopened. Only Cinder changed. The ID stayed `pickup-9-8`. Moving it back restored the saved file.
- Moved Solid from (15,10) to (17,9) and saved. Undoing both edits and saving reproduced the original bytes. The parsed checkpoint matches that restored editor project. Removing just the three definitions and the three placement lists reproduces Lesson 4.
- Started the game with **Emulator → Build & Play**, pressed **Z** to leave Earth and tried it again at the empty hatch. Both outlines blinked. Rebuilt a separate copy containing only `cmd/` and `smsengine.json`. Its image matched the desktop build and two fresh CLI builds.

The [lesson recordings](../guides/red-suns/images/05-entities/) cover creating the player, aligning the hitbox, assigning the ration, placement, preview, moving and building in the 1160 × 820 editor. The two gameplay clips use the SMS Engine emulator’s frames from the desktop image at 3× scale. Reviewed the nine loops against the steps, including the pointer, typed keys, held and released inputs, wheel direction and controller equivalents. In the rendered lesson all nine images have captions and alternate text. The labels stay below the action. Opening holds are at least 1.15 seconds and results stay visible for at least 1.4 seconds.

## Build and automated checks

The [copy command](../../romkit/examples/redsuns/maps/main.go) keeps the starter editable and selects either the Lesson 3 probe or the [game](../../romkit/examples/redsuns/maps/cmd/game.go). The [reader](../../romkit/examples/redsuns/maps/cmd/crew.go) uses fixed pose slots and one flag per supply. The [checks before copying](../../romkit/examples/redsuns/crew.go) enforce the lesson’s part order, offsets, loop lengths, hitboxes, effects and placement counts. The [tests](../../romkit/examples/redsuns/maps/entities_test.go) exercise invalid inputs and compare visible prompts and lights with their World tiles during play.

Run from the repository root. The example tree under `romkit/examples/redsuns` was `128bd71d8f767eefdad9ea1d3288b3692a3a63e590f8d6fe243a52798df7fdf9`.

```sh
work=$(mktemp -d)
example=romkit/examples/redsuns
for run in a b
do
    go run ./romkit/examples/redsuns/maps -entities "$example/checkpoints/05-entities.json" "$work/$run"
    go run ./cmd/smsengine-cli rom build -o "$work/$run.sms" "$work/$run/smsengine.json"
done
cmp "$work/a.sms" "$work/b.sms"
cmp "$work/a/cmd/manifest_assets.go" "$example/maps/cmd/manifest_assets.go"
go vet ./...
CGO_ENABLED=0 go test -count=1 -v ./romkit/examples/redsuns/maps
go test -tags smsrom -short ./romkit/examples/redsuns/...
go test -tags "smsrom probe" ./romkit/examples/redsuns/maps/cmd
CGO_ENABLED=0 go test -count=1 ./internal/romkit ./internal/romkit/actor ./internal/playback
go test -count=1 ./romkit/examples/redsuns ./romkit/examples -run '^Test(RedSuns|ExampleAssetDeclarationsAreCurrent)'
EGL_PLATFORM=x11 LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a -s '-screen 0 1280x960x24' go test -short ./...
```

All passed. The 32,768-byte image has kit checksum `360b`. The linker reported 7,477 bytes of code and 20,759 bytes of assets, leaving 4,516 of 32,752 usable bytes. Static RAM used 92 bytes with an 88-byte stack budget. Exports include 425 patterns, a 150-byte actor library and 14 bytes of placements per map. Gameplay uses seven hardware sprites on Cinder and eight on Shoal and Shard. The flight uses ten with at most three per scanline.

| Build | SHA-256 | Difference in exported assets |
|---|---|---|
| Restored game | `2eb019d802ed9bd676ca261d23b7caa719b1eb50cc452e73861782ca8803b0ac` | Reference |
| Moved ration | `df6428934736fa0cca4dcce6f60bc6ae4a4efcb10b3dce92be712821334d3971` | Only `room1entities.bin` |
| Moved wall | `f1552fb0748990e5e303d1c71f6be21fade0a7164340e0d70ff03d757c7f7be5` | Only `room1environment.bin` |
| Terrain probe | `1f1560e42267f7a1e9b53cd7dcc8acd340112c93c295aecfbe00cd7061c44e03` | Identical cartridge to [Lesson 3](157-maps.md) |

## Independent replay

Used [check.py](../../.agents/skills/validate-rom/scripts/check.py) and Genesis Plus GX v1.7.4 20221128, core SHA-256 `40791618c03ea3f1fa04d925835b10671c8429c5ff9919ef58401303c57df920`. Master System II, NTSC-U at 59.922743 frames per second, BIOS and overscan disabled. Continue in the same terminal. Durations count frames. Each route starts with a fresh machine. The second Button 1 press in `enter` tries to launch with neither item.

```sh
check=.agents/skills/validate-rom/scripts/check.py
python3 "$check" --kit "$work/a.sms" --out "$work/reset"
enter="wait:100 1:4 wait:140 1:4 wait:4"
c="$enter right:32 up:40 right:136 down:80 left:168 up:40 wait:10 1:4 wait:160"
s="right:24 up:104 right:136 down:56 wait:64 down:32 right:24 down:16 left:184 wait:10 1:4 wait:160"
i="down:32 right:88 down:16 wait:108 right:96 up:96 down:16 left:96 up:16 left:56 down:48 left:32 wait:10 1:4 wait:300"
revC="$enter down:40 right:168 up:80 left:136 down:40 left:32 wait:10 1:4 wait:196"
revS="right:184 up:16 left:24 up:88 left:136 down:104 left:24 wait:10 1:4 wait:244"
revI="right:32 up:48 right:56 down:16 right:96 up:16 down:96 left:96 up:16 left:88 up:32 wait:10 1:4 wait:300"
python3 "$check" --kit "$work/a.sms" --out "$work/forward" --route "$c $s $i" \
    --capture 100 145 244 257 330 406 468 755 860 922 1064 1242 1306 1340 1570 1736 1862 2020 2180 2315 2444 2529 2560 2750
python3 "$check" --kit "$work/a.sms" --out "$work/reverse" --route "$revC $revS $revI" \
    --capture 252 550 680 755 958 1166 1410 1540 1792 2066 2275 2390 2620 2670 2690 2698
```

Startup and reset frames 100 and 200 matched at **1 START**. The first run showed the wormhole at 145, Food aboard at 330, both supplies at 468 and **1 LAUNCH** at 755. Shoal at 922 and Shard at 1736 each had both items on the ground and six lights. The last blast reached both suns by 2560. **HOME** was visible at 2750 and at 2698 on the reverse trip.

For the remaining checks, append the inputs below to `$enter` in the same replay command and use a fresh output directory. The last two rows compare the edited images above with the restored game.

| Check | Input after landing | Visible result by frame |
|---|---|---|
| Missing oxygen | `right:32 up:40 down:40 left:32 wait:8 1:4 wait:16` | 424, still at the hatch with **GET AIR** |
| Missing food | `down:40 right:168 up:80 down:80 left:168 up:40 wait:8 1:4 wait:16` | 856, **GET FOOD** |
| Alien | `right:32 up:40 right:80 down:32 wait:160 1:4 wait:50` | 428, **CAUGHT** and **1 RETRY**. At 624 both supplies and the clock were back |
| Timeout | `wait:1800 1:4 wait:50` | 2048, **TOO LATE**. At 2100, **GET BOTH** |
| Moved ration | `right:32 up:40 wait:8 right:16 wait:8` | 332, **GET BOTH** at the old cell, **GET AIR** there on the original. At 356 both showed **GET AIR** |
| Moved wall | `right:32 up:40 right:136 wait:12` | 472, stopped at (16,9) with **GET AIR**. The original showed **TO HATCH**. Appending `down:8 right:24 up:8 right:48 wait:12` reached oxygen on the edited map by 570 |

All captured audio samples were zero. These checks cover the emulators above. No physical console was tested. ROMs, captures and generated exports stayed outside Git.
