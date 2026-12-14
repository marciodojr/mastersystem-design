# 92. Playtest the encounter and journey

[Roadmap](../roadmaps/v1.15.0.md#92-playtest-the-encounter-and-journey) · [Walkthrough](../../romkit/examples/grimoires/README.md#play-the-three-room-journey) · [Release notes](../releases/v1.15.0.md)

## Player feedback

The organizer reported that one player suggested moving one dungeon patrol vertically along the hidden path. The tested build has two horizontal patrols. The suggestion concerns the route they take.

Still needed for the [first-time playtest](../roadmaps/v1.15.0.md#92-playtest-the-encounter-and-journey) are observations of how players recognize damage, use the fruit, understand the stun and recover from defeat. Record what each player tried before receiving help and what hints they received. Give only the controls and the goal of returning to the keeper with the tablet's clue. Leave the detour for the player to discover.

## Scripted journeys at `d18580b`

Use the arrows or D-pad to walk, **Z** (Button 1) to interact and **X** (Button 2) to cast Light. Release the direction after entering a room. The following checks used input scripts in SMS Engine and Genesis Plus GX, independently of the player feedback.

| Journey | Checkpoints in both emulators |
|---|---|
| Tablet first, stay on the road | Read the tablet at frame 1542. After visiting the keeper, reveal the village inscription at 2718 and hear the keeper's explanation at 2964. Reset at the end of the route returns to the village by 3100. |
| Inscription first, take the detour | Reveal the inscription at 808. Stay on the thorns through defeat. At 1562 the traveler has three hearts at the forest entrance and the roots are still clear. Take one hit at 1638, cast Light on the approach to the fruit and recover the heart by 1942. Read the tablet at 2486 and see the keeper's explanation at 3466. Reset returns to the village by 3602. |

Each crossing showed one uniform frame. The engines number the frames one apart. In each engine the final reset frame matched its own frame 100 pixel for pixel.

| Route | SMS Engine | Genesis Plus GX |
|---|---|---|
| Tablet first | 785, 1155, 1905, 2209 | 784, 1154, 1904, 2208 |
| Inscription first | 907, 2099, 2849, 3153 | 906, 2098, 2848, 3152 |

A temporary Go driver supplied the same inputs to SMS Engine's machine, captured completed frames and drained audio each frame. After the opening 100 frames and before reset, every audio batch contained nonzero samples. Genesis Plus GX v1.7.4 20221128 ran in NTSC mode with BIOS disabled. Its WAV captures also contained nonzero samples in each frame-length window over that interval. This checks signal continuity. The [PSG tests](../../internal/romkit/rombuild/tracks_test.go) check individual cues and music transitions.

## Repeat the checks

Run `go test -count=1 -v ./internal/romkit/rombuild -run '^TestGrimoires'` for the [controller checks](../../internal/romkit/rombuild/grimoires_test.go). With [Genesis Plus GX installed](../contributor-setup.md#install-genesis-plus-gx-for-rom-validation), use the [3,100-frame input script](86-three-room-journey.md#scripted-replay) for the direct route. For the detour run the following from the repository root.

```sh
work=$(mktemp -d)
go run ./cmd/smsengine-cli build -o "$work/game.sms" romkit/examples/grimoires/smsengine.json
route='wait:100 up:32 wait:6 left:8 wait:6 up:40 wait:6 right:16 wait:6 up:8 wait:6 1:8 wait:28 1:8
wait:28 1:8 wait:28 left:16 wait:6 down:24 wait:6 left:48 wait:6 up:8 wait:6 1:8 wait:28 1:8
wait:28 1:8 wait:28 down:16 wait:6 right:152 wait:6 up:16 wait:6 2:8 wait:28 1:8 wait:28
down:16 wait:6 right:32 wait:6 right:24 wait:28 right:112 wait:6 2:8 wait:28 left:40 wait:6
down:16 wait:390 right:48 wait:6 down:16 wait:6 up:16 wait:6 right:144 wait:6 up:40 wait:6 2:8
wait:24 up:48 wait:6 down:88 wait:6 right:32 wait:6 up:16 wait:6 up:24 wait:28 right:104
wait:6 2:8 wait:28 right:88 wait:6 up:56 wait:6 1:8 wait:28 1:8 wait:28 1:8 wait:28 1:8
wait:28 down:48 wait:6 left:192 wait:6 left:24 wait:28 down:16 wait:6 left:224 wait:6 left:24
wait:28 left:32 wait:6 up:40 wait:6 left:88 wait:6 up:8 wait:6 1:8 wait:28 1:8 wait:28 1:8
wait:28 reset:100'
python3 .agents/skills/validate-rom/scripts/check.py --kit "$work/game.sms" \
  --out "$work/detour" --route "$route" \
  --capture 100 808 905 906 907 1562 1638 1888 1942 2097 2098 2099 2486 \
            2847 2848 2849 3151 3152 3153 3466 3602
```

## Saved obstacle

In a disposable workspace, a temporary test selected the dungeon in the Map model, copied stone tile 152 from (21, 9) to (20, 16), set Solid and saved. Reopening preserved both layers. Build & Play produced the edited ROM. This exercised the workspace model without a brush gesture. Follow the [obstacle instructions](86-three-room-journey.md#workspace-and-obstacle-check) to repeat with the direct route. At frame 1440 both engines reached (24, 16) on the original and stopped at (19, 16) on the edited map. The edited SHA-256 was `022bec1d6d24097d9098b9710e7818a6182025fc7c3ecd3fa3fc8d0a80e8c169`. The bundled map is unchanged.

## Cartridge and timing

The unedited workspace and [two clean CLI builds](91-forest-patrol.md#independent-replay-of-the-expanded-patrols) produced the same 32 KiB image. SHA-256 was `9eb4803220b8099763af33b1309fcbc3861c3c61f230698f41f284a52a80eee1` and the kit checksum was `e600`.

| Resource | Result |
|---|---|
| ROM | 17,391 bytes code, 15,267 assets, 16 header, 94 free |
| RAM | 759 bytes static, 94 bytes stack bound |
| Background | 210 of 448 patterns |
| Sprites | Eight slots with Light active. At most five overlap one scanline because the two patrol lanes are 16 pixels apart. |
| Timing | Longest measured quest update 51,961 of 59,736 NTSC T-states |

Physical cartridge and console playback remain unverified.
