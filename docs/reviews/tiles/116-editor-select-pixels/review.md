# M116 · Select pixels (`select`)

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Move a patch across a mirrored seam by copying, clearing the source and pasting at one pixel.

## Starting point

- Revision `79a99beb` · Local Select tiles fixes included. Linux Xvfb, X11 EGL, isolated homes and private libraries.
- Use the [three-gem Editor setup](../116-editor-select-tiles/review.md) with clean history, saved project A, Pencil and no selection. Zoom five steps.

## Control

Tiles → Editor → Select pixels (`select`), dashed square left of Select tiles. Press M outside text fields or click the button.

## Expected behavior

Select a region and move its contents through copy and paste.

A reverse drag selects inclusive pixels. Escape restores the starting selection during Ctrl drag. Copy preserves the mask. Delete and Paste each create one edit. Only Save writes A. Leave B, maps, palette and unrelated artwork untouched.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620. Repeat M quickly then pause. Select x=5…10 at y=3 and toggle out x=7. Copy, Delete and Paste at (16,1). Expect a blue gap at x=18. Branch history, retry a failed Save in S01, discard on close or replacement and compare complete manifests after reopen. Paced X11 captures.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 and S02 selected five pixels across two cells. See R02 for discoverability. |
| Undo | Pass | Both runs restored the blue destination while leaving the source cleared. |
| Redo | Pass | Both restored the five red pixels. Undo and fresh Paste left Redo inactive. |
| Save | Pass | S01 retained unsaved edits after denied access. Retry and S02 reopened identically. |
| Discard changes | Pass | S01 close and S02 replacement both supported cancel and then discard. |
| Runtime calls | Pass | Recorded outcomes and focused tests support the source trace below. |
| Package imports | Pass | Both package lists agree with the rendered graph. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S01 and S02 show the outline changing during drag and shrinking on reversal. |
| Repeated work | Three M presses and a pause left one active tool. Preview recalculates from the starting selection. No save occurred. CPU calls were not counted. |
| Undo unit | Copy creates no revision. Delete and Paste are separate edits. Both search orders are covered by [TestSheetSearchAndPaintShareHistory](../../../../internal/smsengine/gui/editor/sheet_test.go). |
| Repeated activation | Button then M was stable. After Undo, Paste could be repeated without filling the gap. |
| Cancellation and focus | Escape with Ctrl held restored six pixels before release. Cancelling discard returned to Tiles. Search focus is covered by the history tests. |

## Scenarios

S03 and S04 repeat both widths after R02. Hover Select pixels in Editor and Indexed Import. Expect the same toggle help with M. Select two pixels and toggle one out in Import. Neither view should write A.

### S01 — Move five pixels and recover from denied Save at 1160 × 820

**Steps** Hover and click Select pixels, repeat M, drag left from (10,3) to (5,3). Start a Ctrl drag, press Escape before releasing, then Ctrl+click (7,3). Copy with Ctrl+C, Delete, click (16,1) and paste with Ctrl+V. Undo, Redo, Undo, paste again and try Redo. Deny writes on A, click Save, restore permissions and retry with Ctrl+S. Delete the pasted shape, cancel Close, press M, close again and discard. Reopen A.

![Five selected pixels move across a seam and survive a failed save and retry](S01.gif)

**Result** Pass. Copy reported five pixels. The original gap stayed red. The pasted gap stayed blue and the five pasted pixels remained selected. Permission denied left the project dirty and disk unchanged. Reopening restored the saved move.

### S02 — Discard during project replacement at 848 × 620

**Steps** Repeat S01 through the history branch. Save normally, delete the destination, open B and cancel the discard prompt. Press M, open B again, confirm discard, check B and reopen A.

![Compact selection, paste and cancellation followed by project replacement](S02.gif)

**Result** Pass. The compact toolbar and M produced the same selection. Cancel retained the deletion. Confirm loaded B. Reopening A showed the saved shape with its gap intact.

**Supporting checks** Compared every captured manifest against the original bytes before Save and saved bytes thereafter. Independently reconstructed the full expected JSON. The first two cells reference sheet patterns 2 and 3 with offsets 29–30 and 29–31 cleared respectively. The second retains its flip. Pattern 1 in the third cell gained red at offsets 8, 9, 11, 12 and 13. All other data including palettes and maps matched. B matched the original example.

Focused checks passed with `EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor -run 'Clipboard|Paste|Selection|Search|CancelTileToggle'`.

### S03 — Shared pixel hint at 1160 × 820

**Steps** Hover Select pixels in Editor and activate it. Use the [Select tiles fixture and private PNG picker](../116-editor-select-tiles/review.md) in Indexed Import at Original size. Hover and activate Select pixels. Drag from (6,3) to (5,3), Ctrl+click (5,3) and press Escape.

![Editor and Import show the configured modifier and M, then Import removes one pixel](S03.gif)

**Result** Pass. Both hints showed “Select pixels · Ctrl+click to add or remove pixels [M]”. Only (6,3) remained selected before Escape. All 15 manifest snapshots matched the starting file.

### S04 — Compact pixel hint at 848 × 620

**Steps** Repeat S03 in the compact window. Check that the full hint including M fits in each toolbar and that Escape clears the remaining pixel.

![Compact Editor and Indexed Import hints followed by the two-pixel selection and toggle](S04.gif)

**Result** Pass. Both hints fit, the selection shrank from two pixels to one and Escape cleared it. All 15 manifest snapshots were unchanged.

**Supporting checks** [TestSelectionHints](../../../../internal/smsengine/gui/editor/tiles/layout_test.go) passed with the default modifier and a temporary Go overlay setting the toggle to Shift. The overlay left project bindings untouched. Both Select tools use [selectionHint](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) with their own command and the [shared label template](../../../../internal/smsengine/gui/editor/tiles/ui/toolbar.yaml).

## Code and packages

The recordings show the canvas and disk outcomes. The call paths below come from source inspection, without runtime instrumentation. Direct package edges were checked with `go list -json ./internal/smsengine/gui/editor ./internal/smsengine/gui/editor/tiles`.

- [Toolbar hints](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) and [command eligibility](../../../../internal/smsengine/gui/editor/tiles/commands.go) distinguish the tool from clipboard commands. [Gesture routing](../../../../internal/smsengine/gui/editor/tiles/editor.go) handles Escape.
- [selectShape and applyPixels](../../../../internal/smsengine/gui/editor/tiles/pixels.go) compute [inclusive bounds](../../../../internal/edit/grid.go), [toggle cells](../../../../internal/edit/selection.go) against the original selection and keep a mask for holes. Copy snapshots the selected ink before Delete.
- [pastePixels and selectPatch](../../../../internal/smsengine/gui/editor/tiles/paste.go) skip gaps, call [PasteSheet](../../../../internal/romkit/tile/sheet_paint.go) for a changed sheet and select the result. The workspace owns [history](../../../../internal/smsengine/gui/editor/history.go), [save](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

```mermaid
sequenceDiagram
    actor A as Artist
    participant T as Tiles
    participant E as edit
    participant P as ROMKit tile
    participant W as Workspace
    A->>T: M then drag
    T->>E: GridRectangle and optional ToggleCells
    E-->>T: Current region
    alt Escape during drag
        T-->>A: Restore original selection
    else Release
        T-->>A: Show selection without editing
        A->>T: Copy
        T-->>A: Report selected pixel count
        A->>T: Delete
        T->>P: PaintSheet
        W->>T: Observe edit revision
        A->>T: Paste
        alt Missing destination or clipboard
            T-->>A: Command unavailable
        else Valid changed destination
            T->>P: PasteSheet with masked changes
            W->>T: Observe second revision
            A->>W: Undo then Redo
            W->>T: Restore checkpoints
            A->>W: Save
            W-->>A: Retain edits on failure or mark saved
            A->>W: Discard a later deletion
        end
    end
```

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> E[internal/edit]
    T --> I[frontend/interaction]
    T --> P[romkit/tile]
    W --> P
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Add a regression that builds a sparse selection by dragging across a mirrored seam and toggling out a pixel. Check the copied count, destination gap and two edit revisions. | editor/tiles | Implemented | [TestSparsePixelMoveAcrossMirroredSeam](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) passed with distinct ink values to verify displayed order. S01 combines the separate [mask](../../../../internal/smsengine/gui/editor/tiles/commands_test.go) and [seam](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) cases without injecting a prepared selection. |
| R02 | Workflow | Share a configurable Select pixels hint across Editor and Import. Explain Ctrl+click to add or remove pixels and keep each command’s own shortcut. | Tiles toolbars | Implemented | S03 and S04 supersede the old hints. [TestSelectionHints](../../../../internal/smsengine/gui/editor/tiles/layout_test.go) passed with both bindings. |

## File review

Check the new hints in S03 and S04. Is the toggle gesture clear at both sizes?

**Reviewer notes**

**Feedback log**

F01 · Chat, R01 and R02 · “continue” · Interpreted as proceeding with both recommended changes. Regression passed and hints verified in S03 and S04. Awaiting review.

F02 · Chat · “continue” · Proceed to Flip horizontally after the verified fixes.
