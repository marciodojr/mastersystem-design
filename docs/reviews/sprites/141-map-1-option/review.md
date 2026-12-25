# M141 · Map 1 option

[Checklist](../../../milestones/sprites-control-checklist.md#m141) · [Roadmap](../../../roadmaps/v1.22.0.md#141-patterns-and-preview-colors)

**Review status** Pass on scripted checks. Artist comments are recorded separately.

## Process

Return to following slot 1. Change its assignment in Palettes and check which views follow.

## Starting point

Use revision `5dcc9e96` and a clean, disposable Pickup Room with Player marker selected in Fit. Start with an empty history and a private library. Use the expanded [fixture and recovery procedure](../141-sprite-source-header/workflow.md) for scrolling and color comparisons.

## Control

Map 1 option in the toolbar preview menu. Use the pointer, wheel and keyboard where supported.

## Expected behavior

Return to following slot 1. Change its assignment in Palettes and check which views follow. Preserve tile artwork and game palette assignments. Only confirmed asset edits may enter project history.

## Validation method

Compare real window states in paced Xvfb captures. The [shared workflow](../141-sprite-source-header/workflow.md) lists the fixture variants, disk comparisons, recovery runs and limits of the artist evidence. Pair this control with **Palette assignment** for the project boundary.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | Map palette rows and toolbar dropdown. Choose Sprites explicitly before returning to Map 1. |
| Use and usability | Pass | S07–S08. Both leaving the workspace and choosing Map 1 explicitly restored Alternate. Neither changed the project. S05–S06. The animated coin changed to Primary and back to Alternate with the assignment. |
| Undo | Pass | Undo in Palettes restored Alternate. Preview made no extra step. |
| Redo | Pass | The assignment alone can replay. See TestGamePaletteAssignmentHistory. |
| Save | Pass | No preview choice entered A. Palette project writes use the shared save path. |
| Discard changes | Pass | Returning to A uses its saved slot 1. Overrides belong to the open project. |
| Runtime calls | Pass | The spritePaletteMenu path below agrees with S05–S06. |
| Package imports | Pass | Direct edges checked with `go list`. See the shared workflow. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S05–S06. The animated coin changed to Primary and back to Alternate with the assignment. |
| Repeated work | Try to restore Map 1 after visiting Animations. Assign Primary to slot 1 in Palettes, compare views and undo. |
| Undo unit | View only. Undo in Palettes restored Alternate. Preview made no extra step. |
| Repeated activation | Each input updates the view only. The shared double-click runs cover the subsequent commit. |
| Cancellation and focus | Escape releases the menu before canvas input. See Preview dropdown S03–S04. |

## Scenarios

### S01 — Map 1 option at 848 × 620

**Steps** Try to restore Map 1 after visiting Animations. Assign Primary to slot 1 in Palettes, compare views and undo.

![Map 1 option at 848 × 620](S01.gif)

**Result** Partial. The first click was in Animations, so it missed the Sprites-only menu.

### S02 — Map 1 option at 1160 × 820

**Steps** Try to restore Map 1 after visiting Animations. Assign Primary to slot 1 in Palettes, compare views and undo.

![Map 1 option at 1160 × 820](S02.gif)

**Result** Partial. The first click was in Animations, so it missed the Sprites-only menu.

### S03 — Follow slot 1 at 848 × 620

**Steps** Choose Sprites and Map 1. Confirm Primary for slot 1 in Palettes. Compare Sprites, Animations and Tiles Sprite. Undo the assignment.

![Follow slot 1 at 848 × 620](S03.gif)

**Result** Pass. Sprites and Animations followed Primary. The sheet kept Alternate. Undo restored Alternate in Sprites.

### S04 — Follow slot 1 at 1160 × 820

**Steps** Choose Sprites and Map 1. Confirm Primary for slot 1 in Palettes. Compare Sprites, Animations and Tiles Sprite. Undo the assignment.

![Follow slot 1 at 1160 × 820](S04.gif)

**Result** Pass. Sprites and Animations followed Primary. The sheet kept Alternate. Undo restored Alternate in Sprites.

### S05 — Map follows the assignment at 848 × 620

**Steps** Leave Map Sprite preview on. Restore Map 1 in Sprites. Assign Primary to slot 1, return to Map and undo the assignment from Palettes.

![Map follows the assignment at 848 × 620](S05.gif)

**Result** Pass. The animated coin changed to Primary and back to Alternate with the assignment.

### S06 — Map follows the assignment at 1160 × 820

**Steps** Leave Map Sprite preview on. Restore Map 1 in Sprites. Assign Primary to slot 1, return to Map and undo the assignment from Palettes.

![Map follows the assignment at 1160 × 820](S06.gif)

**Result** Pass. The animated coin changed to Primary and back to Alternate with the assignment.

### S07 — Game colors at 848 × 620

**Steps** Choose Twilight, visit Map and return. Choose Twilight again and select the first menu row.

![Return to game colors at 848 × 620](S07.gif)

**Result** Pass. Both leaving the workspace and choosing Map 1 explicitly restored Alternate. Neither changed the project.

### S08 — Game colors at 1160 × 820

**Steps** Choose Twilight, visit Map and return. Choose Twilight again and select the first menu row.

![Return to game colors at 1160 × 820](S08.gif)

**Result** Pass. Both leaving the workspace and choosing Map 1 explicitly restored Alternate. Neither changed the project.

## Code and packages

Static trace from [dispatch](../../../../internal/smsengine/gui/editor/workspace.go) and [actor routing](../../../../internal/smsengine/gui/editor/actors.go) to [`spritePaletteMenu`](../../../../internal/smsengine/gui/editor/sprite_palette.go). [History](../../../../internal/smsengine/gui/editor/history.go) captures revisions and [Save](../../../../internal/smsengine/gui/editor/assets.go) writes confirmed data. The recordings show outcomes. The arrows below describe calls inferred from source, including host callbacks. [`TestPaletteAssignmentConfirmation`](../../../../internal/smsengine/gui/editor/palettes_test.go) supplies a supporting automated check.

```mermaid
sequenceDiagram
    User->>Workspace: Map 1 option
    Workspace->>Workspace: spritePaletteMenu
    alt Cancelled or unavailable
        Workspace-->>Workspace: No project edit
    else View update
        Workspace-->>Workspace: Render current choice
    end
    opt Separate confirmed edit
        Workspace->>History: Palette assignment
        Workspace->>Project: Save on request or discard branch
    end
```

```mermaid
flowchart LR
    editor --> maps
    maps --> UI[frontend/ui]
    sprites --> tilepreview
    editor --> sprites
    editor --> history
    editor --> project
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep spritePaletteMenu in editor and exercise it through TestPaletteAssignmentConfirmation. | editor | Implemented | Current trace and supporting check above. |
| R02 | Workflow | Choose Sprites explicitly before returning to Map 1. | Sprites | Implemented | S05–S06. The animated coin changed to Primary and back to Alternate with the assignment. |
| R03 | Workflow | Default to game colors and clear named comparisons on tab and mode changes. | Sprites | Implemented | S07–S08 and TestSpritePalettePreviewIsIsolated. |

## File review

**Reviewer notes**

**Feedback log**

See the [artist comparison](../141-sprite-source-header/workflow.md#artist-comparison) for the original feedback and scope of the retest. No separate per-control endorsement is assumed.
