# 147–153. Bernadete's Adventures

[Roadmap and dependencies](../roadmaps/v1.23.0.md) · [Game design](../games/bernadete/game-design.md) · [Play or edit a copy](../../romkit/examples/bernadete/README.md) · [Controller tests](../../internal/romkit/rombuild/bernadete_test.go)

The example runs from the prologue to the reunion. Milestones 147–152 have scripted evidence below. The remaining work for 153 is an unaided playtest.

## Three rescues

These results cover the [animated animals](../games/bernadete/art/README.md) and [three-hit bosses](../games/bernadete/game-design.md#bosses-and-rewards). The sections on the [first cartridge](#cartridge-and-opening) and [music](#music-and-pickup-playback) below preserve the measurements and shorter routes from earlier builds.

Tested from `710a75c4de26a8feb85004d57c4ad421ef376639816c9b473bed2ed18af8a15d` with the double jump, keeper pattern, arena platforms, heart display and damage response. Two clean copies built with Go 1.27.4 on Linux and the desktop workspace under Xvfb with `EGL_PLATFORM=x11` produced the same image.

| Measurement | With the double jump and hearts |
|---|---|
| Cartridge | 65,536 bytes, Sega mapper, kit checksum `f8cd` |
| Full SHA-256 | `1cceb14490e3a59dc952c952396116067c7fa47079d960b6744f48ac27a857c9` |
| Fixed ROM | 14,074 bytes of code, 11,266 resident asset bytes, 20 directory bytes, 7,392 free |
| Switched ROM | 3,579 and 12,500 bytes free in banks 2 and 3 |
| Static RAM and stack | 3,884 bytes of 4,096 static, 142 bytes of checked stack |
| Graphics | 256 patterns, 29 groups on a 6 × 44 sheet, five two-pose loops and up to 12 sprite slots in combat |

SMS Engine and Genesis Plus GX v1.7.4 20221128 ran the same image with the US NTSC Master System II profile, BIOS and overscan disabled in GX. The GX title frames at 100 and 200 matched across reset. After palette normalization, 196 of 353 sampled frames matched directly and 156 matched one frame later in SMS Engine. The remaining sample fell during a blank screen. Both scoring routes included one extra frame in SMS Engine for the final animation.

| Route | Same frame | One later | Different | Reunion frame | Points | Lives | Hearts |
|---|---:|---:|---:|---:|---:|---:|---:|
| Nine goals without berries | 63 | 47 | 0 | 8,144 | 4,500 | 7 | 3 |
| All 27 strawberries | 62 | 48 | 0 | 9,656 | 7,200 | 10 | 3 |
| Garden round trip, keeper retry, missed gust and sensor alarm | 71 | 61 | 1 | 9,650 | 4,500 | 6 | 1 |

On the recovery route, GX frame 2,425 was solid navy while SMS Engine showed black. Capturing every frame from 2,396 through 2,450 isolated the difference to the blank transition into Retry. GX showed navy on frames 2,420–2,429 and SMS Engine showed black one frame later. The last visible action and first visible retry panel matched with the one-frame offset. The game returned with three hearts, one fewer life and the same score. The missed gust left two hearts at 6,182. The sensor alarm at 9,462 took another heart. Turning invisible let Bernadete finish the rescue and restart at 9,752.

The `arena` controller test walked to both ends of the room. The outer edges of the player sprite reached screen pixels 8 and 255, leaving the masked first column clear. A mistimed jump to the left knocked Bernadete right despite continued left input. The `retry` test walked right into the first spike, checked the hop, counted down the three hearts and repeated on each life. The berry scored and chimed once across all three attempts.

In the direct run, Bernadete jumped onto the right platform. The keeper reached the left at GX frame 1,598, double jumped to the right by 1,654, charged back to center at 1,682 and jumped left by 1,710. After a charge right, a double jump left and a final charge right, he stopped at 1,878. The controller test compared his position with the editable sprite at both peaks of both double jumps, at each turn and on his first breath. It also checked his blink after contact. The `miss` test tried a side drop, a ground press, a low drop, an ordinary landing and a drop during the attack. The counter stayed at zero.

Holding Button 1 left Bernadete under the cage. A second press in midair reached the ledge. The `boots` test checked the input boundary and rejected an extra jump before landing. Both scoring routes used the double jump to reach the cage, grain and upper branches. Each route compared the seated pose with all four editable tiles during all nine drops. These are the sampled counter and reward frames from the all-berry route.

| Boss | Opening | Hit 1 | Hit 2 | Hit 3 | Reward panel |
|---|---|---:|---:|---:|---|
| Keeper | Stops on the right after the final charge | 2,478 | 2,946 | 3,414 | Boots at 3,452 |
| North wind | Cloud drops after sheltering | 5,831 | 6,000 | 6,169 | Rope at 6,207 |
| Sorter | Second crate clears the belt | 8,883 | 9,158 | 9,433 | Cloak at 9,471 |

The dog was free at 3,654. Feeding appeared at 6,445 before the basket reached Uncle at 6,582. The cats were safe at 7,293 and 9,619. The four animals at the reunion each changed pose after 16 frames and returned to the initial pose after 32. The opening, reward, retry, Game Over and reunion panels kept a blank footer. In standalone desktop playback under Xvfb, three separate presses of X advanced from the title to the garden and a tap of Z collected the first strawberry.

The timed port trace described under [camera and score](#camera-and-score) measured the latest display-enabled VDP data writes at 13,917, 13,919 and 14,423 T-states for the three routes respectively. The PSG replay matched all five themes and counted nine pickup cues on the direct route and 36 with all berries.

## Cartridge and opening

The first build used the local v1.23.0 branch from `58dca949a4ed4a870f9084f4154c0be2ec4c83e1f13d4e7e46fcbbaa661690cb` plus the Bernadete workspace and horizontal scroll operation. Go 1.27.4 on Linux built identical images from two independent copies. The workspace and CLI produced the same bytes. The table records that build before the [soundtrack update](#music-and-pickup-playback). The original artwork, music and pickup effect have [library snapshots](../../romkit/library/README.md). No external ROM or game assets were used.

| Measurement | Observed |
|---|---|
| Cartridge | 65,536 bytes, Sega mapper, kit checksum `9a96` |
| Full SHA-256 | `9254890083a0fe46ce75ba3888b126f038038c3859da2c88484c55dd393b02d4` |
| Fixed ROM | 9,712 bytes of code, 2,353 resident asset bytes, 20 directory bytes, 20,667 free |
| Switched ROM | 631 and 16,384 bytes free in banks 2 and 3 |
| Static RAM and stack | 3,844 bytes of 4,096 static, 104 bytes of checked stack. Leave room for caption edits. The compiler allocates two bytes per array element. |
| Graphics | 228 patterns in a 6 × 38 sheet, 22 pose groups, two palettes and three 32 × 24 backgrounds |
| Sprites | Up to 13 slots during movement, 19 during the basket descent and 24 in the reunion. Four figures share the ground line there, using eight sprites. The cats occupy the windows above. |

**147.** The title, arrival and birth, Grandpa's request and the first controllable scene appeared at frames 100, 137, 174 and 211. A separate test held Button 2 for 70 frames. Only the birth panel appeared. The next panel required a release and press. The default Genesis Plus GX reset check produced identical frames at 100 and 200.

## Camera and score

**148.** The [kit test](../../internal/romkit/rombuild/go_assets_test.go) checks every pixel of a five-pixel scroll, the two locked status rows, masked left edge and removal of the offset and flags. [The game](../../romkit/examples/bernadete/cmd/video.go) scrolls up to 464 pixels, projects the objects relative to the camera and writes ledges as columns wrap. The same spikes and fruit remained anchored in the garden on the outward and return jumps. At frame 787 the background was back at the original position and Bernadete faced left.

A separate moving comparison used the following input. Frame numbers count from reset.

```text
wait:100 2:2 wait:35 2:2 wait:35 2:2 wait:35 right:36 right:30 1:1 right:20 wait:34 right:38 right:32 1:1 right:20 wait:34 right:36 wait:6 left:36 1:1 left:20 wait:34 left:70 1:1 left:20 wait:34 left:66 wait:6
```

At 211, 447, 499 and 787 both emulators showed the same settled frame. During motion the same-numbered captures differed. Genesis Plus GX frames 277, 290, 350, 410, 417–422, 425, 532, 568 and 730 matched SMS Engine one frame later, including the airborne wrap and landing. Comparisons round RGB565 output to the four SMS channel levels. No claim of frame-exact synchronization between emulators.

An initial version calculated sprite positions during VBlank and ran past the write window with uncollected berries. Moving projection ahead of the wait and clearing pending status after long map transfers fixed the observed overrun. A disposable Z80 port trace replayed the three routes below using 59,736 T-states per raster and a pending status at line 193. The latest display-enabled VDP data writes were 13,473, 13,761 and 13,762 T-states after that boundary, respectively, within the nominal 15,732. The trace excluded startup and transfers with display disabled. These are instruction-level measurements.

**149.** In the direct run, the key brought the score from 500 to 1,000 and lives from three to four. With all berries, the dog rescue moved the score from 1,900 to 2,400 and lives from four to five. The retry test jumped at the same berry on three attempts. Only the first jump scored and played the chime. The count fell to zero, Game Over appeared and a fresh press restored zero points and three lives.

## First rescue replays

SMS Engine and Genesis Plus GX v1.7.4 20221128 ran the same image with the US NTSC Master System II profile, BIOS and overscan disabled in GX. All 175 selected checkpoints matched after palette normalization. They are sampled frames, distinct from the moving comparison above.

| Route | Checkpoints | Reunion frame | Score | Lives |
|---|---:|---:|---:|---:|
| Nine goals without berries | 54 | 5,899 | 4,500 | 7 |
| All 27 strawberries | 54 | 7,411 | 7,200 | 10 |
| Return through the garden and lose three lives | 67 | 8,084 | 4,500 | 4 |

- **150.** In the all-berry run the keeper blocked progress at 2,041. Jumping over him awarded boots at 2,174. The ordinary jump peaks at 40 pixels. The boots reach 84 and cleared the 64-pixel cage ledge at 2,332. At 2,430 the dog was out and bandaged. In the recovery run, staying still lost a life at 2,235. The keeper returned at 2,648.
- **151.** The all-berry run reached the low branch at 3,767 and the north wind at 4,456. Running left earned the rope at 4,566. Feeding appeared at 4,836 before the basket reached Uncle at 4,973. The warehouse climb worked at 5,630. In the recovery run, missing shelter cost a life at 4,681. On retry the rope was awarded at 5,204.
- **152.** The first cat was safe at 5,684 in the all-berry run. The second was located at 6,395. Stopping the sorter after both crates earned the cloak at 7,220. Bernadete became invisible at 7,294 and saved the second cat at 7,374. In the recovery run, crossing while visible raised the alarm at 7,458. The retry kept the first cat and cloak. Both cats appeared at the reunion. A fresh game showed the title at 8,186.

## Music and pickup playback

Two clean copies of `471439ed1677fa4b0885d86496a0afc5c9e81fd630b70c27cd2050dac870e1e4` with the [five themes](../../romkit/examples/bernadete/README.md#listen-to-the-soundtrack), mixer calls and panel timing changes produced identical images with Go 1.27.4 on Linux.

| Measurement | With music |
|---|---|
| Cartridge | 65,536 bytes, Sega mapper, kit checksum `8059` |
| Full SHA-256 | `bb34bf80e161a1f02d6849b93e26780486cb273d9db9d8922be6de9388195f83` |
| Fixed ROM | 10,450 bytes of code, 11,266 resident asset bytes, 20 directory bytes, 11,016 free |
| Switched ROM | 615 and 16,384 bytes free in banks 2 and 3 |
| Static RAM and stack | 3,860 bytes of 4,096 static, 104 bytes of checked stack |

The [controller test](../../internal/romkit/rombuild/bernadete_test.go) checked opening audio and silence at Game Over in SMS Engine. A separate Z80 bus replay of the same inputs supplied a ready VBlank on each wait and compared the PSG writes with the project steps. It followed the melody, bass and percussion through all three boss changes and the reunion. The harmony returned in time after each five-frame chime. There were nine chimes on the direct route, 36 with all berries and one across the three retry jumps.

With music enabled, the first version of the scene redraw delayed the sorter landing. Rebuilding the hidden columns before the hint restored the timing. SMS Engine and Genesis Plus GX matched at all 175 checkpoints in the three routes above with the same settings, scores and lives. The timed port trace measured the latest display-enabled VDP data writes at 13,767, 13,768 and 13,766 T-states after the boundary. GX produced identical title images at frames 100 and 200 on `wait:100 reset:100`. The 44.1 kHz capture repeated the opening phrase after reset.

Standalone `smsengine rom play` ran under Xvfb with `EGL_PLATFORM=x11` and `MASTERSYSTEM_DIAGNOSTICS=1`. After three presses of X, walking right and jumping under the first berry raised the score to 100. A process-local ALSA file capture contained the opening tune and the chime over the music. At update 420 the player reported 308,362 generated samples and 1,174,720 consumed bytes. This checks desktop output up to the capture device. Physical speakers and console hardware remain untested.

## Reproduce the two scoring routes

Run the [example build](../../romkit/examples/bernadete/README.md#build-without-a-display) first. The full Go test logs a controller script for each score. The commands below use the [local independent core](../contributor-setup.md#install-genesis-plus-gx-for-rom-validation) to capture the title, a seated drop, a hit and the reunion on each route and replay them with SMS Engine.

```sh
work=$(mktemp -d)
cp romkit/build/bernadete.sms "$work/game.sms"
go test -count=1 -v ./internal/romkit/rombuild -run '^TestBernadete$' > "$work/routes.log"
check=.agents/skills/validate-rom/scripts/check.py
direct=$(sed -n 's/^.*score 4500, route //p' "$work/routes.log")
berries=$(sed -n 's/^.*score 7200, route //p' "$work/routes.log")
python3 "$check" --banked --expect-kib 64 "$work/game.sms" --out "$work/direct" --route "$direct" --capture 100 1878 1962 1974 3023 8144
python3 "$check" --banked --expect-kib 64 "$work/game.sms" --out "$work/berries" --route "$berries" --capture 100 2382 2466 2478 9656
SMS_REPLAY_DIR="$work" go test -count=1 -v ./internal/romkit/rombuild -run '^TestReplayGXRoute$'
```

For the recovery route, start with the garden round trip above and repeat the outward path. Follow the direct route with the following changes.

- At the keeper panel, use `2:2 wait:410 2:2 wait:35` to lose a life and dismiss Retry. Repeat the yard up to the keeper and resume the direct route.
- At the wind panel, replace `2:2 wait:8 left:28 wait:45 right:32` with `2:2 wait:107 right:19` to take a hit and approach the lowered cloud.
- After dismissing the cloak reward, replace `2:2 wait:35 right:31` with `right:12 wait:40 2:2 wait:35 2:2 wait:35 right:34`. This raises the alarm, dismisses the message, uses the cloak and walks to the cat. After the reunion, use `2:2 wait:100` to restart.

## Workspace and playtest

**153.** Before the soundtrack update, in an isolated Xvfb session with `EGL_PLATFORM=x11`, the 1160 × 820 workspace opened the project, built the CLI image and displayed the opening. Standalone playback reached a jump beside the first strawberry. A copy saved a pencil change in pattern 150, pixel (3, 3), from palette index 11 to 1. After reopening and rebuilding, the sky showed repeated white dots. The workspace and CLI agreed on the edited SHA-256, `1cff32cd9b7e5b00e06e0e9e1d6568cb028a167cbf4f5e8843b39c9740ef9f69`. In another copy, moving the first thorn from 176 to 192 shifted the same eight-pixel image 16 pixels right.

The full ROM builder and compiler suite passed, including the maintained workspace, declaration, library snapshot and Grimoires checks. The CLI, playback, interaction, project storage, history and ROM kit dependency checks passed. Both executables built, the example type-checked with the `smsrom` tag and `go vet ./...` passed.

The scripted runs do not measure first-time comprehension. Observe a new player without giving them the rescue guide. Record where they jump, when they notice each reward, whether they try the rope at the hook and whether they can finish without a hint. Report any assistance and replay revised prompts separately.
