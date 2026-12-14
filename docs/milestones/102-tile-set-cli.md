# 102. Build and place sets from the CLI

[Roadmap](../roadmaps/v1.17.0.md#102-build-and-place-sets-from-the-cli) · [Reproduce the complete workflow](../guides/import-tile-sets.md) · [M101 storage baseline](101-pattern-reuse.md)

## What changed

Both executables route `tilesets convert`, `tilesets inspect`, `tilesets place` and the `library tilesets` actions to the [same handler](../../internal/smsengine/cli/tileset.go). The [import planner](../../internal/romkit/tileset/plan.go) prepares a separate graphics catalog and copies the destination layer. It validates the workspace and computes the full shared room budget. The [portable layout](../../internal/romkit/tileset/layout.go) ties sheet positions to the ordered library patterns by SHA-256. The destination assigns its own local IDs.

A preview creates a new directory and returns a JSON report. Apply recomputes the plan and checks the token against the absolute project path, original project bytes, set contents, conversion settings, proposed edits and publication destination. The CLI rechecks the manifest before replacing it with a temporary file in the same directory. Reusing an identical set without changes skips the write. A different drawing under the same name is rejected. Local library publication uses the existing immutable snapshot workflow.

## Observed results

- Ran the [walkthrough](../guides/import-tile-sets.md) without a display on a disposable Grimoires copy. The automatic 16 × 16 result had RGB root mean square error 16.61 and zero palette ties. Both executables produced identical PNG previews. Set creation allocated IDs 310–313 with no room changes. Dungeon placement reused all four IDs and changed only the four selected base cells.
- The full project used 313 editable patterns and nine generated patterns, leaving 126 of 448 slots. The printed budget covers pattern storage. It does not predict whether a particular ROM will link.
- Published the set to a scratch library and imported it with its layout into a second project. The previews matched. The [CLI tests](../../internal/smsengine/cli/tileset_test.go) also reconstructed a mirrored pair with a different starting tile ID, checked both target layers, cancellation, stale tokens, repeat imports, palette and name conflicts, out-of-bounds placement and a simulated rename failure. Exactly 448 slots passed. A 449th failed without changing the manifest.
- [Correction tests](../../internal/romkit/artwork/corrections_test.go) reproduced a shared edit through a mirrored occurrence and a local edit that split just one occurrence. Conflicting writes to the same shared pixel failed.

## Disposable ROM check

Two builds of the walkthrough project on base `e52d241` with the M102 changes produced 65,536 bytes, boot checksum `670b` and SHA-256 `94c3b268413c5212d3ea977c294c1ce0f087db329cd8dd9dda2d157a73ca1a2f`. The checked-in game remains unchanged. This trial checks conversion and placement. Final art review and the full return routes remain in milestone 107.

At frame 1234, a temporary SMS Engine machine probe compared the 16 × 16 area starting at pixel (40, 80) with `review/preview.png`. All 256 pixels matched exactly. Genesis Plus GX v1.7.4 20221128 matched all 256 at two bits per channel. Its RGB565 capture returned 82 or 172 for some channels where the PNG uses 85 or 170. The opening captures at frames 100 and 1334 matched byte for byte across reset. The core used NTSC-U Master System II with BIOS and overscan disabled. Physical hardware was not tested.

To reproduce the independent check after the walkthrough, set `book` and `road` from [the M98 route](98-return-journey.md#reproduce-the-captures) and keep the walkthrough's `work` directory.

```sh
python3 .agents/skills/validate-rom/scripts/check.py --banked --expect-kib 64 \
  "$work/game.sms" --out "$work/replay" --route "$road wait:30 reset:100" \
  --capture 100 1234 1334
cmp "$work/replay/100.ppm" "$work/replay/1334.ppm"
```
