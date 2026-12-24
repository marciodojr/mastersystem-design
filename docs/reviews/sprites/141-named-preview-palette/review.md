# M141 · Named preview palette

[Checklist](../../../milestones/sprites-control-checklist.md#m141) · [Roadmap](../../../roadmaps/v1.22.0.md#141-patterns-and-preview-colors)

**Review status** Pass on scripted checks. Artist comments are recorded separately.

## Process

Check grid, enlarged pattern, composition and swatches. Verify the override does not reassign game colors or leak into animation.

## Starting point

Use revision `5dcc9e96` and a clean, disposable Pickup Room with Player marker selected in Fit. Start with an empty history and a private library. Use the expanded [fixture and recovery procedure](../141-sprite-source-header/workflow.md) for scrolling and color comparisons.

## Control

Named preview palette in the toolbar preview menu. Use the pointer, wheel and keyboard where supported.

## Expected behavior

Check grid, enlarged pattern, composition and swatches. Verify the override does not reassign game colors or leak into animation. Preserve tile artwork and game palette assignments. Only confirmed asset edits may enter project history.

## Validation method

Compare real window states in paced Xvfb captures. The [shared workflow](../141-sprite-source-header/workflow.md) lists the fixture variants, disk comparisons, recovery runs and limits of the artist evidence. Pair this control with **Palette assignment** for the project boundary.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | Map palette rows and toolbar dropdown. Limit the override to Sprites and label the color source in the toolbar. |
| Use and usability | Pass | S09–S10. The temporary comparison ended on the mode change. The toolbar identified the game palette again and the coin returned to Alternate. S07–S08. The coin appeared in Alternate. The first static coin was obscured by priority scenery. |
| Undo | Pass | Undo in Palettes restored Alternate. Preview made no extra step. |
| Redo | Pass | The assignment alone can replay. See TestGamePaletteAssignmentHistory. |
| Save | Pass | No preview choice entered A. Palette project writes use the shared save path. |
| Discard changes | Pass | Returning to A uses its saved slot 1. Overrides belong to the open project. |
| Runtime calls | Pass | The spritePreviewColors path below agrees with S07–S08. |
| Package imports | Pass | Direct edges checked with `go list`. See the shared workflow. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S07–S08. The coin appeared in Alternate. The first static coin was obscured by priority scenery. |
| Repeated work | Select Twilight and compare Gold coin, the grid, group, animation and Tiles Sprite. Return to the Sprites tab. |
| Undo unit | View only. Undo in Palettes restored Alternate. Preview made no extra step. |
| Repeated activation | Each input updates the view only. The shared double-click runs cover the subsequent commit. |
| Cancellation and focus | Escape releases the menu before canvas input. See Preview dropdown S03–S04. |

## Scenarios

### S01 — Named preview palette at 848 × 620

**Steps** Select Twilight and compare Gold coin, the grid, group, animation and Tiles Sprite. Return to the Sprites tab.

![Named preview palette at 848 × 620](S01.gif)

**Result** Partial. Twilight affected sprite artwork. Animations kept Alternate. Returning to the tab restored Animations mode.

### S02 — Named preview palette at 1160 × 820

**Steps** Select Twilight and compare Gold coin, the grid, group, animation and Tiles Sprite. Return to the Sprites tab.

![Named preview palette at 1160 × 820](S02.gif)

**Result** Partial. Twilight affected sprite artwork. Animations kept Alternate. Returning to the tab restored Animations mode.

### S03 — Compare all views at 848 × 620

**Steps** Choose Twilight while tile 1 is selected. Inspect the group and animation, visit Map and Tiles Sprite, then explicitly choose Sprites.

![Compare all views at 848 × 620](S03.gif)

**Result** Pass. Twilight remained local to Sprites. The tile sheet and animation retained Alternate. Map needed Sprite preview enabled.

### S04 — Compare all views at 1160 × 820

**Steps** Choose Twilight while tile 1 is selected. Inspect the group and animation, visit Map and Tiles Sprite, then explicitly choose Sprites.

![Compare all views at 1160 × 820](S04.gif)

**Result** Pass. Twilight remained local to Sprites. The tile sheet and animation retained Alternate. Map needed Sprite preview enabled.

### S05 — Locate the Map overlay at 848 × 620

**Steps** With Twilight selected, enter Map, zoom out and collapse Brush. Scroll the inspector.

![Locate the Map overlay at 848 × 620](S05.gif)

**Result** Partial. Visibility was collapsed. This showed background art only.

### S06 — Locate the Map overlay at 1160 × 820

**Steps** With Twilight selected, enter Map, zoom out and collapse Brush. Scroll the inspector.

![Locate the Map overlay at 1160 × 820](S06.gif)

**Result** Partial. Visibility was collapsed. This showed background art only.

### S07 — Map sprite layer at 848 × 620

**Steps** Repeat with Visibility open and enable Sprite preview. Inspect the animated coin near the center.

![Map sprite layer at 848 × 620](S07.gif)

**Result** Pass. The coin appeared in Alternate. The first static coin was obscured by priority scenery.

### S08 — Map sprite layer at 1160 × 820

**Steps** Repeat with Visibility open and enable Sprite preview. Inspect the animated coin near the center.

![Map sprite layer at 1160 × 820](S08.gif)

**Result** Pass. The coin appeared in Alternate. The first static coin was obscured by priority scenery.

### S09 — Game colors at 848 × 620

**Steps** Hover Game · Map 1, choose Twilight, inspect its hint and visit Animations. Return to Sprites.

![Return to game colors at 848 × 620](S09.gif)

**Result** Pass. The temporary comparison ended on the mode change. The toolbar identified the game palette again and the coin returned to Alternate.

### S10 — Game colors at 1160 × 820

**Steps** Hover Game · Map 1, choose Twilight, inspect its hint and visit Animations. Return to Sprites.

![Return to game colors at 1160 × 820](S10.gif)

**Result** Pass. The temporary comparison ended on the mode change. The toolbar identified the game palette again and the coin returned to Alternate.

## Code and packages

Static trace from [dispatch](../../../../internal/smsengine/gui/editor/workspace.go) and [actor routing](../../../../internal/smsengine/gui/editor/actors.go) to [`spritePreviewColors`](../../../../internal/smsengine/gui/editor/sprite_palette.go). [History](../../../../internal/smsengine/gui/editor/history.go) captures revisions and [Save](../../../../internal/smsengine/gui/editor/assets.go) writes confirmed data. The recordings show outcomes. The arrows below describe calls inferred from source, including host callbacks. [`TestSpriteMapPreviewInks`](../../../../internal/smsengine/gui/editor/sprite_source_test.go) supplies a supporting automated check.

```mermaid
sequenceDiagram
    User->>Workspace: Named preview palette
    Workspace->>Workspace: spritePreviewColors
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
| R01 | Code | Keep spritePreviewColors in editor and exercise it through TestSpriteMapPreviewInks. | editor | Implemented | Current trace and supporting check above. |
| R02 | Workflow | Limit the override to Sprites and label the color source in the toolbar. | Sprites | Implemented | S07–S08. The coin appeared in Alternate. The first static coin was obscured by priority scenery. |
| R03 | Workflow | Default to game colors and clear named comparisons on tab and mode changes. | Sprites | Implemented | S09–S10 and TestSpritePalettePreviewIsIsolated. |

## File review

**Reviewer notes**

**Feedback log**

See the [artist comparison](../141-sprite-source-header/workflow.md#artist-comparison) for the original feedback and scope of the retest. No separate per-control endorsement is assumed.
