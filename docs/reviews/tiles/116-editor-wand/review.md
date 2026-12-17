# M116 · Wand (`wand`)

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

## Pixel-only revision

At `72b07add` with local Wand changes, repeat the fixture and validation below. S03 at 1160 × 820 and S04 at 848 × 620 start with an active whole-tile selection before using the button or W. Expect the selection to clear and the hint to describe pixels and Ctrl-click. Toggle the diagonal dot twice, then repeat the fill and history branch. Both saved drawings must contain only the six changed pixels, even after discard and reopen. S01 and S02 retain the original behavior for comparison.

## Process

**Original workflow for S01 and S02**

Recolor a connected stripe through a mirrored tile without touching a diagonal dot. Repeat as a whole-tile operation. Save, make another edit, discard it and reopen.

## Starting point

- Commit `72b07add`, no local application changes. Linux Xvfb with X11 EGL, private home and library. Copy gotiles to A and gopickuproom to A/B.
- In A use a 3 × 1 sheet with tile 1 repeated, middle occurrence flipped horizontally, slot 0. Fill the pattern with index 4, then set (5,3), (6,3), (7,3) and (4,4) to index 2. Coordinates start at zero. Keep all other project data. Start clean with Pencil, primary 1, no selection or history. Zoom five wheel increments over the center.

## Control

**Tiles → Editor → Wand** (`tile.editor.wand`) beside Line. Click or press **W** with editor focus. Wand always uses pixels. Ctrl-click toggles regions. The previous version inherited the rectangle unit in S01 and S02.

## Expected behavior

Click (6,3) to trace six edge-connected red pixels across the seam. Exclude diagonal red dots. S02 formerly expanded to two cells in tile mode. S03 and S04 must retain only the six pixels. Ctrl adds and removes an independent region. Selection and cancellation leave disk and project history alone. Fill commits one edit. Undo and Redo restore it, a new fill replaces the redo branch. Save only the first two occurrences and preserve the third, source, groups, palettes and B.

## Validation method

Paced X11 window captures with a pointer ring and manifest snapshot per frame. Check the full saved JSON against expected pixels and IDs. Exercise rapid W, pause, cancel, retry, branch and reopen.

- S01 at 1160 × 820 uses pixel mode, a denied save then retry, and discard on close. Expect six yellow pixels.
- S02 at 848 × 620 uses tile mode and discard on project replacement. Expect 128 yellow pixels.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S03 and S04 clear a whole-tile selection and show the pixel and Ctrl-click hint. |
| Undo | Pass | One undo removed the fill, kept the region and cleared the dirty state. |
| Redo | Pass | Redo restored white. Yellow replaced that branch after Undo. |
| Save | Pass | S03 rejected the write at frame 24 and saved on retry. S04 saved at frame 26. Both reopened with six yellow pixels. |
| Discard changes | Pass | Both cancelled once. S03 closed A and S04 replaced it with B. Neither retained the deletion. |
| Runtime calls | Pass | Gestures, state checks, tests and the manifest snapshots agree with the source trace below. |
| Package imports | Pass | Verified both diagrams with Mermaid 11.12 and direct dependencies using go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S03 and S04 outlined six pixels. The pixel control and Wand stayed highlighted together. |
| Repeated work | The region held steady through a pause. [Wand](../../../../internal/romkit/tileui/capabilities.go) has drag disabled. The [input route](../../../../internal/smsengine/gui/editor/tiles/editor.go) therefore runs the search on press only. |
| Undo unit | Only Fill wrote a project change. [TestSheetSearchAndPaintShareHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) covers search and artwork ordering independently. |
| Repeated activation | Click, Enter without a selection, then three rapid W presses produced no fill. Ctrl-click twice returned to the starting region. |
| Cancellation and focus | Escape during press removed the draft. M worked after cancelling discard and after opening B. Focus loss is covered by the shared gesture path, not a separate desktop recording. |

## Scenarios

### S01 — Recolor only the stripe at 1160 × 820

**Steps** Hover and click Wand. Try Enter without a selection. Press W three times. Hold on (6,3), press Escape and release. Click again. Ctrl-click the dot at (4,4) twice. Pause. Click Fill, undo, redo and undo. Pick yellow (5), press G and try Redo. Undo and redo yellow. Make A read-only and click Save. Restore write access and press Ctrl+S. Delete, close, cancel with Escape, press M and close again. Discard and reopen A.

![Pixel Wand crosses the mirrored seam, toggles a diagonal dot and saves after retry](S01.gif)

**Result** Pass. Exactly x=5 through 10 at y=3 changed to index 5. The diagonal dots stayed red. Save reported permission denied and retained the draft. After discarding the deletion, the stripe was still yellow on reopen.

### S02 — Recolor both touched tiles at 848 × 620

**Steps** Repeat the initial hover, click and empty Enter. Choose Shift+M before the W burst. Cancel the first press and click again. Ctrl-click (21,3) twice to add and remove the third tile. Use Enter for white and repeat the history branch and yellow fill. Save with Ctrl+S. Delete, open B, cancel, press M, then reopen B and confirm discard. Press M in B and reopen A.

![Tile Wand adds and removes a third tile and preserves the two saved tiles through project replacement](S02.gif)

**Result** Pass. The first 128 pixels became yellow, including the blue background and diagonal dots inside those two tiles. The third occurrence stayed intact. Pickup Room accepted M. Reopening A restored the two yellow tiles.

### S03 — Switch from a selected tile with the Wand button at 1160 × 820

**Steps** Choose Shift+M and click (6,3). Hover Wand, activate it and try Enter. Repeat S01, including the Ctrl-click pair, failed Save, retry and discard on close.

![The new hint and pixel selection after starting with a whole tile](S03.gif)

**Result** Pass. The tile highlight cleared before Enter. Only the connected stripe filled. Undo and Redo restored the expected colors. The failed save left the draft intact.

### S04 — Switch from a selected tile with W at 848 × 620

**Steps** Start like S03, then select one tile again. Press W three times. Cancel the first press, retry, toggle the diagonal dot twice and fill with Enter. Repeat the yellow branch and discard on replacement from S02.

![W switches to pixels and leaves the background untouched in the compact window](S04.gif)

**Result** Pass. Both activation routes cleared the tile selection. The compact window saved six yellow pixels instead of the 128 in S02. The third occurrence and diagonal dots were untouched.

**Supporting checks**

For S03 and S04, frames through 24 and 25 respectively matched the original. For S01 and S02, frames 1–22 matched the starting manifest byte for byte. Every subsequent snapshot matched the saved bytes. The complete saved JSON matched a separately constructed expectation. The first two cells received private IDs 2 and 3 with next ID 4. For the flipped occurrence, write the expected pixel at local x coordinate 7 minus displayed local x. Source pattern 1, third cell, palettes, groups and B stayed unchanged.

The focused selection, gesture, search and discard tests passed under Xvfb in `internal/edit`, `internal/smsengine/gui/editor/tiles` and `internal/smsengine/gui/editor`. See [selection shape](../../../../internal/edit/selection_test.go), [empty Fill and sparse clipboard](../../../../internal/smsengine/gui/editor/tiles/commands_test.go) and [selection cancellation](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go).

## Code and packages

The recordings and disk comparisons establish visible outcomes. The sequence below traces the source, including branches exercised by supporting tests. It is not an instrumented call log.

- [Toolbar](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) and [keyboard](../../../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml) share [registerCommands](../../../../internal/smsengine/gui/editor/tiles/commands.go). The command requires an active editor without text focus. Fill requires a nonempty selection.
- [startStroke, dragStroke and selectShape](../../../../internal/smsengine/gui/editor/tiles/pixels.go) own the gesture. [SelectionShape and ToggleCells](../../../../internal/edit/selection.go) trace matching indices in four directions from the press point. Wand returns the matching pixel coordinates directly. [Import Artwork](../../../../internal/smsengine/gui/editor/import_draft.go) also uses step 1 for Wand and keeps its Line unit independent. A bounding rectangle replaces the mask only when every position inside it belongs to the region.
- Fill calls applyPixels, [finishPaint](../../../../internal/smsengine/gui/editor/tiles/sheet.go) and [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go). The workspace observes the revision and owns [history](../../../../internal/smsengine/gui/editor/history.go), [save](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go). The graph shows selected direct imports from Go package metadata. The revision observation is not a reverse import.

```mermaid
sequenceDiagram
    actor A as Artist
    participant W as Workspace
    participant T as Tiles
    participant E as edit
    participant R as ROMKit
    A->>T: Wand or W
    alt Text field owns input
        T-->>A: Tool unchanged
    else Editor ready
        T->>T: Clear any tile selection and use pixels
        A->>T: Press a displayed pixel
        T->>E: SelectionShape with seed, step and ink predicate
        E-->>T: Connected pixels only
        opt Ctrl with prior pixel selection
            T->>E: ToggleCells against press snapshot
        end
        alt Cancel gesture
            T-->>A: Restore prior region
        else Release
            T-->>A: Show selection without project edit
            A->>T: Fill or Enter
            T->>R: PaintSheet after ink checks
            R-->>T: Updated sheet
            W->>T: Observe revision and capture history
            A->>W: Undo then Redo
            W->>T: Restore checkpoint
            A->>W: Save
            alt Write denied
                W-->>A: Keep draft for retry
            else Saved
                A->>W: Delete then close or replace
                W-->>A: Cancel or discard later edit
            end
        end
    end
```

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> I[frontend/interaction]
    T --> U[frontend/ui]
    T --> E[internal/edit]
    T --> R[romkit/tile]
    H --> E
    H --> R
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Test the exact pixel mask and a diagonal-only neighbor in a third tile. | internal/edit | Implemented | [Exact mask and diagonal test](../../../../internal/edit/selection_test.go) passes for both input steps. [Editor](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) and [Import](../../../../internal/smsengine/gui/editor/import_test.go) also verify the switch from tiles. |
| R02 | Workflow | Show the active unit in the Wand hint and explain Ctrl-click toggling. | Tiles toolbar | Implemented | F01 makes pixels the only unit. [Editor](../../../../internal/smsengine/gui/editor/tiles/ui/toolbar.yaml) and [Import](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) describe pixels and Ctrl-click. S03 and S04 show the new tooltip. |

## File review

Please check the pixel-only result in S03 and S04. S02 shows the former tile expansion.

**Reviewer notes**

**Feedback log**

F01 · Chat, S02 and R01–R02 · “implement the suggestions, but for magic wand will only work for pixels not whole tiles” · Apply both suggestions with pixel-only selection in Editor and Import. Implemented in [Editor](../../../../internal/smsengine/gui/editor/tiles/commands.go) and [Import](../../../../internal/smsengine/gui/editor/import_draft.go). Verified by S03, S04 and the tests linked above.
