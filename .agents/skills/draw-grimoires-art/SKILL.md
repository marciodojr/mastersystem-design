---
name: draw-grimoires-art
description: Propose, create or edit Grimoires game artwork, including tiles, scenery, sprites, HUD graphics and animation poses. Present the concept for approval before implementation. Skip editor UI work and placement-only changes.
---

## Find the drawing

Open [art direction](../../../docs/games/grimoires/art-direction.md) and only the relevant collection and subject. Check the current pixels, shared uses and [game code](../../../romkit/examples/grimoires/cmd/main.go). From the repository root, choose one [read-only lookup](scripts/inspect_art.py) instead of loading the full manifest.

```sh
inspect=.agents/skills/draw-grimoires-art/scripts/inspect_art.py
python3 "$inspect" --cell forest 24 5
python3 "$inspect" --sprite south0
python3 "$inspect" --slot 198
```

The helper also accepts `--tile-id` or `--animation`. It sees manifest references only. Search runtime patterns, uploads and frame tables separately. For example, `wing` selects the moth’s patterns directly.

## Present the concept and wait

1. Check the current request and [subject record](../../../docs/games/grimoires/art/README.md). If the user already explicitly approved the exact drawing for this implementation, use that selection without asking twice.
2. Otherwise, show a [visual proposal](../../../docs/games/grimoires/art/README.md#propose-a-drawing). Use supplied art or create a concept from the relevant game references with the available image tool. If no visual is available, prepare the brief and ask for the missing image. For edits show the current appearance and the proposed difference. For animation show the key poses together.
3. Identify the revision, scope, size, palette and details to keep. Ask the user to approve that revision for implementation or request changes. **Wait for explicit approval before changing game pixels, assets, palettes, code, library copies or accepted references.** Silence and general instructions to continue leave the decision pending.
4. Revise only the proposal until approved. Record the selected image and scope in the subject record. If an agreed feature must change, return to review with the new revision.

## Implement the approved drawing

- Edit [project sources](../../../romkit/examples/grimoires/smsengine.json). Map cells use persistent `tileId` values resolved through the catalog. Sprite parts and Go code use zero-based slots. Avoid renumbering. For a local edit to a shared pattern, isolate the intended use before painting.
- Follow [Mode 4 export](../../../docs/rom-development/14-kit-tooling-and-asset-contracts.md#mode-4-export). Work in 8 × 8 patterns. Backgrounds select one palette per cell. Sprites use palette 1 with index zero transparent and must resolve to slots 0–255. Check generated patterns against the 448 background slots.
- For [sprites and animation](../../../docs/guides/smsengine-workspace.md#create-sprites-and-entities), preserve origins, part order, hitboxes and timing unless included in scope. Check 64 sprites total and eight per scanline in the busiest pose. Respect the [traveler’s ordering](../../../docs/games/grimoires/art/characters/README.md#traveler) and game-driven effects.
- Sync the [bundled Grimoires Tile Set](../../../romkit/library/README.md#go-example-tile-sets) for shared pattern changes. Follow [ROM validation](../validate-rom/SKILL.md), using the [return routes](../../../docs/milestones/98-return-journey.md#reproduce-the-captures) where relevant. Compare the result at 256 × 192 with the approved concept, including affected rooms and frame transitions. Update the subject record and collection link. Report observed checks, differences and remaining gaps.
