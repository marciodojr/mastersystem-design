# M122 · Tile boundaries

[Checklist](../../../milestones/tiles-control-checklist.md#m122) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Inspect Furniture before importing a local copy.

## Starting point

- Revision `702bf5e8` · Linux Xvfb with local Library redesign, Editor tool changes and a temporary Go overlay for scripted workspace input, logging and frame capture.
- Use two clean Pickup Room copies and a private library containing Review · Furniture. Open Tiles → Library with no card selected and empty history.

## Control

Library top toolbar, Tile boundaries, command tile.library.edges. Select a card to enable canvas navigation. Check tile guides at 1× and 2× with the pixel preference unchanged.

## Expected behavior

Check availability at 1× and 2× and toggle independently of the pixel grid.

Only Import adds a local set. View changes must leave project data, history and library files alone.

## Validation method

Odd scenarios at 1160 × 820 and even scenarios at 848 × 620 share paced frames across the three toolbar checks. Check tile guides at 1× and 2× with the pixel preference unchanged. Repeat, pause, import, undo, redo, branch and try a denied save. Retry and reopen. Cancel then confirm replacement and close. Compare project files and library contents.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | 1× rejected the click. Three clicks at 2× left boundaries enabled and the pixel grid off. Both guides appeared at 20×. See S05 and S06. |
| Undo | Pass | One Undo removed Furniture, restoring the original clean project snapshot. |
| Redo | Pass | Redo restored the imported snapshot. Undo followed by a fresh import cleared Redo. |
| Save | Pass | Denied writes left the file unchanged and the project dirty. Retry saved two sets. Reopen showed two. Map layers and placements matched baseline. |
| Discard changes | Pass | S03–S06 cancelled then confirmed both prompts. The first file matched the successful save and the second matched baseline byte for byte. |
| Runtime calls | Pass | Scripted dispatch and TestLibraryCanvasToolbar plus the static trace below. |
| Package imports | Pass | Direct imports checked with go list for editor and tiles. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | 1× rejected the click. Three clicks at 2× left boundaries enabled and the pixel grid off. Both guides appeared at 20×. |
| Repeated work | Repeated input settled without pending work. TestLibraryCanvasToolbar checks texture identity across Fit. |
| Undo unit | Import owns the sole history step. TestSheetSearchAndPaintShareHistory covers search interleaving. |
| Repeated activation | Each enabled guide click toggles once. Repeating Fit leaves the same view. Disabled clicks are inert. |
| Cancellation and focus | No draft or asynchronous work. Text entry took priority during rename. Escape retained the dirty copy in each discard dialog. |

## Scenarios

The recordings use real workspace frames with scripted input on Linux Xvfb, EGL X11. They share one import sequence across three reviews. The test overlay recorded project snapshots, guide flags, preview offsets and history availability. The packaged library entry was compared recursively after each run. Physical pointer timing was outside this check.

### S01 — Duplicate name at 1160 × 820

**Steps** Select Furniture. Try Tile boundaries at 1×. At 2× toggle three times, then zoom to 20× and enable Pixel grid. Import, undo, redo, undo and import again. Deny writes, save, restore access, retry and reopen. Reimport with the original name.

![Tile boundaries and Furniture import at 1160 pixels](S01.gif)

**Result** Partial. 1× rejected the click. Three clicks at 2× left boundaries enabled and the pixel grid off. Both guides appeared at 20×. After Save, importing under the same name failed safely. No dirty edit remained for the replacement prompt. S03 and S04 correct the setup.

### S02 — Duplicate name at 848 × 620

**Steps** Select Furniture. Try Tile boundaries at 1×. At 2× toggle three times, then zoom to 20× and enable Pixel grid. Import, undo, redo, undo and import again. Deny writes, save, restore access, retry and reopen. Reimport with the original name.

![Tile boundaries and Furniture import at 848 pixels](S02.gif)

**Result** Partial. 1× rejected the click. Three clicks at 2× left boundaries enabled and the pixel grid off. Both guides appeared at 20×. After Save, importing under the same name failed safely. No dirty edit remained for the replacement prompt. S03 and S04 correct the setup.

### S03 — Distinct local copy at 1160 × 820

**Steps** Select Furniture. Try Tile boundaries at 1×. At 2× toggle three times, then zoom to 20× and enable Pixel grid. Import, undo, redo, undo and import again. Deny writes, save, restore access, retry and reopen. Name the next import Second. Cancel then confirm folder replacement. Import into the other copy and repeat with Close.

![Tile boundaries and Furniture import at 1160 pixels](S03.gif)

**Result** Pass. 1× rejected the click. Three clicks at 2× left boundaries enabled and the pixel grid off. Both guides appeared at 20×. Naming the second copy Second reached both discard routes. Neither discard wrote changes.

### S04 — Distinct local copy at 848 × 620

**Steps** Select Furniture. Try Tile boundaries at 1×. At 2× toggle three times, then zoom to 20× and enable Pixel grid. Import, undo, redo, undo and import again. Deny writes, save, restore access, retry and reopen. Name the next import Second. Cancel then confirm folder replacement. Import into the other copy and repeat with Close.

![Tile boundaries and Furniture import at 848 pixels](S04.gif)

**Result** Pass. 1× rejected the click. Three clicks at 2× left boundaries enabled and the pixel grid off. Both guides appeared at 20×. Naming the second copy Second reached both discard routes. Neither discard wrote changes.

### S05 — Selection guidance at 1160 × 820

**Steps** Hover the disabled control. Select Furniture. Try Tile boundaries at 1×. At 2× toggle three times, then zoom to 20× and enable Pixel grid. Import, undo, redo, undo and import again. Deny writes, save, restore access, retry and reopen. Name the next import Second. Cancel then confirm folder replacement. Import into the other copy and repeat with Close.

![Tile boundaries and Furniture import at 1160 pixels](S05.gif)

**Result** Pass. The disabled hint explained how to select a set. 1× rejected the click. Three clicks at 2× left boundaries enabled and the pixel grid off. Both guides appeared at 20×. Import, history, save retry, reopen and both discard checks passed.

### S06 — Selection guidance at 848 × 620

**Steps** Hover the disabled control. Select Furniture. Try Tile boundaries at 1×. At 2× toggle three times, then zoom to 20× and enable Pixel grid. Import, undo, redo, undo and import again. Deny writes, save, restore access, retry and reopen. Name the next import Second. Cancel then confirm folder replacement. Import into the other copy and repeat with Close.

![Tile boundaries and Furniture import at 848 pixels](S06.gif)

**Result** Pass. The disabled hint explained how to select a set. 1× rejected the click. Three clicks at 2× left boundaries enabled and the pixel grid off. Both guides appeared at 20×. Import, history, save retry, reopen and both discard checks passed.

## Code and packages

Static trace checked against [toolbarInput](../../../../internal/smsengine/gui/editor/tiles/toolbar.go), [registerCommands](../../../../internal/smsengine/gui/editor/tiles/commands.go), [drawLibraryPreview](../../../../internal/smsengine/gui/editor/tiles/library_preview.go) and [sheetGuides.draw](../../../../internal/smsengine/gui/editor/tiles/canvas.go). The overlay observed state changes at dispatch boundaries. [Import](../../../../internal/smsengine/gui/editor/tiles/tile_set_library.go) starts the project edit. The workspace owns [restore](../../../../internal/smsengine/gui/editor/history.go) and [save](../../../../internal/smsengine/gui/editor/assets.go).

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant C as Command registry
    W->>T: UpdateAt
    T->>C: execute tile.library.edges
    alt Disabled
        C-->>T: Reject without mutation
    else Enabled
        C->>T: At 2x or higher toggle edgesHidden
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
| R01 | Code | Protect the 1× rejection and 2× activation in both sources without changing Editor guides. | Tiles | Implemented | [TestLibraryCanvasToolbar](../../../../internal/smsengine/gui/editor/tiles/library_workspace_test.go) passed. |
| R02 | Workflow | Explain the missing selection when hovering the disabled Tile boundaries button. | Tiles | Implemented | [toolbarHint](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) reuses the canvas prompt. S05 and S06 verify the result. |

## File review

**Reviewer notes**

**Feedback log**

No control-specific feedback recorded. Implementation authorized without individual approval.
