# M117 · Colors and previews

**Complete.** [M116](116-pixel-editing.md) is complete. This integration review covers the [20 controls](tiles-control-checklist.md#m117) and the [roadmap requirements](../roadmaps/v1.19.0.md#117-colors-and-previews).

## Combined swatch reliability

On Linux X11 EGL under Xvfb, b6900443 plus local M117 changes, start with the three-cell gotiles fixture, clean Pencil at 1 px, no selection, mirrored middle occurrence and private settings and library. S01 uses 1160 × 820 and S02 uses 848 × 620. Choose and paint with alternating mouse buttons using all 16 indices per button. Record workspace input, ink changes, gesture starts and release revisions in a diagnostic build. Send the next transition as soon as the previous one is sampled. Check for one revision per changed stroke and compare the whole saved chart with the expected indices. The faster fixed-duration check runs separately.

| Run | Input and observed result |
|---|---|
| [S01 · wide chart](../reviews/tiles/117-integration/S01.gif) | 64 presses reached the workspace. The 32 swatch presses changed no revision. Each of the 32 canvas presses started a gesture and each release committed once. |
| [S02 · compact chart](../reviews/tiles/117-integration/S02.gif) | The same counts and saved indices matched. The third cell gained one private pattern containing 0 through F twice. The original two occurrences stayed intact. |
| [S03 · wide timed clicks](../reviews/tiles/117-integration/S03.gif) | Switched 3 → 4 → 3 → 4 for both buttons. All eight strokes replaced the intended pixels, one per button. |
| [S04 · compact timed clicks](../reviews/tiles/117-integration/S04.gif) | All eight strokes committed with the intended indices. Both offsets ended at 4. |
| [S05 · wide assignment](../reviews/tiles/117-integration/S05.gif) | Right-clicking 1 showed L + R. Right-clicking 2 left L at 1 and moved R to 2. Sprite zero showed R and Transparent. |
| [S06 · compact assignment](../reviews/tiles/117-integration/S06.gif) | The same assignment sequence passed. Both runs kept revision zero and the original file. |

The chart starts with offsets 0–31 set to (offset + 1) modulo 16. Each mark must therefore change an index. Pencil writes the left chart to rows 0–1 and the right chart to rows 2–3 of the third tile. S03 and S04 use 350 ms swatch presses and 400 ms canvas presses without waiting for input samples. The first four runs matched the expected complete project JSON after Save. The recordings show discrete checkpoints; the input counts come from the diagnostic trace.

The [workspace test](../../internal/smsengine/gui/editor/sheet_test.go) also sends press and release on consecutive updates with no idle frame. It checks the original 3/4 sequence and all 16 indices per button, with the right ink offset by eight so every mark must change the same pixel. The [Tiles tests](../../internal/smsengine/gui/editor/tiles/primary_swatches_test.go) exercise both banks and Sprite. The earlier missed clicks remain documented in the [primary](../reviews/tiles/117-primary-swatches/review.md) and [secondary](../reviews/tiles/117-secondary-swatches/review.md) records. They did not recur in these runs. The old recordings alone cannot establish the cause. No production input timing changed.

## Integration checks

### Drawing and preview

Rechecked the original [Preview recordings](../reviews/tiles/117-preview-header/review.md) using their lossless source frames. For every pixel in the 24 × 8 preview, the RGB value matched the center of the corresponding zoomed canvas pixel at six wide and seven compact checkpoints. These included painting, Undo, Redo and Save. The [render test](../../internal/smsengine/gui/editor/tiles/sheet_render_test.go) covers mixed slots and transparent Sprite zero.

The full Tiles suite exercised mirrored ink picking, [Swap](../reviews/tiles/117-swap-in-inspector/review.md), both [minimum](../reviews/tiles/117-brush-smaller/review.md) and [maximum](../reviews/tiles/117-brush-larger/review.md) size limits, and [scrolling to Preview](../reviews/tiles/117-inspector-scroll/review.md). [Selection](../reviews/tiles/117-selection-header/review.md) records the active tile’s column, row and ink count after painting and Undo.

### Tiles, Map and the library

The [slot 0](../reviews/tiles/117-selected-slot-0/review.md) and [slot 1](../reviews/tiles/117-selected-slot-1/review.md) recordings cover edits and persistence. The [Map brush test](../../internal/smsengine/gui/editor/maps/groups_test.go) exercises mixed source slots, override and reset. The [placement regression](../../internal/romkit/tilemap/stamp_test.go) checks four rows on both base and scenery layers. Existing placements keep their slots, new placements reflect the reassignment, an override forces one slot and resetting to **Use tile colors** restores the mixed slots.

[The workspace integration test](../../internal/smsengine/gui/editor/palettes_test.go) publishes a two-cell sheet adapted from gotiles, with one mirrored occurrence in the other bank. It imports the pair into gopickuproom, undoes and redoes the import, saves and reopens with an empty library. Both displayed patterns, both cell slots, the artwork pair and the full palette catalog survive. The two game assignments retain their pre-import values. Explicit assignment through Map requires confirmation and can be undone.

### Tiles and Palettes

[Opening the primary ink](../reviews/tiles/117-open-primary-ink/review.md) navigates to the artwork palette and selected index. The workspace tests exercise both slots at both sizes. A shared color edit updates the project and Map preview. Reopening preserves tile indices and sheet assignments. When both game slots use the same palette, Map follows the shared colors without a separate alternate bank. The tests also verify that copying a library palette leaves game assignments intact and editing the local copy leaves the published colors intact.

| Artist action | What changes | What stays unchanged |
|---|---|---|
| Paint a pixel in the current bank | Its stored index | Other occurrences of the source pattern |
| Edit a shared color in Palettes | The color displayed by every reference to that asset and index | Stored pixel indices |
| Assign a slot to selected tiles | Which artwork palette interprets the indices | Existing map placements |
| Switch to Sprite or show slot markers | The current view | Pixel indices, palette assets and game assignments |

## Code and package interactions

The [workspace](../../internal/smsengine/gui/editor/workspace.go) dispatches input. [Painting](../../internal/smsengine/gui/editor/tiles/inspector.go) selects inks, [sheet edits](../../internal/smsengine/gui/editor/tiles/sheet.go) commit the stroke, and [palette navigation](../../internal/smsengine/gui/editor/palettes.go) resolves an artwork asset. [Save](../../internal/smsengine/gui/editor/assets.go) persists the workspace snapshot.

```mermaid
sequenceDiagram
    participant A as Artist
    participant W as Workspace
    participant T as Tiles
    participant P as Palettes
    participant D as Project
    A->>W: Choose left or right swatch
    W->>T: Update active ink
    A->>W: Press and release Pencil
    W->>T: Commit changed pixels once
    A->>W: Open primary ink
    W->>T: Resolve artwork palette ID
    W->>P: Focus asset and index
    A->>P: Edit shared color
    P-->>W: Refresh consumers
    W->>D: Save artwork and palette catalog
```

Direct imports checked with go list follow. The editor coordinates workspace navigation.

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> P[editor/palettes]
    W --> M[editor/maps]
    W --> H[smsengine/history]
    T --> H
    T --> S[romkit/tileset]
    S --> L[romkit/assetlibrary]
    S --> A[romkit/projectassets]
    S --> G[romkit/tilemap]
    G --> B[romkit/tile]
```

## Verification

The [checklist](tiles-control-checklist.md#m117) has 20 reviews with seven passing results each. The audit checked local links, two diagrams per control, 107 original recording references and 42 implemented suggestions. The six additional recordings above cover both swatches. Historical partial runs remain in their original reports. The new diagrams rendered in headless Chrome.

Checks run from the repository root on Linux with software rendering. No physical mouse or additional operating system was tested.

```sh
go run ./internal/uigen -all -check
python3 .agents/skills/verify-frontend/scripts/deps.py
CGO_ENABLED=0 go test -count=1 ./internal/romkit ./internal/romkit/{tile,tilemap,tileset,assetlibrary,projectassets} ./internal/frontend/interaction ./internal/smsengine/history
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/... ./internal/frontend/ui
git diff --check
```
