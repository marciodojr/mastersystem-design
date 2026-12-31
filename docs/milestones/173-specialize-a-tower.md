# 173 · Specialize a tower

[Roadmap](../roadmaps/v1.27.0.md#173-specialize-a-tower) · [Dependency 172](172-read-the-wave.md) · [Lesson 4](../guides/tidewatch/04-upgrades.md) · [Finished checkpoint](../../romkit/examples/tidewatch/checkpoints/04-upgrades.json)

**Complete locally.** Down on any of the twelve scouting previews starts the [refit shop](../../romkit/examples/tidewatch/starter/cmd/refit.go) with eleven coins, two empty pads and the selected opponents. This keeps the first six-coin puzzle and the three-coin loans playable. Every tower has two exclusive branches with two [upgrades](../../romkit/examples/tidewatch/starter/cmd/upgrades.go) each. The second purchase adds a star beside the badge. A sale returns the full investment. Retry restores the budget before the purchases.

## Desktop and art

In a disposable Lesson 3 project, painted the arrow tail, glint and chisel edge in Tiles, saved, closed, reopened and ran **Build & Play** on Linux with Xvfb and X11 EGL. The [checkpoint test](../../romkit/examples/tidewatch/course_test.go) checks all eleven changed pixels and the inherited route and walk. The desktop build matched the Lesson 4 hash below. Checked the four recovery entries at 1160 × 820 and 848 × 620. [Course isolation](../../internal/smsengine/gui/editor/desktop_course_test.go) opens, builds and saves the fourth practice copy on a fresh profile and one with a Red Suns shortcut.

The [recordings](../guides/tidewatch/images/04-upgrades/) cover the sheet, both badges, scouting, purchases, a refused branch and the sale. Checked the labels, releases, prices and resulting badges against the recorded desktop. The opening game frame is from the bend Skewer victory. The site rendered and checked 18 pages. The five site tests passed and both extracted projects built. Tidewatch reproduced the starter and Red Suns kept its prior hash.

## Replays

Built the changes to 5df9d727 twice from separate project copies using the [checkout method](../../romkit/examples/tidewatch/README.md#check-from-a-checkout). Substitute the selected checkpoint for the disposable project's manifest. Each pair of 65,536-byte images matched. The [banked header policy](../hardware-decisions/88-banked-rom.md#boot-header-and-integrity) covers the fixed portion of the image. Compare full hashes for changes to switched tiles and maps.

| Project | Fixed checksum | SHA-256 |
|---|---|---|
| Starter | 6c4f | `bf0c4aeea305afc16786c0b8b0c49d45f71ff37f532ed3fc5434f7e0a72e2085` |
| Lesson 1 | 6c5f | `2a4afa81553b323f6afe09e11151933abd56b25f5108c1f5f99182c303258b48` |
| Lesson 2 | 6c5f | `3d3e4bfc95d14f04e48c4690ac1b6a0a2ac0abada21376069bc510d07119d36e` |
| Lesson 3 | 5694 | `166c2c5e725fd6d25ddcbcb72af156c9439451eab2fa16199521191d655efbdd` |
| Lesson 4 | 5694 | `8ee8e04cd67c7cf2a14ecb7acd79f225925f6af1bd243ae262f2c7a38291cecf` |

Used the [same Genesis Plus GX version, options and comparison as 168](168-lantern-pier.md#replays) with the banked check. Each route starts with 100 idle frames. U, D, L and R are directions, Z is Button 1 and X is Button 2. Hold each for eight frames and release for 12, replacing the last release with 800 idle frames. For Skewer use the following route.

```sh
python3 .agents/skills/validate-rom/scripts/check.py --banked --expect-kib 64 "$work/game.sms" --out "$work/Skewer" \
  --route 'wait:100 left:8 wait:12 right:8 wait:12 down:8 wait:12 1:8 wait:12 1:8 wait:12 left:8 wait:12 up:8 wait:12 1:8 wait:12 up:8 wait:12 1:8 wait:12 right:8 wait:12 1:8 wait:800' \
  --capture 100 101 160 161 240 241 260 261 280 281 300 301 600 601 1120 1121
SMS_REPLAY_DIR="$work" go test -count=1 -v ./internal/romkit/rombuild -run '^TestReplayGXRoute$'
```

The [cartridge tests](../../internal/romkit/rombuild/tidewatch_refit_test.go) list the input strings for all 24 upgrades, both extra Bolt comparisons, the supported Cold Front and solo Breach. Checked the displayed names, prices, purse before and after each purchase, final coins and hearts. On the same nine-coin spend, Skewer won against Barnacles 7/2 and lost against Shellbacks 2/0. Breach finished 6/1 and 4/2 respectively. Against Barnacles, Mist ended with nine coins and no hearts. Cold Front finished with nine coins and both hearts.

| Additional Lesson 4 route | Result |
|---|---|
| LRDZZLUZURZRZUZXX | LOCKED held the balance at four, AT MAX at two. Undo restored eleven. |
| LRDZZLUZURZRZZXZ | Cancelled the nine-coin refund and reopened it with two coins. |
| LRDZZLUZURZRZZXZZ | Confirmed the sale and recovered eleven. |
| LDZRRZLUZUZLZLZLLUZUZ | Double Time required two coins. The last coin stayed in the purse. |
| LRRDZZLUZUZRZ, 760 extra idle frames, ZDU | Lost, retried and left both modes. Balances returned to eleven, three and six. |
| LRDZZLURZZXZZDU | Cancelled and accepted the seven-coin refund, then returned to the regular shop. |

For each Lesson 4 route let F be 80 plus 20 times the number of keys. Compared frames 100 through F−20 at intervals of 20 and F plus −6, 72, 250, 280, 320, 368, 400, 500, 600 and 800. The extended retry instead used 100 through 360 every 20, then 820, 1030, 1140 and 1240. All 855 samples across 34 routes matched the next SMS Engine frame after rounding RGB565 to SMS levels. Menu redraws span several blanks, so wait for the new prompt before reading a price.

Replayed the five [starter routes](168-lantern-pier.md#replays) through retry and reset. Compared 100, 140, 180, 400, 510, 520, 540, 580, 620, 900, 930, 970, 990 and 1010. Lessons 1–3 each used RZZZ at frames 100, 140, 300, 510 and 900. These 85 samples also matched with the one-frame offset. No physical console, native Windows or macOS or independent reader run.

## Capacity and checks

The previous starter had 3,732 fixed bytes free. Moving the tiles and map to the existing [64 KiB Sega layout](../rom-development/20-go-rom-contract.md#cartridge-selection) left 18,396 fixed bytes before the upgrade work. The new starter uses 17,751 bytes of code, 844 resident asset bytes and ten directory bytes. **14,147 fixed bytes remain.** The two switched banks have 3,645 and 12,681 free bytes. Static RAM uses 3,703 bytes, checked stack 82 and uploaded patterns 350 of 448. Badges and stars use the background. Sprite patterns stay at 40–76.

The busiest tested update took 53,705 of 59,736 T-states with Cold Front, a Drum and the Broodpod split. The latest data write was at 12,422 of 15,960 blanking T-states. Peak traffic was 29 data bytes. The [storm test](../../internal/romkit/rombuild/tidewatch_test.go) still covers eight sprites on a row and the same 11 hits with and without effects. Remeasure the crowded cases with items and sound.

The first desktop suite reported a segmentation fault after the tile preview rendering subprocess printed PASS. The isolated test and complete rerun passed on Linux. The cause was not established.

```sh
go test -count=1 -v ./internal/romkit/rombuild ./romkit/examples/tidewatch -run '^Test(Tidewatch|PierCheckpoint|MaintainedWorkspacesBuildFromCopy|ExampleAssetDeclarationsAreCurrent)'
go test -count=1 ./internal/romkit
go vet ./internal/romkit/rombuild ./romkit/examples/tidewatch ./internal/smsengine/gui/editor/...
go run ./internal/uigen -all -check
go build -o romkit/build/bin/ ./cmd/smsengine-cli ./cmd/smsengine
env EGL_PLATFORM=x11 xvfb-run -a -s '-screen 0 1280x960x24' go test -count=1 ./internal/smsengine/gui/editor/tiles -run '^TestSheetPreviewRendering$'
env EGL_PLATFORM=x11 xvfb-run -a -s '-screen 0 1280x960x24' go test -count=1 ./internal/smsengine/... ./cmd/smsengine ./cmd/smsengine-cli
romkit/build/site-env/bin/python docs/site/build.py
romkit/build/site-env/bin/python docs/site/check.py
romkit/build/site-env/bin/python -m unittest discover -s docs/site
```
