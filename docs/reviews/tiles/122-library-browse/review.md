# M122 · Browse

[Checklist](../../../milestones/tiles-control-checklist.md#m122) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Verified under standing authorization

## Process

Inspect Furniture before importing a local copy.

## Starting point

- Revision `702bf5e8` · Linux Xvfb with local Library redesign, Editor tool changes and a temporary Go overlay for scripted workspace input, logging and frame capture.
- Use two clean Pickup Room copies and a private library containing Review · Furniture. Start in Tiles Editor with no Library card selected and empty history.

## Control

Tiles → Library → Source, Browse, control browse. Return from Publish to Browse. Clear the project preview, show Furniture and keep its selection when repeating Browse.

## Expected behavior

Find an existing shared set for import.

Only Import adds a local set. View changes must leave project data, history and library files alone.

## Validation method

Odd scenarios at 1160 × 820 and even scenarios at 848 × 620 share paced frames across the rail and source checks. Return from Publish to Browse. Clear the project preview, show Furniture and keep its selection when repeating Browse. Repeat, pause, import, undo, redo, branch and try a denied save. Retry and reopen. Cancel then confirm replacement and close. Compare project files and library contents.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | The project preview cleared. The shared card opened the 384-cell sheet and repeating Browse preserved it. See S05 and S06. |
| Undo | Pass | One Undo removed Furniture, restoring the original clean project snapshot. |
| Redo | Pass | Redo restored the imported snapshot. Undo followed by a fresh import cleared Redo. |
| Save | Pass | Denied writes left the file unchanged and the project dirty. Retry saved two sets. Reopen showed two. Map layers and placements matched baseline. |
| Discard changes | Pass | S03–S06 cancelled then confirmed both prompts. The first file matched the successful save and the second matched baseline byte for byte. |
| Runtime calls | Pass | Scripted dispatch and TestLibraryRailAndSourceTransitions plus the static trace below. |
| Package imports | Pass | Direct imports checked with go list for editor and tiles. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The project preview cleared. The shared card opened the 384-cell sheet and repeating Browse preserved it. |
| Repeated work | Repeated input settled without pending work. TestLibraryRailAndSourceTransitions checks selected state across mode changes. |
| Undo unit | Import owns the sole history step. TestSheetSearchAndPaintShareHistory covers search interleaving. |
| Repeated activation | Repeating the current source retained the preview and made no project edit. |
| Cancellation and focus | Leaving Publish dropped pending confirmation while retaining the candidate in S05 and S06. Escape retained the dirty copy in each discard dialog. |

## Scenarios

The recordings use real workspace frames with scripted input on Linux Xvfb, EGL X11. They share one import sequence across the three source and rail reviews. The test overlay recorded project snapshots, source, confirmation state, preview identity and history availability. The packaged library entry was compared recursively after each run. Physical pointer timing was outside this check.

### S01 — Baseline at 1160 × 820

**Steps** Open Library, select Furniture, repeat Library and pause. Visit Editor and return. Click Publish twice and start publication review. Press Escape. Choose Browse, select Furniture, repeat Browse and pause. Import, undo, redo, undo and import again. Deny writes, save, restore access, retry and reopen. Name the next import Second. Cancel then confirm replacement. Import into the other copy and repeat with Close.

![Browse and Furniture import at 1160 pixels](S01.gif)

**Result** Pass. The project preview cleared. The shared card opened the 384-cell sheet and repeating Browse preserved it. Both files matched their respective saved baselines after discard.

### S02 — Baseline at 848 × 620

**Steps** Open Library, select Furniture, repeat Library and pause. Visit Editor and return. Click Publish twice and start publication review. Press Escape. Choose Browse, select Furniture, repeat Browse and pause. Import, undo, redo, undo and import again. Deny writes, save, restore access, retry and reopen. Name the next import Second. Cancel then confirm replacement. Import into the other copy and repeat with Close.

![Browse and Furniture import at 848 pixels](S02.gif)

**Result** Pass. The project preview cleared. The shared card opened the 384-cell sheet and repeating Browse preserved it. Both files matched their respective saved baselines after discard.

### S03 — Source switching after extraction at 1160 × 820

**Steps** Open Library, select Furniture, repeat Library and pause. Visit Editor and return. Click Publish twice and start publication review. Press Escape. Choose Browse, select Furniture, repeat Browse and pause. Import, undo, redo, undo and import again. Deny writes, save, restore access, retry and reopen. Name the next import Second. Cancel then confirm replacement. Import into the other copy and repeat with Close.

![Browse and Furniture import at 1160 pixels](S03.gif)

**Result** Pass. The project preview cleared. The shared card opened the 384-cell sheet and repeating Browse preserved it. Both files matched their respective saved baselines after discard.

### S04 — Source switching after extraction at 848 × 620

**Steps** Open Library, select Furniture, repeat Library and pause. Visit Editor and return. Click Publish twice and start publication review. Press Escape. Choose Browse, select Furniture, repeat Browse and pause. Import, undo, redo, undo and import again. Deny writes, save, restore access, retry and reopen. Name the next import Second. Cancel then confirm replacement. Import into the other copy and repeat with Close.

![Browse and Furniture import at 848 pixels](S04.gif)

**Result** Pass. The project preview cleared. The shared card opened the 384-cell sheet and repeating Browse preserved it. Both files matched their respective saved baselines after discard.

### S05 — Leave during publication review at 1160 × 820

**Steps** Open Library, select Furniture, repeat Library and pause. Visit Editor and return. Click Publish twice and start publication review. Switch to Editor and back, verify that confirmation closed and start review again. Press Escape. Choose Browse, select Furniture, repeat Browse and pause. Import, undo, redo, undo and import again. Deny writes, save, restore access, retry and reopen. Name the next import Second. Cancel then confirm replacement. Import into the other copy and repeat with Close.

![Browse and Furniture import at 1160 pixels](S05.gif)

**Result** Pass. The project preview cleared. The shared card opened the 384-cell sheet and repeating Browse preserved it. Both files matched their respective saved baselines after discard. The candidate survived the rail change and confirmation was no longer armed.

### S06 — Leave during publication review at 848 × 620

**Steps** Open Library, select Furniture, repeat Library and pause. Visit Editor and return. Click Publish twice and start publication review. Switch to Editor and back, verify that confirmation closed and start review again. Press Escape. Choose Browse, select Furniture, repeat Browse and pause. Import, undo, redo, undo and import again. Deny writes, save, restore access, retry and reopen. Name the next import Second. Cancel then confirm replacement. Import into the other copy and repeat with Close.

![Browse and Furniture import at 848 pixels](S06.gif)

**Result** Pass. The project preview cleared. The shared card opened the 384-cell sheet and repeating Browse preserved it. Both files matched their respective saved baselines after discard. The candidate survived the rail change and confirmation was no longer armed.

## Code and packages

Static trace checked against [SelectRailMode](../../../../internal/smsengine/gui/editor/tiles/modes.go), [libraryPanel](../../../../internal/smsengine/gui/editor/tiles/library_inspector.go) and [selectLibrarySource](../../../../internal/smsengine/gui/editor/tiles/tile_set_library.go). The overlay observed state changes at dispatch boundaries. [Import](../../../../internal/smsengine/gui/editor/tiles/tile_set_library.go) starts the project edit. The workspace owns [restore](../../../../internal/smsengine/gui/editor/history.go) and [save](../../../../internal/smsengine/gui/editor/assets.go).

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    W->>T: UpdateAt
    T->>T: libraryPanel and selectLibrarySource for Browse
    alt Active rail or source repeated
        T-->>W: Preserve current selection
    else New source
        T->>T: Clear selection and load shared entries or active project sheet
    end
    T->>T: Escape or rail exit cancels review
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
    tiles --> tileui
    tiles --> ui
    tiles --> tilepreview
    tiles --> tileset
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Move source changes into selectLibrarySource and test that clicking Browse again keeps the local name and zoom. | Tiles | Implemented | [TestLibraryRailAndSourceTransitions](../../../../internal/smsengine/gui/editor/tiles/library_workspace_test.go) passed. |
| R02 | Workflow | Explain what stays selected when returning to Library, switching sources or previewing another project set. | Tiles guide | Implemented | [Library instructions](../../../guides/use-asset-library.md) and S05–S06. |

## File review

**Reviewer notes**

**Feedback log**

No control-specific feedback recorded. Implementation authorized without individual approval.
