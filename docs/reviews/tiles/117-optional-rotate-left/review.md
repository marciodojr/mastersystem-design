# M117 · Optional transform · `rotate_left`

[Checklist](../../../milestones/tiles-control-checklist.md#m117) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

## Process

Turn one mirrored drawing counterclockwise. Compare Selection with the toolbar, save one turn and discard the next.

## Starting point

Linux Xvfb with X11 EGL at b6900443 with local M117 shared command and hint changes. Reuse the [three-gem fixture](../116-editor-select-tiles/review.md) with private settings and library, disposable gotiles A and nested gopickuproom B. The 3 × 1 sheet uses one pattern with the middle occurrence horizontally mirrored. Start clean in Pencil with no selection and empty history. S01 and S02 use the normal build. S03 and S04 use a temporary Go overlay enabling only generatedTileTransforms.Visible.

## Control

Tiles → Editor → Selection → third Transform icon, rotate_left. Compare with the toolbar Rotate left command. No default shortcut.

## Expected behavior

Hide the optional row by default. Reject a non-square sheet or a selection with holes. Each valid click rotates a square once, mapping displayed (x,y) to (y,n−1−x) for side n. Save only the rotated middle occurrence, retaining its transform, both neighbors, the source pattern, palette and map.

## Validation method

S01 and S02 check default visibility at 1160 × 820 and 848 × 620. S03 and S04 compare the enabled row and toolbar at those sizes. Reject the full sheet, select the middle tile, turn via the toolbar, undo and repeat via the inspector. Test Redo after branching, Undo and Redo. Save and rotate again. S03 exercises denied writes, retry and discard on Close. S04 discards through project replacement. Cancel discard before confirming, reopen A and compare the displayed pixels, per-frame project snapshots, saved JSON and B. GIFs use discrete X11 captures at 800 ms with pointer rings.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 and S02 hide the row. S03 and S04 show the same left turn via both routes. S05 and S06 verify the direction in the updated hints. |
| Undo | Pass | Undo restored the middle cell after each route. |
| Redo | Pass | The inspector edit replaced the old branch. Redo did nothing until the inspector turn was undone, then restored one turn. |
| Save | Pass | A private pattern stored the single turn. S03 covered denied writes and retry. |
| Discard changes | Pass | Escape retained two turns. Confirming discard and reopening A restored one turn. |
| Runtime calls | Pass | Input tests and captures agree with the shared Rotate left path below. |
| Package imports | Pass | Direct imports checked with go list. |

### Interaction checks

| Check | Observation |
|---|---|
| Immediate feedback | The full sheet produced a square requirement. Selecting the middle cell changed the hint and the next click turned only that cell. |
| Repeated work | Invalid input returns before pixel changes. Four valid turns restored the original drawing in the pointer test. |
| Undo unit | Each changed turn took one Undo. No revision was recorded for a gapped mask. |
| Repeated activation | Holding and releasing added no extra turns. Consecutive presses committed once each. No default shortcut competes with the click. |
| Cancellation and focus | The command has no pending preview. Escape cancelled discard and kept the second turn. Shared search history tests passed. |

## Scenarios

### S01 — Inspect the default panel at 1160 × 820

**Steps** Open A, fold Painting, expand Selection and hover at the expected third icon position.

![Wide Selection panel with no optional controls](S01.gif)

**Result** Pass. Groups directly followed the selection details. The file stayed unchanged.

### S02 — Inspect the default panel at 848 × 620

**Steps** Repeat S01 at compact width and check the space above Groups.

![Compact Selection panel with no optional controls](S02.gif)

**Result** Pass. The hidden row reserved no space and the project stayed clean.

### S03 — Compare left turns at 1160 × 820

**Steps** Repeat S01 with the temporary build. Zoom five steps and compare the inspector and toolbar hints. Click the inspector rotation without a selection. Select the middle tile, hover and click the toolbar rotation, then undo. Hover and click the inspector rotation. Try Redo, undo and redo. Deny write access to A, attempt Save, restore access and retry with Ctrl+S. Turn again. Cancel Close, close with discard and reopen A.

![Wide rejection, local turns, failed save, retry and discard on Close](S03.gif)

**Result** Pass. The rectangular sheet stayed intact. Frames 11 and 14 show the same counterclockwise quarter-turn. The failed save kept the drawing dirty. Retry saved just the first turn and discard removed the second.

### S04 — Compare left turns at 848 × 620

**Steps** Repeat S03 through Redo, save normally and turn again. Open B, cancel discard, repeat and confirm. Reopen A.

![Compact comparison, history, save and project replacement](S04.gif)

**Result** Pass. The selected hint identified a 90° left turn. The middle occurrence retained its horizontal transform and received one private pattern. The two neighbors and B remained unchanged.

### S05 — Check rotation hints and four turns at 1160 × 820

**Steps** Enable the optional row in the temporary build. Hover Rotate left and Rotate right in both the inspector and toolbar on the rectangular sheet. Try Rotate left. Zoom, select the mirrored middle tile, hover the third inspector icon and press it four times.

![Wide direction hints and four counterclockwise rotations](S05.gif)

**Result** Pass. Both locations named the direction before the square requirement. The selected hint identified a 90° left turn. Each turn matched the expected displayed pixels. The fourth restored the drawing and the project file stayed unchanged.

### S06 — Check rotation hints and four turns at 848 × 620

**Steps** Repeat S05 at compact width. Check both hints near the right edge and the middle tile after each turn.

![Compact direction hints and four counterclockwise rotations](S06.gif)

**Result** Pass. Both descriptions fit. Every turn matched the expected pixels across all three occurrences. The saved project stayed unchanged.

## Code and packages

The [inspector manifest](../../../../internal/smsengine/gui/editor/tiles/ui/inspector.yaml) hides Transform by default. The [generator](../../../../internal/uigen/tile_modes.go) resolves the third action to tile.editor.rotate_left. The [Selection panel](../../../../internal/smsengine/gui/editor/tiles/inspector.go) uses the [toolbar icon and hint](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) and forwards a press inside the visible button to [execute](../../../../internal/smsengine/gui/editor/tiles/commands.go). [canRotate and applyPixels](../../../../internal/smsengine/gui/editor/tiles/pixels.go) validate the region and turn the displayed pixels. [finishPixels](../../../../internal/smsengine/gui/editor/tiles/sheet.go) commits the changed drawing.

The source trace below covers the paths exercised by the desktop and input tests.

```mermaid
sequenceDiagram
    participant A as Artist
    participant S as Selection panel
    participant C as Editor commands
    participant P as Pixel operations
    participant D as Sheet
    alt Row hidden
        S-->>A: Skip transform row
    else Hover third icon
        S-->>A: Show toolbar hint for current region
    else Press inside clipped button
        A->>S: Rotate left
        S->>C: Execute tile.editor.rotate_left
        opt Editor ready
            C->>P: applyPixels with rotate_left
            alt Region fails canRotate
                P-->>A: Request a square without gaps
            else Square selection changes
                P->>P: Read source column into reversed row order
                P->>D: finishPixels then finishPaint
            end
        end
    end
```

Relevant direct imports checked with go list follow.

```mermaid
flowchart LR
    E[smsengine/gui/editor] --> T[editor/tiles]
    E --> H[smsengine/history]
    T --> H
    T --> U[frontend/ui]
    T --> P[frontend/tilepreview]
    T --> M[romkit/tilemap]
    P --> M
    T --> A[romkit/tile]
```

### Supporting checks

For each enabled run, 14 checkpoints compared all 192 displayed pixels. At 6× the cyan selection edge covered the right center sample of one red pixel after turn two. Sampling the left center of each pixel avoided the border. Saved manifests matched the expected edit.

The temporary TestOptionalRotateLeftReview exercised the third icon and toolbar command at both widths. Press, hold and release produced one revision per changed turn. Four turns restored the original drawing. A mask with two separated corners produced no revision. The existing [direction tests](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go), [rotation hint tests](../../../../internal/smsengine/gui/editor/tiles/layout_test.go), optional flip regression, shared search history and save tests passed.

The permanent TestOptionalInspectorRotations checks both directions at both widths. It compares each inspector command with the toolbar on a mirrored occurrence, checks one revision per press and rejects a rectangle and a gapped square. The full Tiles, editor and UI generator packages passed. Generated files matched their inputs.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep a permanent inspector rotation test using the shared mirrored fixture. Check the third icon against the toolbar, one revision per turn, restoration after four turns and rejection of gaps at both widths. | gui/editor/tiles | Implemented | [TestOptionalInspectorRotations](../../../../internal/smsengine/gui/editor/tiles/inspector_test.go) passed all four direction and size combinations. |
| R02 | Workflow | Identify the direction even when rotation is unavailable. Use “Rotate left · Select a square without gaps” and the corresponding right-hand hint in both locations. | Tiles | Implemented | The shared [toolbar hint](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) now uses [direction-specific labels](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml). Both locations passed in [S05](S05.gif) and [S06](S06.gif). |

## File review

Compare the direction hints in S05 and S06 with the earlier descriptions in S03 and S04.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “please do that.” · Added permanent coverage for both rotation icons and verified the updated hints. The rejection status remains unchanged.
