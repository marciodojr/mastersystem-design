# Example and library sheet review

[Library index and layouts](../../../romkit/library/README.md#go-example-tile-sets) · [Open an example sheet](../../guides/use-asset-library.md#open-an-example-sheet) · [Canvas design](114-tiles-tab/full-set.md)

All 13 bundled Tile Sets have a rectangular layout. The eight older entries contribute 83 named groups. The five review sheets keep their original 14 groups. Every pattern occurs in a sheet. Every sheet has an implicit **Whole set** selection.

## What to check in the editor

| Asset pilot room · 18 × 10 | Library room · 20 × 24 |
|---|---|
| ![Floor, walls and a pickup in the center of the room](example-library/goassetpilot.png) | ![The starting room above the cleared room](example-library/golibraryroom.png) |
| Check the pickup at column 8, row 4. The wall, post and floor groups come from the room drawing loop. | Each 20 × 12 half represents a different state. Check the gem, boss and locked door above, then the open door below. |

| Pickup Room · 32 × 25 | Grimoires · 32 × 24 |
|---|---|
| ![Four trees, a wall, and a strip of sprite parts and lettering](example-library/gopickuproom.png) | ![Mural and buildings above the ruins, effects, traveler poses and lettering](example-library/grimoires.png) |
| The **Room** group covers the first 24 rows. All scenery overlays sit on blank ground cells. The bottom row shows source patterns. The blue gem’s two parts retain their pixel offsets in the actor definition. | The sheet collects objects from four rooms and twelve traveler poses. The project has a separate **Broken pillar** sheet. Its original 313-pattern library entry includes those four patterns as a 2 × 2 group. |

These previews show indexed artwork. Room priority, collision data, actor offsets and gameplay stay with their project. The four one-pattern examples use 1 × 1 sheets. Green screen and Pickup chime have no editable graphics.

## Verification

- Installed the embedded library in a fresh directory. Imported all eight example entries through the CLI, saved and inspected each new local set. Layouts and preview PNGs matched exactly, including Grimoires when the destination deferred allocation of all 313 patterns.
- The [catalog test](../../../internal/romkit/rombuild/example_tile_sets_test.go) checks every example and every bundled sheet. It verifies pattern coverage, preview colors, groups, provenance and remapping to new IDs. All eight preview palettes resolved. The [sound comparison](../../../internal/romkit/rombuild/example_sounds_test.go) verified all 23 sound publications.
- In the Linux desktop editor at 1160 × 820 and 848 × 620, imported Pickup Room and Grimoires into copies of Pickup gem tiles. Used Undo, Redo and Save. The saved groups matched the installed layouts. The destination palettes stayed intact. The editor save and reopen test also compared exported artwork for all eight graphics examples.
- Ran `go test -count=1 ./...` under Xvfb, `go vet ./...` and the [workspace comparison](../../../.agents/skills/verify-frontend/scripts/workspace.py). The example now offers **Sheet** and **Patterns**. At compact width hover over the header for the full set name.

## ROM comparison

The working tree was based on `7647486` with the editor and sheet changes. Built each example from isolated copies before and after the migration with `smsengine-cli rom build --output <image> <project>/smsengine.json`. Repeated the new builds with the updated embedded catalog. All 35 exported binary assets and all ten ROMs matched byte for byte. Desktop **Build & Play** launched Pickup Room in NTSC mode and produced the same ROM as the CLI. The [ROM checks](../../../.agents/skills/validate-rom/scripts/check.py) used `--kit` for the fixed images and `--banked --expect-kib 64` for Grimoires.

| Example directory | KiB | SHA-256 before and after |
|---|---:|---|
| `goassetpilot` | 32 | `3ff7d44ffce6b9911252cfa9b68d6147b431891d072de89cac6b8f59f3fa2d48` |
| `goassets` | 32 | `3293852f15c54e6802b51c6ade2651a622ffb7748fccc0a0274ed2d134654973` |
| `gofill` | 32 | `167c3b901f38507a119cd4da1eaf8fe0761c725bf40a2519080f97bc1de481ae` |
| `golibraryroom` | 32 | `7d17618f0f03416c4d2eab73f09dd8c8365e05e242a519010041a1dae56f79a0` |
| `gopickup` | 32 | `cc597961428ae4b70dc0eb474dd5b07944a53c313d378b881616eccb97704683` |
| `gopickuproom` | 32 | `057a9168a5836371fc1969e4eec60ea48e79fa5e4cd5130ff7ca779f3df8168a` |
| `gotiles` | 32 | `a8191ca2e965a96cf6e526c4c57193bb52cf34658a1597da7ebea642e06f72f4` |
| `grimoires` | 64 | `0aad07d41216a0b8d368f21b6eae4ba3901fb7b9af5e680a8dbbd5973056ead5` |
| `mode4` | 32 | `1dc7c9e9030a4ffcc1c6d0d3341651eff288458493dd0f3f549e9e602f72c35a` |
| `psg` | 32 | `d437fec3e9d79a5e8bd80d0dfd793026d47a6af48c9df6a29fc2508363f991f4` |

Genesis Plus GX v1.7.4 20221128 ran in Master System II mode, NTSC-U, with BIOS and overscan disabled. The Green screen frames at 100 and 200 were solid green with silent audio. The Grimoires [forest crossing](../../milestones/78-forest-crossing.md) used `wait:100 up:32 wait:6 right:128 wait:6 right:24 wait:28 left:24 wait:28 reset:100`. Captures showed the village at 100 and 272–273, a blank transition at 274, the forest landing at 275–276 and 324, and the village again at 376 and after reset at 476. All nine frames and the audio matched the pre-migration run byte for byte. No physical hardware was tested.
