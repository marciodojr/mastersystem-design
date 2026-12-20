# M117 · Open primary ink in Palettes

[Checklist](../../../milestones/tiles-control-checklist.md#m117) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

## Process

Paint one pixel, open its primary ink from Painting, change its color in Palettes and return to Tiles. Verify the pending pixel and palette change are separate edits.

## Starting point

Linux X11 EGL under Xvfb, b6900443 with local M117 changes through Swap. Use disposable gotiles A and nested gopickuproom B with private settings and library. Start with the [three-cell fixture](../117-secondary-swatches/review.md), clean history, no selection, Pencil 1 px, L 1 and R 0. Zoom five steps. Both game slots use Primary. S01 has all cells in slot 0 sharing Primary. In S02 all cells use slot 1 with a separate artwork asset named Meadow, a copy of Primary with ink 1 set to SMS 0F. Neither game slot uses Meadow.

## Control

Tiles → Editor → Painting → Palettes icon immediately left of Swap. Left-click to open the primary ink. No dedicated shortcut. Return via the Tiles tab.

## Expected behavior

Navigation should focus the chosen artwork palette and index without adding an edit. Painting at (16,0) should isolate cell three with offset 0 set to 1. Assign SMS 19 (hex) to ink 1 in the opened asset. Expect only this asset’s color to change, with shared uses following it. Preserve all other indices, mirrored neighbors, game slot IDs and artwork assignments.

## Validation method

S01 at 1160 × 820 checks the shared palette, failed Save and retry, and discard on Close. S02 at 848 × 620 checks a distinct artwork palette, normal Save and discard on replacement with B. Attempt to undo the color after returning, open and return again, then redo. After saving make a stroke, undo, branch and attempt Redo. Cancel then confirm discard and reopen A. Compare recorded files with original and saved bytes, validate the entire saved JSON and check the chart against the expected palette. Use separate direct tests for imported artwork, focus reset and repeated navigation. Record paced X11 states with pointer rings.

S03 at 1160 × 820 uses the shared asset. Assign SMS 19 as in S01, then undo and redo inside Palettes. Return to Tiles and inspect the unsaved stroke. This contrasts with S01 and S02, where the active workspace determines what Undo restores.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Both clicks focused ink 1 correctly. S06 and S07 verify corrected usage labels and hint clearance at both sizes. |
| Undo | Pass | In Tiles, Undo removed the stroke while retaining SMS 19. This follows the existing workspace history rule. |
| Redo | Pass | Opening Palettes again and returning preserved Redo for the stroke. A new pencil mark replaced an undone branch. |
| Save | Pass | The permission failure preserved A. Retry and normal Save changed only the expected asset and cell. |
| Discard changes | Pass | Escape preserved the branch. Both confirmed routes dropped it. A reopened with the saved pixel and palette. |
| Runtime calls | Pass | Source paths agree with recorded editor states, callback tests and the imported palette check. |
| Package imports | Pass | Checked direct dependencies with go list. |

### Interaction checks

| Check | Observation |
|---|---|
| Immediate feedback | Frame 4 shows the slot and palette name. Frame 6 shows ink 1 selected and frame 7 confirms the destination in the assignment hint. |
| Repeated work | Navigation activates Palettes and refreshes its view. FocusInk resets filters and scroll without editing the palette catalog. The direct checks found no revision change after repeated returns. |
| Undo unit | Navigation has no history entry. Tiles and Palettes have separate histories. TestSheetSearchAndPaintShareHistory covers search and painting inside Tiles. |
| Repeated activation | The first click changes tabs. Three consecutive round trips per imported bank at each size preserved the selected asset, catalog and clean state. |
| Cancellation and focus | There is no navigation draft. TestOpenTilePalette checks exit from filtered library and publish views. Returning to Tiles kept the pending edit and its history. |

## Scenarios

### S01 — Change a shared ink at 1160 × 820

**Steps** Paint the pending pixel. Hover and open the Palettes icon, assign SMS 19 to Primary ink 1 and return. Undo in Tiles, revisit Palettes, return and redo. Deny writes, try Save, restore access and retry. Paint (18,5), undo, paint (17,5) and try Redo. Cancel Close, then confirm discard and reopen.

![Shared ink with save retry and Close](S01.gif)

**Result** Pass. Primary ink 1 changed from white to SMS 19. Undo in Tiles removed the pixel and retained the color, as specified by TestTileUndoPreservesPaletteEdits. Redo restored the pixel. Both game slots retained ID 1. All 27 manifest snapshots and nine 192-pixel checks matched, including the reopened chart.

### S02 — Change an artwork-only ink at 848 × 620

**Steps** Repeat with Meadow in artwork slot 1. Save normally and branch as in S01. Open B, cancel, check the drawing, then confirm replacement. Reopen A.

![Meadow focus, usage labels and project replacement](S02.gif)

**Result** Partial. Meadow ink 1 changed from yellow to SMS 19. Neither game slot nor Primary changed. All 33 manifest snapshots and nine chart checks matched. B stayed byte-identical to its source. Frame 6 labels Meadow both “Unused” and “1 tile set” because the card checks game assignments only.

### S03 — Undo in Palettes at 1160 × 820

**Steps** Repeat the first color edit from S01. Stay in Palettes for Undo and Redo, then return to Tiles.

![Undo and Redo in the color editor](S03.gif)

**Result** Pass. Frames 9–11 show ink 1 and the selected color preview changing from RGB (85, 170, 85) to white and back. The pending pixel at (16,0) still displayed RGB (85, 170, 85) on return. All 13 manifest snapshots remained identical.

### S04 — Baseline palette cards at 848 × 620

**Steps** Start with Meadow as in S02 and add an unreferenced copy named Spare. Use Primary in both game slots. Hover the Palettes icon, open ink 1 and return to Tiles without edits.

![Shared game slots before the card and hint changes](S04.gif)

**Result** Partial. The earlier build labeled Meadow and Spare “Unused” despite Meadow being assigned to the tile set. Primary retained its 0 + 1 badge. All six manifest snapshots matched the original.

### S05 — Baseline palette cards at 1160 × 820

**Steps** Start with Meadow as in S02 and add an unreferenced copy named Spare. Use Primary in game slot 0 and Night in game slot 1. Hover the Palettes icon, open ink 1 and return to Tiles without edits.

![Separate game slots before the card and hint changes](S05.gif)

**Result** Partial. The earlier build labeled Meadow and Spare “Unused” despite Meadow being assigned to the tile set. Primary and Night retained their separate slot badges. All six manifest snapshots matched the original.

### S06 — Updated palette cards at 848 × 620

**Steps** Start with Meadow as in S02 and add an unreferenced copy named Spare. Use Primary in both game slots. Hover the Palettes icon, open ink 1 and return to Tiles without edits.

![Shared game slots after the card and hint changes](S06.gif)

**Result** Pass. Meadow shows “Artwork” and Spare shows “Unused”. The hint sits above the title with both ink previews and all swatches visible. Primary retained its 0 + 1 badge. All six manifest snapshots matched the original.

### S07 — Updated palette cards at 1160 × 820

**Steps** Start with Meadow as in S02 and add an unreferenced copy named Spare. Use Primary in game slot 0 and Night in game slot 1. Hover the Palettes icon, open ink 1 and return to Tiles without edits.

![Separate game slots after the card and hint changes](S07.gif)

**Result** Pass. Meadow shows “Artwork” and Spare shows “Unused”. The hint sits above the title with both ink previews and all swatches visible. Primary and Night retained their separate slot badges. All six manifest snapshots matched the original.

## Code and packages

The [inspector](../../../../internal/smsengine/gui/editor/tiles/inspector.go) passes the chosen slot and primary index to the callback installed in [assets.go](../../../../internal/smsengine/gui/editor/assets.go). [ArtworkPalette](../../../../internal/smsengine/gui/editor/tiles/run.go) reads the active tile set’s palette ID. [openTilePalette](../../../../internal/smsengine/gui/editor/palettes.go) looks up that ID before [selectTab](../../../../internal/smsengine/gui/editor/workspace.go) activates Palettes. [FocusInk](../../../../internal/smsengine/gui/editor/palettes/editor.go) reveals the selected entry. The sequence is derived from source. The missing-ID guard was inspected only.

```mermaid
sequenceDiagram
    actor Artist
    participant Tiles
    participant Workspace
    participant Palettes
    Artist->>Tiles: Click Palettes in Painting
    alt No callback installed
        Tiles-->>Artist: Disabled icon
    else Callback installed
        Tiles->>Workspace: openTilePalette(slot, ink)
        Workspace->>Tiles: ArtworkPalette(slot)
        Tiles-->>Workspace: Active set palette ID
        alt ID absent from catalog
            Workspace-->>Tiles: Stay in Tiles
        else Found
            Workspace->>Palettes: Activate via selectTab
            Workspace->>Palettes: FocusInk(asset position, ink)
            Palettes-->>Artist: Show project palette and ink
            Note over Workspace,Palettes: Navigation ends without a project edit
            opt Artist assigns a color
                Artist->>Palettes: Choose SMS color
                Palettes->>Workspace: Install edited catalog
            end
        end
    end
```

The button callback runs in the workspace. Tiles imports neither the workspace nor the Palettes editor. The [palette grid and card](../../../../internal/smsengine/gui/editor/palettes/layout.go) share [tile set counts](../../../../internal/smsengine/gui/editor/palettes/editor.go) computed once per drawing pass. A tile set referencing the same palette in both slots counts once. [Workspace history](../../../../internal/smsengine/gui/editor/history.go) chooses the active tab’s undo stack.

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> P[editor/palettes]
    W --> S[editor/shell]
    W --> A[romkit/projectassets]
    T --> A
    P --> A
    T --> U[frontend/ui]
    P --> U
```

[Button tests](../../../../internal/smsengine/gui/editor/tiles/palette_choices_test.go) and [palette history tests](../../../../internal/smsengine/gui/editor/palettes_test.go) passed. A temporary extension to TestArtworkPaletteHistoryAndOfflineReopen imported a library set with red and blue at index 3, saved and reopened with an empty library, then called openTilePalette for each bank three times per size. All 12 visits focused the imported IDs and ink 3 without changing revision, dirty state or catalog. These direct calls bypassed the icon. The permanent test now checks both banks at both sizes, including both Undo and Redo stacks on return. Run the permanent checks from the repository root.

```sh
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor/palettes ./internal/smsengine/gui/editor -run 'TestProjectPaletteBadges|TestOpenSelectedArtworkPalette|TestOpenTilePalette|TestArtworkPaletteHistoryAndOfflineReopen|TestTileUndoPreservesPaletteEdits|TestPaletteTransactions|TestSheetSearchAndPaintShareHistory|TestGamePaletteAssignmentHistory'
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep the offline import navigation check in the permanent workspace suite. Verify both artwork IDs, ink 3, unchanged game slots and clean history after return. | gui/editor | Implemented | [Offline import regression](../../../../internal/smsengine/gui/editor/palettes_test.go) passed for both banks and sizes. |
| R02 | Workflow | Show “Artwork” on project cards used by tile sets outside the game slots. Reserve “Unused” for unreferenced palettes. Reuse the tile set usage calculation and retain game slot badges. | Palettes | Implemented | [Badge tests](../../../../internal/smsengine/gui/editor/palettes/usage_test.go) and S06–S07 confirm all five badge states and consistent counts. |
| R03 | Workflow | Place the Palettes icon hint above Painting using Swap’s placement. | Tiles | Implemented | The [inspector](../../../../internal/smsengine/gui/editor/tiles/inspector.go) anchors the hint above Painting. See frame 2 of S06 and S07. |

## File review

Compare the original badges in S04 and S05 with S06 and S07, especially frames 2 and 4.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01–R03 · “implement the suggestions” · Kept the imported palette navigation regression, corrected artwork usage badges and moved the tooltip above Painting. Verified in S06 and S07.
