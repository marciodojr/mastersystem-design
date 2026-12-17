# M115 · Menu · Copy (`copy`)

[Checklist](../../../milestones/tiles-control-checklist.md#m115) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Copy the upper-left corner of one gem into the center of another. Verify that zeros overwrite color, the original survives, and the untouched middle gem stays identical.

## Starting point

- Revision `7fda095` · Local dock, selection, context menu and Cut fixes. Linux Xvfb, private library and separate copies of gotiles for each recording.
- Open clean with no history or clipboard. Append three variants of the initial pattern with upper-left indices 2, 3 and 4 as IDs 2–4 in Gem 2, a 3 × 1 sheet. Include Gem 3, five other sets and a private second palette. Select Gem 2 and zoom. Retain initial JSON.

## Control

Tiles Editor canvas. Use M to select pixels. Right-click inside the rectangle, then left-click Copy (tile.browser.copy). Ctrl+C shares this command. Requires a nonempty selection and no text focus or room preview.

## Expected behavior

Copy via the menu and paste elsewhere.

Copy must enable Paste without editing pixels, history or disk. One Paste is one edit. Copy after Undo must leave Redo available. Only Save should persist the destination.

## Validation method

S01 at 1160 × 820 tests the menu alone, denied Save, retry and discard on close. S02 at 848 × 620 adds rapid Ctrl+C after menu Copy and discards by opening a private gopickuproom copy. Cancel the first popup with Escape, then copy (0,0)–(3,3) and paste into (18,2)–(21,5). Undo, copy again and redo. Compare decoded JSON against the expected patch. Cut, undo, paint a branch, try Redo, cancel discard, confirm and reopen. Coordinates are inclusive and zero-based. Use xdotool with paced GIFs of real window states.

S03 copies two disconnected pixels with indices 2 and 7 into a 4 × 4 target, saves and checks gaps. S04–S06 target two separated tiles, cuts them and pastes across three tiles. Expect counts of 2 and 128, unchanged gaps and separate history steps.

S07 retries Shift+M with explicit key-down and key-up events to verify the tile shortcut and count.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 and S02 transfer the correct patch. S03 and S06 verify the new pixel count and spacing. |
| Undo | Pass | S01 and S02 return to a clean sheet in one Undo after Paste. Copy has no revision in the probe. |
| Redo | Pass | Ctrl+C after Undo preserves Redo. Painting after undoing a later Cut prevents redoing that Cut. |
| Save | Pass | S01 denies Save and retries. Both projects match the expected JSON and reopen with the pasted corner. |
| Discard changes | Pass | S01 cancels then confirms close. S02 cancels then confirms replacement. Only the saved edit survives. |
| Runtime calls | Pass | Static trace below checked against both recordings and the clipboard probe. |
| Package imports | Pass | Direct edges verified with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The menu closes and the selection remains. S01 and S02 predate the status update. S03 and S06 show actual selected pixel counts. |
| Repeated work | One patch allocation per accepted Copy in the code. S02 repeats the operation and pauses with no dirty indicator or delayed mutation. |
| Undo unit | Only Paste creates an edit. S01 and S02 interleave Copy with Undo and Redo. Shared search history was tested separately. |
| Repeated activation | Menu Copy followed rapidly by Ctrl+C in S02 gives the same saved result as S01. |
| Cancellation and focus | Escape leaves Paste unavailable before the first Copy. Text focus blocks the command in code. No draft or delayed work. OS focus loss was not exercised. |

## Scenarios

### S01 — Copy the corner, retry Save and close at 1160 × 820

**Steps** Follow the wide route above. Inspect the Copy hint and cancel once. After copying, reopen the menu to inspect Paste. Paste with Ctrl+V. Undo, use Ctrl+C on the restored destination and redo. Temporarily deny directory writes for Save, restore access and retry. Branch and test close cancellation and discard.

![Menu Copy, Paste, history, rejected Save, retry and reopening](S01.gif)

**Result** Pass. Of 16 destination pixels, nine changed, including two that became zero. The original and middle tile stayed intact. The failed save preserved the original bytes. The retry matched the full expected project, and reopening excluded the branch.

### S02 — Repeat Copy and replace the project at 848 × 620

**Steps** Start Ctrl+C 230 ms after clicking Copy. Pause, paste and repeat the history check. Save normally. After branching, cancel opening the other project and press M to verify the editor responds. Confirm replacement and reopen the first project.

![Compact Copy and shortcut repeat, independent Redo and discard on replacement](S02.gif)

**Result** Pass. The same nine destination changes persisted. Copy after Undo left the original Paste available for Redo. Replacement discarded the branch without altering the saved file.

### S03 — Copy separated pixels at 1160 × 820

**Steps** Copy (0,0) with Ctrl+C, Ctrl-select (3,3) and use menu Copy. Paste into (18,2)–(21,5), undo, redo and save.

![One pixel, two pixels and Paste with the gaps intact](S03.gif)

**Result** Pass. The status changed from “Copied 1 pixel” to “Copied 2 pixels”. The complete saved JSON matched the expected project, including the selected indices 2 and 7 and untouched gaps.

### S04 — Attempt tile selection at 848 × 620

**Steps** Send Shift+M and Ctrl-select the first and third gems. Copy, cut, paste and undo.

![Shortcut attempt remains in pixel mode](S04.gif)

**Result** Partial. The automated shortcut left pixel mode active. The status correctly counted two pixels. This run does not verify the tile shortcut.

### S05 — Select two tiles with the toolbar at 848 × 620

**Steps** Use Select tiles, Ctrl-select the outer tiles, copy, cut and paste over the row. Undo twice.

![Two selected tiles counted as 128 pixels](S05.gif)

**Result** Partial. The count and Cut are visible. The frame immediately after Paste still shows the menu. S06 repeats with a longer pause.

### S06 — Verify tile gaps after Paste at 848 × 620

**Steps** Repeat S05 and pause after Paste before undoing each edit.

![Outer tiles restored without clearing the middle gem](S06.gif)

**Result** Pass. The status showed “Copied 128 pixels”. Only the outer gems disappeared on Cut. Paste restored both with the middle gem intact. Undo reversed Paste and Cut separately. The saved file stayed unchanged.

### S07 — Retry Shift+M at 848 × 620

**Steps** Send explicit Shift and M press and release events, select the outer gems and use Ctrl+C.

![Tile shortcut followed by a count of 128 copied pixels](S07.gif)

**Result** Pass. Shift+M selected whole tiles. Ctrl+C reported 128 pixels and left the project file unchanged.

## Code and packages

The diagrams trace source code, with the behavior checked on screen and through tests. The [popup](../../../../internal/smsengine/gui/editor/tiles/browser.go) and [Ctrl+C](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) share [tile.browser.copy](../../../../internal/smsengine/gui/editor/tiles/commands.go). The command rejects an empty selection, text focus and room preview. Escape or a second right click dismisses the popup before execution.

[applyPixels and capture](../../../../internal/smsengine/gui/editor/tiles/pixels.go) allocate a new patch with its own dimensions and row-major index bytes. A separate mask distinguishes gaps from selected zeros. The [Paste follow-up](../115-menu-paste/review.md) uses the destination only for upper-left alignment. Copy returns after assigning the patch to the editor. [pastePixels](../../../../internal/smsengine/gui/editor/tiles/paste.go) sends changed pixels and growth to [PasteSheet](../../../../internal/romkit/tile/sheet_paint.go). The workspace handles [history](../../../../internal/smsengine/gui/editor/history.go), [save](../../../../internal/smsengine/gui/editor/assets.go), [close](../../../../internal/smsengine/gui/editor/workspace.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant R as ROMKit
    W->>T: Menu Copy or Ctrl+C
    alt Cancel or disabled command
        T->>T: Preserve the prior clipboard
    else Valid selection
        T->>T: Capture selected indices and gaps, report pixel count
        T-->>W: No revision or save
    end
    W->>T: Later Paste
    alt Pixels already match
        T->>T: Report unchanged pixels
    else Changed pixels
        T->>R: PasteSheet
        R-->>T: Updated project on success
        T-->>W: One edit revision
        W->>T: Restore on Undo or Redo
        W->>W: Save snapshot or discard later changes
    end
```

Direct imports verified with go list for editor and editor/tiles. The workspace calls above describe runtime flow.

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    T --> U[frontend/ui]
    T --> I[frontend/interaction]
    T --> C[romkit/tileui]
    T --> R[romkit/tile]
```

[Clipboard commands](../../../../internal/smsengine/gui/editor/tiles/commands_test.go), [zero-index Copy](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) and [shared history](../../../../internal/smsengine/gui/editor/tiles/search_test.go) passed. Before the change a temporary Go overlay copied indices 1 and 0, cleared the source, attempted Ctrl+C with a mask and pasted to another row. The original indices survived. The permanent test now rejects an empty selection because masked selections are valid. Only Clear and Paste advanced the revision. Run the permanent checks with `EGL_PLATFORM=x11 go test -count=1 ./internal/smsengine/gui/editor/tiles -run 'SheetClipboard|SharedSearchHistory'`.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Make the snapshot test permanent. Change the source after copying, try an unavailable Copy, then verify exact pasted indices and revision count. | Tiles tests | Implemented | [TestClipboardSelectionSnapshot and line and wand tests](../../../../internal/smsengine/gui/editor/tiles/commands_test.go) and [disconnected tiles](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) passed. |
| R02 | Workflow | Show “Copied 4 × 4 pixels” using the actual dimensions in the existing status bar after a successful menu or shortcut Copy. Check both sizes and preserve history. | Tiles | Implemented | F01 revised the format to a pixel count. [Copy status](../../../../internal/smsengine/gui/editor/tiles/pixels.go) verified in [S03](S03.gif) and [S06](S06.gif). |

## File review

The status counts selected pixels, including zero values and excluding gaps.

**Reviewer notes**

**Feedback log**

F01 · Chat · R02 · “Copy only Copy retangular sections? If not then the confirmation with the N x M pixels is misleading.” Follow-up “proceed then.” Implemented irregular clipboard operations, pixel count and snapshot regression coverage. See S03–S06.
