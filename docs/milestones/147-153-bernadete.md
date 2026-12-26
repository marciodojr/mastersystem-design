# 147–153. Bernadete's Adventures

[Roadmap and dependencies](../roadmaps/v1.23.0.md) · [Game design](../games/bernadete/game-design.md) · [Play or edit a copy](../../romkit/examples/bernadete/README.md) · [Controller tests](../../internal/romkit/rombuild/bernadete_test.go)

The example runs from the prologue to the reunion. Milestones 147–152 have scripted evidence below. The remaining work for 153 is an unaided playtest.

## Three rescues

These results cover the [animated animals](../games/bernadete/art/README.md) and [three-hit bosses](../games/bernadete/game-design.md#bosses-and-rewards). The sections on the [first cartridge](#cartridge-and-opening) and [music](#music-and-pickup-playback) below preserve the measurements and shorter routes from earlier builds.

Tested from `690c35bf77f461dd82412af2ac7bcad382ccc498df431ac550e97e74cdb5df78` with the seated drop, revised controls, boss collision checks and new sprite patterns. Two clean copies built with Go 1.27.4 on Linux and the desktop workspace under Xvfb with `EGL_PLATFORM=x11` produced the same image.

| Measurement | With the seated drop |
|---|---|
| Cartridge | 65,536 bytes, Sega mapper, kit checksum `4d86` |
| Full SHA-256 | `9eac67dcdf59a5fb16971bd162e9a907e4988f0da6b7e6b140aada9e8a04fd29` |
| Fixed ROM | 12,434 bytes of code, 11,266 resident asset bytes, 20 directory bytes, 9,032 free |
| Switched ROM | 3,579 and 12,514 bytes free in banks 2 and 3 |
| Static RAM and stack | 3,870 bytes of 4,096 static, 136 bytes of checked stack |
| Graphics | 256 patterns, 29 groups on a 6 × 44 sheet, five two-pose loops and up to 12 sprite slots in combat |

SMS Engine and Genesis Plus GX v1.7.4 20221128 ran the same image with the US NTSC Master System II profile, BIOS and overscan disabled in GX. The GX title captures at 100 and 200 matched across reset. Of 259 gameplay checkpoints, 192 matched at the same frame and 67 matched one frame later in SMS Engine after palette normalization. The latter include seated drops, branch landings, moving sparks and the reunion. For the two scoring routes we waited one extra frame in SMS Engine to compare the final animation.

| Route | Same frame | One later | Reunion frame | Score | Lives |
|---|---:|---:|---:|---:|---:|
| Nine goals without berries | 59 | 23 | 7,431 | 4,500 | 7 |
| All 27 strawberries | 60 | 22 | 8,943 | 7,200 | 10 |
| Garden round trip, two boss losses and sensor alarm | 73 | 22 | 9,616 | 4,500 | 4 |

The controller test checked for a blank footer on the opening, reward, retry, Game Over and reunion panels. In standalone desktop playback under Xvfb, three separate presses of X advanced from the title to the garden and a tap of Z collected the first strawberry.

The `boots` test and a separate GX replay followed the direct route to frame 2,277 under the cage. A tap returned Bernadete to the ground by 2,333. Holding for 23 ticks, releasing for one and pressing again in midair left her below the ledge at 2,434. A continuous 24-tick hold starting after frame 2,471 put her on the ledge by 2,527. Button 2 then freed the dog. The same hold worked on the two orchard branches in both scoring routes.

Both scoring routes compared every opaque pixel of the seated pose with the four editable patterns during all nine drops. The tests checked the counter before the jump, during descent and after contact. In the all-berry run the on-screen counter advanced at the following sampled frames. The score and lives stayed fixed through each fight.

| Boss | Opening | Hit 1 | Hit 2 | Hit 3 | Reward panel |
|---|---|---:|---:|---:|---|
| Keeper | Charge ends on the left | 2,239 | 2,423 | 2,607 | Boots at 2,645 |
| North wind | Cloud drops after sheltering | 5,118 | 5,287 | 5,456 | Rope at 5,494 |
| Sorter | Second crate clears the belt | 8,170 | 8,445 | 8,720 | Cloak at 8,758 |

The dog was free at 2,941. Feeding appeared at 5,732 before the basket reached Uncle at 5,869. The cats were safe at 6,580 and 8,906. On the recovery route, the keeper and wind returned after a lost life. The alarm at 8,990 left the cloak available on retry at 9,440. The game returned to the title at 9,718.

The `miss` controller test dropped beside the keeper, pressed Button 2 on the ground, dropped from below his head and jumped without attacking. After the opening expired, it dropped over the moving keeper and held Button 2 into the next opening. The counter stayed at zero. A seated drop onto the resting keeper counted once, even with another press during the bounce. Missing the next dodge led to Retry. In both scoring runs the test compared four 16 × 16 crops of the reunion. Each changed after 16 frames and returned to its initial image after 32. The desktop Sprites editor opened **Seated drop** as a 16 × 16 sprite with four patterns.

In the all-berry replay, Bernadete's blond hair appeared in the cradle at frame 137 and in Grandpa's introduction at 174. The German Shepherd's ears and muzzle were visible behind the bars at 2,843. The hen had brown feathers at feeding and in the rescue panel. At 8,943 both white kittens appeared in the windows, with a black flank patch on the left kitten and an orange patch on the right.

An earlier build sampled Right after processing the attack button. On the recovery route the read crossed a frame boundary, shifting Bernadete by two pixels in the wind fight. Sampling both directions alongside the buttons fixed the difference at frame 5,893 and the seven later affected checkpoints.

The timed port trace described under [camera and score](#camera-and-score) measured the latest display-enabled VDP data writes at 13,527, 13,531 and 13,529 T-states for the three routes respectively. The PSG replay matched all five themes and counted nine pickup cues on the direct route and 36 with all berries.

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
python3 "$check" --banked --expect-kib 64 "$work/game.sms" --out "$work/direct" --route "$direct" --capture 100 1723 1735 7431
python3 "$check" --banked --expect-kib 64 "$work/game.sms" --out "$work/berries" --route "$berries" --capture 100 2227 2239 8943
SMS_REPLAY_DIR="$work" go test -count=1 -v ./internal/romkit/rombuild -run '^TestReplayGXRoute$'
```

For the recovery route, start with the garden round trip above and repeat the outward path. Follow the direct route, waiting 120 frames after dismissing each of the first two boss introductions. Dismiss Retry and repeat that phase up to the boss. After earning the cloak, walk into the beam before using it, dismiss both messages, then repeat the floor and use the cloak. The sorter stays off.

## Workspace and playtest

**153.** Before the soundtrack update, in an isolated Xvfb session with `EGL_PLATFORM=x11`, the 1160 × 820 workspace opened the project, built the CLI image and displayed the opening. Standalone playback reached a jump beside the first strawberry. A copy saved a pencil change in pattern 150, pixel (3, 3), from palette index 11 to 1. After reopening and rebuilding, the sky showed repeated white dots. The workspace and CLI agreed on the edited SHA-256, `1cff32cd9b7e5b00e06e0e9e1d6568cb028a167cbf4f5e8843b39c9740ef9f69`. In another copy, moving the first thorn from 176 to 192 shifted the same eight-pixel image 16 pixels right.

The full ROM builder and compiler suite passed, including the maintained workspace, declaration, library snapshot and Grimoires checks. The CLI, playback, interaction, project storage, history and ROM kit dependency checks passed. Both executables built, the example type-checked with the `smsrom` tag and `go vet ./...` passed.

The scripted runs do not measure first-time comprehension. Observe a new player without giving them the rescue guide. Record where they jump, when they notice each reward, whether they try the rope at the hook and whether they can finish without a hint. Report any assistance and replay revised prompts separately.
