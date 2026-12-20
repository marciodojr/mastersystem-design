# M122 · Fit canvas (`F`)

[Checklist](../../../milestones/tiles-control-checklist.md#m122) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Inspect Furniture before importing a local copy.

## Starting point

- Revision `702bf5e8` · Linux Xvfb with local Library redesign, Editor tool changes and a temporary Go overlay for scripted workspace input, logging and frame capture.
- Use two clean Pickup Room copies and a private library containing Review · Furniture. Open Tiles → Library with no card selected and empty history.

## Control

Library top toolbar, Fit canvas (`F`), command tile.library.fit. Select a card to enable canvas navigation. Zoom and pan Furniture, then restore the whole sheet by button and F. Keep Game 1, the inspected cell and card zoom.

## Expected behavior

Zoom and pan, then refit the selected sheet. Keep the color comparison and browser size.

Only Import adds a local set. View changes must leave project data, history and library files alone.

## Validation method

Odd scenarios at 1160 × 820 and even scenarios at 848 × 620 share paced frames across the three toolbar checks. Zoom and pan Furniture, then restore the whole sheet by button and F. Keep Game 1, the inspected cell and card zoom. Repeat, pause, import, undo, redo, branch and try a denied save. Retry and reopen. Cancel then confirm replacement and close. Compare project files and library contents.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Both routes zeroed pan and restored automatic fitting. Game 1, cell 204, guide choices and the enlarged cards survived. See S05 and S06. |
| Undo | Pass | One Undo removed Furniture, restoring the original clean project snapshot. |
| Redo | Pass | Redo restored the imported snapshot. Undo followed by a fresh import cleared Redo. |
| Save | Pass | Denied writes left the file unchanged and the project dirty. Retry saved two sets. Reopen showed two. Map layers and placements matched baseline. |
| Discard changes | Pass | S03–S06 cancelled then confirmed both prompts. The first file matched the successful save and the second matched baseline byte for byte. |
| Runtime calls | Pass | Scripted dispatch and TestLibraryCanvasToolbar plus the static trace below. |
| Package imports | Pass | Direct imports checked with go list for editor and tiles. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Both routes zeroed pan and restored automatic fitting. Game 1, cell 204, guide choices and the enlarged cards survived. |
| Repeated work | Repeated input settled without pending work. TestLibraryCanvasToolbar checks texture identity across Fit. |
| Undo unit | Import owns the sole history step. TestSheetSearchAndPaintShareHistory covers search interleaving. |
| Repeated activation | Each enabled guide click toggles once. Repeating Fit leaves the same view. Disabled clicks are inert. |
| Cancellation and focus | No draft or asynchronous work. Text entry took priority during rename. Escape retained the dirty copy in each discard dialog. |

## Scenarios

The recordings use real workspace frames with scripted input on Linux Xvfb, EGL X11. They share one import sequence across three reviews. The test overlay recorded project snapshots, guide flags, preview offsets and history availability. The packaged library entry was compared recursively after each run. Physical pointer timing was outside this check.

### S01 — Duplicate name at 1160 × 820

**Steps** Select Furniture. Enlarge the cards, inspect cell 204 in Game 1 and middle-drag at 20×. Click Fit twice, pause, zoom again and press F. Import, undo, redo, undo and import again. Deny writes, save, restore access, retry and reopen. Reimport with the original name.

![Fit canvas (`F`) and Furniture import at 1160 pixels](S01.gif)

**Result** Partial. Both routes zeroed pan and restored automatic fitting. Game 1, cell 204, guide choices and the enlarged cards survived. After Save, importing under the same name failed safely. No dirty edit remained for the replacement prompt. S03 and S04 correct the setup.

### S02 — Duplicate name at 848 × 620

**Steps** Select Furniture. Enlarge the cards, inspect cell 204 in Game 1 and middle-drag at 20×. Click Fit twice, pause, zoom again and press F. Import, undo, redo, undo and import again. Deny writes, save, restore access, retry and reopen. Reimport with the original name.

![Fit canvas (`F`) and Furniture import at 848 pixels](S02.gif)

**Result** Partial. Both routes zeroed pan and restored automatic fitting. Game 1, cell 204, guide choices and the enlarged cards survived. After Save, importing under the same name failed safely. No dirty edit remained for the replacement prompt. S03 and S04 correct the setup.

### S03 — Distinct local copy at 1160 × 820

**Steps** Select Furniture. Enlarge the cards, inspect cell 204 in Game 1 and middle-drag at 20×. Click Fit twice, pause, zoom again and press F. Import, undo, redo, undo and import again. Deny writes, save, restore access, retry and reopen. Name the next import Second. Cancel then confirm folder replacement. Import into the other copy and repeat with Close.

![Fit canvas (`F`) and Furniture import at 1160 pixels](S03.gif)

**Result** Pass. Both routes zeroed pan and restored automatic fitting. Game 1, cell 204, guide choices and the enlarged cards survived. Naming the second copy Second reached both discard routes. Neither discard wrote changes.

### S04 — Distinct local copy at 848 × 620

**Steps** Select Furniture. Enlarge the cards, inspect cell 204 in Game 1 and middle-drag at 20×. Click Fit twice, pause, zoom again and press F. Import, undo, redo, undo and import again. Deny writes, save, restore access, retry and reopen. Name the next import Second. Cancel then confirm folder replacement. Import into the other copy and repeat with Close.

![Fit canvas (`F`) and Furniture import at 848 pixels](S04.gif)

**Result** Pass. Both routes zeroed pan and restored automatic fitting. Game 1, cell 204, guide choices and the enlarged cards survived. Naming the second copy Second reached both discard routes. Neither discard wrote changes.

### S05 — Selection guidance at 1160 × 820

**Steps** Hover the disabled control. Select Furniture. Enlarge the cards, inspect cell 204 in Game 1 and middle-drag at 20×. Click Fit twice, pause, zoom again and press F. Import, undo, redo, undo and import again. Deny writes, save, restore access, retry and reopen. Name the next import Second. Cancel then confirm folder replacement. Import into the other copy and repeat with Close.

![Fit canvas (`F`) and Furniture import at 1160 pixels](S05.gif)

**Result** Pass. The disabled hint explained how to select a set. Both routes zeroed pan and restored automatic fitting. Game 1, cell 204, guide choices and the enlarged cards survived. Import, history, save retry, reopen and both discard checks passed.

### S06 — Selection guidance at 848 × 620

**Steps** Hover the disabled control. Select Furniture. Enlarge the cards, inspect cell 204 in Game 1 and middle-drag at 20×. Click Fit twice, pause, zoom again and press F. Import, undo, redo, undo and import again. Deny writes, save, restore access, retry and reopen. Name the next import Second. Cancel then confirm folder replacement. Import into the other copy and repeat with Close.

![Fit canvas (`F`) and Furniture import at 848 pixels](S06.gif)

**Result** Pass. The disabled hint explained how to select a set. Both routes zeroed pan and restored automatic fitting. Game 1, cell 204, guide choices and the enlarged cards survived. Import, history, save retry, reopen and both discard checks passed.

## Code and packages

Static trace checked against [toolbarInput](../../../../internal/smsengine/gui/editor/tiles/toolbar.go), [registerCommands](../../../../internal/smsengine/gui/editor/tiles/commands.go), [drawLibraryPreview](../../../../internal/smsengine/gui/editor/tiles/library_preview.go) and [sheetGuides.draw](../../../../internal/smsengine/gui/editor/tiles/canvas.go). The overlay observed state changes at dispatch boundaries. [Import](../../../../internal/smsengine/gui/editor/tiles/tile_set_library.go) starts the project edit. The workspace owns [restore](../../../../internal/smsengine/gui/editor/history.go) and [save](../../../../internal/smsengine/gui/editor/assets.go).

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant C as Command registry
    W->>T: UpdateAt
    T->>C: execute tile.library.fit
    alt Disabled
        C-->>T: Reject without mutation
    else Enabled
        C->>T: Reset previewNavigation
        T->>T: drawLibraryPreview
    end
    Note over T: View action stops here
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
    tiles --> command
    tiles --> ui
    tiles --> tilepreview
    tiles --> tileset
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Check that fitting preserves the comparison and cached texture in Browse and Publish. | Tiles | Implemented | [TestLibraryCanvasToolbar](../../../../internal/smsengine/gui/editor/tiles/library_workspace_test.go) passed. |
| R02 | Workflow | Explain the missing selection when hovering the disabled Fit canvas (`F`) button. | Tiles | Implemented | [toolbarHint](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) reuses the canvas prompt. S05 and S06 verify the result. |

## File review

**Reviewer notes**

**Feedback log**

No control-specific feedback recorded. Implementation authorized without individual approval.
