# M116 · Rotate left (`rotate_left`)

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Turn an asymmetric mark counterclockwise across a tile boundary and compare with turning one mirrored tile. Save one quarter-turn and discard a later turn.

## Starting point

Revision `79a99beb` with local selection and flip fixes. Use the [three-gem Editor setup](../116-editor-select-tiles/review.md) on Linux Xvfb with X11 EGL. Start saved in Pencil with no selection, clean history, private library and disposable gotiles A containing gopickuproom B. Zoom five steps. The middle occurrence is horizontally mirrored.

## Control

Tiles → Editor → Rotate left (`tile.editor.rotate_left`) beside Flip vertically. Use the toolbar outside an active gesture or modal. No shortcut is assigned.

## Expected behavior

Inside a solid square of side n, each local (x,y) moves to (y,n−1−x). Reject holes and non-square regions without edits. Each changed click adds one revision. Leave all other displayed pixels, palettes and maps alone. Only Save writes A.

## Validation method

Use paced X11 captures and compare full manifests. Both sizes start with an unselected 24 × 8 sheet. S01 at 1160 × 820 cancels a drag, tries a non-square rectangle, then selects (4,1) through (9,6) and toggles a hole. Repair it and expect the horizontal bar to turn into a vertical line at x=6. S02 at 848 × 620 turns the middle tile. Check Undo and Redo, branch from Undo, retry denied Save in S01 and discard a further turn via close or replacement. Reopen A.

The initial S01 and S02 recordings used the earlier horizontal-hint build. The subsequent vertical tooltip change does not touch Rotate left. The focused Go tests used the current working tree.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Both turns matched the counterclockwise prediction. S03 and S04 show the square requirement before clicking. |
| Undo | Pass | Undo reversed a single turn. Failed attempts left the sheet clean. |
| Redo | Pass | Redo restored the quarter-turn. A fresh turn after Undo left no extra Redo. |
| Save | Pass | S01 recovered from denied access. Both reopened at one turn. |
| Discard changes | Pass | Cancel kept the second turn. Confirm discarded it through close and replacement. |
| Runtime calls | Pass | Observed pixels and a temporary Go test support the source trace. |
| Package imports | Pass | Direct edges checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The artwork turned on click. S01 and S02 originally showed “Rotate left”. S01 displayed separate errors for holes and non-square regions. |
| Repeated work | Four rapid commands added four revisions and restored all pixels in the temporary test. A paused desktop click produced a single turn. |
| Undo unit | One changed click per step. [TestSheetSearchAndPaintShareHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) checks search order and focus with paint. |
| Repeated activation | No shortcut is assigned. Repairing the hole allowed retry. A second click intentionally rotated another 90°. |
| Cancellation and focus | S01 cancelled a drag with Escape. The temporary test rejected mid-drag activation. Both cancelled discard prompts returned to Editor. |

## Scenarios

S03 and S04 check the new guidance on the 3 × 1 fixture at both widths. Reject a non-square sheet, rectangle and square with a gap. Repair, turn and undo. S05 and S06 keep just the first cell and verify the whole-set hint and one turn at both widths. Expect no writes.

### S01 — Across a mirrored seam at 1160 × 820

**Steps** Hover and try Rotate left on the full sheet. Press M. Cancel a drag, then try a 4 × 6 region. Select the planned 6 × 6 square. Ctrl+click (7,3), try rotation and restore that pixel. Rotate, Undo, Redo, Undo and rotate again. Try Redo. Deny writes to A and click Save. Restore access and press Ctrl+S. Rotate once more. Cancel Close, press M, then close and discard. Reopen A.

![Rejected rectangles and gap, repaired square, rotation across the seam and save retry](S01.gif)

**Result** Pass. The full sheet and rectangle asked for a square. The hole produced “Use a rectangle for transforms.” The repaired square turned the five red pixels at x=5…9 into a vertical line at x=6, y=1…5. The extra mark moved from (4,4) to (7,6). The third gem stayed unchanged. The denied save retained the edit and the retry persisted it.

### S02 — Mirrored middle tile at 848 × 620

**Steps** Try the whole sheet. Use Select tiles to pick the middle gem. Hover and rotate. Repeat S01’s history branch, save normally and rotate again. Open B, cancel discard, press M, then repeat and confirm. Reopen A.

![Compact rotation of one mirrored cell and discard during replacement](S02.gif)

**Result** Pass. The middle gem’s top bar became a vertical run at x=11, y=5…7. Its single mark moved to (12,4). Neither neighboring tile changed. The reopened drawing retained one turn.

**Supporting checks** Compared every pixel at key steps using a 3 × 3 center sample per zoomed pixel. A single sample at (15,4) in S02’s second turn caught the cyan selection edge. The surrounding samples and magnified frame confirmed red. Checked full project JSON against an independently rotated square, undoing the middle reflection for storage. Only the changed cells gained independent references, two in S01 and one in S02. All other fields including palette and maps matched. Checked captured bytes before and after Save and compared B to its example.

Focused editor tests passed for selection, flips, transforms, strokes and shared history. A temporary Go overlay used different inks at source offsets 1, 14 and 40. One turn put them at offsets 48, 9 and 61 for a standalone tile and 8, 49 and 5 for a horizontally mirrored occurrence. Four turns restored every displayed pixel in both cases. The non-square sheet and a pending selection drag produced no revision.

### S03 — Reject gaps and repair the square at 1160 × 820

**Steps** Hover and click on the unselected 24 × 8 sheet and the 4 × 6 rectangle. Select (4,1) through (9,6), remove (7,3) with Ctrl+click, then hover and try again. Restore that pixel, hover, rotate and undo.

![The same square guidance appears before and after each rejection, then the repaired square turns](S03.gif)

**Result** Pass. Each invalid target showed “Select a square without gaps to rotate” before clicking and in the error. Repair changed the hint to “Rotate selection 90° left”. Only the selected square turned. Undo restored the stripe.

### S04 — Compact selection hints at 848 × 620

**Steps** Repeat S03 at the compact width and compare the hint and status line on all three rejected targets.

![Compact invalid targets and the repaired selection turning left](S04.gif)

**Result** Pass. The guidance fit at both locations. The repaired square rotated across the seam and one Undo restored it. All 48 project snapshots across S03 and S04 matched the original file.

### S05 — Rotate an entire square tile set at 1160 × 820

**Steps** Keep only the first cell of the fixture on a 1 × 1 sheet. Zoom five steps. Hover without selecting, click and undo.

![One complete tile rotates left without a selection](S05.gif)

**Result** Pass. The hint said “Rotate entire tile set 90° left”. The right-hand bar moved to the top. One Undo restored the drawing.

### S06 — Compact whole-set hint at 848 × 620

**Steps** Repeat S05 in the compact window and check the target and direction before clicking.

![Compact whole-set hint, left turn and Undo](S06.gif)

**Result** Pass. The complete hint was visible and the turn matched S05. All 12 project snapshots from S05 and S06 matched the one-cell fixture.

**Supporting checks** S03–S06 used a new desktop build. [TestRotateLeftDirectionAndHistory](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) checks each path’s first turn, four revisions and restoration. [TestRotateLeftHints](../../../../internal/smsengine/gui/editor/tiles/layout_test.go) checks the left hint and matching rejection for both rotation commands. The Tiles, editor and UI generator packages passed, as did generated-file freshness and frontend dependency checks.

## Code and packages

The [toolbar](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) and both rotation commands share [canRotate](../../../../internal/smsengine/gui/editor/tiles/pixels.go). The [label definitions](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) supply the new left hints and shared guidance. Rotate right retains its original tooltip.

This source trace explains the recorded outcomes. The temporary Go overlay checked revision counts and displayed pixels without instrumenting individual calls.

- The [toolbar](../../../../internal/smsengine/gui/editor/tiles/ui/toolbar.yaml) exposes the command. The [shortcut list](../../../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml) is empty for this action. [registerCommands](../../../../internal/smsengine/gui/editor/tiles/commands.go) gates execution during a gesture or dialog.
- [area and applyPixels](../../../../internal/smsengine/gui/editor/tiles/pixels.go) reject masks and unequal sides. For a square the source column is n−1−y and the source row is x. A full single-cell drawing uses [Rotate270](../../../../internal/smsengine/gui/editor/tiles/transforms.go) via [Transform.Apply](../../../../internal/romkit/tile/transform.go).
- [finishPixels and finishPaint](../../../../internal/smsengine/gui/editor/tiles/sheet.go) call [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go). [EditSheet](../../../../internal/romkit/tile/sheet_edit.go) reverses display transforms for storage and separates changed shared cells. The workspace manages [history](../../../../internal/smsengine/gui/editor/history.go), [saving](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

```mermaid
sequenceDiagram
    actor A as Artist
    participant T as Tiles
    participant R as ROMKit tile
    participant W as Workspace
    A->>T: Rotate left
    alt Gesture active
        T-->>A: Command unavailable
    else Selection has holes or unequal sides
        T-->>A: Report selection error
    else Solid square
        alt Entire single tile
            T->>R: Apply Rotate270
        else Selected square or larger sheet
            T->>T: Capture square and read source at (n-1-y, x)
        end
        alt Pixels changed
            T->>R: PaintSheet and EditSheet
            R-->>T: Updated sheet
            W->>T: Observe revision and capture history
            A->>W: Undo or Redo
            W->>T: Restore snapshot
            A->>W: Save and retry on failure
            A->>T: Rotate again
            A->>W: Cancel then confirm discard
        else Symmetric artwork
            T-->>A: No new revision
        end
    end
```

Selected direct imports verified with `go list -json ./internal/smsengine/gui/editor ./internal/smsengine/gui/editor/tiles`. The workspace observes Tiles through callbacks.

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> R[romkit/tile]
    T --> I[frontend/interaction]
    T --> M[romkit/tilemap]
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep a regression for the standalone tile and mirrored selection paths. Assert the first turn’s direction with distinct inks and all four revisions. | editor/tiles | Implemented | [TestRotateLeftDirectionAndHistory](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) passed on both paths. |
| R02 | Workflow | Explain the square requirement before clicking. Use the same wording for hints and rejection when a region is non-square or has gaps. For valid squares identify the target and 90° direction. | Tiles toolbar | Implemented | S03–S06 and [TestRotateLeftHints](../../../../internal/smsengine/gui/editor/tiles/layout_test.go) verify all three hints and the rejection text. |

## File review

Do the hints in S03–S06 make the target and direction clear?

**Reviewer notes**

**Feedback log**

F01 · Chat · “continue.” · Interpreted as proceeding with both recommendations. R01 and R02 implemented and verified in tests and S03–S06.

F02 · Chat · “continue” · Proceed to Rotate right following verification.
