# Import approved artwork as editable game graphics

[Optimized Tile Sets proposed for v1.17.0](../roadmaps/v1.17.0.md) · Sprites and animations unscheduled · [Roadmap](../roadmap.md#future-release-proposals) · [Grimoires drawing workflow](../games/grimoires/art/README.md)

An artist selects a subject from an approved picture, sets its size and previews it with the project’s colors. The importer proposes editable patterns, sprite parts or timed frames. The artist can fix lost details at game size before applying anything. Keep the source image out of the ROM.

## What can be automated

| Input | Candidate output | Decisions the artist supplies |
|---|---|---|
| Illustration or isolated prop | A complete indexed Tile Set and a reusable layout for Map | Crop or mask, target dimensions, background palette and details to preserve |
| Transparent pose | Sprite built from nonempty 8 × 8 parts | Anchor, silhouette, part priority and any cleanup |
| Separate pose files or an imported strip | Ordered sprite references and a looping or one-shot animation | Frame rectangles, common anchor, order, durations in VBlank ticks and loop choice |

A single view leaves hidden surfaces, new poses and movement timing unspecified. Start with authored key poses. An optional tool to suggest missing poses would need its own visual review before conversion. Keep hitboxes, collision, behavior and game code under explicit author control.

## Feasibility check

A read-only Go experiment at `22c5cb7` sampled the [traveler pose sheet](../images/grimoires-traveler.png) and compared it with the [project](../../romkit/examples/grimoires/smsengine.json). This is a controlled test of an enlarged pixel drawing. Quality when reducing a painted illustration still needs a trial.

- Use four columns in south, north, west, east order and three rows in standing, stride 1, stride 2 order. For zero-based column `c` and row `r`, the first pixel block starts at `(144c + 32, 176r + 8)`. Sample the center of each 10 × 10 block over an 8 × 16 pose.
- Treat the known sheet background `#8498B0` as transparent. Match opaque colors to the first matching nonzero entry of palette 1. Split each pose into head and body and compare with the corresponding sprite parts.
- All **12 poses** matched visually, including transparency. The 24 parts yielded 16 unique patterns. **1,503 of 1,536** indices matched. Entries 11 and 14 both encode color 62. The 33 ambiguous pixels show why replacing existing art should preserve a matching original index and flag ambiguous replacements. An RGB image alone cannot recover that choice.

## Suggested delivery order

1. **Static tiles first.** Build a display-free Go converter under `internal/romkit`. Accept PNG and the existing WebP studies. Record the digest of each source drawing, crop, optional mask, target grid, palette selection, overrides and algorithm version. Sample exact pixel grids directly. For paintings, reduce covered areas to the target footprint, then map colors to the selected [SMS palette](../rom-development/14-kit-tooling-and-asset-contracts.md#mode-4-export) with deterministic tie breaking. Require a background for uncovered map pixels. Show the source, candidate at 1× and enlarged grid, color error and reuse counts.
2. **Optimize and reuse the whole set.** Compare indexed 8 × 8 patterns under all eight [orientations](../../internal/romkit/tilemap/tilemap.go). Retain the transform per cell so the layout reproduces the artwork. Measure editable patterns and exported slots separately. Horizontal and vertical flips are free in the name table. Quarter-turns can require another pattern. Verify savings on a sheet with known equivalences.
3. **Use SMS Engine for production.** Deliver repeatable CLI operations for preview, correction, optimized Tile Set creation and placement. Build repository skills around those operations. Use the same implementation in the workspace. Follow the [v1.17.0 plan](../roadmaps/v1.17.0.md) to produce a small broken pillar fragment for the [Grimoires dungeon](../games/grimoires/art/environments/dungeon/README.md).
4. **Edit the assembled sheet.** Preserve layout and orientation after optimization. Extend [multi-tile editing](105-tile-set-editing.md) so artists can correct a seam, choose between one occurrence and all shared uses, and place a block in Map.

## Later extensions

1. **Sprites.** Use an explicit mask or alpha threshold. Reserve palette 1 index zero for transparent pixels. Snap each part relative to the chosen origin. Reuse identical patterns, omit empty parts and preserve ordering. Check [actor encoding](../../internal/romkit/actor/encode.go) before applying. Grimoires already has 309 editable patterns. A new sprite pattern appended at the end needs an identical slot below 256 or a deliberate allocation in the lower range. Report conflicts without moving existing patterns.
2. **Animations.** Keep the same canvas and anchor across frames. Reuse identical poses and emit [animation records](../../internal/romkit/actor/animation.go) with positive durations. Preview the loop boundary, stationary feet and busiest frame in context. Start with the traveler sheet in a scratch project. Grimoires reads its first twelve sprites in a fixed order and animates the cape separately. Importing frames alone will not change that runtime.
3. **Extend editor integration to actors.** Share one conversion path between the CLI and workspace. Keep Ebitengine in the desktop adapter. Show a dry run of additions, replacements, palette conflicts and capacity before applying. Use the [tile catalog](../../internal/romkit/tile/catalog.go) for stable IDs. Apply the reviewed result as a single undoable edit. Cancel or validation failure must leave the project unchanged.

## Acceptance checks for scheduling

- Run twice with identical inputs and compare indices, layout, pose order and durations. Preserve duplicate-color indices when editing. Verify transparency, empty frames, invalid crops and stable anchors.
- Check the full export including generated scenery against 448 background patterns, sprite references against slots 0–255, and scene load against 64 sprites and eight per scanline. Report the limiting frame or row. Measure ROM and bank usage.
- Require a side-by-side review of a painted subject at native size. Check save, reopen, undo, redo and matching CLI and workspace exports. Replay an original test scene in both emulators using [ROM validation](../../.agents/skills/validate-rom/SKILL.md). Keep existing projects byte-identical when import is unused.
