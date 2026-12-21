# 130. Reveal the mural with Wind

[Roadmap](../roadmaps/v1.20.0.md#130-reveal-the-mural-with-wind) · [How to play](../../romkit/examples/grimoires/README.md#draw-back-the-curtain) · [Wind page](126-wind-page.md) · [Rescue](129-drive-out-the-demon.md)

![The green gust lifts the gold hem. The curtain opens from the center to reveal the child and the keeper leaving Velis.](../images/grimoires-wind-mural.gif)

The lady can be saved before the traveler learns Wind. She steps aside, the stair unlocks and the hem keeps stirring. Return with the page and cast Wind from the head of the carpet. At 256 × 192 the child’s turquoise scarf, the keeper’s white beard, their joined hands and the gold letters of VELIS are visible together. There is no timer or text over the picture.

## Opening the curtain

The [game](../../romkit/examples/grimoires/cmd/main.go) accepts a fresh cast on row 13, columns 14–16, facing any direction. The player can stand still at the end of the aisle without lining up with a single pixel. The hem lifts for eight updates. Over the next 88 updates the two halves part from the center. The bottom moves first and the top follows three sweeps later. Control returns after 96 updates, about 1.6 seconds.

The [curtain](../games/grimoires/art/environments/curtain/README.md) still occupies the scenery layer. The [painting](../games/grimoires/art/environments/velis-mural/README.md) is the original background. The new [base map export](../rom-development/20-go-rom-contract.md) gives the game access to both views of the same room. Each step restores at most two cells with the original palette and flip bits. On a return visit, the game stages the uncovered map and restores the four corners of the heart display from the scenery.

The lady uses video slots 124–127. The lit gate letters in those slots are always read from the cartridge. The battle borrows 213–244 from the hidden painting. As the demon flees the game restores 214–244 one pattern per update, then 213 as the demon disappears. This keeps the rescued lady and the whole painting visible together.

## Replay the reveal

Build the game as in the [battle replay](129-drive-out-the-demon.md#replay-the-battle). Use the same setup and variable definitions through `windDoor=`, skipping its `replayJourney` calls. Keep the pauses between pages. From the repository root in the same shell, run the following.

```sh
climb='up:52 wait:10'
descend='down:52 wait:10 down:24 wait:28'
light="$win $climb $cast $descend"
fetch="down:84 wait:10 right:132 wait:10 up:44 wait:10 $learn"
home='left:8 wait:6 down:48 wait:6 left:136 wait:6 up:88 wait:6 up:24 wait:28'
again="$light $fetch $home"
ready="$again $turn $cast up:44 wait:10 2:44 up:8 wait:8"
open="$ready 2:8 wait:148"
visit="$open $descend up:24 wait:56"
fallen="$visit down:24 wait:28 down:84 wait:10 right:68 wait:480 right:52 wait:10 up:84 wait:10 up:24 wait:36"
fresh="$fallen reset:100 ${start#wait:100 }"
replayJourney mural "$fresh" 2106 2643 4314 4377 4522 4602 4690 4766 4800 5050 5160 5270 5460 5616 5660 5764 $(seq 5776 5964) 6020 6050 6100 6144 6364 6650 6840 7056 7156 9200 9626
replayJourney combat "$windDoor $talk wait:10 up:52 wait:10 2:8 wait:120" 3050 3335 3407 3423 3510 3625
replayJourney retry "$retry" 2910 4772 4892 5026
replayJourney cross 'wait:100 up:32 wait:6 right:128 wait:6 right:24 wait:28 left:24 wait:28' 272 273 274 275 276 324 376 476
SMS_REPLAY_DIR="$work" go test -count=1 -v ./internal/romkit/rombuild -run '^TestReplayGXRoute$'
go test -count=1 -v ./internal/romkit/rombuild -run '^TestGrimoires'
```

SMS Engine and Genesis Plus GX v1.7.4 20221128 ran the same 64 KiB cartridge. GX used Master System II, NTSC-U, BIOS off and overscan off.

| Frames | Observed in both emulators |
|---|---|
| 2106, 2643, 4377, 4602 | Entered without Wind. The curtain stayed closed during the strike, at the rescue and on reentry. |
| 4690, 5660, 5764 | Light at the front, Wind at the stairs and Wind one row short left the mural hidden. |
| 5797–5894 | A fresh Wind cast moved the hem. The first two cells appeared at frame 5806 in GX and 5807 in SMS Engine. All 128 cells matched the project at 5893 and 5894 respectively. |
| 6144, 7056 | After leaving and after losing a life on the bridge the painting remained open and the lady stayed safe. |
| 9200 | After reset the lady greeted the traveler again in front of the closed curtain. |
| Other routes | Wind on the carpet during combat left the cloth intact at 3423. The retry succeeded after a lost life. The forest crossing, return and reset worked. |

The [controller test](../../internal/romkit/rombuild/grimoires_wind_test.go) also holds X across the winning hit and conversation, then walks into range with X held on the return visit. It checks the center and outer folds during the opening and compares all 8,192 pixels before and after the reveal.

At equal frame numbers, 112 of 238 complete screens matched after conversion to Master System colors. The emulators differed during transfers, motion and ambient animation. Comparing just the 128 × 64 wall at GX frames 5776–5963 and SMS Engine frames 5777–5964 gave 188 matching pairs. The GIF samples every third SMS Engine frame and holds the last frame.

## Cartridge and timing

Two clean builds from `f6aeebdc` plus the milestone 130 changes produced identical 65,536-byte images. The kit checksum was `6908` and SHA-256 was `12ed5d7acff9958a73888e31d0c73c93b55e5bc906dd4eaad44a2268142ba2fb`.

| Resource | Measurement |
|---|---|
| Fixed area | 24,679 B code, 5,664 B resident assets, 30 B directory, 2,379 B free |
| Switched banks | 1,517 B and 10,172 B free |
| Static RAM and stack bound | 2,670 B and 136 B |
| Patterns | 399 editable and 17 generated, 32 slots free |

The previous cartridge had 298 fixed bytes free. The [compiler](../../internal/romkit/rombuild/gocompile/statements.go) now branches directly on comparison flags in conditions. The [compiler test](../../internal/romkit/rombuild/go_integration_test.go) checks unsigned comparisons, boolean values and short-circuit calls. The [room tests](../../internal/romkit/rombuild/rooms_test.go) check palette, priority, rotation and stable existing exports.

Across eight controller sequences and 16 starting offsets, the longest sampled update was 53,163 of 59,736 T-states. The latest sampled video write outside transfers was at 17,942 T-states, within the 20,381 regression bound and beyond [nominal VBlank](98-return-journey.md#limits). Physical hardware and first-time player testing remain open.
