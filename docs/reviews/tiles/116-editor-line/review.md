# M116 · Line (`line`)

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

## Current behavior

The reviewer requested direct drawing with Painting’s inks and brush size. S01 and S02 below document the earlier selection tool. Import Artwork retains that selection behavior.

For S03 and S04, use the same clean three-gem fixture and zoom as before. Set Brush size to 2 px, choose index 5, and check the Line hint. Move the endpoint off course and back. Escape must cancel. Release should paint a 13 × 2 band from x=3 through 15 at y=3 and 4 without Fill. Verify one Undo, Redo and Save. Use the primary ink at 1160 × 820 and secondary at 848 × 620.

## Process

**Original selection review**

Draw a straight band across neighboring occurrences of one pattern. Try a pixel line and then a strip of whole tiles. Cancel, retry, fill, change ink, save and discard a later edit.

## Starting point

- Revision `4c7f7ba1` with the local artwork palette changes, including the Painting layout and the new Fill checks. Run SMS Engine on Linux under Xvfb with X11 EGL. Use a private home, library and disposable projects.
- In a copy of **gotiles**, set the sheet to 3 × 1. Use tile ID 1 in slot 0 three times and flip the middle occurrence horizontally. Keep the original palette, pixels and pattern slot. Put an unedited **gopickuproom** copy in the child directory B.
- Open A in Tiles with Pencil, ink 1, no selection, empty history and no dirty marker. Zoom five steps over the drawing. Pixel coordinates below start at zero.

## Control

**Tiles → Editor → Line** between Select tiles and Wand. Click the icon or press **L** with canvas focus. **M** chooses pixels and **Shift+M** chooses tiles before Line. The last unit survives tool changes. Drag inside the sheet. Escape during drag restores the previous selection.

## Expected behavior

Select both endpoints across a tile boundary in both units. Cancel and retry. Verify only Fill paints.

The status identifies the unit. Selection alone has no project history entry. Filling the mask makes one edit. Preserve the third occurrence, the original pattern, all palette IDs, group data and the other project. Undo should restore the original, Redo should restore the fill, and a different fill after Undo should replace the redo branch.

## Validation method

Use paced window captures with a measured pointer ring. Check each frame against an adjacent copy of the manifest. Compare the final JSON with an independently expanded expectation including new private IDs. Trigger save rejection with a read-only project directory, restore write permission and retry. Use the real close request and the built-in Open folder picker. Reopen A to verify the save point.

- S01 at 1160 × 820 should save only the 12 pixels from (3,3) to (14,3). Cancel and then confirm discard on close.
- S02 at 848 × 620 should save just the first two whole tiles in index 5. Cancel and then confirm discard on project replacement.

| Check | Result| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 and S02 show both units, cancellation and a retry. Maintainer feedback pending. |
| Undo | Pass | Both fills returned to the clean gem drawing with the line selected. |
| Redo | Pass | Both restored the fill. Filling with ink 5 after Undo replaced the first redo branch. |
| Save | Pass | S01 rejected a write, kept the draft and saved after retry. Both reopened at ink 5. |
| Discard changes | Pass | S01 closed and S02 opened B. Both cancelled the prompt once and retained the saved fill after accepting. |
| Runtime calls | Pass | Visible outcomes, 82 manifest snapshots and the focused checks below agree with the traced handlers. |
| Package imports | Pass | Direct edges checked with Go package metadata. ROMKit and edit have no desktop dependencies. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Dragging changes the highlighted mask before release. Both counts include the endpoints. |
| Repeated work | Three L presses 125 ms apart selected one tool. The mask stayed put through a pause. Recomputing the line uses the latest endpoint. |
| Undo unit | Line and Escape left Undo empty. Filling across the seam took one Undo in Tiles. |
| Repeated activation | Both runs tried Enter without a selection, switched units, cancelled and retried. Redo after the ink 5 branch left that fill intact. |
| Cancellation and focus | Escape during the first drag removed the draft. Escape after the second release cleared the mask. The shortcut handler checks text focus. No separate text-field recording was made. |

## Scenarios

### S01 — Pixel line and close at 1160 × 820

**Steps** Hover Line, click it and press Enter with no selection. Drag from (3,3) to (14,3) and cancel before release. Select tiles, press L and repeat the drag. Clear the two-tile selection. Press M, then L three times and repeat in pixels. Pause, use the bucket, undo, redo and undo. Pick ink 5 and press G. Try Redo, then Undo and Redo. Deny writes, try Save, restore permissions and press Ctrl+S. Delete the selection. Cancel the first close, then close again and discard. Reopen A and zoom in.

![Selecting the two endpoints, filling twelve pixels, retrying Save and discarding a deletion on close](S01.gif)

**Result** Pass. The first tile gained five yellow pixels and the horizontally flipped neighbor gained seven. The initial drag and the first released selection left the gems untouched. The failed save displayed a permission error. The first 30 manifest captures match the original bytes. The remaining eight match the successful save.

### S02 — Tile line and replacement at 848 × 620

**Steps** Repeat the cancelled first drag. Press M then L, release a pixel line and clear it. Click Select tiles and press L three times. Drag the same endpoints, pause and press Enter. Exercise the same history branch with G and ink 5. Save and Delete. Choose B in Open folder, cancel the discard prompt and retry. Confirm, check Pickup Room, then reopen A.

![Switching from pixels to two full tiles, filling both, replacing the project and reopening the saved drawing](S02.gif)

**Result** Pass. The compact status showed 12 × 1 pixels, then 2 × 1 tiles. The first 29 manifests matched the baseline. All 15 remaining captures matched the save. The first two displayed tiles contain 128 yellow pixels. The third gem and B remained unchanged.

### S03 — Primary line at 1160 × 820

**Steps** Increase the stepper once, left-click yellow, hover Line and click it. Drag toward the lower edge and redirect the endpoint horizontally. Cancel, repeat and release. Undo, redo and save.

![A two-pixel primary line follows the endpoint across a flipped tile](S03.gif)

**Result** Pass. The hint showed 2 px. The first preview disappeared on Escape. The final line crossed the seam without leaving the earlier diagonal behind.

### S04 — Secondary line at 848 × 620

**Steps** Right-click yellow after setting 2 px. Hover Line, press L and repeat S03 with the right mouse button and no selection.

![The secondary ink draws a straight line in the compact editor](S04.gif)

**Result** Pass. Primary stayed white. The saved band used index 5. Both runs changed 26 positions across two private occurrences, preserved the flipped orientation and left the original pattern untouched.

## Code and packages

**Current trace for S03 and S04.** [Line](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) shows the shared brush width. In [dragStroke](../../../../internal/smsengine/gui/editor/tiles/pixels.go), Line restores the press snapshot, clears provisional growth and palette choices, and runs GridLine from the fixed start through the latest endpoint. Each point uses the Pencil tip, selection clipping and ink checks. Release commits once. The package graph below still applies.

```mermaid
sequenceDiagram
    participant T as Tiles
    participant E as edit
    participant R as ROMKit
    T->>T: Capture origin, ink and original pixels
    loop Endpoint changes
        T->>T: Restore original drawing
        T->>E: GridLine from origin
        E-->>T: Centers for brush preview
    end
    alt Escape or incompatible ink
        T->>T: Restore drawing without an edit
    else Release with changes
        T->>R: PaintSheet
        R-->>T: One updated sheet
    end
```

**Historical trace for S01 and S02**

The recordings show window state and file changes. The call sequence is a source trace. The [toolbar](../../../../internal/smsengine/gui/editor/tiles/ui/toolbar.yaml) and [L binding](../../../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml) reach [registerCommands](../../../../internal/smsengine/gui/editor/tiles/commands.go). [startStroke, dragStroke and selectShape](../../../../internal/smsengine/gui/editor/tiles/pixels.go) retain the unit, take a rollback snapshot and rebuild the mask. [SelectionShape](../../../../internal/edit/selection.go) divides the endpoints by the step before [GridLine](../../../../internal/edit/grid.go). The [gesture](../../../../internal/edit/gesture.go) finishes on release or cancellation.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant E as edit
    participant R as ROMKit
    W->>T: Line or L
    alt Text input owns focus
        T-->>W: Reject the tool command
    else Editor ready
        T->>T: Keep pixel or tile unit
        T->>E: SelectionShape with both endpoints
        E-->>T: GridLine mask
        alt Escape during drag
            T->>T: Restore prior selection
        else Release
            T-->>W: Selection only
            opt Fill with a new ink
                T->>R: PaintSheet for selected pixels
                R-->>T: Private IDs for changed occurrences
                T-->>W: One revision
                W->>T: Undo or redo the drawing
                W->>W: Save then discard later edits
            end
        end
    end
```

[applyPixels](../../../../internal/smsengine/gui/editor/tiles/pixels.go) checks each pixel against the mask. A palette conflict cancels the fill. [finishPaint](../../../../internal/smsengine/gui/editor/tiles/sheet.go) commits through [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go) and [EditSheet](../../../../internal/romkit/tile/sheet_edit.go). [History](../../../../internal/smsengine/gui/editor/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go) belong to the host. The graph shows direct imports verified with `go list -json` for these packages. Both diagrams rendered in Mermaid. The host observes the Tiles revision and owns history.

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

For both saved manifests, start with the original JSON and give the first two cells private sheet-only IDs 2 and 3. Set the next ID to 4. Write the selected coordinates to their private copies of pattern 1. Reverse the second tile’s local x coordinate before writing. Full equality against this expectation verified the flip, the third cell, original pattern and palettes. The [selection tests](../../../../internal/edit/selection_test.go), [editor gestures](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go), [Fill and clipboard checks](../../../../internal/smsengine/gui/editor/tiles/commands_test.go) and [mixed palette checks](../../../../internal/smsengine/gui/editor/tiles/palette_choices_test.go) passed.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Add a table test for the complete Line → Fill sequence in both units, including a reversed diagonal and a flipped neighbor. | editor/tiles | Implemented | [TestLineBrush](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) checks direct drawing, reversed diagonal, flipped neighbor, both inks and history in place of the retired selection workflow. S01 and S02 verify the horizontal seam. Compare exact masks and one revision for diagonal endpoints too. |
| R02 | Workflow | Include the current unit in the Line tooltip. | Tiles toolbar | Implemented | S03 and S04 verify the [live pixel width](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) instead of the retired unit choice. S02 shortens the status once a mask exists. Check that hovering Line shows pixels or tiles before the next drag. |

## File review

Please check the revised Line preview and release behavior in S03 and S04.

**Reviewer notes**

**Feedback log**

The reviewer requested direct ink drawing with the shared thickness setting. Both suggestions were adapted to that change.
