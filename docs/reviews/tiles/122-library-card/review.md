# M122 · Tile set card

[Checklist](../../../milestones/tiles-control-checklist.md#m122) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Inspect Furniture before importing a local copy.

## Starting point

- Revision `702bf5e8` · Linux Xvfb with local Library redesign, Editor tool changes and a temporary Go overlay for scripted workspace input, logging and frame capture.
- Use two clean Pickup Room copies and a private library containing Review · Furniture. Open Tiles → Library with no card selected and empty history.

## Control

Tiles Library, Tile set card, bottom browser in both sources. Start with an empty preview. Select Furniture from filtered shared results and the project card in Publish. Verify sheet dimensions and Editor isolation.

## Expected behavior

Select by identity in each source. Verify the empty canvas before selection and the complete sheet afterward.

Only Import adds a local set. View changes must leave project data, history and library files alone.

## Validation method

Odd scenarios at 1160 × 820 and even scenarios at 848 × 620 share paced frames across the browser and panel checks. Start with an empty preview. Select Furniture from filtered shared results and the project card in Publish. Verify sheet dimensions and Editor isolation. Repeat, pause, import, undo, redo, branch and try a denied save. Retry and reopen. Cancel then confirm replacement and close. Compare project files and library contents.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | The initial preview was empty. The filtered Furniture card displayed all 384 cells. The active Publish card retained the 800-cell project sheet. See S05 and S06. |
| Undo | Pass | One Undo removed Furniture, restoring the original clean project snapshot. |
| Redo | Pass | Redo restored the imported snapshot. Undo followed by a fresh import cleared Redo. |
| Save | Pass | Denied writes left the file unchanged and the project dirty. Retry saved two sets. Reopen showed two. Map layers and placements matched baseline. |
| Discard changes | Pass | S05–S06 cancelled then confirmed both prompts. The first file matched the successful save and the second matched baseline byte for byte. |
| Runtime calls | Pass | Scripted dispatch and the focused tests below plus the static trace below. |
| Package imports | Pass | Direct imports checked with go list for editor and tiles. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The initial preview was empty. The filtered Furniture card displayed all 384 cells. The active Publish card retained the 800-cell project sheet. |
| Repeated work | TestSearchDebounce verifies one application at 250 ms after the final input. The second idle update did no filter work. |
| Undo unit | Query edits share the timeline but leave the project clean. Import adds one project step. TestSheetSearchAndPaintShareHistory covers search interleaving. |
| Repeated activation | Two header clicks restored the original fold state. Reselecting an active card preserved the preview. |
| Cancellation and focus | Esc immediately cleared the focused filter. Search was empty on reopen. Escape retained the dirty copy in each discard dialog. |

## Scenarios

The recordings use real workspace frames with scripted input on Linux Xvfb. S05 used the default EGL setting after X11 startup stopped during gamepad initialization before any frame. Other runs used EGL X11. They share one import sequence across three reviews. The test overlay recorded project snapshots, query, applied filter, match count, panel and preview state and history availability. The original library files were compared after each run. S03–S06 included Review · Coin alongside Furniture. Physical pointer timing was outside this check.

### S01 — Furniture only at 1160 × 820

**Steps** Open the library, type Fu then rn, pause and select Furniture. Fold and reopen Source. Choose Publish, click the active card, toggle Source twice and search for Def. Return to Browse, append zzz and pause. Clear with Escape, undo in Editor, then undo once and redo twice in Library. Search FuRn and select Furniture. Import, undo, redo, undo and import again. Deny writes, save, restore access, retry and reopen. Name the next copy Second. Cancel then confirm replacement. Import in the other project and repeat with Close.

![Tile set card and Furniture import at 1160 pixels](S01.gif)

**Result** Pass. The initial preview was empty. The filtered Furniture card displayed all 384 cells. The active Publish card retained the 800-cell project sheet. Both discarded projects matched the expected files.

### S02 — Furniture only at 848 × 620

**Steps** Open the library, type Fu then rn, pause and select Furniture. Fold and reopen Source. Choose Publish, click the active card, toggle Source twice and search for Def. Return to Browse, append zzz and pause. Clear with Escape, undo in Editor, then undo once and redo twice in Library. Search FuRn and select Furniture. Import, undo, redo, undo and import again. Deny writes, save, restore access, retry and reopen. Name the next copy Second. Cancel then confirm replacement. Import in the other project and repeat with Close.

![Tile set card and Furniture import at 848 pixels](S02.gif)

**Result** Pass. The initial preview was empty. The filtered Furniture card displayed all 384 cells. The active Publish card retained the 800-cell project sheet. Both discarded projects matched the expected files.

### S03 — Coin and Furniture at 1160 × 820

**Steps** Open the library, type Fu then rn, pause and select Furniture. Fold and reopen Source. Choose Publish, click the active card, toggle Source twice and search for Def. Return to Browse, append zzz and pause. Clear with Escape, undo in Editor, then undo once and redo twice in Library. Search FuRn and select Furniture. Import, undo, redo, undo and import again. Deny writes, save, restore access, retry and reopen. Name the next copy Second. Cancel then confirm replacement. Import in the other project and repeat with Close.

![Tile set card and Furniture import at 1160 pixels](S03.gif)

**Result** Pass. The initial preview was empty. The filtered Furniture card displayed all 384 cells. The active Publish card retained the 800-cell project sheet. Both discarded projects matched the expected files.

### S04 — Coin and Furniture at 848 × 620

**Steps** Open the library, type Fu then rn, pause and select Furniture. Open colors, then reopen Source. Fold and reopen Source. Choose Publish, click the active card, toggle Source twice and search for Def. Return to Browse, append zzz and pause. Clear with Escape, undo in Editor, then undo once and redo twice in Library. Search FuRn and select Furniture. Import, undo, redo, undo and import again. Deny writes, save, restore access, retry and reopen. Name the next copy Second. Cancel then confirm replacement. Import in the other project and repeat with Close.

![Tile set card and Furniture import at 848 pixels](S04.gif)

**Result** Pass. The initial preview was empty. The filtered Furniture card displayed all 384 cells. The active Publish card retained the 800-cell project sheet. Both discarded projects matched the expected files.

### S05 — Header hint with both sets at 1160 × 820

**Steps** Open the library, type Fu then rn, pause and select Furniture. Fold and reopen Source. Choose Publish, click the active card, toggle Source twice and search for Def. Return to Browse, append zzz and pause. Clear with Escape, undo in Editor, then undo once and redo twice in Library. Search FuRn and select Furniture. Import, undo, redo, undo and import again. Deny writes, save, restore access, retry and reopen. Name the next copy Second. Cancel then confirm replacement. Import in the other project and repeat with Close.

![Tile set card and Furniture import at 1160 pixels](S05.gif)

**Result** Pass. The initial preview was empty. The filtered Furniture card displayed all 384 cells. The active Publish card retained the 800-cell project sheet. Both discarded projects matched the expected files.

### S06 — Header hint with both sets at 848 × 620

**Steps** Open the library, type Fu then rn, pause and select Furniture. Open colors, then reopen Source. Fold and reopen Source. Choose Publish, click the active card, toggle Source twice and search for Def. Return to Browse, append zzz and pause. Clear with Escape, undo in Editor, then undo once and redo twice in Library. Search FuRn and select Furniture. Import, undo, redo, undo and import again. Deny writes, save, restore access, retry and reopen. Name the next copy Second. Cancel then confirm replacement. Import in the other project and repeat with Close.

![Tile set card and Furniture import at 848 pixels](S06.gif)

**Result** Pass. The initial preview was empty. The filtered Furniture card displayed all 384 cells. The active Publish card retained the 800-cell project sheet. Both discarded projects matched the expected files.

## Code and packages

Static trace checked against [sheetList](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go), [editSearch](../../../../internal/smsengine/gui/editor/tiles/search.go), [libraryPanel](../../../../internal/smsengine/gui/editor/tiles/library_inspector.go) and [librarySource](../../../../internal/smsengine/gui/editor/tiles/tile_set_library.go). The overlay observed state changes at dispatch boundaries. [Import](../../../../internal/smsengine/gui/editor/tiles/tile_set_library.go) starts the project edit. The workspace owns [restore](../../../../internal/smsengine/gui/editor/history.go) and [save](../../../../internal/smsengine/gui/editor/assets.go).

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant H as Tiles history
    W->>T: UpdateAt
    T->>T: sheetList and sheetSource
    alt Search edit
        T-->>H: RecordSearch callback
        T->>T: Apply final filter after debounce
        H-->>T: Undo or redo restores the owning field
    else Panel or card
        T->>T: Toggle layout or preview selected identity
    end
    Note over T: No project mutation yet
    W->>T: Separate Import click
    T->>T: importLibraryTileSet and markDirty
    W->>W: Undo and redo the copy
    alt Save
        W->>W: Retry on failure
    else Discard
        W->>W: Cancel or confirm replacement or close
    end
```

```mermaid
flowchart LR
    editor --> tiles
    editor --> history
    tiles --> interaction
    tiles --> ui
    tiles --> tilepreview
    tiles --> tileset
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Guard reselecting the active card against resetting the inspected cell or local copy name. | Tiles | Implemented | [TestLibrarySheetBrowserAndInspector](../../../../internal/smsengine/gui/editor/tiles/library_workspace_test.go) passed. |
| R02 | Workflow | Explain how to preview shared and local sheets without opening Editor tabs. | Tiles | Implemented | [Browser](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go), [Source](../../../../internal/smsengine/gui/editor/tiles/library_inspector.go) and [guide](../../../guides/use-asset-library.md). S05 and S06. |

## File review

**Reviewer notes**

**Feedback log**

No control-specific feedback recorded. Implementation authorized without individual approval.
