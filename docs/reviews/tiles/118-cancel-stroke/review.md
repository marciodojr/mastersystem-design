# M118 · Cancel stroke

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Abandon an accidental Pencil drag across mirrored copies, retry it deliberately and check that only the retry survives saving.

## Starting point

Revision feb2d48f with local changes through Cross-tile stroke. Linux Xvfb, private home and library per run. Open a clean copy of gotiles (A) with gopickuproom copied to A/B. Tiles starts with Pencil size 1, white primary ink, no selection or history. Keep the initial manifest bytes. Use the [cross-tile fixture](../118-cross-tile-stroke/review.md) with Step and horizontally mirrored Idle sharing ID 1 in different banks. White uses indices 1 and 3 respectively. Zoom in eight steps.

## Control

Press Escape while holding the primary mouse button over a Pencil stroke in Tiles. Continue moving before releasing. Also test Escape on the release frame through the input API.

## Expected behavior

Show the stroke immediately. Escape must restore all pixels and preserve IDs, next ID, history, saved state and unrelated data. Movement until release must leave the restored drawing intact. A fresh press and release commits once. A cancelled drag after Undo must preserve Redo.

## Validation method

S03 at 1160 × 820 and S04 at 848 × 620 check explicit Pencil cancellation after Undo. Expect “Stroke cancelled” through release and a working Redo. Check that the earlier edit stays unsaved.

S01 at 1160 × 820 starts at (14, 11) and crosses to (18, 11). S02 at 848 × 620 reverses the drag. Pause across the seam, cancel, retry, undo, cancel again and redo. Deny the first Save in S01 and retry. Check the saved manifest, branch after Undo and try Redo. Cancel the discard prompt, test input, then discard through Close in S01 or Open in S02. Reopen A. Compare snapshots and count change callbacks under repeated input.

All recordings use paced X11 captures with a pointer ring. The input probe separately checks rapid release, repeated held frames and cancellation on an already dirty sheet.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Both previews disappear on Escape. S03 and S04 confirm that explicit Escape now replaces the previous status. |
| Undo | Pass | Frame 15 restores the original in one step after the retry. |
| Redo | Pass | Frame 23 restores the retry after a second cancellation. A committed branch replaces Redo. |
| Save | Pass | S01 checks failure and retry. Both runs reopen with only the retry. |
| Discard changes | Pass | S01 uses Close, S02 replaces A with B. Escape returns input to A in each prompt. |
| Runtime calls | Pass | The probe observed zero change callbacks on cancellation and one on a fast retry. |
| Package imports | Pass | Checked the graph against go list for editor and editor/tiles. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Frames 4–6 show white pixels spreading across the seam. Frame 7 restores both positions before release. |
| Repeated work | Twenty held samples at one point produced no revision or publication. |
| Undo unit | Only the completed stroke enters history. TestSheetSearchAndPaintShareHistory checks both search and drawing orders. |
| Repeated activation | Moving while held after Escape leaves the drawing intact. The next press starts a fresh stroke. The probe also checked cancellation on release. |
| Cancellation and focus | TestCaptureAndHandoff checks focus loss at the gesture boundary. TestPencilGestureSwitchAndModal covers tool and modal changes. Both desktop runs check shortcut recovery after a prompt. |

## Scenarios

### S01 — Cancel a forward drag at 1160 × 820

**Steps** Drag from Step to Idle, press Escape and move to x = 20 before release. Retry, undo, cancel the same drag again and redo. Deny writes, retry Save with write access restored, then undo and paint a different pixel. Try Redo. Cancel Close with Escape, press M, close again and discard. Reopen A.

![Forward drag, cancellation, retry, failed Save and Close](S01.gif)

**Result** Pass. Frames 9 and 22 show the clean drawing. Frame 23 restores the five pixels. The denied write left the original manifest intact. After retry and discard the saved stroke returned.

### S02 — Cancel a reverse drag at 848 × 620

**Steps** Start in Idle and cross into Step. Press Escape and move to x = 12 before releasing. Repeat the history checks, save and branch. Open B, cancel the discard prompt and press M. Repeat Open and discard. Check B accepts M, then reopen A.

![Reverse drag, cancellation, Redo and replacement with another project](S02.gif)

**Result** Pass. The reverse drag rolled back completely. Redo survived cancellation, then became unavailable after the branch. Reopening A showed the saved retry.

### S03 — Confirm cancellation at 1160 × 820

**Steps** Commit the forward stroke, undo, then start the same drag. Press Escape, move before releasing and redo.

![Pencil cancellation and Redo at 1160 × 820](S03.gif)

**Result** Pass. “Stroke cancelled” replaced “Undid tile edit” in frame 13 and remained visible through release. Frame 15 matched the undone canvas at all 384 pixel centers. Redo restored exactly the five original marks and the unsaved indicator. All 16 manifest snapshots matched the original.

### S04 — Confirm cancellation at 848 × 620

**Steps** Commit the reverse stroke, undo, then start the same drag. Press Escape, move before releasing and redo.

![Pencil cancellation and Redo at 848 × 620](S04.gif)

**Result** Pass. “Stroke cancelled” replaced “Undid tile edit” in frame 13 and remained visible through release. Frame 15 matched the undone canvas at all 384 pixel centers. Redo restored exactly the five original marks and the unsaved indicator. All 16 manifest snapshots matched the original.

## Code and packages

The sequence follows [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go), [startStroke and cancelStroke](../../../../internal/smsengine/gui/editor/tiles/pixels.go) and [Gesture.end](../../../../internal/edit/gesture.go). Escape takes precedence over sampling the release position. After explicit Pencil cancellation, UpdateAt reports the [confirmation](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml). The gesture clears its handlers before invoking the rollback callback. Only a successful release can reach [finishPaint](../../../../internal/smsengine/gui/editor/tiles/sheet.go), [history](../../../../internal/smsengine/gui/editor/history.go) and [saving](../../../../internal/smsengine/gui/editor/assets.go). The probe measured revisions and notifications. The internal call order comes from source inspection.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant G as Gesture
    participant P as ROMKit
    W->>T: Press and drag
    T->>G: Begin and route samples
    G-->>T: Preview on scratch pixels
    alt Escape before or during release
        T->>G: Cancel
        G-->>T: Finish with commit false
        T->>T: Restore pixels, selection, dirty flag and revision
        Note over T: No IDs allocated or history published
    else Release changed pixels
        T->>P: Validate and paint sheet
        alt Rejected
            T->>T: Restore committed sheet and report error
        else Accepted
            T-->>W: Publish once
            W->>T: Undo or Redo
            W->>W: Save or retry on failure
            W->>W: Discard a later branch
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

- All 76 original manifest snapshots matched the expected bytes. Only the retry produced stored IDs 3 and 4 with next ID 5. Groups, transforms, hardware slots, palettes, B and both libraries stayed intact.
- In S01 and S02, compared all 384 pixel centers to frame 9. Undo and the second cancellation matched it exactly. The retry, Redo and reopening changed only x = 14–18 at y = 11. The branch changed only (20, 11).
- [Workspace tests](../../../../internal/smsengine/gui/editor/sheet_test.go) cover Escape preserving Redo, seam history and search ordering. [Seam tests](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) cover visible and hidden boundaries. [Gesture tests](../../../../internal/edit/gesture_test.go) and [command tests](../../../../internal/smsengine/gui/editor/tiles/commands_test.go) cover cancellation and handoff.
- The temporary input probe at both sizes compared full history snapshots before and after cancelling on clean and dirty sheets. A quick retry published once and a reverse retrace added no edit.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Extend the [mixed-palette test](../../../../internal/smsengine/gui/editor/tiles/palette_choices_test.go) with cancellation on a dirty sheet. Check the full snapshot, pending IDs, revision and notification count. | editor/tiles | Implemented | TestQuickStrokeAcrossMirroredPalettes checks both sizes and preserves the first unsaved edit through Escape, movement and release. |
| R02 | Workflow | Show “Stroke cancelled” in the status bar on explicit Escape during a Pencil drag. Keep tool switches and automatic cancellations quiet. | editor/tiles | Implemented | [S03](S03.gif) and [S04](S04.gif) confirm the [explicit Escape handler](../../../../internal/smsengine/gui/editor/tiles/editor.go). TestPencilGestureSwitchAndModal checks automatic cancellations stay quiet. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement” · Added dirty-sheet coverage and explicit Pencil cancellation feedback. Verified at both sizes.
