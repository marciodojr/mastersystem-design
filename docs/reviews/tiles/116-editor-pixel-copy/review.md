# M116 · Pixel Copy

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

## Process

Copy a disconnected highlight across a mirrored seam into another region. Try two placements and save only the second one.

## Starting point

Revision `703806e3` plus the local boundary regression test and review. Linux Xvfb with X11 EGL, private home and library, disposable gotiles A containing gopickuproom B. Use the [three-cell fixture](../116-editor-select-all/review.md) with repeated pattern 1 and a horizontally mirrored middle cell. In the source pattern set offsets 29, 30 and 31 to inks 2, 3 and 5. Start in Pencil with no clipboard, edits or selection and zoom five steps.

## Control

Tiles → Editor → Ctrl+C (`tile.browser.copy`). Use M and Ctrl-click for the sparse selection, then Ctrl+V to inspect the snapshot. Reuse [M115 Menu Copy](../115-menu-copy/review.md) for the context menu and prior decision to show a count.

## Expected behavior

Copy without a selection should leave the drawing unchanged. Selecting x = 5–10 on row 3 and excluding x = 7 should report five pixels. Paste at (16,1) should show indices 2, 3, 4, 5, 3, 2 including the untouched gap at x = 18. Copy adds no project revision or disk changes and should preserve Redo. Paste adds one edit.

## Validation method

S03–04 repeat empty Copy before and after a five-pixel snapshot at both sizes. Check the new hint, paste the preserved patch and verify that Search retains its own shortcut handling.

S05–06 repeat S03–04 after guarding against a typed c arriving with Ctrl+C. Expect the full query def to remain selected.

S07 repeats S06 at compact width with a longer delay between zoom steps because the setup failed before Copy.

Use paced X11 captures at 1160 × 820 (S01) and 848 × 620 (S02). Repeat Copy, deselect, try Copy again and paste at a one-pixel destination. Undo and redo, undo and branch to (16,6). Save after a denied write in S01 and normally in S02. Paste again, cancel and confirm discard through Close or Open folder, then reopen. Compare both full manifests and check clipboard isolation and history with focused tests.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Both sizes reported five pixels and preserved the gap. S05 and S07 verify the new prompt after empty Copy. User observations pending. |
| Undo | Pass | One Undo removed the first paste. Copy alone did not add a drawing step. |
| Redo | Pass | Redo restored the first paste. The second destination replaced that branch. A permanent test also checks Copy while Redo was available. |
| Save | Pass | S01 denied write preserved A. Retry and S02 saved only the second destination. |
| Discard changes | Pass | Both runs cancelled the confirmation and retained the extra paste, then discarded it and reopened A. |
| Runtime calls | Pass | Recordings, snapshot tests and workspace input checks support the trace. |
| Package imports | Pass | Direct imports verified with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Frames 7–8 showed “Copied 5 pixels” with the source untouched. |
| Repeated work | Each explicit Copy captures values and a mask for the selected bounds. Two commands produced the same usable patch. No project commit occurred. |
| Undo unit | Only changed pastes created drawing entries. Undo after editing Search restored the query independently in the temporary test. |
| Repeated activation | Repeating Copy and then pressing Ctrl+C without a selection kept the five-pixel snapshot available. |
| Cancellation and focus | Escape deselected without clearing the clipboard. S01–02 retained the previous status. S05 and S07 replace it with the hint. Search focus isolates Ctrl+C from the pixel clipboard. |

## Scenarios

### S01 — Copy across a mirrored seam at 1160 × 820

**Steps** Try Ctrl+C with no selection. Press M, drag from (5,3) to (10,3) and Ctrl-click (7,3) to exclude it. Copy twice, deselect and press Ctrl+C again. Select (16,1), paste, deselect, undo, redo and undo. Paste at (16,6), deselect and try redo. Deny folder writes, click Save, restore permission and retry with Ctrl+S. Paste again at (16,1). Cancel Close, then confirm discard and reopen A.

![Wide editor copies five pixels, preserves a gap, saves the second destination and discards the extra paste](S01.gif)

**Result** Pass. Both pastes preserved the displayed order. The excluded position stayed blue. The denied write preserved the original bytes. Frame 22 saved sheet-only pattern 2 for the third cell with offsets 48–53 reading 2, 3, 4, 5, 3, 2 and nextTileId 3. The original pattern, mirrored source, palette assignments and map stayed unchanged. Reopen showed only the row 6 paste.

### S02 — Compact copy and replacement at 848 × 620

**Steps** Repeat the S01 selection and history sequence. Save normally, paste again at (16,1), then open B. Cancel, repeat and confirm discard. Verify B accepts M and reopen A.

![Compact editor retains the sparse clipboard after deselection and recovers the saved row after project replacement](S02.gif)

**Result** Pass. Frame 21 saved the same five changed indices as S01. Cancel kept both pastes. Reopen restored only the row 6 copy. All 70 snapshots across both runs matched their expected manifests. B remained byte-identical.

### S03 — Empty selection feedback at 1160 × 820

**Steps** Repeat S01 through the first paste. Undo and redo, then type def in Search, select all and press Ctrl+C.

![The new hint preserves the pixel snapshot but the selected query becomes c](S03.gif)

**Result** Partial. The first and second empty Copy prompts appeared. The five-pixel paste retained its gap. The desktop delivered the shortcut letter to Search, replacing def with c. See S05.

### S04 — Empty selection feedback at 848 × 620

**Steps** Repeat S03 at compact width. Check the full status text and the query after Ctrl+C.

![The compact hint fits but Ctrl+C changes the selected search query](S04.gif)

**Result** Partial. The clipboard remained usable and the hint fit. Search reproduced the same input problem. See S07.

### S05 — Search guard at 1160 × 820

**Steps** Repeat S03 with the shared text input guard. Check the hint, pasted shape and query selection.

![Wide editor preserves the selected Search text and the earlier pixel copy](S05.gif)

**Result** Pass. The prompt replaced “Copied 5 pixels” and the original patch still pasted. Ctrl+C left def selected. No files changed.

### S06 — Compact setup at 848 × 620

**Steps** Start the compact rerun and locate the source after zooming.

![Compact setup lost the target during zoom before Copy could run](S06.gif)

**Result** Partial. The source was outside the visible drawing area after setup. The capture stopped before Copy. S07 repeats the check.

### S07 — Search guard at 848 × 620

**Steps** Repeat S04 with longer intervals between initial wheel events. Check the hint and the query before and after Ctrl+C.

![Compact editor preserves the pixel clipboard and the selected query](S07.gif)

**Result** Pass. The hint fit at compact width. The pasted shape retained its gap and def stayed selected after Ctrl+C. Both files were unchanged.

## Code and packages

[Shortcuts](../../../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml) enter [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) and [toolbarShortcut](../../../../internal/smsengine/gui/editor/tiles/toolbar.go). Focused text prevents the drawing shortcut. The [command registry](../../../../internal/smsengine/gui/editor/tiles/commands.go) requires a ready Editor, an active selection and no room preview. Disabled commands leave the prior clipboard intact. [capture and applyPixels](../../../../internal/smsengine/gui/editor/tiles/pixels.go) copy displayed indices and the inclusion mask into a patch. Copy reports the selected pixel count and returns before painting.

[pastePixels](../../../../internal/smsengine/gui/editor/tiles/paste.go) starts at the destination minimum, skips excluded positions and calls [PasteSheet](../../../../internal/romkit/tile/sheet_paint.go). The pasted shape stays selected. The workspace owns [history](../../../../internal/smsengine/gui/editor/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

The diagrams follow source inspection and go list. [Clipboard snapshot tests](../../../../internal/smsengine/gui/editor/tiles/commands_test.go) cover deleting the source and rejecting empty Copy. [TestSparsePixelMoveAcrossMirroredSeam](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) checks the displayed order and gap. [TestSheetCopyPreservesRedoAndSearchHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) checks repeated Copy, empty Copy, Redo and query Undo. [TextInput.Edit](../../../../internal/frontend/interaction/text_input.go) consumes the copy chord before a simultaneous printable c can replace selected text. This check covers preserving text, not operating-system clipboard contents. Repeat the existing checks with

```sh
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor -run 'TestSheetCopyPreservesRedoAndSearchHistory|TestClipboardSelectionSnapshot|TestClipboardSparsePixelsAndWand|TestSparsePixelMoveAcrossMirroredSeam|TestSheetSearchAndPaintShareHistory'
```

```mermaid
sequenceDiagram
    actor Artist
    participant Editor as Tiles Editor
    participant Clip as Clipboard patch
    participant Sheet as ROMKit sheet
    participant Workspace
    Artist->>Editor: Ctrl+C
    alt Search focused
        Editor-->>Artist: Preserve query and selection
    else Empty selection
        Editor-->>Artist: Prompt for pixels or tiles and keep clipboard
    else Ready selection
        Editor->>Clip: Snapshot indices and mask
        Editor-->>Artist: Report count without revision
        Artist->>Editor: Select destination and press Ctrl+V
        Clip-->>Editor: Selected pixels in displayed order
        Editor->>Sheet: Paste included positions
        Sheet-->>Editor: Updated sheet
        Editor-->>Workspace: One revision for changed pixels
        Artist->>Workspace: Undo or Redo
        Workspace-->>Artist: Restore drawing
        Artist->>Workspace: Save
        Workspace-->>Artist: Persist drawing or retry after failure
        Artist->>Workspace: Paste again and close or replace
        Workspace-->>Artist: Cancel or discard
    end
```

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> I[frontend/interaction]
    W --> H[smsengine/history]
    W --> P[romkit/tile]
    T --> I
    T --> H
    T --> P
    T --> C[internal/command]
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep the temporary workspace test for repeated Copy after Undo, Redo preservation and Search history. | gui/editor | Implemented | [Shared history regression](../../../../internal/smsengine/gui/editor/sheet_test.go) and [text input tests](../../../../internal/frontend/interaction/input_test.go) passed. |
| R02 | Workflow | When Ctrl+C is pressed on the drawing without a selection, show “Select pixels or tiles to copy” in the status bar. Keep the prior clipboard and leave focused text input alone. | Tiles Editor | Implemented | [Shortcut feedback](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) verified in [S05](S05.gif) and [S07](S07.gif). |

## File review

See S05 and S07 for the new feedback and focused Search checks.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement all” — Added permanent history coverage, empty Copy feedback and a guard for the typed character found in S03–04. See S05 and S07.
