# M118 · Sheet

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Open the assembled artwork and paint a known occurrence. Change one pixel of Idle, save it, then discard a different edit. Check the other copies throughout.

## Starting point

Revision feb2d48f with local changes through Sheet dialog Cancel. Linux Xvfb, EGL_PLATFORM=x11, isolated settings and library. Copy gotiles into A and gopickuproom into A/B. Start clean in Tiles with empty history, no selection, one-pixel Pencil and primary index 1. A contains an asymmetric blue and red pattern, blank and horizontal flip above a rotation, blank Step and repeated Idle. The original, flip, rotation and Idle all refer to ID 1. Record A before launch.

## Control

Tiles → Editor → Sheet. The assembled canvas opens with the active tile set. Press and release Pencil on the bottom-right occurrence, aiming at sheet pixel (19, 11) from zero. Hover and zoom in first.

## Expected behavior

A press previews the mark. Release should commit one edit. Only Idle should acquire one sheet-only reference with a single pixel changed to index 1. Keep every other reference, transform, palette, group, dimension and hardware slot intact. Undo removes the edit and Redo restores it. Save should persist only that change.

## Validation method

S01 at 1160 × 820 checks the target, Save failure and retry and Close. S02 at 848 × 620 checks the same target and replacement by B. Compare complete manifests, test Undo, Redo, branching and discard, then reopen A. Use paced X11 frames with pointer rings. Check repeated input, cancellation and history separately.

S03 at 1160 × 820 and S04 at 848 × 620 compare release feedback on two adjacent pixels, a retrace after Undo and Redo, and a longer drag.

S05 and S06 pause at the start of the drag and capture the held mark before moving to a second point.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 and S02 opened the assembled sheet. Hover identified tile (2, 1) and pixel (19, 11). Only that white mark survived reopening. |
| Undo | Pass | One Undo restored all 384 original pixels and cleared Unsaved before Save. |
| Redo | Pass | Redo restored the target. After Undo and painting (20, 11), Redo left that branch intact. |
| Save | Pass | S01 showed a permission error, retained Unsaved and succeeded on retry. Both saved manifests matched the expected object. |
| Discard changes | Pass | Cancelling either prompt returned to the branch and accepted M. Discarding the branch restored the saved pixel on reopening. |
| Runtime calls | Pass | Held, cancelled and repeated input checked by a temporary Go probe. The sequence follows source calls. |
| Package imports | Pass | Checked direct edges with go list for editor, editor/tiles and romkit/tile. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Hover showed source index 4. The new color appeared while held. S03 and S04 show pixel and tile coordinates on release. S05 and S06 retain “Sheet updated.” for a drag. |
| Repeated work | Thirty stationary samples preserved the draft without a revision. Three identical strokes and extra releases yielded one revision, one sheet-only entry and one original slot in the probe. |
| Undo unit | Each release with a changed pixel produced one edit. TestSheetSearchAndPaintShareHistory covers both search and paint orders. |
| Repeated activation | Pencil is already active at startup. The probe retraced the target and the two recordings painted the adjacent point after Undo. Ctrl+S retried after failure. |
| Cancellation and focus | Deactivation rolled back the held mark in the probe. TestPencilGestureSwitchAndModal checks tool change and modal capture. Both discard prompts returned keyboard control on Escape. |

## Scenarios

### S01 — Paint Idle and close at 1160 × 820

**Steps** Open A. With Pencil at the target, zoom to 10× and check the coordinates. Press, hold and release. Undo and redo. Deny writes to the private folder, save, restore access and retry. Undo, paint (20, 11) and try Redo. Close, cancel the prompt and press M. Close again, discard and reopen A. Zoom and check the result.

![Pencil on Idle, failed Save, retry and Close](S01.gif)

**Result** Pass. The first write left the original bytes intact. Retry saved the change at (19, 11). The adjacent mark remained after cancelling Close. Reopening discarded that branch and restored only the intended mark.

### S02 — Paint Idle and replace the project at 848 × 620

**Steps** Repeat through Redo at 9×. Save normally and create the same branch. Open B, cancel the discard prompt and press M. Open B again and discard. Check M in B, reopen A, zoom and check the artwork.

![Compact Sheet painting, Undo, Redo, Save and replacement](S02.gif)

**Result** Pass. The compact readout showed the same coordinate and color. B opened unchanged. A reopened with just the original saved mark. The final zoom reached 8×, so the comparison used that grid spacing.

### S03 — Distinguish adjacent marks at 1160 × 820

**Steps** Paint (19, 11), move away, undo and redo. Retrace the same pixel, paint (20, 11) and move away. Attempt a quick drag.

![Distinguish adjacent marks at 1160 × 820](S03.gif)

**Result** Partial. Both messages named the correct pixel in tile (2, 1). Retracing left the Redo status intact. The quick drag recorded only one changed pixel. S05 and S06 check a longer drag.

### S04 — Distinguish adjacent marks at 848 × 620

**Steps** Paint (19, 11), move away, undo and redo. Retrace the same pixel, paint (20, 11) and move away. Attempt a quick drag.

![Distinguish adjacent marks at 848 × 620](S04.gif)

**Result** Partial. Both messages named the correct pixel in tile (2, 1). Retracing left the Redo status intact. The quick drag recorded only one changed pixel. S05 and S06 check a longer drag.

### S05 — Check a multi-pixel stroke at 1160 × 820

**Steps** Hold at (19, 11), pause, move right with the button held, release, move away and undo.

![Check a multi-pixel stroke at 1160 × 820](S05.gif)

**Result** Pass. Multiple marks appeared during the gesture. Release showed “Sheet updated.” and one Undo removed the entire stroke.

### S06 — Check a multi-pixel stroke at 848 × 620

**Steps** Hold at (19, 11), pause, move right with the button held, release, move away and undo.

![Check a multi-pixel stroke at 848 × 620](S06.gif)

**Result** Pass. Multiple marks appeared during the gesture. Release showed “Sheet updated.” and one Undo removed the entire stroke.

## Code and packages

The Pencil records changed positions during the stroke. On a successful one-pixel commit, the [status template](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) uses zero-based coordinates in the resulting sheet, including shifts from growth above or to the left. No extra sheet scan is needed.

[openSheet](../../../../internal/smsengine/gui/editor/tiles/sheet.go) reads the layout and displayed pixels in row order. [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) routes the press through the [registered panel](../../../../internal/smsengine/gui/editor/tiles/module.go) to [pixelInput](../../../../internal/smsengine/gui/editor/tiles/canvas.go). [startStroke and dragStroke](../../../../internal/smsengine/gui/editor/tiles/pixels.go) work on displayed pixels. The [gesture](../../../../internal/edit/gesture.go) supplies a commit or cancel callback. For this in-bounds stroke, [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go) calls [EditSheet](../../../../internal/romkit/tile/sheet_edit.go), which isolates the changed occurrence and validates the result. [History](../../../../internal/smsengine/gui/editor/history.go) and [Save](../../../../internal/smsengine/gui/editor/assets.go) operate on committed state.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant G as Gesture
    participant P as ROMKit tile
    W->>T: Open active sheet
    T->>P: SheetFor and SheetPixels
    P-->>T: Cells and oriented artwork
    W->>T: Press at pixel 19,11
    T->>G: Begin with snapped position
    G-->>T: Preview mark
    alt Cancel or deactivate
        T->>G: Cancel
        G-->>T: Restore draft snapshot
    else Release
        T->>G: Route release
        G-->>T: Finish stroke
        alt No changed pixels
            T->>T: Drop stroke without edit
        else Changed pixel
            T->>P: PaintSheet and EditSheet
            alt Invalid result
                P-->>T: Error
                T->>T: Reload committed sheet and report
            else Valid result
                P-->>T: Independent Idle reference
                T->>T: Report coordinates for one changed Pencil pixel
                T-->>W: Publish edit through callback
                W->>T: Restore Undo or Redo snapshot
                W->>W: Save or retain edit for retry
                W->>W: Discard later branch on Close or Open
            end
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
    T --> U[frontend/ui]
    T --> P[romkit/tile]
```

### Supporting checks

- Compared all 384 logical pixel centers against the Undo image at release, Redo, branch and reopen. Exactly one differed each time. Only the branch had white at (20, 11).
- Compared every captured manifest with the original or saved bytes. Only cell 5 changed reference to ID 3. Its sheet-only pixels copy ID 1 with offset 27 changed from 4 to 1. Next ID advanced to 4. All other fields, including the hardware slots, groups, transforms and palettes, matched. B and both libraries stayed untouched.
- The temporary probe used a separate 2 × 2 repeated sheet. Focused [stroke and zoom](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go), [tool changes](../../../../internal/smsengine/gui/editor/tiles/commands_test.go), [workspace history](../../../../internal/smsengine/gui/editor/sheet_test.go) and [orientation tests](../../../../internal/romkit/tile/sheet_edit_test.go) passed.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Workflow | For a single-pixel Pencil edit, show “Painted pixel (19, 11) in tile (2, 1).” using the actual sheet coordinates. Keep multi-pixel feedback separate. | editor/tiles | Implemented | [S03](S03.gif) and [S04](S04.gif) verify adjacent marks and retracing. [S05](S05.gif) and [S06](S06.gif) verify multi-pixel feedback. [Growth test](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) passed. |
| R02 | Code | Add a permanent workspace test for one click on a repeated occurrence beside flipped and rotated copies. | editor | Implemented | [TestSheetSinglePixelOccurrenceHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) passed for a repeated occurrence beside flipped and rotated copies, including full Undo and Redo snapshots. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement.” · Added single-pixel Pencil feedback and a workspace regression. Verified both window sizes on Linux Xvfb. All follow-up drawings remained unsaved.
