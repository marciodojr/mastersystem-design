# 125. Meet the bellringer

[Roadmap](../roadmaps/v1.20.0.md#125-meet-the-bellringer) · [Two-button prototype](124-two-spells.md) · [Play the village](../../romkit/examples/grimoires/README.md#meet-the-bellringer)

The bellringer stands between the bell and the east gate. From (24, 13) face north and press **Z**. He remembers a single toll from the ruins. Speak to him before or after the ceremony, or walk straight past him. His story never changes the keeper’s answers. The bell itself stays silent until [the reply](../roadmaps/v1.20.0.md#131-answer-the-bell).

| Before the ceremony | After learning Light |
|---|---|
| ![The bell, its cut rope and the bellringer to the left of the gate](../images/grimoires-bell.png) | ![The bellringer says OUR ROPE WAS ALREADY CUT](../images/grimoires-bellringer.png) |

## Artwork and placement

| [Signal bell · 01](../games/grimoires/art/objects/signal-bell/README.md) | [Bellringer · 02](../games/grimoires/art/characters/bellringer/README.md) |
|---|---|
| <img src="../games/grimoires/art/objects/signal-bell/concept.webp" width="220" alt="Brass bell under a red roof, with a short frayed rope"> | <img src="../games/grimoires/art/characters/bellringer/front.webp" width="220" alt="Bareheaded villager with clasped hands, a plain tunic and long trousers"> |
| [16 × 24 recipe](../games/grimoires/art/objects/signal-bell/recipe.json) · scenery at (21, 10) | [8 × 16 recipe](../games/grimoires/art/characters/bellringer/recipe.json) · scenery at (24, 11) |

Both approved studies use the [village](../games/grimoires/art/environments/village/README.md) colors. The second bellringer study gives him a bare head, lean silhouette and simple belted tunic. At native size his hair distinguishes him from the white-haired keeper. The rim, short rope and gap above the feet are visible beside the larger arch.

To reproduce the imports, start with a fresh copy of the [game](../../romkit/examples/grimoires/smsengine.json) from `98da2441`. Follow [conversion](../../.agents/skills/convert-tile-set/SKILL.md) and [placement](../../.agents/skills/place-tile-set/SKILL.md) for the bell first, then the bellringer. Use the WebP and recipe from each record, slot 0 (Village daylight) and the coordinates above with `--room village --layer scenery`. Inspect each saved set before placing it. The preview and saved layout and PNG matched byte for byte. Only the eight empty scenery cells gained artwork. The village flowers and their forest uses keep the original patterns.

The two sheets need six and two distinct patterns. Flip reuse saves zero bytes. Eight more generated patterns combine them with the map. The [library](../../romkit/library/README.md#go-example-tile-sets) keeps both as named groups. In the village terrain only the feet at (21, 12), (22, 12) and (24, 12) gained solid flags. The path behind them on row 11 and the approach on row 13 remain open.

## Verification

On `98da2441` with these changes, two builds produced the same 65,536 bytes. The banked checksum is `6d40` and SHA-256 is `9a64f4053fd943faba6e74e1bfdceccb33981f796e75620811cd85e8168e801f`.

| Measurement | Result |
|---|---|
| Code, resident assets, directory | 18,047 B, 4,660 B, 25 B |
| Free space in fixed area and switched banks | 10,020 B fixed, 907 B and 14,831 B switched |
| Static RAM and stack bound | 928 B and 98 B |
| Background usage | 321 editable + 17 generated = 338 of 448 slots, 10,816 B |
| Longest sampled quest update | 55,449 of 59,736 T-states |
| Latest sampled non-transfer video write | 20,339 T-states, below the 20,381 regression limit and beyond [nominal VBlank](98-return-journey.md#limits) |

The [ROM test](../../internal/romkit/rombuild/grimoires_test.go) checks the two dialogue lines, holding Z, facing the gatepost, closing the panel, all three crossings, the inscription and both clue orders. The [recipe checks](../../internal/romkit/artwork/convert_test.go) replay both conversions. The [library check](../../internal/romkit/rombuild/example_tile_sets_test.go) compares every additional sheet with its published group. The CLI and editor import tests now measure the four additional patterns for a pillar study against the loaded project.

## Replay the village

Run these commands from the repository root. For the five longer [return routes](98-return-journey.md#reproduce-the-captures), also run the block starting at `road=` in that record before the final Go test. Keep this build and the same shell. Each route includes a reset and 100 frames of idle time.

```sh
work=$(mktemp -d)
cp -R romkit/examples/grimoires/cmd romkit/examples/grimoires/smsengine.json "$work/"
go run ./cmd/smsengine-cli rom build -o "$work/game.sms" "$work/smsengine.json"
replayJourney() {
  name=$1
  route=$2
  shift 2
  python3 .agents/skills/validate-rom/scripts/check.py --banked --expect-kib 64 \
    "$work/game.sms" --out "$work/$name" --route "$route reset:100" --capture 100 "$@"
}
book='wait:100 up:32 wait:6 left:8 wait:6 up:40 wait:6 right:16 wait:6 up:8 wait:6
1:8 wait:28 1:8 wait:28 1:8 wait:28 left:16 wait:6 down:24 wait:6 left:48 wait:6
up:8 wait:6 1:8 wait:28 1:8 wait:28 1:8 wait:28 down:16 wait:6'
before='wait:100 up:32 wait:6 right:72 wait:6 up:32 wait:6'
after="$book right:128 wait:6 up:32 wait:6"
talk='1:36 wait:6 1:36 wait:6 1:36 wait:6'
replayJourney before "$before $talk" 216 254 290 332 380 480
replayJourney after "$after $talk" 764 800 842 890 990
replayJourney cross 'wait:100 up:32 wait:6 right:128 wait:6 right:24 wait:28 left:24 wait:28' 272 273 274 275 276 324 376 476
SMS_REPLAY_DIR="$work" go test -count=1 -v ./internal/romkit/rombuild -run '^TestReplayGXRoute$'
```

SMS Engine and Genesis Plus GX v1.7.4 20221128 (SMS II, NTSC-U, BIOS and overscan off) agreed on all 13 village samples at SMS color precision. Both showed `ONE RING CAME FROM THE RUINS` at 290 and 800, then `OUR ROPE WAS ALREADY CUT` at 332 and 842. The road returned at 380 and 890. The Linux Xvfb desktop run with `EGL_PLATFORM=x11` showed the same exchange using arrows and Z.

Across all eight routes 69 of 77 captured frames matched. GX blanked on crossing frame 274 and SMS Engine on 275. They agreed by 276 and on the held landing, return and reset. The other six differences were local to the traveler at 1638 on both gate routes and the flying moth at 2066/2102 and 3010/3046 on the chamber detours. The [prior cartridge](107-dungeon-fragment.md#cartridge-measurements) showed differences at the same points. Both clue orders still led to the keeper with or without the chamber. The defeat route restarted successfully. GX produced non-silent stereo audio. Physical hardware, a physical controller and first-time player discovery remain untested.
