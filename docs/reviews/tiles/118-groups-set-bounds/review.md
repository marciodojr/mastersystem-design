# M118 · Groups · Set bounds

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Protect a two-tile drawing from a partial crop. Crop around the complete group, undo and add blank margins to the original sheet instead. Save and reopen the enlarged sheet.

## Starting point

Revision feb2d48f with the local sheet editor and Groups changes through Slice sheet. Isolated Linux X11 EGL under Xvfb with private settings, library and disposable copies of gotiles A and gopickuproom B. A opens clean with empty history and no selection. A 3 × 2 sheet repeats an asymmetric tile with a mirrored middle column. Pair (ID 1) covers the middle and right tiles of the bottom row.

## Control

Tiles → Editor → Groups → Set bounds (frame). With a whole-tile rectangle the button proposes a crop. With no selection it opens Resize tile set. Arrow keys or sliders adjust dimensions. Enter accepts and Escape cancels.

## Expected behavior

Reject cutting Pair. A valid crop keeps both cells and moves Pair to (0, 0). Undo restores the six original cells. Growing to 4 × 3 keeps every original coordinate, group, palette and transform and adds six blank cells to the right and bottom. Cancellation adds no history. Each accepted action should undo in one step. Discard must restore saved dimensions.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 select half of Pair, then the full group. Confirm the crop, undo and clear the selection. Cancel a size change, retry, add one column and row, undo, redo and save. S01 denies the first write before retry. Undo, branch with another edit, try Redo, cancel discard, then discard via Close in S01 or replacement with B in S02. Reopen A and inspect. Compare saved manifests with the original and validate blank data. Paced 800 ms X11 snapshots use pointer rings.

S03 and S04 confirm the original size without editing, then try Undo at both sizes. Expect a clean project and empty history.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01–S02 protect Pair. S05–S06 verify the corrected feedback, view and clean state. |
| Undo | Pass | S05–S06 and the workspace regression verify a single edit and no extra history. |
| Redo | Pass | Redo restores 4 × 3. A new 4 × 2 branch prevents replay. |
| Save | Pass | S01 denied write preserves A. Both saves match the complete expected project. |
| Discard changes | Pass | Close and replacement both preserve the saved 4 × 3 sheet after abandoning 4 × 2. |
| Runtime calls | Pass | Editor probe, focused tests and recordings agree with the two paths below. |
| Package imports | Pass | Verified direct dependencies with go list. |

### Interaction checks

Original observations in S01–S04 precede the fixes verified in S05–S06.

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Partial crop names Pair. A valid crop reports four cells to remove. Resize leaves “Undid tile edit” visible in S01–S02. |
| Repeated work | Arrow keys update a draft. Waiting and cancelling leaves the project revision unchanged. |
| Undo unit | Each real edit takes one step. S03–S04 consume one step with no artwork change. |
| Repeated activation | Reopening after Escape starts from original dimensions. Accepting them triggers the defect. |
| Cancellation and focus | Escape cancels resize. Cancelling discard lets M switch to pixel selection in A. |

## Scenarios

### S01 — Crop, grow and close at 1160 × 820

**Steps** Try half of Pair, then confirm the full Pair crop. Undo, clear selection, cancel a resize and grow to 4 × 3. Undo and redo. Deny Save, retry, undo and resize to 4 × 2. Try Redo. Cancel Close, then discard and reopen.

![Crop protection, enlargement, denied save and close](S01.gif)

**Result** Partial. Pair survives. The crop retains zoom. Growth drops from 7× to 2× and moves the inspector back to the top. The failed write leaves the original intact. Reopening shows 4 × 3.

### S02 — Replace the project at 848 × 620

**Steps** Repeat the crop, cancellation, growth and history sequence. Save directly, undo, resize to 4 × 2 and attempt Redo. Cancel opening B, then allow replacement and reopen A.

![Compact resize and replacement](S02.gif)

**Result** Partial. Growth resets zoom to 1× and retains the Undo message. B opens successfully. A retains its saved margins.

### S03 — Unchanged dimensions at 1160 × 820

**Steps** Open Groups on clean A. Click Set bounds, press Enter at 3 × 2 and undo.

![Unchanged wide sheet becomes unsaved](S03.gif)

**Result** Fail. Unsaved appears. Undo reports a tile edit despite identical sheet content.

### S04 — Unchanged dimensions at 848 × 620

**Steps** Open Set bounds with no selection. Accept 3 × 2 unchanged and press Ctrl+Z.

![Unchanged compact sheet creates history](S04.gif)

**Result** Fail. The compact window reproduces the extra history entry. Disk content stays unchanged.

### S05 — Preserve the drawing view at 1160 × 820

**Steps** Zoom to 7× and open Groups. Accept 3 × 2 unchanged, then grow to 4 × 3. Undo. Increase the width and return to the original width before confirming. Redo.

![Wide resize retains zoom and history](S05.gif)

**Result** Pass. The first confirmation leaves A clean. Resizing reports 4 × 3 tiles and retains 7× and the Groups position. Redo restores 4 × 3 after the second unchanged confirmation.

### S06 — Preserve the drawing view at 848 × 620

**Steps** Zoom to 6×, open Groups and accept the initial dimensions. Grow one column and row, undo, move the width out and back, accept and redo.

![Compact resize retains zoom and history](S06.gif)

**Result** Pass. The unchanged confirmation leaves the clean state intact. Groups stays in place, the status reports 4 × 3 and Redo restores the larger sheet at 6×. Both runs keep the on-disk project byte-identical.

## Code and packages

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant P as ROMKit tile
    W->>T: Set bounds
    alt Tile rectangle
        T->>P: FrameSheet
        P-->>T: Group error or translated sheet
        opt Valid and confirmed
            T->>T: commitSheet and reloadSheet
        end
    else No selection
        T->>T: arrangeInput updates draft
        alt Enter with original dimensions
            T->>T: endArrangement only
        else Enter with changed dimensions
            T->>P: SizeSheet on project copy
            P-->>T: Valid resized sheet
            T->>T: commitSheetWithStatus and reloadSheet
        end
    end
    W->>T: CaptureHistory and check revision
```

[Groups](../../../../internal/smsengine/gui/editor/tiles/groups.go) routes selected tiles through [FrameSheet](../../../../internal/romkit/tile/group.go), which checks containment and translates group coordinates. Confirmation uses the [sheet commit path](../../../../internal/smsengine/gui/editor/tiles/sheet.go). With no selection, [arrangeInput](../../../../internal/smsengine/gui/editor/tiles/arrange.go) applies [SizeSheet](../../../../internal/romkit/tile/sheet_storage.go) only for changed dimensions. Both crop and resize now reload the active sheet through the shared commit path. The [workspace](../../../../internal/smsengine/gui/editor/assets.go) handles persistence and [discard confirmation](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

```mermaid
flowchart LR
    W[smsengine/gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    W --> A[romkit/projectassets]
    T --> H
    T --> P[romkit/tile]
    T --> V[frontend/tilepreview]
    T --> U[frontend/ui]
    U --> I[frontend/interaction]
    T --> I
```

### Supporting checks

After implementation both editor packages passed in full. [TestUnchangedResizePreservesHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) checks clean and dirty projects, revision, status and Redo after restoring the original dimensions. [TestSheetGrowthAndNewSheetSlots](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) checks zoom, pan, scroll and palette slots.

Original investigation before implementation

Seven existing Go tests passed across ROMKit tile, Tiles and the parent editor covering framing, resize, group preservation, cancellation and history. A temporary workspace test compared CaptureHistory before and after. Escape after a 350 ms pause preserved revision and clean state. Enter at original dimensions produced equal snapshots, revision +1, dirty state and available Undo.

Compared each captured manifest against the original or saved bytes. The complete expected project adds six sheet-only zero-filled patterns (IDs 2–7), advances nextTileId to 8 and expands the matrix. Original cells, flips, palette assignments, Pair and all other project data match. B stayed byte-identical.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Close unchanged resize without committing. Add a regression checking dirty state, revision and preservation of Undo and Redo. | gui/editor/tiles | Implemented | [Dimension guard](../../../../internal/smsengine/gui/editor/tiles/arrange.go) and history regression passed in follow-up checks. See S05–S06. |
| R02 | Workflow | Preserve zoom and panel position on resize using the existing sheet commit path. Report the new dimensions after success. | gui/editor/tiles | Implemented | [Shared commit](../../../../internal/smsengine/gui/editor/tiles/sheet.go) and size message verified in S05–S06. |

## File review

Should accepting unchanged dimensions just close the dialog? Should resizing keep the drawing view and show the resulting size? Please record decisions for R01 and R02 separately.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement” · Applied both recommendations and verified the results in S05–S06.
