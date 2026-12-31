# 175 · Bring the fleet home

[Roadmap](../roadmaps/v1.27.0.md#175-bring-the-fleet-home) · [Dependency 174](174-pack-for-a-siege.md) · [Lesson 6](../guides/tidewatch/06-fleet.md) · [Practice 06](../../romkit/examples/tidewatch/checkpoints/06-fleet.json)

**Complete locally.** On the empty left pad, X starts the [voyage](../../romkit/examples/tidewatch/starter/cmd/voyage.go). Earlier practice modes and the independent refit loop remain available. Each shore opens with eleven coins and two hearts. Two more offers in each pack row unlock at each shore. Right after a victory carries purchases into the next wave on that shore. Z restores the planning snapshot. A new shore resets the budget, towers and pack.

## Maps and counters

Lantern Pier uses the walk and Solid path from the project. In Twin Locks, walkers enter alternately at (4,12) and (4,16) and meet at (12,14). On Storm Steps the upper and lower approaches take turns opening. They join at (16,14). Each entrance moves two tiles east to allow two tiles of vertical travel within the original 232-pixel route. The two new maps use a shared lookup table rebuilt at shore entry. The [map artwork](../../romkit/examples/tidewatch/starter/smsengine.json) and the turns in Go must agree.

Mixed waves use two consecutive groups to keep the Broodpod's spare slot available. The player sees the second group before launching. There is no income bonus or shopping break between groups. The last fight leads to a separate Homecoming scene with a flagship and nine instances of the editable boat.

| Boss | Warning and response | Observed result |
|---|---|---|
| Harbor Crab | A double snap, two triangles and raised claws signal the front guard. Keep the gun on the bend or pierce the shell with Chisel. | Both builds stopped the Crab and four escorts. Selling the gun cost both hearts. |
| Ink Queen | The noise swells as the lower bridge darkens. Keep a Flare covering the merge. | Both builds revealed the two Inklings. Retry restored the defense and repeated the warning. |
| Storm Eel | The pads light up and a burst of noise warns of the jam before the Rays. | Echo and a timed Spare fuse both worked. In the cartridge test, the same Double Time build without its fuse lost to the Eel. |

## Desktop and artwork

On Linux with Xvfb and X11 EGL, opened a disposable copy of Practice 05 in the editor. Painted a three-pixel stripe and five-pixel pennant on the first tile of Fleet. Saved and reopened the project. The [checkpoint test](../../romkit/examples/tidewatch/course_test.go) checks those eight pixels, unchanged maps, walk and sound, and the distinct boss effects. The saved project and compact checkpoint built byte-identically. The [recordings](../guides/tidewatch/images/06-fleet/) show the edit, launch, prices, Breach and Drum purchase. The [three cues](../guides/tidewatch/audio/06-fleet/) are trimmed 44.1 kHz stereo captures from the second route in Genesis Plus GX.

Checked the sixth recovery entry at 1160 × 820 and 848 × 620. At the smaller size created Practice 06 via **Open as new practice**. Its manifest matched the checkpoint, and its CLI build and **Build & Play** on the authored copy matched the Lesson 6 image. The standalone player also entered the campaign and reached Chisel at five coins. The [course isolation test](../../internal/smsengine/gui/editor/desktop_course_test.go) checks recovery alongside Red Suns and keeps the two shortcuts separate.

## Replays

Built both copies of each 65,536-byte cartridge from separate project directories on d8eeed3e with the local campaign changes. Used the [checkout commands](../../romkit/examples/tidewatch/README.md#check-from-a-checkout) and replaced the disposable manifest for each lesson. Each pair matched. The fixed checksum excludes switched assets, so compare the entire image.

| Project | Fixed checksum | SHA-256 |
|---|---|---|
| Starter | 969b | `ba22c1795c46f7a33af592ec4649175fe1ad1f2a82e0eb552d01d795c9a950ea` |
| Lesson 1 | 96ab | `36af7c14f3e1cb99122bb607b94e3b8022123d44c2edde0dcf0985459141e2e8` |
| Lesson 2 | 96ab | `f7f3f6ba731dc7766d6a55c1f38fa0b2c802ba77874406412d4e18f788630688` |
| Lesson 3 | 8059 | `87c05d7c75b8525ba7b88e9f840c5ef14055d544aa66122455217750e10bb5d3` |
| Lesson 4 | 8059 | `c348389a318eb96b34f77df949db78d17c5be9f42d8650d99c3865aee8ce591c` |
| Lesson 5 | 7d0d | `e903b293ff5460ea489eb43bc01f1a1fcb9d0b63bbb77ceb5d7736dbd5cc497c` |
| Lesson 6 | 7d0d | `9026815b73e72ceccbd6e716f93372199ac056562e2305c15cc9ca0b8558588f` |

Used the [Genesis Plus GX core and settings from 168](168-lantern-pier.md#replays), v1.7.4 20221128, Master System II, NTSC-U, BIOS and overscan disabled. U, D, L and R are directions, Z is Button 1 and X is Button 2. Each input is eight frames held and 16 released. Each dash adds 24 idle frames. Start with 100 idle frames, X and 96 extra idle frames. On subsequent waves press R and wait 48 extra frames, or 96 at a shore change.

Use the following inputs from the bend. All unlisted waves use RZ. Global numbers 11–20 correspond to LOCKS 01–10 and 21–30 to STEPS 01–10.

| Wave | Echo | Fuse |
|---|---|---|
| 1 | `ZZLURZUZLZLZZ` | `ZZLURZLZLZRDZZXZ` |
| 2 | `RRDRZZXZ` | `RRDZRZRZZXZ` |
| 11 | `ZLLZLLZLZLLUZUZRRRDRZZXZ` | `ZLLZLURZUZLZLZRDRZZXZ` |
| 13 | `RZ` | `LUZRRZ` |
| 21 | `ZLLZLLZLZLLURZUZRRRDRZZXZ` | `ZLLZLLZLZLLUZUZRRRLZZXZ----------Z` |
| 22 | `RZ` | `RRDRZZXZ` |
| 24 | `RRLLZZXZZ` | `RRLLZZXZZ` |
| 25 | `RZ` | `RRLZZXZ----------Z` |
| 27 | `RRLLZZXZZ` | `RRLLZZXZZ` |
| 29 | `RZ` | `RRLZZXZ----------Z` |
| 30 | `RZ` | `RRLZZXZ----------Z` |

For Echo only, on waves 10, 20 and 30 play ZZRZ before the normal input to sell the gun and start. Wait 800 extra frames, press Z to retry, then wait 48 extra frames. Both routes wait 1,152 extra frames after waves 5–9 on each shore and wave 30. Other waves wait 810. At the rescue, press Z, wait 120 extra frames, press D, wait 120, sample the return to practice and leave eight more idle frames.

Capture the starting board at 100, each planning board before the listed keys, and each result at the end of its wait. Sample at 96 and 300 frames after launch, also at 594 on the longer waits. On each boss add 168 after launch. For the three deliberate losses include 260 after the sale sequence, the end of the 800-frame wait and the restored planning board. Include the new campaign and return to practice. The first route ran 38,640 frames and the second 37,416. To check the opening of the Echo route, set `work` to a fresh directory containing the Lesson 6 cartridge as `game.sms`. Include one extra idle frame for the final comparison.

```sh
python3 .agents/skills/validate-rom/scripts/check.py --banked --expect-kib 64 "$work/game.sms" --out "$work/first-wave" \
  --route 'wait:100 2:8 wait:112 1:8 wait:16 1:8 wait:16 left:8 wait:16 up:8 wait:16 right:8 wait:16 1:8 wait:16 up:8 wait:16 1:8 wait:16 left:8 wait:16 1:8 wait:16 left:8 wait:16 1:8 wait:16 1:8 wait:826 right:8 wait:65' \
  --capture 100 101 220 221 604 605 808 809 1342 1343 1414 1415
SMS_REPLAY_DIR="$work" go test -count=1 -v ./internal/romkit/rombuild -run '^TestReplayGXRoute$'
```

All **151 Echo and 142 Fuse samples** matched SMS Engine one frame later after rounding RGB565 to SMS levels. Checked the warning, the unarmed loss, restored tower, second approach, changing gates, final scene and new campaign. Echo ended each shore with 80, 55 and 50 coins. Fuse ended with 80, 54 and 42. Each retained both hearts. The [cartridge tests](../../internal/romkit/rombuild/tidewatch_voyage_test.go) read the last balance before the result scene replaces the counters. Both routes produced identical per-tick life, coin, health and remaining counts when repeated with cosmetic effects hidden.

### Earlier projects and reset

Repeated the [five starter routes and four earlier victories](174-pack-for-a-siege.md#cartridge-and-replays) and the Net, Held and Wrap checks from Practice 05. **170 of 172 samples** matched at the same offset. The two exceptions were after reset on the leak and loss paths. Inspected frames 1001–1021 on both. SMS Engine showed the starting board at 1010 and GX at 1011. Comparing GX with SMS Engine one frame later gives differences at 1009 and 1010. Both displayed the original board from 1011 through the rest of that window and at 1074. The [reset test](../../internal/romkit/rombuild/tidewatch_test.go) checks the settled board after the full tile upload. Exact reset timing remains an emulator difference.

## Budget and checks

The starter uses 26,500 bytes of code, 1,674 bytes of resident assets and 25 directory bytes. **4,553 fixed bytes remain.** The two switched banks have 1,277 and 8,487 free bytes. Static RAM uses 3,286 bytes, checked stack 128 and uploaded patterns 424 of 448. At shore changes the boss uses two low sprite slots in pattern memory. Raised claws reuse two patterns absent from the first shore. The full row still fits five walkers, an extra boss part, cursor and spark in eight sprites. The storm pixel test and the 11-hit comparison passed.

| Ready VBlank probe | Peak T-states out of 59,736 | Last video write out of 15,960 |
|---|---:|---:|
| Echo, wave 18 peak | 46,708 | 13,460 |
| Echo, effects hidden | 46,613 | 12,659 |
| Fuse, wave 18 peak | 51,679 | 13,460 |
| Fuse, effects hidden | 51,235 | 12,659 |
| Broodpod with Cold Front, Drum and Compass in refit | 58,062 | 12,545 |

Peak traffic was 29 data bytes. Probes exclude startup, idle polling and full-screen transfers with the display blanked. The closer refit limit leaves 1,674 T-states. Recheck before adding more work to the enemy loop. The website built and checked 20 pages, five site tests passed and both extracted projects built. Tidewatch reproduced the starter hash. Red Suns retained its previous hash.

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

The packaged release, native Windows and macOS, physical hardware and an independent reader remain unverified. The campaign saves edited project data and keeps play progress only for the current run.
