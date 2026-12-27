# 147–153. Bernadete's Adventures

[Roadmap and dependencies](../roadmaps/v1.23.0.md) · [Game design](../games/bernadete/game-design.md) · [Play or edit a copy](../../romkit/examples/bernadete/README.md) · [Controller tests](../../internal/romkit/rombuild/bernadete_test.go)

The example runs from the prologue to the reunion. Milestones 147–152 have scripted evidence below. The remaining work for 153 is an unaided playtest.

## Dot’s trip to the vet

Aunt meets Bernadete at the pharmacy after the second kitten’s rescue. The [fourth chapter](../games/bernadete/game-design.md#twelve-phases) adds three editable maps. Dot has [two walking poses](../games/bernadete/art/README.md#dots-rescue). On the road she jumps alongside Bernadete. The clinic fight stays on the same map through the tick’s fall, the collar pickup and the rescue.

### Walking tick and Dot’s markings

The [new poses](../games/bernadete/art/README.md#dots-rescue) give Dot a mostly black coat with a white blaze, muzzle, chest, paws and tail tip. The tick crosses the hill between volleys, alternating its outer feet. The [controller tests](../../internal/romkit/rombuild/bernadete_test.go) check all five shot positions from both sides, the moving shell and feet, the three openings and the rescue. A seated drop still counts only while the tick is exhausted.

The [16 × 16 sprite operation](../rom-development/20-go-rom-contract.md) updates each pose in two transfers. Its [bounds tests](../../internal/romkit/rombuild/go_assets_test.go) cover the last valid slots, the lower right tile, coordinate overflow and pattern overflow. In port traces, the latest name or sprite table writes on the two scoring routes were 15,539 and 15,522 T-states into the 15,732 T-state blank. A separate double jump into the rising diagonal at frame 18,181 took one heart at a height of 79 pixels.

With the walking tick changes on `bb06a5c9`, two Go 1.27.4 CLI builds and the Linux Xvfb editor build with `EGL_PLATFORM=x11` produced the same 262,144 bytes. SHA-256 is `8cd16e82ba1d302eb739982daab3e8a47b44237f0f55df5d58a7afdf0da18560` and the kit checksum is `a449`. Code uses 31,811 bytes, resident assets 816 and the directory 45, leaving 80 fixed bytes free. RAM use is 5,178 bytes with a 176-byte stack estimate. All twelve SMS Engine controller replays passed.

Genesis Plus GX v1.7.4 20221128 ran the [same routes](#reproduce-the-two-scoring-routes) as a US NTSC Master System II with BIOS and overscan disabled. Title frames 100 and 200 matched across reset. After rounding each RGB channel to the nearest Master System level, 33 of 79 captures matched the same SMS Engine frame. The remaining 46 matched one frame later in SMS Engine. Physical hardware remains untested.

| Replay | Observed frames | Result |
|---|---|---|
| Direct | Dot at 17,102. Five-way shots at 18,018, 18,160 and 18,300. Crossings at 18,094 and 18,227. Exhausted tick at 18,347. Hit counters at 18,429, 18,909 and 19,389. | Collar at 19,506, rescue at 20,076 and five animals with 6,000 points at 20,152 |
| All 36 berries | Clinic at 19,407, first volley at 20,127 and third hit at 21,498. | 9,600 points, twelve lives and two hearts at 22,261 |
| Clinic retry | Low shot at 18,031, contact at 18,111 and last heart gone by 18,183. Restart prompt at 18,358. | Button 1 returned to the clinic with three hearts, seven lives and 5,500 points at 18,420 |

### Earlier stationary tick

With the chapter and compiler changes on `b9a9923f`, two Go 1.27.4 CLI builds and Build & Play under Linux Xvfb with `EGL_PLATFORM=x11` produced the same 262,144 bytes. SHA-256 is `8c3d511c3f1de67e95df88d7605d34488b573e13f5ddb6b98d34d054d05bd1c7` and the kit checksum is `27af`. Code uses 31,875 bytes, resident assets 816 and the bank directory 45. That leaves **16 fixed bytes**. The three occupied asset banks have 632, 541 and 7,723 bytes free. Eleven more banks are available. RAM use is 5,170 bytes with a 188-byte stack estimate. The sheet contains 447 patterns, leaving one slot for the initial blank tile when imported into a new project.

The [compiler tests](../../internal/romkit/rombuild/gocompile/compiler_test.go) exercise indexed stores, byte wraparound, unsigned comparisons and immediate arithmetic on the emulated Z80. Captions store a length and the visible characters. The game centers them at draw time. All twelve [controller tests](../../internal/romkit/rombuild/bernadete_test.go) passed. The two scoring routes each played twelve boss hit sounds and eight discovery fanfares. The direct route played ten chimes and the all-berry route played 46.

Genesis Plus GX v1.7.4 20221128 used US NTSC Master System II settings with BIOS and overscan disabled. Title frames 100 and 200 matched across reset. The [replay commands](#reproduce-the-two-scoring-routes) exercise collection, combat, recovery and the reunion.

| Route | Observations | Result |
|---|---|---|
| Direct | Aunt at 15,863, pill counter at 3/3 by 16,560, Dot bounding at 17,102, clinic sign at 17,413. The tick fires four low balls and one high ball in each volley at 18,038, 18,119 and 18,200. It shrinks at 18,240. The counter shows successive hits at 18,329, 18,681 and 19,033. The collar floats at 19,150 and the rescue dialogue appears at 19,720. | Five animals, 6,000 points and nine lives at 19,796 |
| All 36 berries | The pharmacy follows the second cat. Dot joins at 18,612 and the clinic opens at 19,407. A hit at the warehouse sensor carries over. | 9,600 points, twelve lives and two hearts at 21,905 |
| Clinic retry | Standing still for three volleys costs three hearts. The retry prompt appears by 18,358. A fresh Button 1 press restarts the clinic at 18,420. | 5,500 points, seven lives and three hearts |

On the two scoring routes the latest name or sprite table writes were 15,529 and 15,542 T-states into the 15,732 T-state blank. After rounding each RGB channel to the nearest Master System level, 31 of 62 Genesis Plus GX captures matched SMS Engine at the same frame and the other 31 matched one frame later in SMS Engine. This covers 38 direct, 18 all-berry and six clinic retry samples. Physical console timing and speakers remain untested.

## Three rescues

These earlier builds ended at the warehouse. The results cover the [animated animals](../games/bernadete/art/README.md) and [three-hit bosses](../games/bernadete/game-design.md#bosses-and-rewards). The sections on the [first cartridge](#cartridge-and-opening) and [music](#music-and-pickup-playback) below preserve the measurements and shorter routes from earlier builds.

### Sorting floor rescue

After the third hit the sorter falls through the floor. The [folded cloak](../games/bernadete/art/README.md#invisibility-cloak) floats over the hill until Bernadete walks into it. The game shows the pickup and the second cat's thank-you in the warehouse. The [controller tests](../../internal/romkit/rombuild/bernadete_test.go) check the beam, the cat behind it, both cat poses and the warehouse windows. Holding Button 2 through the fanfare leaves the sensor active. Holding it through the rescue leaves the dialogue open.

With these changes on `b20a367f`, two Go 1.27.4 CLI builds and the editor build under Linux Xvfb with `EGL_PLATFORM=x11` produced the same 262,144 bytes. SHA-256 is `2388d1a73aa4ef073d9b945783e67751ea8eaed12a402834e3b76a8564ceb650` and the kit checksum is `8f8c`. All 12 SMS Engine routes passed. Both scoring routes played six discovery fanfares and nine boss hit sounds.

Genesis Plus GX v1.7.4 20221128 used US NTSC Master System II settings with BIOS and overscan disabled. Title frames 100 and 200 matched across reset. On the [direct route](#reproduce-the-two-scoring-routes), the display stayed enabled from the third hit on frame 15,019 through frame 15,810. The reunion transition began after a fresh press.

| Replay | Observed frames | Reunion | Latest name or sprite write in the 15,732 T-state blank |
|---|---|---|---:|
| Direct | Sorter falling at 15,088, cloak at 15,109, pickup at 15,322, cat beyond the beam at 15,640, rescue at 15,762 | 4,500 points at 15,846 | 15,235 |
| All berries | Two hearts after touching the beam at 17,204, cloak active at 17,285, rescue at 17,388 | 7,200 points at 17,451 | 15,250 |
| Sensor retry | Restart prompt at 17,520, three hearts at 17,570, sensor without a rematch at 18,186, rescue at 18,328 | 7,200 points at 18,401 | 15,250 |

After rounding GX colors to SMS palette levels, 147 of the 340 SMS Engine captures matched GX at the same frame and 181 matched the preceding GX frame. These include all 33 captures of the sorter ending and sensor retry. In the remaining 12 samples during earlier map changes, SMS Engine showed black and GX showed dark blue. Physical hardware remains untested.

### Cage Keeper artwork

The [masked burglar](../games/bernadete/art/README.md#keeper-walk) replaces the previous keeper in the example and shared Tile Set. Compared with `93695cbf83a199bf2323fffea183b8b5767f36c402be818564837b7f631881c7`, all 174 changed cartridge bytes fall in patterns 44–47 and 75–76. Two clean Go 1.27.4 CLI builds produced the same 262,144-byte image with checksum `28ec` and SHA-256 `ba56bdf5952c73cd81fd8b203269cc8e05f1fc03b00edc6054cdfd40dc6d90c0`.

The `arena`, `miss` and `boots` tests passed in SMS Engine. Using the first 5,565 frames of the [direct route](#reproduce-the-two-scoring-routes) with the [jump camera settings](#jump-camera), Genesis Plus GX showed both walk poses, the dialogue, the charges, the opening and the fall. After palette normalization, 72 of 256 sampled frames matched SMS Engine directly and 184 matched one frame later. The title matched across reset.

### Jump camera

The [camera](../../romkit/examples/bernadete/cmd/camera.go) stays level for ordinary jumps, low double jumps and recoil. It measures height above the original takeoff point and follows only the second ascent. At 56, 64 and 72 pixels, the view rises by two pixels. It returns at 68, 60 and 52 pixels, or earlier near a high landing. The [renderer](../../romkit/examples/bernadete/cmd/video.go) moves the scene and sprites together while keeping the status rows fixed.

The [Go ROM kit](../rom-development/20-go-rom-contract.md) builds intermediate positions for the two fixed status rows. The game uses patterns 292–447 and borrows 36 slots from offscreen art. The extra four-pixel position uses 96 more slots selected per area. Two blanked frames restore those graphics when changing phases. The [kit test](../../internal/romkit/rombuild/go_assets_test.go) checks both cache layouts and changes to status cells during a pan.

#### Rounded jump peak

The [player movement code](../../romkit/examples/bernadete/cmd/main.go) moves one pixel of ascent from frame 16 to frame 13 and mirrors the change on descent. The single jump reaches 40 pixels on frames 15–17 and returns to level ground on frame 32. Recoil, seated drops, bounces and boss movement keep their previous timing. The camera still follows only high double jumps.

With these changes on `36e8b8a9f569f693d10d0eeaec7304405451bfbd3c7c92897cf4e167c1063cd8`, two Go 1.27.4 CLI builds and the desktop editor under Linux Xvfb with `EGL_PLATFORM=x11` produced identical 262,144-byte cartridges. SHA-256 is `44dd98c61f07a6ea0f5e32e6582adf174da7a9c1ba79ff5f4093a40b232fd7dc` and the kit checksum is `e228`. The linker reported 31,225 code bytes, 810 resident asset bytes, a 30-byte directory, 687 fixed bytes free, 5,212 static RAM bytes and a 188-byte stack budget.

The `camera` test checks every frame of a tap and a held jump against the same path. In the [stationary jump](#repeat-the-stationary-jump), Genesis Plus GX v1.7.4 20221128 showed the peak on frames 318–320 and the landing on frame 335. The same poses appeared one frame later in SMS Engine. The garden and status rows stayed fixed. GX used US NTSC Master System II settings with BIOS and overscan disabled. The title matched across reset. Physical hardware remains untested.

All 12 [game replays](../../internal/romkit/rombuild/bernadete_test.go) passed. The cage jump reached 80 pixels above takeoff with a six-pixel camera lift. Both [scoring routes](#reproduce-the-two-scoring-routes) finished on the same frames as before, at 4,500 points on frame 15,242 and 7,200 on frame 16,754. The latest display-enabled name and sprite table writes on the direct, all-berry and roof retry routes were 15,237, 15,230 and 15,237 T-states into the 15,732-T-state blanking interval.

#### High double jumps

With the camera changes on `16f719ec0fddda31bdcc2695257ca80d74d403e76c96a6654f93091467e31e40`, two clean Go 1.27.4 CLI builds and the desktop editor under Linux Xvfb with `EGL_PLATFORM=x11` produced identical 262,144-byte images. SHA-256 is `ae83c3f81ad9983e37ab86e61f48c17d9f06c7e28c984eb8b2f84f7f1986ee74` and the kit checksum is `2286`. The linker reported 31,100 code bytes, 810 resident asset bytes, a 30-byte directory, 812 fixed bytes free, 5,210 static RAM bytes and a 188-byte stack budget.

All 12 [game replays](../../internal/romkit/rombuild/bernadete_test.go) passed. The [garden jump](#repeat-the-stationary-jump) left the skyline, spikes and status rows in place through takeoff, the 40-pixel crest and landing. In `boots`, pressing again 30 frames after takeoff produced a 48-pixel jump with no camera movement. Pressing again after 12 frames cleared the cage ledge. The scenery moved through 0, 2, 4, 6, 4, 2 and 0 pixels. The two status rows stayed fixed.

Genesis Plus GX v1.7.4 20221128 used US NTSC Master System II settings with BIOS and overscan disabled. The title matched across reset. The skyline stayed level on frames 302–342. On the [direct route](#reproduce-the-two-scoring-routes), capture frames 5,400–5,457 to see the camera lift at 5,422, 5,425 and 5,428 and settle at 5,442. Check frames 12,376–12,434 for the wide roof jump and 12,655 for the chimney. The direct and all-berry routes finished on frames 15,242 and 16,754 at 4,500 and 7,200 points. The latest display-enabled writes to the name and sprite tables were 15,233, 15,239 and 15,233 T-states into the 15,732-T-state blanking interval on the direct, all-berry and roof retry routes.

Of 309 palette-normalized samples, 126 matched SMS Engine directly and 169 matched one frame later. The other 14 were the same blank phase transitions as in the previous build. GX showed dark blue and SMS Engine showed black at the aligned transitions. Physical hardware remains untested.

#### Previous two-pixel camera

With the changes on `8a3e51bd6f60eb1e271ce2c071956afe5fbed6ae4ee7167a1395e9ad56ccfbfd`, two clean Go 1.27.4 CLI builds and Build & Play under Linux Xvfb with `EGL_PLATFORM=x11` produced identical 262,144-byte cartridges. The linker reported 31,140 code bytes, 810 resident asset bytes, a 30-byte directory, 772 fixed bytes free, 5,208 static RAM bytes including the 1,120-byte cache and a 188-byte stack budget. The kit checksum is `3734` and SHA-256 is `9e28b38027e8aa0eec8b4233d307d2d42437b9bbde85cf178c983eeb3cbcea39`.

The [stationary jump](#repeat-the-stationary-jump) at frames 302–342 moved the skyline from 0 to 16 pixels and back in eight equal steps each way. The top 16 scanlines stayed identical throughout in SMS Engine and Genesis Plus GX. On the [direct route](#reproduce-the-two-scoring-routes), inspect frames 12,376–12,434 for the wide jump and 12,526–12,552 for the first chimney plank. The camera returned to zero by the roof landing. The latest display-enabled writes to the name and sprite tables on the direct, all-berry and roof retry routes were 15,234, 15,231 and 15,234 T-states into the 15,732-T-state blanking interval. Pattern preparation runs outside that interval.

All 12 game replays passed. The direct and all-berry routes reached the reunion on frames 15,242 and 16,754 at 4,500 and 7,200 points. Genesis Plus GX v1.7.4 20221128 used US NTSC Master System II settings with BIOS and overscan disabled. The title matched across reset. Of 309 palette-normalized samples, 128 matched SMS Engine directly and 167 one frame later. The 14 differences were blank frames during phase changes. GX showed dark blue and SMS Engine showed black at frames 7,197–7,202 and 12,095 on the direct route and 8,037–8,042 and 13,271 on the all-berry route. Physical hardware remains untested.

#### Repeat the stationary jump

Build the [example](../../romkit/examples/bernadete/README.md) and run the following from the repository root.

```sh
go test -count=1 ./internal/romkit/rombuild -run '^Test(GoPanHeader|Bernadete)$/^(camera|boots|compact|two-pixel)$'
work=$(mktemp -d)
python3 .agents/skills/validate-rom/scripts/check.py --banked --expect-kib 256 \
  romkit/build/bernadete.sms --out "$work/jump" \
  --route 'wait:100 2:2 wait:35 2:48 wait:6 2:2 wait:7 right:20 1:12 wait:30 wait:26 wait:14 1:1 wait:63' \
  --capture $(seq 302 342)
```

#### Initial intermediate positions

With the camera changes on `1a1d9afe2292f718430e4be3b999606a80e677cfc79e784b6f5592c4675ce240`, two clean CLI builds and Build & Play under Linux Xvfb with `EGL_PLATFORM=x11` produced identical 262,144-byte images. Go 1.27.4 reported 29,939 code bytes, 810 resident asset bytes, a 30-byte directory and 1,973 fixed bytes free. Static RAM used 4,854 bytes including the 768-byte header cache. The stack budget was 188 bytes. The kit checksum is `6fe2` and SHA-256 is `7c08d3343b769cc9e2c6a648bd3d93a0d272a1db11d9f0378925c4e080b4f610`.

In SMS Engine and Genesis Plus GX the skyline moved through 0, 3, 5, 8, 11, 13 and 16 pixels, then reversed through the same positions. The top 16 scanlines stayed identical throughout. The previous game moved through 0, 8 and 16 pixels. The controller test checks the first spike against the skyline on every frame. The wide rooftop jump reached 24 pixels and returned to zero in the [direct replay](#reproduce-the-two-scoring-routes) at frames 12,376–12,429.

Genesis Plus GX v1.7.4 20221128 used US NTSC Master System II settings with BIOS and overscan disabled. The title matched across reset. Of 309 palette-normalized captures on the direct, all-berry and roof retry routes, 125 matched SMS Engine directly and 176 matched one frame later. The same eight blank [orchard transfer](#orchard-exit) frames differed as before. The last display-enabled writes to the name and sprite tables were 15,231, 15,228 and 15,231 T-states into the 15,732-T-state blanking interval, respectively. Pattern preparation runs outside that interval. Physical hardware remains untested.

#### Initial whole-tile camera

The camera changes on top of `5295838b44a4bb10e8db77762c9c3bbd6463b7ed46069a4336781d9a81b9f234` produced identical 262,144-byte cartridges in two clean CLI builds and Build & Play under Linux Xvfb with `EGL_PLATFORM=x11`. Go 1.27.4 reported 28,752 bytes of code, 810 resident asset bytes, a 30-byte directory, 3,160 fixed bytes free, 4,090 bytes of static RAM and a 360-byte stack budget. The kit checksum is `28ec` and SHA-256 is `c5e9fa5de670753fa882a5d389963805ff532f8d85dff1a755dd8b9b8fded681`.

The initial stationary jump test checked offsets of 8, 16, 8 and 0 pixels against the garden skyline and a spike. All pixels of the two status rows stayed fixed. The [direct replay](#reproduce-the-two-scoring-routes) also covers the following views.

| Frames | What to look for |
|---|---|
| 338, 345, 354, 362 | The garden moves vertically as horizontal scrolling starts. Bernadete lands on the first platform. |
| 2,986, 2,998, 3,265, 8,994 | The keeper, the seated attack and the wind’s leaves follow the ground. The boss counter stays at the top. |
| 12,376–12,429 | The double jump clears the wide gap. The roof returns to its original height. |
| 12,542, 12,658, 13,494 | The planks and chimney move together, including the jump to the kitten. |

Both scoring routes reached the reunion at the same frames and scores as the [roof build](#warehouse-roof). The roof retry route passed both falls. The last display-enabled video writes on the direct, all-berries and roof retry routes were 15,246, 15,239 and 15,246 T-states into the 15,732-T-state NTSC blanking interval. These measurements cover scripted input.

Genesis Plus GX v1.7.4 20221128 used the US NTSC Master System II profile with BIOS and overscan off. The title matched before and after reset. After palette normalization, 125 of 309 captures matched SMS Engine on the same frame and 176 matched one frame later. The eight differences were blank [orchard transfers](#orchard-exit) at frames 7,197–7,200 and 8,037–8,040. Physical hardware remains untested.

### Warehouse roof

With the roof changes on top of `b71a1ae17a460115dec54f78618c5665230b016ca00665195e267db919cbaaf3`, the rope reaches a stair landing in 3–1. The first cat waits on the tenth platform in 3–2. The other waits behind the sorter in 3–3. The [climb](../../romkit/examples/bernadete/cmd/roof.go) updates one row of plank sprites per vertical blank when the camera moves.

Two clean Go 1.27.4 CLI builds and the Linux desktop workspace under Xvfb with `EGL_PLATFORM=x11` produced the same 262,144-byte cartridge. The desktop opened the 6 × 50 sheet and played the title. The kit checksum is `7ea4` and SHA-256 is `2714929ad896330ce02f9aa5615abbaba4dae1b3531434ac1e02755d45c6f8ad`. The linker reported 26,469 code bytes, 810 resident asset bytes and 30 directory bytes, leaving 5,443 fixed bytes free. Static RAM uses 4,082 bytes with a 176-byte stack budget.

The previous cartridge had seven fixed bytes free. The [banked track layout](../rom-development/20-go-rom-contract.md#concurrent-psg-tracks) places 9,604 bytes of expanded PSG records in bank 2 when they no longer fit with the code. The 292 graphics patterns, five maps and initial RAM image fit alongside them across banks 2 and 3, with 632 and 1,419 bytes free respectively. `TestBankedTrackOverflow` compared the music and cue writes across a bank 3 tile upload and rejected a track bundle larger than one bank. The full game replays compared the PSG writes with the five editable themes.

The [controller replays](#reproduce-the-two-scoring-routes) used Genesis Plus GX v1.7.4 20221128, US NTSC Master System II, BIOS and overscan off. Frames 100 and 200 matched across reset.

| Direct | All berries | Observation |
|---|---|---|
| 12,021 and 12,070 | 13,197 and 13,246 | Bernadete stood beside the stairs and walked up to the hatch. The score rose 500 points. |
| 12,120 | 13,296 | The sunset roof appeared. |
| 12,248 and 12,442 | 13,480 and 13,730 | One jump cleared the first hole and two cleared the second. |
| 12,526 | 13,870 | The climb began on a full-width landing at 00/10. |
| 12,628–13,571 | 13,972–14,915 | The counter advanced on all ten landings. The waving kitten appeared on the chimney cap. |
| 13,613 and 13,650 | 14,957 and 14,994 | The first rescue earned 500 points. The message stayed over the chimney until the sorting floor opened. |
| 15,242 | 16,754 | The reunion showed 4,500 or 7,200 points. |

On the `roof` route the chimney stopped Bernadete on both sides at frames 12,155 and 12,240. Walking off the first edge and jumping short at the second each cost a full life. The restart prompts appeared by 12,432 and 12,918. Buttons 2 and 1 returned her to the start of 3–2 with three hearts and 3,500 points. The separate recovery route reached the reunion at 18,378 with 4,600 points.

After rounding RGB channels to the Master System palette, 125 of 294 captures matched SMS Engine on the same frame and 161 matched one frame later. The eight differences were the [blank frames between 2–2 and 2–3](#orchard-exit). The latest display-enabled VDP writes on the direct, all-berry, roof retry and recovery routes occurred 15,235, 15,230, 15,235 and 15,252 T-states into the 15,732 available. These are emulator checks. Physical hardware remains untested.

### Hen dialogue in the orchard

With the dialogue changes on top of `341828f9dc31419c059e64c4d2084a969e66546f77c14dac1933745171526a60`, Bernadete stays on the upper branch through feeding and lowering the basket. The game draws the messages below the branch and restores the covered rows after feeding. A fresh press after Uncle’s thank-you opens the loading dock.

Two clean Go 1.27.4 CLI builds and the Linux desktop workspace under Xvfb with `EGL_PLATFORM=x11` produced the same 262,144-byte ROM. Its kit checksum is `513e` and SHA-256 is `6a01f30895c69784596ea19e296894f0843924b9a93f68440252dbcef14b3d3a`. Code uses 22,315 bytes, resident assets 10,410 and the directory 20, leaving seven fixed bytes free. Static RAM uses 4,088 bytes with a 172-byte stack budget.

The [scoring replays](#reproduce-the-two-scoring-routes) used Genesis Plus GX v1.7.4 20221128 with the US NTSC Master System II profile, BIOS and overscan off. Frames 100 and 200 matched across reset. A separate capture of every direct-route frame from 11,130 through 11,320 showed no screen changes. Bernadete stayed at (190, 32), the trees to the left of the basket stayed in place and the message area matched its original pixels again at 11,204.

| Direct | All berries | Observation |
|---|---|---|
| 11,167 and 11,183 | 12,175 and 12,191 | The hen flapped beside Bernadete while the feeding message waited for a fresh press. |
| 11,204 | 12,212 | The branches returned behind the message. The lowering hint remained. |
| 11,236 and 11,261 | 12,244 and 12,269 | The basket descended to Uncle. |
| 11,304 and 11,320 | 12,312 and 12,328 | The hen flapped beside Uncle while the thank-you and life reminder appeared over the orchard. |
| 11,374 | 12,382 | Gramma’s greeting waited on the loading dock. |
| 14,392 | 15,904 | The reunion showed 4,500 or 7,200 points. |

After rounding RGB channels to the Master System palette, 79 captures matched SMS Engine on the same frame and 116 matched one frame later. The other eight were the [blank frames between 2–2 and 2–3](#orchard-exit), before the rescue.

The latest display-enabled VDP writes occurred 15,249 and 15,248 T-states into the 15,732 available on the two scoring routes. The recovery route reached the reunion at 17,528 with 4,600 points. These checks cover emulators. Physical hardware remains untested.

### Gramma on the loading dock

With the new greeting on top of `b1404287f448264d4346bb4f98d8094baf2433f4f773fb49fa06bb11d58c7ae6`, the basket panel thanks Bernadete. Gramma asks for help in 3–1 and the two lines about the cats appear over the warehouse. Her [four patterns](../games/bernadete/art/README.md#gramma) use slots 82–85 in the game and the bundled Tile Set.

Two clean Go 1.27.4 CLI builds and the Linux desktop workspace under Xvfb with `EGL_PLATFORM=x11` produced the same 262,144-byte ROM. Its kit checksum is `4c37` and SHA-256 is `4a9edd560669517e314f46bd5b9ab7797f6a56e51366377f36cd0081409e1def`. Code uses 22,318 bytes, resident assets 10,410 and the directory 20, leaving four fixed bytes free. Static RAM uses 4,082 bytes with a 172-byte stack budget.

The [controller tests](../../internal/romkit/rombuild/bernadete_test.go) hold Button 2 through the map change, then check the text and both beige borders. After a fresh press, Right and Jump leave Bernadete in place while Gramma exits. The [scoring replays](#reproduce-the-two-scoring-routes) used Genesis Plus GX v1.7.4 20221128 with the US NTSC Master System II profile, BIOS and overscan disabled. Frames 100 and 200 matched across reset.

| Direct | All berries | Observation |
|---|---|---|
| 11,304 | 12,312 | The chicken rescue panel showed Uncle’s catch, the thank-you and the extra-life reminder. |
| 11,340–11,358 | 12,348–12,366 | Gramma stood on the ramp and her three lines stayed visible through the held press and release. |
| 11,387 and 11,399 | 12,395 and 12,407 | Gramma walked down to the loading dock. The windows behind her message returned. |
| 11,429 and 11,455 | 12,437 and 12,463 | Gramma passed behind Bernadete and left through the left edge. |
| 14,376 | 15,888 | Both runs reached the reunion with 4,500 and 7,200 points respectively. |

After rounding RGB channels to the Master System palette, 66 of the 187 captures matched SMS Engine directly. Another 113 matched one frame later. The remaining eight were the [blank orchard transfer frames](#orchard-exit). The latest display-enabled VDP writes occurred 13,902 and 13,901 T-states into the 15,732 available on the direct and all-berry routes respectively.

For a dock retry, follow the direct route through 11,455, then use `right:36 1:1 right:28 wait:34 1:1 right:27 wait:34 right:13 wait:180 1:2 wait:36 right:22 wait:5`. GX showed the restart prompt at 11,809, the rope hint without Gramma at 11,847 and Bernadete moving by 11,874. The recovery replay reached the reunion at 17,512 with 4,600 points. These checks cover emulators. Physical hardware remains untested.

### Orchard exit

On top of `70460cebfb878c0f4e6563d216de9ec649d004afbdb68514bf3fec6c312e99a1`, reaching the upper marker in 2–2 now plays the goal chime, awards 500 points and starts 2–3. The [controller test](../../internal/romkit/rombuild/bernadete_test.go) uses only movement and jumps to finish the orchard. It checks the new phase number, hint, starting position, score and lives before walking to the North Wind.

Two clean Go 1.27.4 CLI builds and the Linux desktop workspace under Xvfb with `EGL_PLATFORM=x11` produced the same 262,144-byte ROM. Its kit checksum is `5319` and SHA-256 is `1742dca564412f782511186af4a52806a07388fa4a9ac35dd34cca07c2d8c7e0`. Code uses 22,227 bytes, resident assets 10,410 and the directory 20, leaving 95 fixed bytes free. Static RAM uses 4,026 bytes with a 172-byte stack budget.

The [scoring replays](#reproduce-the-two-scoring-routes) used Genesis Plus GX v1.7.4 20221128 with the US NTSC Master System II profile, BIOS and overscan disabled. The title matched across reset. Both routes showed four blank frames during the map transfer and no dialogue at the marker.

| Direct | All berries | Observation |
|---|---|---|
| 7,195–7,196 | 8,035–8,036 | The score rose from 2,000 to 2,500 or from 3,500 to 4,000. The latter awarded a seventh life. |
| 7,201 | 8,041 | Bernadete appeared at the left edge of 2–3 with the chicken objective visible. |
| 7,723 | 8,731 | The North Wind spoke to Bernadete in the arena. |
| 14,262 | 15,774 | The reunion showed 4,500 or 7,200 points. |

After rounding RGB channels to the Master System palette, 59 captures matched SMS Engine on the same frame and 104 matched one frame later. The remaining eight were the four blank frames on each route. GX showed dark blue while SMS Engine showed black, as in the [previous retry comparison](#earlier-keeper-speed-build). The scenes on either side matched.

The last display-enabled VDP writes fell within VBlank on both routes and on the recovery replay. The latter reached the reunion at 17,398 with 4,600 points. These results cover emulators. Physical hardware remains untested.

### Beige dialogue borders

On top of `b4dd47cd09c53f01efeb7689dae5d00595e878949765578afeadd06a1df97034`, the game now uses pattern 183 above and below every conversation and equipment message. The [controller test](../../internal/romkit/rombuild/bernadete_test.go) checks all 28 cells of both borders against the tile pixels, including the wrap in the boss rooms. It compares the scenery before and after each boss conversation. The status rows remain visible.

Two clean Go 1.27.4 CLI builds and the Linux desktop workspace under Xvfb with `EGL_PLATFORM=x11` produced the same 262,144-byte ROM. Its kit checksum is `57e2` and SHA-256 is `7e3d260339bf4d17741189841677371cc416dfb94782ff94f6d96ac55dc125f5`. Code uses 22,247 bytes, resident assets 10,410 and the directory 20, leaving 75 fixed bytes free. Static RAM uses 4,082 bytes with a 172-byte stack budget. In standalone desktop playback, two presses of X brought up Grandpa’s framed request above the garden.

The [scoring replays](#reproduce-the-two-scoring-routes) used Genesis Plus GX v1.7.4 20221128 with the US NTSC Master System II profile, BIOS and overscan disabled. After rounding RGB channels to the Master System palette, 58 of the 151 captures matched SMS Engine on the same frame. The other 93 matched one SMS Engine frame later, consistent with the [earlier scroll comparison](#camera-and-score). The title at frame 100 matched frame 200 across reset.

| Direct route frames | What to check |
|---|---|
| 100, 135 and 185 | The opening panels and Grandpa’s three lines have the same beige borders. |
| 2,478, 7,803 and 13,245 | The keeper, wind and sorter exchanges fit between two borders above the arena. |
| 5,068, 5,561 and 5,615 | The boots instructions, Grandpa’s one-line reply and Uncle’s greeting fit the text height. |
| 10,726 and 11,038 | The rope message clears and the chicken appears on the high branch. |
| 14,342 | The reunion shows 4,500 points. The all-berry route shows 7,200 at 15,854. |

The latest display-enabled VDP writes occurred 13,840 and 13,904 T-states after VBlank began on the direct and all-berry routes respectively, within the 15,732 available. In the recovery replay GX reached the reunion at 17,478 with 4,600 points. These checks cover emulation. Physical hardware remains untested.

### Meeting Grandpa in the garden

With the garden greeting on top of `1139bf9b6f2a88828d0cc29bbb5581057bca70bd64f304cb11b4c92f5a2db504`, two clean Go 1.27.4 CLI builds and the Linux desktop workspace under Xvfb with `EGL_PLATFORM=x11` produced the same 262,144-byte image. The kit checksum is `4925` and SHA-256 is `50f33545d9a839f57e1dbcc69cfdfa63896147dd3de99f429f388cb7458a0c7e`. Code uses 22,319 bytes, resident assets 10,410 and the directory 20, leaving three fixed bytes free. Static RAM uses 4,080 bytes with a 172-byte stack budget.

Both [scoring routes](#reproduce-the-two-scoring-routes) hold Button 2 across the transition from the cradle to the garden. Genesis Plus GX v1.7.4 20221128 used the US NTSC Master System II profile with BIOS and overscan off. The SMS Engine controller tests checked all three lines, Grandpa's positions, the steady rooftops and the left edge after he left.

| Frames | Observation |
|---|---|
| 100 and 135 | The opening showed Mother with the bus, then the cradle. |
| 163, 185 and 191 | Grandpa stood on the hill above Bernadete. His request stayed visible through the held press and release. |
| 213 and 225 | Grandpa walked down the slope. Right and Jump left Bernadete in place. |
| 255 and 281 | Grandpa passed behind Bernadete and disappeared through the left edge. |
| 295 | Gameplay matched frame 211 of the earlier cartridge pixel for pixel. |

The latest display-enabled VDP write on each scoring route came 15,092 T-states into the 15,732 available after VBlank began. The reunion appeared at frame 14,297 with 4,500 points and at 15,809 with 7,200 points. In the `water` replay the restart prompt was visible at 639 and the garden reopened without Grandpa at 756. The sections below record earlier builds.

### Meeting Uncle and finding the hen

With the dialogue and hen changes on top of `814b453105f4ac359bc848e8717872d18f8d50e73170d2526e195e799f0307f0`, two clean Go 1.27.4 CLI builds and the Linux workspace under Xvfb with `EGL_PLATFORM=x11` produced the same 262,144-byte cartridge. Its SHA-256 is `284d73edfa0220015f9ff95d1fa017040f754c24b1c1fa5f118a751708f3aa58` and the kit checksum is `5a8d`. Code uses 22,233 bytes, leaving 89 fixed bytes after resident assets and the directory. Static RAM uses 4,080 bytes and the stack budget is 172 bytes.

The [scoring routes](#reproduce-the-two-scoring-routes) reached the reunion at frame 14,213 with 4,500 points and frame 15,725 with 7,200 points. The latest display-enabled VDP writes were 13,848 and 13,883 T-states after VBlank began, within the 15,732 available. Genesis Plus GX v1.7.4 20221128 used the US NTSC Master System II profile with BIOS and overscan off. The following captures use that core.

| Direct | All berries | Observation |
|---|---|---|
| 5,463 | 5,967 | Grandpa spoke above the yard as the dog wagged. The row below showed sky. |
| 5,517 | 6,021 | Holding Button 2 through the map change left Uncle waiting on the hill with both lines of dialogue visible. |
| 5,539 and 5,551 | 6,043 and 6,055 | Uncle walked left. Right and Jump left Bernadete at the entrance. |
| 5,581 and 5,607 | 6,085 and 6,111 | Uncle passed behind Bernadete and cleared the left edge. The farm was playable. |
| 10,916 and 10,932 | 11,924 and 11,940 | The hen showed both wing poses on the high branch before Bernadete moved. |

The old rope animation ended the hardware sprite list at slot 4. The first two berries were offscreen, so normal scrolling skipped those slots and the list ended before the hen at slot 9. Hiding the rope and glints individually preserves the rest of the list.

To check a farm retry, follow the direct route through 5,607 and finish with `right:36 1:1 right:28 wait:34 1:1 right:27 wait:34 right:5 right:10 wait:175 2:2 wait:35 right:36 wait:5`. The restart prompt appeared by 5,953. At 5,988 Bernadete had three hearts and the grain hint. At 6,028 she had crossed the hill without another conversation.

### 256 KiB cartridge

Changing the cartridge setting on `99d4912cda4db6b0c12549dbf7acadf8a003622f6fd4bbd80a41179ec9976821` to `sega-256k` added twelve empty 16 KiB banks. The first 65,536 bytes still match the North Wind build below. Two clean Go 1.27.4 CLI builds and the Linux desktop workspace under Xvfb with `EGL_PLATFORM=x11` produced identical 262,144-byte images with SHA-256 `5448ca8786c836622be3052f42d09110670f71ed20b1ad20e152cda280b97047`. The fixed checksum stayed at `2269`.

The linker reported 495 fixed bytes free. Banks 2 and 3 have 3,579 and 12,304 bytes free. Banks 4–15 are empty, for a total of 212,491 free bytes across all switched banks. The [bank marker test](96-cartridge-sizes.md#reproduce-the-marker-test) verified all 14 switched banks, including after reset.

The [two scoring routes](#reproduce-the-two-scoring-routes) reached the reunion in SMS Engine at frame 14,090 with 4,500 points and frame 15,602 with 7,200 points. In Genesis Plus GX v1.7.4 20221128 on the US NTSC Master System II profile with BIOS and overscan off, the two cartridge sizes produced identical pixels at all 60 direct and 50 all-berry captures and identical audio throughout both runs. The measurements below describe earlier 64 KiB builds.

### North Wind volleys and rope pickup

With the new fight on top of `51bc6845132c30c85355606b884f7bfeb9f517d6ad48c55b4c31b922e7c388fe`, Bernadete dodges six throws before each opening. The [scoring routes](#reproduce-the-two-scoring-routes) check all 18 volleys and three seated hits. The following samples use the direct route on Genesis Plus GX v1.7.4 20221128 with the US NTSC Master System II profile, BIOS and overscan off.

| Frames | Observation |
|---|---|
| 7,727 and 7,839 | The cloud dipped at the left and right edges. Both pairs of leaves crossed at Y 140, moving four pixels per frame. |
| 8,287 and 8,343 | The sixth throw left the right corner. The breath puff appeared when the leaves cleared the opposite edge. |
| 8,441, 9,308 and 10,175 | The counter showed one, two and three hits. Bernadete kept three hearts. |
| 10,216 and 10,246 | The cloud leaped toward the middle of the orchard and fell past the rope. |
| 10,348, 10,474 and 10,507 | The rope bobbed above the hill until Bernadete walked into it. It rose above her and **Found it** played for 300 frames. |
| 10,822 and 11,176 | The path to the hen opened in the orchard. Bernadete fed and lowered her, then reached the warehouse with the rope. |

To reproduce the `wind` damage test, follow the direct route through the first `2:2 wait:15` after the North Wind approaches. Finish with `wait:12 1:1 wait:15 1:1 wait:15 2:2 wait:2 wait:15 wait:191 wait:20`. At frame 7,678 the moving cloud had knocked off a heart during an early seated drop. The next volley passed during recovery. The return volley took a second heart by 7,878 while the cloud was still across the hill. The hit counter stayed at zero.

Two clean Go 1.27.4 builds and a Linux Xvfb workspace build with `EGL_PLATFORM=x11` produced the same 65,536 bytes, checksum `2269` and SHA-256 `ea2fac2757c4785e24a62144d14bd79fcbd794448cabc42c0dcd047e4cf9677a`. The editor showed both eight-tick frames of **Leaf volley**. The linker shared the three identical environment grids, saving 1,536 fixed bytes. The cartridge used 21,827 code bytes, 10,410 resident asset bytes and 20 directory bytes with 495 fixed bytes free. Static RAM was 4,080 bytes and the stack budget was 172 bytes.

The table compares palette-normalized samples with SMS Engine. The final column gives the latest display-enabled VDP data write in T-states after VBlank began. All four runs stayed within the 15,732 available.

| Route | Same frame | One later in SMS Engine | Result | Latest write |
|---|---:|---:|---|---:|
| Nine goals | 234 | 631 | Reunion at 14,090 with 4,500 points and 7 lives | 13,848 |
| All 27 berries | 245 | 620 | Reunion at 15,602 with 7,200 points and 10 lives | 13,845 |
| Cloud and leaf contact | 1 | 22 | One heart and zero boss hits at 7,894 | 13,352 |
| [Recovery route](#reproduce-the-two-scoring-routes) | 41 | 164 | Reunion at 17,219 with 4,600 points and 5 lives, restart at 17,321 | 13,902 |

Six other recovery samples differed. At 8,560, 9,232, 17,151, 17,184 and 17,189, blank transitions were navy in Genesis Plus GX and black in SMS Engine. At 14,496 Bernadete was at a different height in a warehouse jump. Replaying frames 14,488–14,504 against 11,874–11,890 on the previous cartridge reproduced all 17 frames byte for byte within each emulator. The routes agreed again by the next sample at 14,608.

### Walking into the boss fights

With the entrances and keeper stride added to `5a14fb4e936fcdb5c6c7eef408ef8fdca02837702c9b73ef1585c5a741ca95b0`, the last crossing leads straight into each fight. The trees, branches and warehouse windows scroll into place. A bridge covers the gap for combat. Each character moves 16 pixels toward the other over 48 frames. The keeper walks, the wind drifts and the sorter rolls.

The [two scoring routes](#reproduce-the-two-scoring-routes) hold Button 2 for 80 frames through the entrance. Both characters stop before the exchange. A fresh press after six released frames clears the dialogue. These frame numbers predate the leaf volleys and come from Genesis Plus GX v1.7.4 20221128 on a US NTSC Master System II with BIOS and overscan off.

| Boss | Approach | Walking | Talking | Fight underway |
|---|---:|---:|---:|---:|
| Cage keeper | 2,301 | 2,345 | 2,387 | 2,422 |
| North wind | 7,505 | 7,549 | 7,591 | 7,626 |
| Runaway sorter | 10,287 | 10,331 | 10,373 | 10,408 |

On the direct route, check frames 2,313–2,418, 7,517–7,622 and 10,299–10,404. On the all-berry route, use 2,817–2,922, 8,525–8,630 and 11,811–11,916. In all six sequences, scanlines 40–95 stayed identical from the camera settling through the first attack. The two dialogue rows returned to their previous pixels. The controller tests also checked the walking poses, both lines of each exchange, three hits per boss, rewards, audio and retries.

Two clean Go 1.27.4 builds and a Linux Xvfb workspace build with `EGL_PLATFORM=x11` produced identical 65,536-byte images. The kit checksum was `3ffe` and SHA-256 was `1a494239eaa727631fb2b22b817d29c30fe62561af789d1a8b3fc81d9fef2d89`. Code used 20,745 bytes, leaving 41 fixed bytes free after resident assets and the directory. Static RAM used 4,014 bytes with a 168-byte stack budget. Both frames of **Keeper walk** appeared in the editor. Standalone playback reached the garden.

The initial redraw after equipment pickups revisited the arena columns and ran past vertical blank. Skipping those columns after the fight brought the last display-enabled write to 13,828 T-states on the direct route, 13,842 with all berries and 13,905 on the recovery route, within the 15,732 available.

In a separate check, hold Right across the jump to the keeper. Follow the direct route through the jump at frame 2,267, then use `right:140 2:2 wait:35`. Bernadete was airborne at 2,298, walking at 2,300 and listening at 2,362. The charge was underway at 2,432.

| Route | Same frame | One later in SMS Engine | Reunion |
|---|---:|---:|---|
| Nine goals | 216 | 363 | 11,463 with 4,500 points and 7 lives |
| All 27 berries | 228 | 351 | 12,975 with 7,200 points and 10 lives |
| Garden return, keeper and sensor retries | 41 | 141 | 14,605 with 4,600 points and 5 lives, restart at 14,707 |

All 1,340 gameplay samples matched after palette normalization, including every frame of the six entrances above. Five additional recovery samples at 8,560, 9,232, 12,032, 14,537 and 14,575 were blank during other transitions. Genesis Plus GX showed navy and SMS Engine showed black. These checks cover emulation. Physical hardware and an unaided playtest remain open.

### Beetle patrols and buried spikes

With the new hazards on top of `5081de1754a91961c34c2c2a48ac24633f4186261085ba292d5ab1706b86fd68`, the garden shows three spikes starting at X 164, 172 and 180. The bases extend two pixels into the turf. The `patrol` test checked both wings as the beetle moved right, turned and came back. Walking into it cost one heart. The `retry` test dropped through a platform onto the beetle, landed safely, then walked into the first tip. Each restart restored the beetle. The two scoring routes cleared both patrols and both rows in all nine phases with three hearts.

The first build with six tips updated every strawberry sprite each frame. The last controller read sometimes crossed into the next frame, moving Bernadete two extra pixels in SMS Engine. Skipping offscreen fruit and drawing the second row only when both are in view restored the same routes in both emulators. At the busiest crossing six tips and two boots fill the eight sprite slots on a scanline. The beetle flies just above them.

Two clean Go 1.27.4 CLI builds and the Linux workspace under Xvfb with `EGL_PLATFORM=x11` produced identical 65,536-byte cartridges. The kit checksum is `c19c` and SHA-256 is `7b451eee40a3f617f9b8dde79a6fd7b6209ffd495c4fb8bad8be0f935402b950`. The fixed banks use 19,960 bytes for code, 11,946 for resident assets and 20 for the directory, leaving 826 free. The switched banks have 3,579 and 12,694 bytes free. Static RAM uses 3,690 bytes and the checked stack uses 176. The Sprites editor displayed both eight-tick poses in **Beetle patrol**. Standalone playback reached the first patrol.

Genesis Plus GX v1.7.4 20221128 used the US NTSC Master System II profile with BIOS and overscan off. The title matched across reset at frames 100 and 200. The table compares palette-normalized samples with SMS Engine. The last column gives the latest display-enabled VDP data write in T-states after VBlank began. All six routes stayed within the 15,732 T-state window.

| Route | Same frame | One later in SMS Engine | End of run | Latest write |
|---|---:|---:|---|---:|
| Nine goals | 41 | 187 | Reunion at 11,328 with 4,500 points and 7 lives | 13,867 |
| All 27 berries | 52 | 176 | Reunion at 12,840 with 7,200 points and 10 lives | 13,874 |
| Garden return, keeper and sensor retries | 42 | 141 | Reunion at 14,432 with 4,600 points and 5 lives, restart at 14,534 | 14,435 |
| Three falls into water | 19 | 13 | Game Over at 1,499, new game by 1,599 | 13,712 |
| Beetle drops and spike damage | 17 | 27 | Game Over and restart by 2,015 | 11,720 |
| Beetle contact | 3 | 22 | Two hearts at 424 | 11,710 |

The 740 gameplay samples matched. Five additional blank frames were navy in Genesis Plus GX and black in SMS Engine. Both matched their own previous build at the same transitions. The water frames were 1,111 and 1,441 (previously 1,036 and 1,386). The recovery frames were 13,376, 14,364 and 14,402 (previously 12,701, 13,634 and 13,672). Physical hardware was not tested.

### Dog rescue dialogue

With the yard dialogue changes on top of `a4adcffdab6c321bf768630b718fea77cc934633dd47a7a5e975840c5f0c9462`, Bernadete reached the ledge at frame 5,155 on the direct route. Holding Button 2 for 64 frames freed the dog and left the conversation visible. The controller test checked all three lines, Bernadete on the ledge, Grandpa on the ground and both dog poses beside him at 5,219 and 5,235. After a fresh press, Bernadete reached the farm by 5,290 with 1,500 points and four lives.

For a longer conversation on that build, follow its direct route through 5,155 and finish with `2:112 wait:184 2:2 wait:110`. In Genesis Plus GX the sky and rooftops in pixel rows 40–79 stayed identical across all 297 frames from 5,155 through 5,451.

Two clean Go 1.27.4 CLI builds and the Linux desktop workspace under Xvfb with `EGL_PLATFORM=x11` produced the same 65,536-byte cartridge. Its kit checksum is `2373` and SHA-256 is `3be678e06474ed8d2ac21640140aa4e872e043b515a2007a7e3c3f3ef43b2a55`. The fixed banks use 18,687 bytes for code, 11,946 for resident assets and 20 for the directory, leaving 2,099 free. The switched banks have 3,579 and 12,702 bytes free. Static RAM uses 3,682 bytes and the checked stack uses 156.

Genesis Plus GX v1.7.4 20221128 ran the US NTSC Master System II profile with BIOS and overscan off. The title matched across reset at frames 100 and 200. The table compares palette-normalized samples with SMS Engine. All display-enabled VDP writes finished within 15,732 T-states of the start of VBlank.

| Route | Same frame | One later in SMS Engine | End of run | Latest write |
|---|---:|---:|---|---:|
| Nine goals | 104 | 112 | Reunion at 10,833 with 4,500 points and 7 lives | 13,861 |
| All 27 berries | 108 | 108 | Reunion at 12,345 with 7,200 points and 10 lives | 13,861 |
| Keeper and sensor retries | 121 | 138 | Reunion at 13,702 with 4,500 points and 5 lives, restart at 13,804 | 14,416 |
| Three falls into water | 40 | 14 | Game Over at 1,444, new game by 1,544 | 13,522 |

The table covers 745 gameplay samples. As in the previous build, one additional sample at frame 1,386 caught the blank transition into Game Over. It was navy in Genesis Plus GX and black in SMS Engine. The Game Over screen matched across emulators.

### Restart with either button

The retry change on top of `ab0fe1e51b3e8acd903a8327bfecd327e77f6d38932e1a7455ad4396c8715c2b` shortens the life-loss pause to two seconds. Pickup fanfares still last five seconds. On the water route, Genesis Plus GX showed 120 identical frames from 375 through 494. The restart prompt began at 495 and filled the status bar by 498. Holding Button 1 through the pause and pressing Right left the map frozen. A fresh Button 1 press returned Bernadete to the start by frame 620 with three hearts and two lives. She stayed on the ground. Button 2 restarted the phase after the next fall. Both buttons also worked at Game Over in separate controller tests.

For a longer wait, replace the water script after `wait:7` with `2:900 wait:600 2:1 wait:36`. Frames 510, 1,389 and 1,989 matched byte for byte in Genesis Plus GX. The recorded audio stayed silent for 25.93 seconds after the short tune. The new press returned Bernadete to the garden by frame 2,026. The recovery replay used Button 1 after the keeper and Button 2 after the warehouse alarm. Both restored three hearts and preserved the score. The cloak still worked at the sensor.

### Earlier spring boots build

With the boot pickup changes on top of `8b882bbec4c0f2fad4564c757a9489605c03186036d9a6a382d1c4397e1093ed`, the direct route scored the third hit by frame 4,577. Genesis Plus GX showed the keeper in the air at 4,615 and falling through the floor at 4,646. At 4,667 the boots floated at the center of the yard. Bernadete walked left to collect them. At 4,767 and 5,020 the jump instructions were visible above the same trees and platforms. By 5,155 she had double jumped onto the cage ledge.

The controller test also tried a second jump before pickup, followed each boot through a full 128-frame cycle and compared the scenery before and during the instructions. The four pickups played **Found it** once each. The cartridge trace matched the five themes, six story chimes and nine boss hits on both scoring routes, plus 27 berry chimes on the longer one. In the desktop Sprites editor, **Spring boots** showed two parts sharing pattern 79.

Two clean CLI builds with Go 1.27.4 and the Linux desktop workspace under Xvfb with `EGL_PLATFORM=x11` produced the same 65,536-byte ROM. Its kit checksum is `d6fc` and SHA-256 is `7a74ac7a762bc11f7c726aef973985dde471d76f04944d246fb923ebaf323a95`. The fixed banks contain 18,268 bytes of code, 11,946 bytes of resident assets and a 20-byte directory with 2,518 bytes free. The switched banks have 3,579 and 12,702 bytes free. Static RAM uses 3,682 bytes and the checked stack uses 156.

Genesis Plus GX v1.7.4 20221128 used the US NTSC Master System II profile with BIOS and overscan off. The title matched across reset at frames 100 and 200. The table compares palette-normalized samples with SMS Engine. All display-enabled VDP writes finished within the 15,732 T-states available after VBlank began.

| Route | Same frame | One later in SMS Engine | End of run | Latest write |
|---|---:|---:|---|---:|
| Nine goals | 93 | 105 | Reunion at 10,833 with 4,500 points and 7 lives | 13,861 |
| All 27 berries | 100 | 98 | Reunion at 12,345 with 7,200 points and 10 lives | 13,861 |
| Keeper and sensor retries | 111 | 128 | Reunion at 13,988 with 4,500 points and 5 lives, restart at 14,090 | 14,426 |
| Three falls into water | 33 | 13 | Game Over by 1,800 and still visible at 1,832 | 13,533 |

### Earlier pickup and life-loss changes

With the changes to `01225057d0dbcc33af9e4c85051a1cebd88ad098e9acb322d806a5f115b57fc5`, taking the bandages, cage key or grain awards 500 points and starts **Found it**. The controller test checked Bernadete and the raised item on the map through frame 298 of each 300-frame fanfare. Jump, action and movement inputs during the pause did not advance the game. The next phase started without a button press. The Sound editor preview showed 27 steps and 300 frames.

The cartridge PSG trace matched all three fanfares, six story chimes and nine boss hits on each scoring route. Collecting all the berries added 27 chimes. Each retry played 60 frames of **Life lost** and muted the next 240 frames. On the water route the picture at frame 377 matched frame 672 byte for byte, including the crossing and the updated life count. By frame 683 Bernadete had returned to the garden start with three hearts and two lives. The last fall kept the crossing in view until the pause ended, then showed Game Over.

Two clean Go 1.27.4 CLI builds and the desktop workspace under Xvfb on Linux with `EGL_PLATFORM=x11` produced the same 65,536-byte cartridge. Its kit checksum is `508d` and SHA-256 is `138e9286985fbd845d987600e23db95c3acde57fbeb1b9665b031b2f960fdd67`. The fixed banks use 16,970 bytes for code, 11,946 for resident assets and 20 for the directory, leaving 3,816 free. The switched banks have 3,579 and 12,762 bytes free. Static RAM uses 3,622 bytes and the checked stack uses 144.

Genesis Plus GX v1.7.4 20221128 ran the US NTSC Master System II profile with BIOS and overscan off. The title matched at frames 100 and 200 across reset. The table compares palette-normalized frames against SMS Engine. All display-enabled VDP writes fell within 15,732 T-states of the start of VBlank.

| Route | Same frame | One later in SMS Engine | End of run | Latest write |
|---|---:|---:|---|---:|
| Nine goals | 84 | 75 | Reunion at 10,397 with 4,500 points and 7 lives | 13,861 |
| All 27 berries | 88 | 71 | Reunion at 11,909 with 7,200 points and 10 lives | 13,861 |
| Keeper and sensor retries | 99 | 101 | Reunion at 13,552 with 4,500 points and 5 lives, restart at 13,654 | 14,435 |
| Three falls into water | 33 | 13 | Game Over by 1,800 and still visible at 1,832 | 13,515 |

### Earlier floating pickup and retry build

The changes on top of `8cece72472d83ac1ee9c318d81561dda1b3167859df8c5e9f10ba7d94b4306e5` raise the pickups by 16 pixels and add a one-shot tune before an automatic retry. The low and high approach platforms moved left by 8 and 32 pixels respectively to clear the third strawberry. The pickup test checked all three berry positions, the bandages, the key and the grain over full 128-frame cycles. Each moved three pixels either side of its new center.

Two clean Go 1.27.4 builds on Linux and the Xvfb desktop workspace with `EGL_PLATFORM=x11` produced the same 65,536-byte cartridge. The kit checksum is `5833` and SHA-256 is `0c5ed7870272027b770586ff6c97eeea631c1db288dbe79ed3401b1882248517`. The fixed banks contain 16,474 code bytes, 11,594 resident asset bytes and 20 directory bytes with 4,664 free. The switched banks have 3,579 and 12,464 bytes free. Static RAM uses 3,920 bytes and the checked stack uses 144.

Genesis Plus GX v1.7.4 20221128 used the US NTSC Master System II profile with BIOS and overscan off. The title matched across reset at frames 100 and 200. The table compares palette-normalized frames and the latest display-enabled VDP writes against a budget of 15,732 T-states after VBlank began.

| Route | Same frame | One later in SMS Engine | End of run | Latest write |
|---|---:|---:|---|---:|
| Nine goals | 66 | 66 | 4,500 points and 7 lives at 9,665 | 13,861 |
| All 27 berries | 71 | 61 | 7,200 points and 10 lives at 11,177 | 13,861 |
| Keeper and sensor retries | 79 | 94 | 4,500 points and 5 lives at 12,820, restart at 12,922 | 14,415 |
| Three falls into water | 31 | 13 | Game Over at 1,600 | 12,845 |

The PSG trace matched all 60 frames of **Life lost** followed by 300 muted frames on each retry. The editor preview showed 11 steps. The water route sent both buttons and Right during the lock. The Retry screen matched at frames 388 and 744. By 756 Bernadete was back in the garden with three hearts and two lives. The keeper and fatal sensor retries returned her to the start of phases 1–3 and 3–3. At frame 12,681 she used the retained cloak to reach the last cat.

### Earlier terrain and hit sounds build

The change from `d71256c8f01eb94a2ebf373462bd117da70604dff27094f0412ba70ff228cd66` adds the scrolling terrain, water damage, the **Out of breath** sprite and two hit effects. Two clean builds under Go 1.27.4 on Linux and a desktop build under Xvfb with `EGL_PLATFORM=x11` produced the same image.

| Measurement | Result |
|---|---|
| Cartridge | 65,536 bytes, Sega mapper, kit checksum `84fa` |
| Full SHA-256 | `1c7e8b78c08b201fd9f74c910cf40835a5e12b2f665e078c78281078e08aa6e7` |
| Fixed ROM | 16,089 code bytes, 11,450 resident asset bytes, 20 directory bytes, 5,193 free |
| Switched ROM | 3,579 and 12,498 bytes free in banks 2 and 3 |
| Static RAM and stack | 3,886 bytes of 4,096 static, 142 bytes of checked stack |
| Graphics | 256 patterns in 31 groups and loose tiles on the 6 × 44 sheet |

Genesis Plus GX v1.7.4 20221128 ran the US NTSC Master System II profile with BIOS and overscan disabled. Title frames 100 and 200 matched across reset. The table compares palette-normalized samples with the same controller inputs in SMS Engine. The last column measures the latest display-enabled VDP data write after VBlank began, against a 15,732 T-state budget.

| Route | Same frame | One later in SMS Engine | End of run | Latest write |
|---|---:|---:|---|---:|
| Nine goals | 68 | 61 | 4,500 points and 7 lives at 9,665 | 13,861 |
| All 27 berries | 71 | 58 | 7,200 points and 10 lives at 11,177 | 13,861 |
| Round trip, keeper retry, gust and alarm | 79 | 86 | 4,500 points and 6 lives at 11,683, restart at 11,785 | 14,426 |
| Three falls into water | 12 | 21 | Game Over at 989 | 12,837 |

The `water` test walked over the first hill, jumped the spike and stepped into the water. On the next attempt Bernadete jumped short of the far bank. On the last try she climbed both one-way platforms and fell from the higher one. Each fall consumed one full life. The `boots` test checked that a boulder blocked walking and that the last platform ended before the cage, keeping the double jump necessary.

The keeper showed the puff above his head at the first opening. The PSG trace matched the five themes, nine boss impacts per scoring route and 9 or 36 pickup chimes. The retry trace counted six player hit sounds and a single berry chime over the first two lost lives and the next pickup attempt. The editor opened **Out of breath** as a four-part 16 × 16 sprite. Standalone playback advanced through the opening and jumped in the garden. The checks used emulated audio and video.

### Earlier keeper speed build

Tested from `04a735498f14f0d7faa28ca3ecfcc6cd468ab0eb93f4113651c486f62cf4922c` with the keeper moving at half speed and updated controller routes. Two clean copies built with Go 1.27.4 on Linux and the desktop workspace under Xvfb with `EGL_PLATFORM=x11` produced the same image.

| Measurement | With the slower keeper |
|---|---|
| Cartridge | 65,536 bytes, Sega mapper, kit checksum `f79a` |
| Full SHA-256 | `2b014644a0fd5f8d6a0ccc3355e7ce68dffc69cc5f40e0f86d1e08cbb0d95c4b` |
| Fixed ROM | 14,095 bytes of code, 11,266 resident asset bytes, 20 directory bytes, 7,371 free |
| Switched ROM | 3,579 and 12,500 bytes free in banks 2 and 3 |
| Static RAM and stack | 3,884 bytes of 4,096 static, 142 bytes of checked stack |
| Graphics | 256 patterns, 29 groups on a 6 × 44 sheet, five two-pose loops and up to 12 sprite slots in combat |

SMS Engine and Genesis Plus GX v1.7.4 20221128 ran the same image with the US NTSC Master System II profile, BIOS and overscan disabled in GX. The GX title frames at 100 and 200 matched across reset. After palette normalization, 196 of 359 gameplay samples matched directly and 163 matched one frame later in SMS Engine. Both scoring routes included one extra frame in SMS Engine for the final animation.

| Route | Same frame | One later | Reunion frame | Points | Lives | Hearts |
|---|---:|---:|---:|---:|---:|---:|
| Nine goals without berries | 63 | 49 | 9,152 | 4,500 | 7 | 3 |
| All 27 strawberries | 62 | 50 | 10,664 | 7,200 | 10 | 3 |
| Garden round trip, keeper retry, missed gust and sensor alarm | 71 | 64 | 10,988 | 4,500 | 6 | 1 |

A separate capture from 2,680 through 2,740 on the recovery route checked the blank transition into Retry. GX showed navy on frames 2,706–2,715 and SMS Engine showed black one frame later. The last visible action and first visible retry panel matched with the one-frame offset. The game returned with three hearts, one fewer life and the same score. The missed gust left two hearts at 7,520. The sensor alarm at 10,800 took another heart. Turning invisible let Bernadete finish the rescue and restart at 11,090.

The `arena` controller test walked to both ends of the room. The outer edges of the player sprite reached screen pixels 8 and 255, leaving the masked first column clear. A mistimed jump to the left knocked Bernadete right despite continued left input. The `retry` test walked right into the first spike, checked the hop, counted down the three hearts and repeated on each life. The berry scored and chimed once across all three attempts.

In the direct run, Bernadete jumped onto the right platform. The keeper moved from screen X 128 to 126 on successive GX frames 1,598 and 1,599. He crossed the yard in 112 frames, twice the previous 56. He reached the left at 1,654, double jumped to the right by 1,766, charged to center at 1,822 and jumped left by 1,878. After a charge right, a double jump left and a final charge right, he stopped at 2,214. The controller test compared his position with the editable sprite at both peaks of both double jumps, at each turn and on his first breath. It also checked his blink after contact. The `miss` test tried a side drop, a ground press, a low drop, an ordinary landing and a drop during the attack. The counter stayed at zero.

Holding Button 1 left Bernadete under the cage. A second press in midair reached the ledge. The `boots` test checked the input boundary and rejected an extra jump before landing. Both scoring routes used the double jump to reach the cage, grain and upper branches. Each route compared the seated pose with all four editable tiles during all nine drops. These are the sampled counter and reward frames from the all-berry route.

| Boss | Opening | Hit 1 | Hit 2 | Hit 3 | Reward panel |
|---|---|---:|---:|---:|---|
| Keeper | Stops on the right after the final charge | 2,814 | 3,618 | 4,422 | Boots at 4,460 |
| North wind | Cloud drops after sheltering | 6,839 | 7,008 | 7,177 | Rope at 7,215 |
| Sorter | Second crate clears the belt | 9,891 | 10,166 | 10,441 | Cloak at 10,479 |

The dog was free at 4,662. Feeding appeared at 7,453 before the basket reached Uncle at 7,590. The cats were safe at 8,301 and 10,627. The four animals at the reunion each changed pose after 16 frames and returned to the initial pose after 32. The opening, reward, retry, Game Over and reunion panels kept a blank footer. In standalone desktop playback under Xvfb, three separate presses of X advanced from the title to the garden and a tap of Z collected the first strawberry.

The timed port trace described under [camera and score](#camera-and-score) measured the latest display-enabled VDP data writes at 13,915, 13,919 and 14,435 T-states for the three routes respectively. The PSG replay matched all five themes and counted nine pickup cues on the direct route and 36 with all berries.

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

Run the [example build](../../romkit/examples/bernadete/README.md#build-without-a-display) first. The full Go test logs a controller script for each score. Use the [local independent core](../contributor-setup.md#install-genesis-plus-gx-for-rom-validation) to capture the four rescues. The damage replay holds still after the clinic introduction and then restarts with Button 1. The additional roof replay checks both falls. To compare a capture with the next frame in SMS Engine, include that frame number in the report’s capture list on a copy and append `wait:1` to the copied route if it ends at the last capture.

```sh
work=$(mktemp -d)
cp romkit/build/bernadete.sms "$work/game.sms"
go test -count=1 -v ./internal/romkit/rombuild -run '^TestBernadete$' > "$work/routes.log"
check=.agents/skills/validate-rom/scripts/check.py
direct=$(sed -n 's/^.*score 6000, route //p' "$work/routes.log")
berries=$(sed -n 's/^.*score 9600, route //p' "$work/routes.log")
python3 "$check" --banked --expect-kib 256 "$work/game.sms" --out "$work/direct" --route "$direct" --capture 100 302 1983 5615 11374 13650 15762 15858 15863 15897 15964 16367 16396 16444 16560 16839 16965 17102 17413 17477 17892 17964 18018 18022 18038 18087 18094 18105 18135 18160 18165 18211 18227 18300 18347 18429 18500 18640 18825 18909 18980 19120 19305 19389 19441 19506 19686 19946 20014 20076 20152
python3 "$check" --banked --expect-kib 256 "$work/game.sms" --out "$work/berries" --route "$berries" --capture 17388 17468 18185 18220 18330 18612 18928 19310 19407 20079 20127 20203 20269 20335 20409 20456 20538 21018 21498 21776 22176 22261
damage="${direct%2:2 wait:40 *}2:2 wait:415 1:2 wait:42"
python3 "$check" --banked --expect-kib 256 "$work/game.sms" --out "$work/damage" --route "$damage" --capture 17962 18031 18111 18183 18358 18420
roof=$(sed -n 's/^.*roof retry at frame [0-9]*, route //p' "$work/routes.log")
python3 "$check" --banked --expect-kib 256 "$work/game.sms" --out "$work/roof" --route "$roof" --capture 12120 12155 12240 12279 12320 12432 12462 12570 12690 12750 12764 12840 12918 12955
SMS_REPLAY_DIR="$work" go test -count=1 -v ./internal/romkit/rombuild -run '^TestReplayGXRoute$'
```

For the diagonal hit, keep the same clinic introduction and use `diagonal="${direct%2:2 wait:40 *}2:2 wait:21 1:1 wait:14 1:1 wait:55 1:1 wait:14 1:1 wait:65 1:1 wait:14 1:1 wait:180"`. Use the same capture command with `--out "$work/diagonal" --route "$diagonal" --capture 18179 18183`.

### Earlier sensor and garden retries

For the **sensor retry** on the warehouse ending at `b9a9923f`, keep the all-berry inputs through the last `right:28 wait:78` on frame 17,257. Replace the remaining inputs with the following sequence. The next two hits use the remaining hearts. Button 1 restarts the phase with the cloak and the first cat safe.

```text
right:15 wait:78 right:15 wait:170 1:2 wait:35 right:36 1:1 wait:55 1:1 right:28 wait:34 1:1 right:27 wait:34 right:5 1:1 right:22 wait:18 right:6 1:1 wait:15 1:1 wait:39 right:37 1:1 right:29 wait:34 1:1 wait:7 right:22 wait:12 1:1 wait:55 wait:6 right:12 1:1 right:22 wait:18 right:6 right:20 wait:25 2:2 wait:12 right:53 wait:6 2:64 wait:16 2:2 wait:40
```

Use the same capture command with `--out "$work/alarm"` and `--capture 17190 17280 17385 17520 17570 18170 18186 18219 18328 18401`. Run the replay test after adding this report.

For the earlier recovery route with the separate sensor panel, use the build before the sorting floor rescue. Insert this sequence after Grandpa leaves the garden, before the direct route’s first `right:36`. On the way back Bernadete collects one berry and reaches the start of the garden at frame 1,147. Continue with the direct route and make the three changes below.

```text
right:36 1:1 right:28 wait:34 1:1 right:27 wait:34 right:5 1:1 right:22 wait:18 right:6 right:37 1:1 right:29 wait:34 1:1 wait:7 right:22 wait:12 wait:6 right:12 1:1 right:22 wait:18 1:1 left:22 wait:18 left:10 1:1 left:26 wait:34 1:1 left:27 wait:34 left:43 1:1 left:22 wait:18 left:5 1:1 left:27 wait:34 1:1 left:28 wait:34 left:36 wait:6
```

- At the keeper’s dialogue after the walk, use `2:2 wait:822 1:2 wait:35` to lose a life and restart with Button 1. Repeat the yard up to the keeper and resume the direct route.
- At the wind’s dialogue, replace `2:2 wait:22 wait:108 wait:8 wait:4 1:1 wait:23 wait:76` with `2:2 wait:22 wait:180 right:15 wait:25` to take a leaf hit and return to the starting position.
- After dismissing the cloak reward, replace `2:2 wait:35 right:31` with `right:12 wait:40 2:2 wait:90 right:15 wait:235 2:2 wait:35` to trigger two alarms. The second alarm takes the last heart. Button 2 restarts the phase. Replay the sorting floor up to X 544, then use `wait:35 2:2 wait:35 right:59` to activate the cloak and reach the cat. After the reunion, use `2:2 wait:100` to restart.

To see the first beetle turn and hit Bernadete, use the following input from power-on. Capture frames 302, 310, 350, 382, 433 and 515.

```text
wait:100 2:2 wait:35 2:48 wait:6 2:2 wait:7 right:20 1:12 wait:30 wait:26 wait:14 wait:1 wait:8 wait:40 wait:32 right:50 wait:7 wait:75
```

For three falls, both restart buttons and a new game, replay the `water` test from power-on.

```text
wait:100 2:2 wait:35 2:48 wait:6 2:2 wait:7 right:20 1:12 wait:30 wait:26 wait:14 right:20 wait:4 right:16 1:1 right:28 wait:34 1:1 right:27 wait:34 right:13 wait:36 2:12 wait:40 1:20 right:20 wait:7 1:12 1:48 right:30 wait:30 1:24 wait:6 right:36 1:1 right:28 wait:34 1:1 right:27 wait:34 1:1 right:22 wait:85 wait:165 2:2 wait:24 right:36 1:1 right:20 wait:35 1:1 right:20 wait:20 right:28 wait:84 wait:120 1:100
```

## Workspace and playtest

**153.** Before the soundtrack update, in an isolated Xvfb session with `EGL_PLATFORM=x11`, the 1160 × 820 workspace opened the project, built the CLI image and displayed the opening. Standalone playback reached a jump beside the first strawberry. A copy saved a pencil change in pattern 150, pixel (3, 3), from palette index 11 to 1. After reopening and rebuilding, the sky showed repeated white dots. The workspace and CLI agreed on the edited SHA-256, `1cff32cd9b7e5b00e06e0e9e1d6568cb028a167cbf4f5e8843b39c9740ef9f69`. In another copy, moving the first thorn from 176 to 192 shifted the same eight-pixel image 16 pixels right.

The full ROM builder and compiler suite passed, including the maintained workspace, declaration, library snapshot and Grimoires checks. The CLI, playback, interaction, project storage, history and ROM kit dependency checks passed. Both executables built, the example type-checked with the `smsrom` tag and `go vet ./...` passed.

The scripted runs do not measure first-time comprehension. Observe a new player without giving them the rescue guide. Record where they jump, when they notice each reward, whether they try the rope at the hook and whether they can finish without a hint. Report any assistance and replay revised prompts separately.
