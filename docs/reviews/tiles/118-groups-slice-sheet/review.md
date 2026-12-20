# M118 · Groups · Slice sheet

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Use the bottom right tile as the frame size for a four-frame animation. Check that the first frame is the top left tile and that the whole batch behaves as one edit.

## Starting point

Revision feb2d48f with local sheet editor, slice availability and scrolling changes. Linux X11 EGL under Xvfb with isolated settings and library and disposable copies of gotiles A and gopickuproom B. A starts clean with no history or selection. The 2 × 2 sheet repeats one asymmetric tile, mirrored on the right. Existing group Pair (ID 7, pose only) spans the top row.

## Control

Tiles → Editor → Groups → Slice sheet (slice). Click with a rectangle of complete tiles that divides the sheet evenly. Enter a prefix, press Enter to preview and click Slice sheet or press Enter to confirm. Escape returns to the draft and a second Escape abandons it.

## Expected behavior

Show four groups in two rows. Only confirmation should append walk 1 through walk 4 with IDs 8 through 11, from left to right and then top to bottom. Keep Pair and all artwork intact. One Undo removes the four groups. Redo restores them. Discard restores the saved batch.

## Validation method

S03 (wide) and S04 (compact) check the hover prediction before prefix entry, compare it with the confirmation preview and repeat with the whole sheet selected.

S01 at 1160 × 820 uses pointer confirmation, a denied Save, retry and Close. S02 at 848 × 620 uses keyboard confirmation and replacement with B. Hover without selection, select the bottom right tile, preview, cancel, retry, confirm, undo, redo and save. Undo, accept a different prefix and try Redo. Cancel discard before accepting it, reopen A and inspect the last frame. Compare the full project at each save boundary. Record discrete X11 frames paced at 800 ms with pointer rings.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Both previews show four groups, a 2 × 2 grid and walk 1 → walk 4. The selected bottom right tile becomes walk 4. |
| Undo | Pass | One Undo removes all four new groups while Pair stays present. |
| Redo | Pass | Redo restores all four. After Undo and a new jump batch, Redo cannot reapply walk. |
| Save | Pass | S01 denied write preserves the original file. Both successful saves append only the expected groups. |
| Discard changes | Pass | Close and project replacement restore the saved walk batch after discarding jump. |
| Runtime calls | Pass | The recordings show the workflow. Focused editor and ROMKit tests verify the operations described below. |
| Package imports | Pass | Direct dependencies verified with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | With no selection the tooltip asks for a whole-tile rectangle. A valid click focuses Frame prefix. |
| Repeated work | Typing edits the draft. Only Enter submits it for frame generation. Hovering over Cancel leaves the preview intact. |
| Undo unit | TestConfirmSliceBatchHistory checks a single revision. S01–S02 confirm one Undo removes the entire batch. |
| Repeated activation | Combined click and Enter, hold and release commit once in the workspace test. The desktop retry after cancellation creates exactly four groups. |
| Cancellation and focus | Cancel and Escape both return to walk. Enter immediately reopens the same preview. TestCloseDuringSlicePreview checks interruption with clean, dirty and undone projects. |

## Scenarios

### S01 — Pointer confirmation at 1160 × 820

**Steps** Fold Painting, zoom, select the tile tool and expand Groups. Hover Slice sheet without a selection. Select the bottom right tile, click Slice sheet, type walk and press Enter. Click Cancel, press Enter and click Slice sheet in the dialog. Undo and redo. Deny write access, try Save, restore access and retry. Undo, slice with jump and try Redo. Cancel Close, then discard and reopen A. Select the top left and bottom right tiles.

![Wide four-frame preview, cancellation, retry and save](S01.gif)

**Result** Pass. The denied save left the original bytes intact. The successful save retained Pair with ID 7 and appended walk 1–4 in order. Discard restored walk after the alternate jump batch.

### S02 — Keyboard confirmation at 848 × 620

**Steps** Repeat the selection and walk preview. Press Escape, Enter to retry and Enter to confirm. Undo, redo and save. Undo and slice with jump. Try Redo, open B and cancel discard. Repeat, discard, inspect B and reopen A. Check both diagonal corners.

![Compact keyboard preview, history and project replacement](S02.gif)

**Result** Pass. The saved project matched the same four additions and preserved the original pose, mirrored cells, pixels and palettes. B remained unchanged. All 78 captured file snapshots matched the expected save state. Both runs reopened with walk 1 at top left and walk 4 at bottom right.

| Group | ID | Column | Row |
|---|---|---|---|
| walk 1 | 8 | 0 | 0 |
| walk 2 | 9 | 1 | 0 |
| walk 3 | 10 | 0 | 1 |
| walk 4 | 11 | 1 | 1 |

### S03 — Predict the batch at 1160 × 820

**Steps** Hover with no selection. Select the bottom right tile, hover again, click and preview w. Escape twice. Select the entire sheet with Ctrl+A and repeat with a.

![Hover predictions and matching previews at 1160 × 820](S03.gif)

**Result** Pass. The first hint predicted four groups of 1 × 1 tiles and the second predicted one group of 2 × 2 tiles. Both matched their previews and fit the window. All 20 captured manifests remained unchanged.

### S04 — Predict the batch at 848 × 620

**Steps** Hover with no selection. Select the bottom right tile, hover again, click and preview w. Escape twice. Select the entire sheet with Ctrl+A and repeat with a.

![Hover predictions and matching previews at 848 × 620](S04.gif)

**Result** Pass. The first hint predicted four groups of 1 × 1 tiles and the second predicted one group of 2 × 2 tiles. Both matched their previews and fit the window. All 20 captured manifests remained unchanged.

## Code and packages

[Groups](../../../../internal/smsengine/gui/editor/tiles/groups.go) checks the selection with ROMKit’s FrameGrid, predicts the count on hover and opens the [prefix field](../../../../internal/smsengine/gui/editor/tiles/browser.go). [Input handling](../../../../internal/smsengine/gui/editor/tiles/sets.go) sends Enter to acceptGroupName. The selected rectangle supplies only the frame dimensions. [GroupFrames](../../../../internal/romkit/tile/group.go) starts from the sheet origin and numbers each row in order. WithGroups validates the combined list on a copy. [Cancellation](../../../../internal/smsengine/gui/editor/tiles/lifecycle.go) restores the draft. [Confirmation](../../../../internal/smsengine/gui/editor/tiles/editor.go) commits the candidate via [commitSheet](../../../../internal/smsengine/gui/editor/tiles/sheet.go). [History](../../../../internal/smsengine/gui/editor/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go) belong to the workspace.

The sequence follows the source. Desktop recordings and manifest comparisons verify outcomes. The direct imports below were checked with go list.

```mermaid
sequenceDiagram
    participant A as Artist
    participant T as Tiles
    participant R as ROMKit tile
    participant D as ConfirmDialog
    participant W as Workspace
    A->>T: Hover Slice sheet
    T->>R: FrameGrid over whole sheet
    R-->>T: Dimensions or invalid fit
    alt Missing or uneven frame
        T-->>A: Disabled with a reason
    else Valid frame size
        T-->>A: Show count and frame size
        A->>T: Click Slice sheet
        T-->>A: Focus frame prefix
        A->>T: Enter walk
        T->>R: GroupFrames over whole sheet
        alt Invalid or duplicate name
            R-->>T: Error, retain draft
        else Valid batch
            T->>R: WithGroups on copy
            R-->>T: Pair and four new frames
            T->>D: Preview count and names
            alt Cancel
                D-->>T: Restore walk draft
            else Confirm
                D-->>T: Commit one candidate
                T-->>W: Publish one change
                W->>T: Restore batch on Undo or Redo
                A->>W: Save or discard later changes
            end
        end
    end
```

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> R[romkit/tile]
    T --> U[frontend/ui]
    T --> I[frontend/interaction]
    U --> I
    W --> P[romkit/projectassets]
    T --> P
```

### Supporting checks

[TestFrameGridMatchesGroupFrames](../../../../internal/romkit/tile/group_test.go) compares predicted dimensions and generated groups for full, offset, uneven, padded and out-of-range rectangles. [TestSliceHintUsesWholeSheet](../../../../internal/smsengine/gui/editor/tiles/groups_test.go) checks the group count for a bottom-right frame and the singular hint for a whole sheet.

[Availability, prefix and name range tests](../../../../internal/smsengine/gui/editor/tiles/groups_test.go), [batch history, interrupted preview and shared search history tests](../../../../internal/smsengine/gui/editor/sheet_test.go) and [TestFrameSheetAndGroups](../../../../internal/romkit/tile/group_test.go) passed. The earlier [frame prefix review](../118-groups-frame-prefix/review.md) covers disabled uneven frames. The [confirmation review](../118-groups-confirm-slice/review.md) covers long names.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Share the frame-fit calculation between ROMKit and Tiles. Return the grid dimensions without creating groups. Keep tooltip wording in Tiles. | romkit/tile and gui/editor/tiles | Implemented | [FrameGrid](../../../../internal/romkit/tile/group.go) is shared by the UI and GroupFrames. The frame geometry and availability tests passed. |
| R02 | Workflow | Show the predicted count and frame size when hovering the enabled button, for example “Slice the whole sheet into 4 groups of 1 × 1 tiles”. | gui/editor/tiles | Implemented | [Hover labels](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) verified in S03–S04. |

## File review

The enabled hint shows the predicted count and frame dimensions before prefix entry.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement” · Shared the frame calculation and added singular and plural hover predictions. Verified in S03–S04.
