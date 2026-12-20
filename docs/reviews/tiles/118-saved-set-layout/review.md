# M118 · Saved set layout

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Change one repeated drawing, save and reopen. Verify both blank positions and the unchanged orientations of the other copies.

## Starting point

Revision feb2d48f with local changes through Groups → Remove. Linux X11 under Xvfb with isolated settings, private library and disposable copies of gotiles A and gopickuproom B. Start clean with no selection or history. In A, a 3 × 2 sheet uses one asymmetric hardware pattern (ID 1) and a stored zero pattern (ID 2). The top row is original, blank, horizontal flip. The bottom row is 90° rotation, blank, original. The last two cells belong to Step and Idle respectively.

## Control

Tiles → Editor → saved set layout. This is the persistence behavior behind the Save button and Ctrl+S. A Pencil click edits a displayed occurrence. Saving writes the current layout. Reopening should reconstruct it without another edit.

## Expected behavior

Only displayed pixel (17, 9) changes from index 4 to 1. The bottom-right cell should reference a new private drawing, with no added hardware slot. Both zero cells remain real, addressable cells. Preserve the other references, transforms, groups, palettes and remaining project data. Undo and Redo act on one stroke.

## Validation method

S01 at 1160 × 820 denies a write then retries with Ctrl+S. S02 at 848 × 620 uses the Save button. Zoom, paint, undo, redo, hover Save, save, repeat Save, undo and branch into a blank cell. Try Redo, cancel discard, then discard via Close or opening B. Reopen A and zoom again. Compare every manifest snapshot against the initial or expected saved file and verify B. Record discrete X11 states paced at 800 ms. Supplement the recordings with model and workspace checks for missing sheets and padding.
S03 at 848 × 620 opens a separate gotiles copy with nine slots and no stored sheet. Hover the title, inspect the last row, paint a real cell, save and reopen. Expect nine cells in an 8 × 2 display with seven trailing padding positions.

S04 (848 × 620) and S05 (1160 × 820) check the revised title hint for nine tiles in an 8 × 2 layout. Verify that hovering leaves the source untouched.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Both reopened drawings match the saved canvas pixel for pixel. S03 distinguishes real blanks from padding. |
| Undo | Pass | The first Undo restores the shared drawing. Undo after a repeated Save also removes just that stroke. |
| Redo | Pass | Redo restores the bottom-right pixel. Painting the lower blank after Undo replaces that branch. |
| Save | Pass | The denied write leaves the original bytes. Retry and compact Save persist only the expected private drawing, reference and ID counter. |
| Discard changes | Pass | Both discard routes preserve the saved drawing and drop the alternate mark. B is unchanged. |
| Runtime calls | Pass | Manifest comparisons, the temporary workspace test and the documented handlers agree on layout ownership. |
| Package imports | Pass | Verified direct edges with go list for editor, tiles, project and rombuild. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The mark appears only in the bottom-right drawing. The title still reports 3 × 2. |
| Repeated work | Reopening twice in the workspace test preserves the catalog and IDs. Existing layouts skip synthesis in EnsureSheets. |
| Undo unit | One Pencil click is one history step. Save and hover add none. Shared search and paint tests cover the two input orders. |
| Repeated activation | S01 and S02 repeat Save immediately. Subsequent snapshots show no duplicate IDs or slots. |
| Cancellation and focus | Escape dismisses discard. The selection shortcut works again before the second Close or Open. |

## Scenarios

### S01 — Save failure, retry and close at 1160 × 820

**Steps** Zoom, mark the bottom-right copy, undo and redo. Hover Save. Deny directory writes, click Save, restore access and press Ctrl+S twice. Undo, paint the lower middle blank, try Redo, cancel Close, then close with discard. Reopen and zoom.

![Wide layout, failed write and retry](S01.gif)

**Result** Pass. The original bytes survived the failure. Save assigned ID 3 to the edited cell. The two blanks still share ID 2. Comparing the 168 × 112 canvas before Save and after reopening found zero changed screen pixels.

### S02 — Save and replace at 848 × 620

**Steps** Repeat the edit and history sequence. Click Save, press Ctrl+S again and make the alternate edit after Undo. Cancel opening B once, then open B with discard. Reopen A and zoom.

![Compact saved layout and project replacement](S02.gif)

**Result** Pass. A retained the intended white pixel and both blank cells. The 144 × 96 canvas matched exactly. The rotated and mirrored copies still reference ID 1.

### S03 — Build a missing layout at 848 × 620

**Steps** Open the nine-slot fixture. Hover the title and zoom. Compare the second position of the last row with the first. Paint pixel (4, 12) in the first position, save, reopen and repeat the inspection.

![Saved blank cells and trailing display padding](S03.gif)

**Result** Pass. The title shows 8 × 2 and its hint counts nine tiles. The black cell reports index 0 before painting. The adjacent gray position says “Grow sheet”. The saved layout contains the nine original IDs in order, seven padding positions and the one changed pixel in ID 9.

### S04 — Compact title at 848 × 620

**Steps** Open the nine-slot fixture from S03 on the updated build. Fold Painting, hover the dimensions and move away.

![Compact title with saved tile and padding counts](S04.gif)

**Result** Pass. The full hint reads “9 saved tiles, including blanks · 7 padding positions” followed by the set name, dimensions and zoom. The source bytes stayed unchanged.

### S05 — Wide title at 1160 × 820

**Steps** Repeat S04 at the wider size. Check the counts with the automatic fit at 2×.

![Wide title with separate padding count](S05.gif)

**Result** Pass. The counts match S04 at 1× and the complete hint fits. Moving away dismisses it without modifying the project.

## Code and packages

[finishPaint](../../../../internal/smsengine/gui/editor/tiles/sheet.go) submits displayed pixels to [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go). [EditSheet](../../../../internal/romkit/tile/sheet_edit.go) separates the changed occurrence before Save. [Workspace persistence](../../../../internal/smsengine/gui/editor/assets.go) passes a snapshot through [SetGraphics](../../../../internal/romkit/rombuild/workspace.go) and [SaveConfig](../../../../internal/smsengine/gui/editor/project/project.go). On open, [PrepareEmbedded](../../../../internal/smsengine/gui/editor/tiles/run.go) calls [EnsureSheets](../../../../internal/romkit/tile/drawing.go). The sequence traces source calls. Snapshots verify the resulting files.

```mermaid
sequenceDiagram
    participant T as Tiles
    participant M as tile.Project
    participant W as Workspace
    participant C as Project config
    T->>M: PaintSheet then EditSheet
    M-->>T: Private drawing for changed shared cell
    W->>T: CommitGesture and Snapshot
    W->>C: SetGraphics then SaveConfig
    alt Validation or write fails
        C-->>W: Report error, retain unsaved state
    else Temporary file replaces manifest
        W->>T: MarkSaved
        W->>C: Reopen via ReadConfig and Graphics
        W->>T: PrepareEmbedded
        T->>M: EnsureSheets
        M-->>T: Existing layout or ordered slots with padding
        T->>M: SheetPixels applies transforms
    end
```

```mermaid
flowchart LR
    W[smsengine/gui/editor] --> T[editor/tiles]
    W --> P[editor/project]
    W --> H[smsengine/history]
    T --> M[romkit/tile]
    P --> R[romkit/rombuild]
    R --> M
```

### Supporting checks

- Compared complete parsed manifests against the expected edit. For S01 and S02 the only changes were the last cell reference, the private pattern with pixel offset 9 changed and the next ID. Every recorded disk snapshot matched the original or final bytes at its expected step.
- The permanent [workspace regressions](../../../../internal/smsengine/gui/editor/sheet_test.go) use the real save and open paths twice for a painted 1 × 1 sheet, a 3 × 2 sheet with only the first and last cells painted, and nine slots without a layout. The complete catalogs and patterns survived both cycles. The sparse drawing test supplies the initial edit through the editor history API. The missing layout test opens a manifest containing only slots for the set.
- [SheetCellRoundTrip, SheetEditOrientations, SheetPadding and StoredPatterns](../../../../internal/romkit/tile/sheet_edit_test.go), [workspace seam and shared history](../../../../internal/smsengine/gui/editor/sheet_test.go), new project storage, mirrored Pencil, title counts, bounds, fit, failed Save retry and Close checks passed.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep the temporary workspace round-trip test as a permanent regression for sparse drawings and missing layouts. | editor | Implemented | [TestSavedSparseSheetLayout and TestSavedLayoutFromSlots](../../../../internal/smsengine/gui/editor/sheet_test.go) passed for two save cycles. |
| R02 | Workflow | When padding exists, explain the difference in the sheet title hint, for example “9 saved tiles, including blanks · 7 padding positions”. Keep the existing hint for complete sheets. | editor/tiles | Implemented | [Title hint](../../../../internal/smsengine/gui/editor/tiles/canvas.go) verified in S04 and S05. [TestSheetTitleGroups](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) checks complete sheets, singular and plural padding, and group names. |

## File review

Compare the original hint in S03 with the separate counts in S04 and S05.

**Reviewer notes**

**Feedback log**

F01 · Chat · “implement” · Approved R01 and R02. Added permanent save and reopen tests and separate padding counts. Verified in S04 and S05.
