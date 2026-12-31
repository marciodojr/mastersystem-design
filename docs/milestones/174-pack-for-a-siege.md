# 174 · Pack for a siege

[Roadmap](../roadmaps/v1.27.0.md#174-pack-for-a-siege) · [Dependency 173](173-specialize-a-tower.md) · [Lesson 5](../guides/tidewatch/05-items.md) · [Practice 05](../../romkit/examples/tidewatch/checkpoints/05-items.json)

**Complete locally.** All 18 [items](../../romkit/examples/tidewatch/starter/cmd/items.go) are available in refit. From START, Right opens the [pack](../../romkit/examples/tidewatch/starter/cmd/pack.go). This keeps Button 2 available for undo. The three rows each offer six choices in a fixed order and show the next item. The eleven-coin budget buys a Bolt and two items with one coin left. Frost frees two more coins for a third item. Prices and effects are in the [lesson tables](../guides/tidewatch/05-items.md#fill-the-other-slots).

After surviving a refit wave, press **Right** to carry the defense into the next scouting encounter. Planning starts with two additional coins, capped at 75 so the two-digit display can accommodate sales and rewards. Retry restores the state at the start of planning. This practice loop includes the Harbor Crab and the twelve scouting encounters. The three campaign maps and their wave schedules belong to 175.

## Editor and recovery

On Linux with Xvfb and X11 EGL, used a disposable copy of Practice 04 to draw four cords in Market and duplicate and edit two Noise steps in Sound. Saved, closed, reopened and ran **Emulator → Build & Play**. The result matched the Practice 05 cartridge below. The [checkpoint test](../../romkit/examples/tidewatch/course_test.go) checks the 20 changed pixels, retained pier and walk, Cast binding and three noise steps. The [desktop test](../../internal/smsengine/gui/editor/desktop_course_test.go) exercises both courses, their libraries and the fifth recovery entry.

Checked the five recovery choices at 1160 × 820 and 848 × 620. Opened a fresh Practice 05 at the smaller size. Its manifest matched the saved checkpoint byte for byte and its CLI build reproduced the same cartridge. Reviewed the [eight recordings](../guides/tidewatch/images/05-items/) against the editor and checked the item, slot and price changes on screen. The combat prompt now reads Z X USE when supplies are packed. A separator in Chart keeps the four escorts and four Skitters legible across the end of the list.

## Cartridge and replays

Built 63706fc5 with the local changes twice from separate copies of each project using the [checkout procedure](../../romkit/examples/tidewatch/README.md#check-from-a-checkout). For a lesson, replace the copy's manifest with that checkpoint. All six pairs matched at 65,536 bytes each. The [banked checksum](../hardware-decisions/88-banked-rom.md#boot-header-and-integrity) covers the fixed area. Use SHA-256 to compare the complete images.

| Project | Fixed checksum | SHA-256 |
|---|---|---|
| Starter | b20b | `bda444b848f4273111500862a98db453579d97d7d6b98dddc4b1bc88340ff3ea` |
| Lesson 1 | b21b | `b2baeeb3a60887ad8abb07907396a1fc8d878849ac22f90115e61d898717bce1` |
| Lesson 2 | b21b | `a44cd9f2a8c1bd90a36af7d874c08031f834228f78c36524ed938b0dfb6d43b8` |
| Lesson 3 | 9c82 | `0b52573c06813fd6da909b8dfc20c34c908d36923f0c941d6f81ee7f17ef7775` |
| Lesson 4 | 9c82 | `4ae01067680ffc4da238fac1ed4b7d3b100959aa9f4ad57e0cafb00bf06399e3` |
| Lesson 5 | 98ce | `0da959f628eaab756d372a6a2abf86919102565748089ecd1d14b8723938fa40` |

Used Genesis Plus GX v1.7.4 20221128 with [the same core and settings as 168](168-lantern-pier.md#replays), Master System II, NTSC-U, BIOS and overscan disabled. The example below casts the Net at frame 580 in a disposable copy of Practice 05. Check the matched frame, the balance after the second shot and the noise sample.

```sh
python3 .agents/skills/validate-rom/scripts/check.py --banked --expect-kib 64 "$work/game.sms" --out "$work/Net" \
  --route 'wait:100 left:8 wait:12 right:8 wait:12 down:8 wait:12 1:8 wait:12 1:8 wait:12 right:8 wait:12 1:8 wait:12 1:8 wait:12 2:8 wait:12 1:8 wait:292 1:8 wait:800' \
  --capture 100 101 240 241 260 261 574 575 592 593 724 725 1380 1381
SMS_REPLAY_DIR="$work" go test -count=1 -v ./internal/romkit/rombuild -run '^TestReplayGXRoute$'
```

Start each route with 100 idle frames. U, D, L and R are directions. Z and X are Buttons 1 and 2. Hold each press for eight frames and release for twelve. Numbers in parentheses add idle frames. Replace the final release with 800 idle frames. In the held case use a 240-frame final press and 568 idle frames. The table gives final coins and hearts for 36 Practice 05 routes. Some trials deliberately let a walker reach the door.

| Trial | Inputs | Observation |
|---|---|---|
| Base | `LRDZZZ` | 9/1 with a bare Bolt on the bend. |
| Net | `LRDZZRZZXZ (280) Z` | 8/2. The line stopped while the Bolt kept firing. |
| NetEarly | `LRDZZRZZXZZ` | 7/1 with a cast before the first shot. |
| Held | `LRDZZRZZZZXZ (280) Z` | 6/2. One cast and a second Net left. |
| TwoCasts | `LRDZZRZZZZXZ (280) Z (140) X` | 6/2. The second throw used the X slot after expiry. |
| Oil | `LDRRRZZXZ (460) Z` | 9/0. The first leak was repaired, then two more got through. |
| OilSlotB | `LDRRZZRZZXZ (460) X` | 7/0. Oil restored a heart and left Net in Z. |
| FlarePot | `LRRRRRDZZRRRZZXZ (220) Z` | 5/2. Both Inklings fell to the Bolt. |
| Mine | `LRDZZRRRRZZXZZ` | 8/2. The first Barnacle fell before Bolt range. |
| Horn | `LLDZZRLLZZXZZ` | 5/2. The link broke and the Bolt hit both targets. |
| Fuse | `LLLLLDZZRLZZXZ (240) Z` | 5/2. The Bolt resumed firing on Jammers. |
| Lens | `LRDZZRDZZXZ` | 7/1. First shot at 108 pixels along the route, 16 earlier than usual. |
| Spring | `LRDZZRDRZZXZ` | 8/2. Reload fell from 40 ticks to 34. |
| Compass | `LRRRRRRDZZRDRRZZXZ` | 3/0 against a Mender. On Barnacles the shot test shows the stronger follower took shot two. |
| Hook | `LRDZZRDRRRZZXZ` | 7/1. First impact pulled the target from 124 to 116. |
| Wire | `LRDZZRDLLZZXZ` | 8/2 with chain hits across the line. |
| Salt | `LRRRRRRDZZRDLZZXZ` | 5/2. The Mender failed to restore health. |
| Purse | `LDZZRUZZXZ` | 8/2 with one extra coin on three saved. |
| Anchor | `LRDZZRURZZXZ` | 7/2. Four kills and one forgiven leak. |
| Shell | `LDRURURRZZXZ` | 9/0. The Crab cost one heart and the next escort took the last. |
| PlainSale | `LDZZZ (680) RZZ` | 16/2 after carrying the Bolt forward and selling it for five. |
| Medal | `LDZZRURRRZZXZ (680) RZZ` | 15/2 after paying two for the Medal and selling for six. |
| Chart | `LDZZRULLZZXZ (680) R` | 9/2 on the next board. Chart showed Barnacles and Shellbacks. |
| Wrap | `LLDRRULLZZ` | 9/2. Chart showed the Crab and escorts followed by Skitters. |
| Lantern | `LRDZZRULZZXZ` | 7/1. Reload fell from 40 ticks to 35 at the bend. |
| Full | `LDRRZZZZRZZ` | 7/2. PACK FULL kept both Nets. |
| InvalidKit | `LDRRDZZ` | 11/2. NO TOWER refused Lens. |
| Denied | `LDZZRZZZZDZZ` | 1/2. NO COINS kept both charges and refused Lens. |
| Cancel | `LDRRZXRX` | 11/2. Closing the preview and leaving the shop spent nothing. |
| SwapCharm | `LDZZRUZZRZZX` | 1/2. Anchor replaced Purse. |
| MoveKit | `LDZZLLZLZRDZZZRZX` | 1/2. Lens moved to the Drum without a second charge. |
| Mixed | `LRDZRRZRZZDZZDZZXZ (300) Z` | 6/2 with Frost, Net, Lens and Purse. One saved coin earned no interest. |
| Retry | `LRDZZRZZXZ (280) Z (640) Z` | 11/2 back on an empty pier. |
| NetChain | `LRDZZRZZXZ (280) Z (640) R` | 10/2 with the Bolt and an empty supply slot. |
| Carry | `LDZZRZZDZZXZ (640) RRZZ (800) Z` | 7/2. Retrying the second wave brought back its unused Net and Lens. |
| BroodCompass | `LRRRDZRRZLURZUZLZLZRDRRZZXZ` | 6/2 with the Cold Front upgrade and a Drum during a split. |

The [cartridge tests](../../internal/romkit/rombuild/tidewatch_items_test.go) also check refused supplies, sale and replacement, the gun and Drum slots, aim, cooldown, expiry, chart text and restoration of the second planning state. Holding Start did not spend the first supply. Holding Z through expiry left the second Net in X. The last walker spent 146 ticks on a pixel, including its usual two. The noise channel received E4 F8, E6 F6 and E6 FC at offsets 0, 6 and 15, followed by mute at 27. The [audio example](../guides/tidewatch/audio/05-items/net.wav) is a trimmed stereo 44.1 kHz capture from GX. Net and Held each had one burst, TwoCasts had two and Lens was silent.

Let F be the start of the final press. Compared frame 100, the frame 20 ticks after each earlier press, and F plus −6, 72, 250, 280, 320, 368, 400, 500, 600 and 800. Net, Held and TwoCasts also included offsets 4, 12, 23, 32, 50, 108, 144, 152 and 170. All 855 Practice 05 samples matched SMS Engine one frame later after rounding GX RGB565 to SMS levels. The [five starter routes through retry and reset](168-lantern-pier.md#replays) used the [same 14 frames as 173](173-specialize-a-tower.md#replays). Lessons 1–4 each used RZZZ at frames 100, 140, 300, 510 and 900. Those 90 samples matched too.

## Capacity and checks

The starter uses 23,593 bytes of code, 849 resident asset bytes and 10 directory bytes. **8,300 fixed bytes remain.** The two switched banks have 47 and 16,384 bytes free. Static RAM uses 3,022 bytes, checked stack 106 bytes and uploaded patterns 368 of 448. Packing two glyphs per word in [the HUD](../../romkit/examples/tidewatch/starter/cmd/display.go) keeps the larger shop vocabulary within static RAM. The 18 icons use background patterns 350–367. The [storm test](../../internal/romkit/rombuild/tidewatch_test.go) still checks eight sprite parts on one row and the same 11 hits with effects on and off.

The Broodpod split with Cold Front, Drum and Compass originally exceeded the frame budget. Skipping weaker targets before checking their range brought the measured peak to 57,698 of 59,736 T-states. The latest video write in the probes was at 13,003 of 15,960 blanking T-states with peak traffic of 29 data bytes. These are sampled bounds for the pier. Recheck before increasing the enemy count or adding boss effects.

The standalone player also opened the pack with the woven Net, five coins and the Barnacle wave selected. The first scripted window teardown produced an X11 BadWindow error. A repeat with a normal window close request exited cleanly.

The site built and checked 19 pages. Five site tests passed. Both extracted archives built. Tidewatch reproduced the starter hash and Red Suns retained its earlier hash. These checks cover the Linux desktop, automated tests and emulator replays. Physical hardware, native Windows and macOS and independent reader testing remain unverified.

```sh
go test -count=1 -v ./internal/romkit/rombuild ./romkit/examples/tidewatch -run '^Test(Tidewatch|PierCheckpoint|MaintainedWorkspacesBuildFromCopy|ExampleAssetDeclarationsAreCurrent)'
go test -count=1 ./internal/romkit
go vet ./internal/romkit/rombuild ./romkit/examples/tidewatch ./internal/smsengine/gui/editor/...
go run ./internal/uigen -all -check
python3 .agents/skills/verify-frontend/scripts/deps.py
go build -o romkit/build/bin/ ./cmd/smsengine-cli ./cmd/smsengine
env EGL_PLATFORM=x11 xvfb-run -a -s '-screen 0 1280x960x24' go test -count=1 ./internal/smsengine/... ./cmd/smsengine ./cmd/smsengine-cli
romkit/build/site-env/bin/python docs/site/build.py
romkit/build/site-env/bin/python docs/site/check.py
romkit/build/site-env/bin/python -m unittest discover -s docs/site
```
