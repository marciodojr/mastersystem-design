# 133. Budget the third page

[Roadmap](../roadmaps/v1.21.0.md#133-budget-the-third-page) · [Disposable prototype and timing test](../../patches/grimoires-133.patch) · [Five-room baseline](132-homeward-journey.md#cartridge-budget)

**The three-page experiment fits in 64 KiB.** The stock compiler missed by 505 fixed bytes. The prototype instead stores the initial contents of static RAM in a switched bank. This leaves 4,409 fixed bytes for the rest of the quest. It does not add graphics slots. [Milestone 134](134-scribe.md) adopted the startup optimization without the test shortcuts.

## What fits

| Resource | Released game | Same game, switched startup | Three-page prototype |
|---|---:|---:|---:|
| Code including startup | 25,090 B | 20,841 B | 21,424 B |
| Resident assets + directory | 6,879 + 40 B | 6,879 + 40 B | 6,879 + 40 B |
| Fixed free | 743 B | 4,992 B | 4,409 B |
| Bank 2 / bank 3 free | 621 / 7,066 B | 621 / 4,110 B | 621 / 3,652 B |
| Static RAM / stack budget | 2,956 / 126 B | 2,956 / 126 B | 3,414 / 126 B |
| Background patterns | 444 / 448 | 444 / 448 | 444 / 448 |

The [original inline startup](../../internal/romkit/rombuild/gocompile/runtime.go) emits individual stores for nonzero initializers. Dialogue is expensive this way. Eight more 28-character rows cost 448 bytes of static RAM because each glyph occupies a two-byte slot. Five flags or counters use another ten. With the stock startup the prototype takes 26,338 bytes of code.

The experiment places one contiguous RAM image **after** the normal switched assets. At boot, select its bank, copy it to $C000 with LDIR, restore bank 2 and initialize the mapper shadow. This trades 2,956 switched bytes for 4,249 fixed bytes on the unchanged game. The prototype leaves 682 bytes under the kit’s 4 KiB static limit. Another 12 full dialogue lines would use 672 of them, before any more state.

**Production follow-up:** keep the old path for fixed ROMs and when the image would not fit a switched gap or save fixed space. Test nonzero RAM, mixed byte and word initializers, reset, bank restoration and a full bank layout. The patch deliberately lacks that selection policy. Do not apply it wholesale to the kit.

**Art allowance:** budget at most four additional 32-byte patterns total, for example two for the scribe, one for ivy and one for the brazier. Reuse existing flame, page and vegetation patterns where possible. This leaves 493 bytes in bank 2 if the tile record grows in place and no additional patterns are generated. Count generated variants again after each edit. If a distinct guard or effect needs more, reclaim or reload patterns before adding it. No new drawing was made or approved here.

The guard borrows sprite slot 4, used by the bridge moth in another room. Its row at y=112 cannot overlap the forest moth at y=64. The forest still uses slots 0–7 during a cast. By inspection the unchanged [whip phase](132-homeward-journey.md#cartridge-budget) remains the peak at 44 slots and eight sprites on one line. The guard is a stationary star with contact damage, not the final patrol.

## Controller observations

Two clean exports of `2d2211ae` plus the patch produced the same 65,536-byte ROM, header checksum `7b25`, SHA-256 `1b9539afeff01d9faedc57ecb4626e5943f8c48d9004aba20cdaab56d0ea63f9`. The unmodified build matched the [released digest](132-homeward-journey.md#cartridge-budget). All eight unmodified Grimoires tests passed.

SMS Engine and Genesis Plus GX v1.7.4 20221128 ran the same six routes on the prototype (Master System II, NTSC-U, no BIOS or overscan). Each ends in a reset. Physical hardware and first-time players were not tested.

- Without the extra pedestal interaction, the direct route showed the tablet at 1542 and returned to the village. Both longer clue orders reached the city and returned to the keeper. The tablet-first detour showed the confession at 6710 and 6766, the acknowledgment at 6838 and the keeper’s explanation at 8160. The gate-first route showed the explanation at 7856.
- In the fixture only, examine the emptied pedestal again for Wind and Fire. Hold Button 1 for 24 updates away from interactions, then release. The forest HUD read Light, Wind, Fire and Light at 1106, 1136, 1166 and 1232. Button 2 on Fire removed the guard by 1202. The spell borrows Light’s effect.
- At the gate the fixture uses facing instead of a choice menu. North gave “THE HALL HEARS OUR NAMES” at 870; east gave “ONLY FAMILIES MAY ASK” at 850. These check dialogue and state costs, not the final decision or NPC behavior.

After rounding RGB channels to the nearest multiple of 85, 43 of 47 full frames matched at the same number. SMS Engine’s gate 6400 and both village 830 captures matched the preceding GX frame. Fire 1106 differed only around the traveler (x=128–140, y=120–135); neither adjacent GX frame matched fully. The next sample at 1136 matched.

The [ready-VBlank harness](../../romkit/examples/grimoires/audio_test.go) sampled the six input sequences before reset, excluding the first 60 polls. Both images peaked at 52,619 of 59,736 T-states between polls. Latest non-transfer video writes were 17,199 (baseline) and 17,209 (prototype), below the 20,381 regression bound but **past nominal VBlank**. These are sampled results, not a hardware safety guarantee. The [bank marker checks](96-cartridge-sizes.md#reproduce-the-marker-test) passed at 64–1,024 KiB in the patched export, with green GX screens identical before and after reset.

## Reproduce the checks

Run in Bash from the repository root. Keep the prototype in disposable exports.

```bash
set -e
root=$PWD
work=$(mktemp -d)
echo "$work"
for name in first game; do
  mkdir "$work/$name"
  git archive 2d2211ae -- cmd internal romkit go.mod go.sum | tar -xf - -C "$work/$name"
  (
    cd "$work/$name"
    manifest=romkit/examples/grimoires/smsengine.json
    if [ "$name" = first ]; then
      go run ./cmd/smsengine-cli rom build -o "$work/base.sms" "$manifest"
    fi
    git apply "$root/patches/grimoires-133.patch"
    go run ./cmd/smsengine-cli rom build -o "$work/$name.sms" "$manifest"
    go test -count=1 -v ./romkit/examples/grimoires -run '^TestGrimoiresDungeonBudget$'
  )
done
cmp "$work/first.sms" "$work/game.sms"
sha256sum "$work/"*.sms
```

Reuse the [M132 route definitions](132-homeward-journey.md#reproduce-the-checks) from the pinned revision, stopping before its replay calls. The helper adds frame 100 and the final reset.

```bash
git show 2d2211ae:docs/milestones/132-homeward-journey.md |
  sed -n '/^replayJourney() {/,/^hint=/p' > "$work/routes"
source "$work/routes"
replayJourney direct "$directTablet" 1542 3000 3100
replayJourney bell "$tabletDetour" 4522 5890 6114 6496 6592 6710 6730 6766 6838 6874 7066 8120 8160 8204 8304
replayJourney gate "$gateDetour" 808 5612 5980 6400 6772 7000 7820 7856 7892 7992
fixture="${book%down:16 wait:6} $tap $tap down:16 wait:6"
walk="$fixture right:152 wait:6"
replayJourney public "$walk up:16 wait:6 $tap $tap" 600 830 870 900
replayJourney private "$walk $tap $tap" 830 850
replayJourney fire "$fixture right:184 wait:6 right:24 wait:28 right:112 wait:6 $cast right:48 wait:6 $turn $turn $cast $turn wait:40" 862 1106 1136 1166 1202 1232 1272
(
  cd "$work/game"
  SMS_REPLAY_DIR="$work" go test -count=1 -timeout 12m -v ./internal/romkit/rombuild \
    -run '^(TestM133Timing|TestReplayGXRoute)$'
)
```

The replay test writes SMS Engine captures beside GX captures. Compare the images separately; the test checks the input report and ROM hash, not pixel equality.
