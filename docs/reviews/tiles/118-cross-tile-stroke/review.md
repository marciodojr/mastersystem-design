# M118 · Cross-tile stroke

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Draw across two positions that share one pattern. Verify a continuous mark across palette banks and a different final color at the same source offset on each side. Check that Undo restores both positions together.

## Starting point

Revision feb2d48f with local work through Repeated stroke. Linux Xvfb with EGL_PLATFORM=x11, private settings and library. Copy gotiles into A and gopickuproom into A/B. Open A clean in Tiles with empty history, no selection and Pencil size 1. Use the 3 × 2 repeated-stroke fixture with Step and Idle both referencing ID 1. Step is unflipped in bank 0. Idle is horizontally flipped in bank 1. Swap indices 1 and 3 in the second palette so white uses different indices. Keep the original manifest bytes.

## Control

Tiles → Editor → Sheet → Pencil. Cross the boundary at x = 16 on row 11. A stroke carries one visible ink. Use an asymmetric span to check distinct results at matching pattern offsets.

## Expected behavior

Paint x = 14 through 18. Step should store white at offsets 30 and 31 as index 1. Idle should store white at offsets 29–31 as index 3. Offset 29 must remain red in Step. Release once with no prompt. Preserve both palettes, the flip, other copies, groups and hardware slots. Undo and Redo should affect the entire stroke. Only Save writes A.

## Validation method

S01 at 1160 × 820 goes left to right and checks denied Save, retry and Close. S02 at 848 × 620 reverses direction and checks replacement by B. Capture paced X11 frames with pointer rings. Check hover, held preview, release, history, branching, discard and reopening against the original manifest. Test cancellation, rapid release and an unavailable ink independently.

S03 at 1160 × 820 removes white from Idle’s bank. Check hover, release after crossing from Step and the result of retrying entirely inside Step.

S04 at 848 × 620 and S05 at 1160 × 820 repeat S03, move farther into Idle before release, verify the first blocking tile after moving away and retry in Step.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 and S02 crossed the seam without a prompt. S04 and S05 confirmed the cancellation message names the blocking tile. |
| Undo | Pass | One Undo removed all five marks and returned to the clean original. |
| Redo | Pass | Redo restored both tiles. After Undo and a new mark at (20, 11), Redo left only that mark. |
| Save | Pass | S01 retained the dirty edit on write failure. Retry and S02 saved the expected object. Both reopened with the five marks. |
| Discard changes | Pass | Escape returned to the branch and accepted M. Discard via Close and Open preserved the saved stroke. |
| Runtime calls | Pass | The input probe checked rapid release, held samples, callback count, Escape and retracing. Source inspection supplied the sequence. |
| Package imports | Pass | Direct imports checked with go list for editor, editor/tiles and romkit/tile. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The preview grew across the boundary while held. S03 previewed only the compatible side until release rolled it back. |
| Repeated work | Twenty stationary samples in the temporary probe produced no revision or change notification. The released stroke published once. |
| Undo unit | S01 and S02 each needed one Undo. TestSheetSearchAndPaintShareHistory covers both search and paint orders. |
| Repeated activation | A press and release with no intermediate sample covered all five pixels. Reversing over the same pixels produced no additional notification. S03 accepted a compatible retry. |
| Cancellation and focus | Escape restored both sides in the probe. TestPencilGestureSwitchAndModal checks tool and modal changes. Both discard prompts returned input on Escape. |

## Scenarios

### S01 — Cross into the flipped tile at 1160 × 820

**Steps** Zoom and hover (14, 11). Press, move through x = 16 to 18, then release. Undo and redo. Deny folder writes, save, restore permission and retry. Undo, paint (20, 11) and try Redo. Close, cancel, press M, then close and discard. Reopen A and zoom.

![Left-to-right stroke, Undo, Redo, failed Save, retry and Close](S01.gif)

**Result** Pass. Both positions acquired independent patterns. The one white line used different indices in the two palettes. Offset 29 stayed red in Step and became white in Idle. The first Save failed without touching disk. Retry persisted both changes.

### S02 — Reverse direction at 848 × 620

**Steps** Start at (18, 11), cross x = 15 and release at 14. Undo, redo, save and create the same branch. Open B, cancel and press M. Repeat Open, discard, check input in B and reopen A.

![Right-to-left stroke, history, project replacement and reopening](S02.gif)

**Result** Pass. Starting on the flipped occurrence produced the same saved data. The branch contained only the adjacent pixel. Reopening A brought back the five saved pixels.

### S03 — Cross into a palette without white at 1160 × 820

**Steps** Replace Alternate index 3 with black in a fresh copy before launch. Hover Idle, start in Step and cross into Idle. Release, retry at (14, 11) alone and undo.

![Missing ink on the right, rollback of the left and a successful retry](S03.gif)

**Result** Partial. Hover identified the unavailable ink. Frames 6–7 showed the first two pixels while held. Release restored the original drawing and left Save inactive. The error suggested changing the palette without identifying which tile blocked the stroke or explaining that neither side was saved as an edit. Retry and Undo worked.

### S04 — Identify the blocking tile at 848 × 620

**Steps** Drag white from (14, 11) through (16, 11) to (22, 11). Release, move away, retry at (14, 11) and undo.

![Cancellation, retry and Undo at 848 × 620](S04.gif)

**Result** Pass. The stroke rolled back and the status named tile (2, 1). The full message fit. Retrying in Step marked the project unsaved and Undo restored the clean drawing. All ten manifest snapshots matched.

### S05 — Identify the blocking tile at 1160 × 820

**Steps** Drag white from (14, 11) through (16, 11) to (22, 11). Release, move away, retry at (14, 11) and undo.

![Cancellation, retry and Undo at 1160 × 820](S05.gif)

**Result** Pass. The stroke rolled back and the status named tile (2, 1). The message remained visible after moving away. Undo restored the original drawing after the retry. All ten manifest snapshots matched.

## Code and packages

[UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) handles a final pointer movement on release. [pixelInput](../../../../internal/smsengine/gui/editor/tiles/canvas.go) starts the [stroke](../../../../internal/smsengine/gui/editor/tiles/pixels.go). The [gesture](../../../../internal/edit/gesture.go) groups the samples. [resolveInk](../../../../internal/smsengine/gui/editor/tiles/sheet.go) calls [BrushInk](../../../../internal/romkit/tile/ink.go) for a different palette. The paint pass retains the first incompatible tile. On release, rejectInk restores the committed pixels and reports the coordinates using the [action label](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml). [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go) calls [EditSheet](../../../../internal/romkit/tile/sheet_edit.go) to reverse transforms and isolate changed occurrences. [History](../../../../internal/smsengine/gui/editor/history.go) and [Save](../../../../internal/smsengine/gui/editor/assets.go) use committed state.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant G as Gesture
    participant P as ROMKit tile
    W->>T: Press Pencil
    T->>G: Begin stroke
    loop Cross the seam
        G-->>T: Draw sampled segment
        T->>P: Resolve ink for other palette
        P-->>T: Matching index or unavailable
    end
    alt Escape
        T->>G: Cancel
        G-->>T: Restore scratch pixels
    else Release
        T->>G: Finish after final sample
        G-->>T: Commit callback
        alt Ink conflict
            T->>T: Roll back the stroke and name the first blocking tile
        else Changed pixels
            T->>P: PaintSheet and EditSheet
            P-->>T: Validated independent occurrences
            T-->>W: Publish one edit
            W->>T: Undo or Redo snapshot
            W->>W: Save or retain dirty state for retry
            W->>W: Discard later branch on Close or Open
        end
    end
```

```mermaid
flowchart LR
    W[smsengine/gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> E[edit]
    T --> I[frontend/interaction]
    T --> P[romkit/tile]
```

### Supporting checks

- Compared all 384 logical pixel centers against Undo at release, Redo, branch and reopen. Only x = 14–18 on row 11 changed, except on the branch which changed only x = 20. S03 after retry and Undo matched the rejected state.
- All 58 captured manifests matched the expected bytes at each step. The complete saved object had sheet-only IDs 3 and 4 for Step and Idle, next ID 5 and exactly the specified stored pixels. Hardware slots, transform, groups, palette assets and assignments, unrelated copies, B and private libraries stayed unchanged.
- The temporary Go probe covered rapid mixed-bank release and reverse retracing. Focused [mirrored boundary](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go), [palette conflict](../../../../internal/smsengine/gui/editor/tiles/palette_choices_test.go), [tool change](../../../../internal/smsengine/gui/editor/tiles/commands_test.go), [workspace history](../../../../internal/smsengine/gui/editor/sheet_test.go) and [orientation](../../../../internal/romkit/tile/sheet_edit_test.go) tests passed.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Workflow | On rejection, name the first blocking tile and explain that the entire stroke was cancelled. Suggest choosing an ink available in both palettes. | editor/tiles | Implemented | [S04](S04.gif) and [S05](S05.gif) verified the cancellation message and recovery. |
| R02 | Code | Add a permanent test combining a mirrored seam, different ink indices and a fast release with no held sample. | editor/tiles | Implemented | [TestQuickStrokeAcrossMirroredPalettes](../../../../internal/smsengine/gui/editor/tiles/palette_choices_test.go) covers rollback, rapid release, mirrored pixels, isolated copies and reverse retracing at both sizes. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement” · Added the first blocking tile to stroke and fill errors and permanent regression coverage for rapid strokes.
