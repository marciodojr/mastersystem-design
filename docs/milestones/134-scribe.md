# 134. Meet the scribe

[Roadmap](../roadmaps/v1.21.0.md#134-meet-the-scribe) · [Play guide](../../romkit/examples/grimoires/README.md#meet-the-scribe) · [Startup prototype](133-third-page-budget.md)

The old scribe knows what is missing before he knows where the names came from. Reading the arch with Light changes his answer. Speaking to him sets no quest flag, teaches no spell and never blocks the main journey.

| Before the ceremony, west 272 | After Light, lit 980 |
|---|---|
| ![The ivy hides the last names](../images/grimoires-scribe.png) | ![These names are from Velis](../images/grimoires-scribe-velis.png) |

The approved [scribe 02](../games/grimoires/art/characters/scribe/README.md) and [ivy 01](../games/grimoires/art/objects/ivy/README.md) replace three flower cells. SMS Engine previews and saved reductions agreed. All three patterns are distinct even with flips. The [sheet test](../../internal/romkit/artwork/convert_test.go) checks the recipes against the project. Only the feet and stone are solid. The [game test](../../internal/romkit/rombuild/grimoires_test.go) checks approaches from east, west and south, the stone, both replies and road crossings on rows 15–17.

## Cartridge and startup

The [banked compiler](../rom-development/20-go-rom-contract.md#cartridge-selection) places required assets first. [Cold and dirty restart tests](../../internal/romkit/rombuild/gocompile/banks_test.go) cover a nonzero bank 3 offset, restoration of bank 2, sparse initializers and fragmented space. Fixed projects retain inline startup. The marker cartridges at 64, 128, 256, 512 and 1,024 KiB showed green before and after reset in Genesis Plus GX.

| 64 KiB build | Unchanged game, new compiler | With scribe and ivy |
|---|---:|---:|
| Code / resident assets / directory (B) | 20,841 / 6,879 / 40 | 20,963 / 6,879 / 40 |
| Fixed free (B) | 4,992 | 4,870 |
| Bank 2 / 3 free (B) | 621 / 4,110 | 525 / 3,998 |
| Static RAM / stack budget (B) | 2,956 / 126 | 3,068 / 126 |
| Background patterns | 444 / 448 | 447 / 448 |

Two builds of each version agreed byte for byte. The compiler-only ROM had checksum `8f7d`, SHA-256 `6f8dbbb84a1100c8e633800a95625457d6eb7e18932b74115fed2f1e5603c31a`. The playable ROM has checksum `b779`, SHA-256 `a9752d9797fc743960618913e93c9064b564dfac4b5afa59ff0193590689b4c8`. Its 430 editable and 17 generated patterns leave **one slot**. Plan to reuse existing page and flame art for Fire. No prototype shortcuts are present.

## Replay results

SMS Engine headless and Genesis Plus GX v1.7.4 20221128 (Master System II, NTSC-U, BIOS and overscan off) ran the same inputs including reset. Before adding the scribe, the direct tablet route and both bell detours matched at 30 of 31 sampled frames. The final build matched at 46 of 48 across six routes, comparing each RGB channel at the nearest Master System level. In both builds SMS Engine gate 6400 matched GX 6399. In the final build SMS Engine west 300 also matched GX 299. These are adjacent-frame matches, not identical timing.

The west approach held Button 1 through the first message. The east approach showed the same clue. The post-Light visit named Velis. The longer routes skipped the scribe, reached the city and returned to the keeper with both clue orders. These checks do not establish hardware compatibility or whether a new player will notice the stone.

## Reproduce

From the repository root in Bash with the [ROM validation prerequisites](../../.agents/skills/validate-rom/SKILL.md), use the original homeward inputs and the current project:

```bash
work=$(mktemp -d)
cp -R romkit/examples/grimoires/{cmd,smsengine.json} "$work/"
go run ./cmd/smsengine-cli rom build -o "$work/game.sms" "$work/smsengine.json"
git show 2d2211ae:docs/milestones/132-homeward-journey.md |
  sed -n '/^replayJourney() {/,/^hint=/p' > "$work/routes"
source "$work/routes"
replayJourney direct "$directTablet" 1542 3000 3100
replayJourney bell "$tabletDetour" 4522 5890 6114 6496 6592 6710 6730 6766 6838 6874 7066 8120 8160 8204 8304
replayJourney gate "$gateDetour" 808 5612 5980 6400 6772 7000 7820 7856 7892 7992
leftVisit="wait:100 up:32 wait:6 right:48 wait:6 up:32 wait:6 right:8 wait:6"
rightVisit="wait:100 up:32 wait:6 right:64 wait:6 up:32 wait:6 left:8 wait:6"
after="$book right:152 wait:6 up:16 wait:6 $cast $tap down:16 wait:6 left:40 wait:6 up:32 wait:6"
replayJourney west "$leftVisit 1:44 wait:6 $tap" 240 272 300 330 430
replayJourney eastSide "$rightVisit $tap $tap" 254 286 322 422
replayJourney lit "$after $tap $tap" 798 912 950 980 1080
SMS_REPLAY_DIR="$work" go test -count=1 -timeout 12m -v ./internal/romkit/rombuild -run '^TestReplayGXRoute$'
```
