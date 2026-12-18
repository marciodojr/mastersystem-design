# M116 · Select all (`select_all`)

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

**Fixed in S09–10.** Original finding — At both widths, hovering over the project browser blocks Ctrl+A after Search loses focus. See S07 and S08.

## Process

Replace a search query without disturbing a small drawing selection. Return to the sheet, select the complete drawing, then edit the selected pixels and check the shared history.

## Starting point

Revision `79a99beb` plus local selection, transformation and preview fixes. Follow the [three-gem Editor setup](../116-editor-select-tiles/review.md) under Linux Xvfb with X11 EGL. Use fresh disposable gotiles A containing gopickuproom B and a private library. Start saved in Pencil, empty history, search and selection. The 3 × 1 sheet repeats one pattern with a mirrored middle cell. Zoom five steps.

## Control

Tiles → Editor → Selection → Select all (`tile.editor.select_all`) and Ctrl+A on the sheet. Compare Ctrl+A inside Search tile sets (`text.select_all`). A modal, active drag or focused text field should block the sheet shortcut.

## Expected behavior

Ctrl+A in Search selects the query alone. Selecting all on the canvas clears any holes and keeps pixel or tile units. Selection alone must not create edits. A single Fill should change all 192 pixels in one step. Only Save persists drawing changes. Keep queries, focus and selection out of saved data.

## Validation method

S09 and S10 repeat the blur checks in pixel and tile modes respectively. Check the hint against the resulting dimensions, clear the selection between browser positions and verify unchanged files.

S07 and S08 test Ctrl+A after Escape without moving the pointer from Search, then over a card and finally the canvas. Expect the unfocused field to leave Ctrl+A available to the drawing.

S03 and S04 stopped after saving. S05 and S06 reopen copies of the saved files to repeat and complete both discard checks.

Record paced X11 frames. S01 at 1160 × 820 and S02 at 848 × 620 compare the panel button, repeated shortcuts, Escape and query replacement over a partial selection. S03 and S04 check an edit at both widths, Undo, Redo, branching, denied Save and retry in S03 and discard through close or replacement. Compare complete manifests after reopening.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S09–10 verify both fixes. S01–02 pass with direct clicks. S07–08 lose Ctrl+A over the browser at both widths. User observations pending. |
| Undo | Pass | S03–04 restored the original gems and clean state in one step. |
| Redo | Pass | Fill returned in one step. A new edit after Undo replaced the redo branch. |
| Save | Pass | S03 denied write left A intact. Retry and S04 saved the same expected drawing. S05–06 reopened it. |
| Discard changes | Pass | S05–06 covered cancel, close, replacement and reopen. Neither manifest changed. |
| Runtime calls | Pass | Desktop runs and a temporary input test isolated the early return before shortcut dispatch. |
| Package imports | Pass | go list confirmed the direct dependencies below. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | At both sizes the button outlined the drawing and reported 24 × 8 pixels. Its hint said “Select every tile in the set [Ctrl+A]”. |
| Repeated work | Selection updates bounds and clears the mask directly. Only search filtering has a 250 ms delay here. |
| Undo unit | Selection adds no revision. Fill is one shared history entry. Undo after replacing def with tile removed the typing run ile, leaving t. Redo restored tile. |
| Repeated activation | Two Ctrl+A presses kept the same bounds. One Escape cleared them. |
| Cancellation and focus | Escape cleared Search and released focus. Hover alone still blocked the shortcut in S07–08. |

## Scenarios

### S01 — Pixel selection at 1160 × 820

**Steps** Collapse Painting, expand Selection, hover and click Select all. Press Escape, then M and click (5,3). Search for def, press Ctrl+A, type tile, undo and redo. Click the same pixel, press Ctrl+A twice and Escape.

![Search replacement leaves one pixel selected until the canvas shortcut selects the drawing](S01.gif)

**Result** Pass. Search selected only def. The drawing went from 1 × 1 to 24 × 8 pixels and then cleared. A stayed clean.

### S02 — Tile selection at 848 × 620

**Steps** Repeat S01 using Select tiles instead of M. Check the count after returning from Search.

![The compact editor selects one tile then all three tiles](S02.gif)

**Result** Pass. Query changes preserved the single tile. Ctrl+A selected 3 × 1 tiles. Neither file changed.

### S03 — Fill and retry Save at 1160 × 820

**Steps** At opening zoom press M, Ctrl+A and Enter. Undo, redo, undo, press G and try redo. Deny folder writes, click Save, restore writes and retry with Ctrl+S.

![The three gems return on Undo and the filled drawing survives a Save retry](S03.gif)

**Result** Partial. The denied write preserved the original bytes. Retry saved ink 1 across all 192 pixels. Recording stopped after retry. S05 completes discard.

### S04 — Fill in tile units at 848 × 620

**Steps** Choose Select tiles and repeat the fill and history sequence from S03. Save normally with Ctrl+S, press Delete and start Open folder.

![The compact editor fills all three tiles and saves the result](S04.gif)

**Result** Partial. Recording stopped during replacement. S06 repeats that part. Both saved manifests matched the expected data exactly. Sheet-only patterns 2–4 each hold 64 pixels of ink 1 and nextTileId is 5. Pattern 1, the middle flip, palettes, map and B stayed unchanged. No query or selection was saved.

### S05 — Discard on close at 1160 × 820

**Steps** Open a byte-identical copy of S03’s saved A. Press M, Ctrl+A and Delete. Cancel Close with Escape, then close again and confirm discard. Reopen A and press Ctrl+A.

![Cancelling keeps the edit and reopening after discard restores the saved white strip](S05.gif)

**Result** Pass. Cancel retained the deletion. Reopening restored all three white cells and the saved bytes were unchanged.

### S06 — Discard on replacement at 848 × 620

**Steps** Open a copy of S04’s saved A. Choose Select tiles, press Ctrl+A and Delete. Open B, cancel, then repeat and confirm discard. Reopen A and press Ctrl+A.

![Replacing A with B and reopening A recovers the saved drawing](S06.gif)

**Result** Pass. Cancel kept A open. Confirmation loaded B. Reopening A showed the white strip. Both files retained their original bytes for this run.

### S07 — Shortcut after Escape at 1160 × 820

**Steps** Press M and click (4,3). Search for def, press Ctrl+A and Escape. Press Ctrl+A over the unfocused field, then over a card, then over canvas pixel (13,5). Move without clicking. Finish with Escape.

![The single pixel stays selected over Search and a card until Ctrl+A over the canvas](S07.gif)

**Result** Fail. Escape cleared the query and focus. Both browser positions blocked Ctrl+A. Only the last position produced 24 × 8 pixels.

### S08 — Shortcut after Escape at 848 × 620

**Steps** Repeat S07 at compact width with the same pointer positions relative to the controls.

![The compact browser also blocks Ctrl+A after focus leaves Search](S08.gif)

**Result** Fail. The selection stayed at one pixel until the pointer moved onto the drawing. Neither run changed disk data.

### S09 — Pixel shortcut after blur at 1160 × 820

**Steps** Expand Selection, press M and hover Select all. Repeat S07, clearing the selection between field and card checks.

![Pixel hint and selection after Escape over Search and a tile-set card](S09.gif)

**Result** Pass. Search kept Ctrl+A while focused. After Escape both positions selected 24 × 8 pixels as advertised. Both manifests stayed byte-identical.

### S10 — Tile shortcut after blur at 848 × 620

**Steps** Repeat S09 with Select tiles. Check the hint, single tile during search and full dimensions after each shortcut.

![Compact tile hint and three selected tiles over both browser targets](S10.gif)

**Result** Pass. The hint and both selections showed 3 × 1 tiles. Escape cleared the selection and both manifests stayed byte-identical.

## Code and packages

[UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) checks gestures and routes group and [browser input](../../../../internal/smsengine/gui/editor/tiles/browser.go) before [toolbar shortcuts](../../../../internal/smsengine/gui/editor/tiles/toolbar.go). [sheetList](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go) calls [editSearch](../../../../internal/smsengine/gui/editor/tiles/search.go), which uses [TextRun.Edit](../../../../internal/frontend/interaction/text_history.go) and [TextInput.SelectAll](../../../../internal/frontend/interaction/text_input.go). The original final hit test consumed hover alone. It now requires pointer input. [TestSelectAllAfterSearchEscape](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) covers both units, both hover positions, focus, drag rejection and revision stability.

A temporary Go overlay exercised UpdateAt on a mirrored sheet. After blur [HasTextFocus](../../../../internal/smsengine/gui/editor/tiles/sets.go) was false and the shortcut matched an enabled command. The pixel selection stayed 3 × 1 over the browser and became 24 × 8 away from it. When delivered, both unit modes cleared a sparse mask without changing revision. A drag blocked the command.

The [Selection panel](../../../../internal/smsengine/gui/editor/tiles/inspector.go) and shortcut share [command registration](../../../../internal/smsengine/gui/editor/tiles/commands.go). The command takes region bounds and clears the mask, retaining step 8 for tile selection or 1 for pixels. Fill follows [applyPixels](../../../../internal/smsengine/gui/editor/tiles/pixels.go), [finishPaint](../../../../internal/smsengine/gui/editor/tiles/sheet.go) and [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go). The workspace owns [history](../../../../internal/smsengine/gui/editor/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

Focused checks passed, including [shared history and search persistence](../../../../internal/smsengine/gui/editor/sheet_test.go).

```sh
CGO_ENABLED=0 go test -count=1 ./internal/frontend/interaction -run 'TextEditSelection|Typing|HistoryChords'
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor -run 'SelectAll|Search|EditorSelection|SelectionRelease'
```

```mermaid
sequenceDiagram
    actor Artist
    participant Editor as Tiles UpdateAt
    participant Browser as sheetList
    participant Field as TextInput
    participant Sheet as Sheet selection
    participant Workspace
    Artist->>Editor: Ctrl+A
    Editor->>Browser: Route browser input
    alt Search focused
        Browser->>Field: SelectAll
        Field-->>Artist: Highlight query
    else Browser pointer action
        Browser-->>Editor: Handle pointer input locally
        Editor-->>Artist: Selection unchanged
    else Keyboard shortcut including browser hover
        Editor->>Sheet: Select bounds and clear mask
        Sheet-->>Artist: Outline and count
        Artist->>Editor: Fill
        Editor->>Workspace: Commit painted sheet
        Artist->>Workspace: Undo or Redo
        Workspace-->>Artist: Restore drawing
        alt Save succeeds
            Workspace->>Workspace: Persist artwork and mark clean
        else Discard confirmed
            Workspace->>Workspace: Close or replace project
        end
    end
```

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    W --> I[frontend/interaction]
    W --> U[frontend/ui]
    W --> P[romkit/tile]
    T --> H
    T --> I
    T --> U
    T --> P
    T --> C[internal/command]
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Let Ctrl+A reach the sheet after blur even over Search or a card. Keep browser clicks and scrolling local. | editor/tiles | Implemented | [Fix](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go) verified in [S09](S09.gif) and [S10](S10.gif). Repeat S07–08 in both units and test focused Search and active drags. |
| R02 | Workflow | Match the hint to the result, e.g. “Select all 24 × 8 pixels” or “Select all 3 × 1 tiles” with the configured shortcut. | Tiles Editor | Implemented | [Fix](../../../../internal/smsengine/gui/editor/tiles/inspector.go) verified in [S09](S09.gif) and [S10](S10.gif). Compare hint and resulting count in S01–02. |

## File review

Please review the corrected behavior in S09 and S10.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement the suggestions” — Implemented both changes. S09 and S10 verify the fixes for S07–08 and the unit hint from S01–02.
