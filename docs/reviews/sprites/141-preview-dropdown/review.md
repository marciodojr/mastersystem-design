# M141 · Preview dropdown

[Checklist](../../../milestones/sprites-control-checklist.md#m141) · [Roadmap](../../../roadmaps/v1.22.0.md#141-patterns-and-preview-colors)

**Review status** Pass on scripted checks. Artist comments are recorded separately.

## Process

Open, toggle closed, click outside, right-click and Escape. No input should pass through to the canvas.

## Starting point

Use revision `5dcc9e96` and a clean, disposable Pickup Room with Player marker selected in Fit. Start with an empty history and a private library. Use the expanded [fixture and recovery procedure](../141-sprite-source-header/workflow.md) for scrolling and color comparisons.

## Control

Preview dropdown in the toolbar preview menu. Use the pointer, wheel and keyboard where supported.

## Expected behavior

Open, toggle closed, click outside, right-click and Escape. No input should pass through to the canvas. Preserve tile artwork and game palette assignments. Only confirmed asset edits may enter project history.

## Validation method

Compare real window states in paced Xvfb captures. The [shared workflow](../141-sprite-source-header/workflow.md) lists the fixture variants, disk comparisons, recovery runs and limits of the artist evidence. Pair this control with **Palette assignment** for the project boundary.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | Map palette rows and toolbar dropdown. Suppress placement feedback while the palette menu owns the pointer. |
| Use and usability | Pass | S03–S04. The ghost disappeared while the menu owned input. No dismissal leaked a canvas edit. |
| Undo | Pass | Undo in Palettes restored Alternate. Preview made no extra step. |
| Redo | Pass | The assignment alone can replay. See TestGamePaletteAssignmentHistory. |
| Save | Pass | No preview choice entered A. Palette project writes use the shared save path. |
| Discard changes | Pass | Returning to A uses its saved slot 1. Overrides belong to the open project. |
| Runtime calls | Pass | The spritePaletteMenu path below agrees with S03–S04. |
| Package imports | Pass | Direct edges checked with `go list`. See the shared workflow. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S03–S04. The ghost disappeared while the menu owned input. No dismissal leaked a canvas edit. |
| Repeated work | Open Preview over a tile placement, click outside over the canvas, reopen and press Escape. |
| Undo unit | View only. Undo in Palettes restored Alternate. Preview made no extra step. |
| Repeated activation | Each input updates the view only. The shared double-click runs cover the subsequent commit. |
| Cancellation and focus | Escape releases the menu before canvas input. See Preview dropdown S03–S04. |

## Scenarios

### S01 — Preview dropdown at 848 × 620

**Steps** Open Preview over a tile placement, click outside over the canvas, reopen and press Escape.

![Preview dropdown at 848 × 620](S01.gif)

**Result** Fail. Outside dismissal added nothing, but the canvas still offered a placement ghost behind the menu.

### S02 — Preview dropdown at 1160 × 820

**Steps** Open Preview over a tile placement, click outside over the canvas, reopen and press Escape.

![Preview dropdown at 1160 × 820](S02.gif)

**Result** Fail. Outside dismissal added nothing, but the canvas still offered a placement ghost behind the menu.

### S03 — Menu capture at 848 × 620

**Steps** Toggle Preview twice. Reopen for each of outside left click, right click and Esc.

![Menu capture at 848 × 620](S03.gif)

**Result** Pass. The ghost disappeared while the menu owned input. No dismissal leaked a canvas edit.

### S04 — Menu capture at 1160 × 820

**Steps** Toggle Preview twice. Reopen for each of outside left click, right click and Esc.

![Menu capture at 1160 × 820](S04.gif)

**Result** Pass. The ghost disappeared while the menu owned input. No dismissal leaked a canvas edit.

## Code and packages

Static trace from [dispatch](../../../../internal/smsengine/gui/editor/workspace.go) and [actor routing](../../../../internal/smsengine/gui/editor/actors.go) to [`spritePaletteMenu`](../../../../internal/smsengine/gui/editor/sprite_palette.go). [History](../../../../internal/smsengine/gui/editor/history.go) captures revisions and [Save](../../../../internal/smsengine/gui/editor/assets.go) writes confirmed data. The recordings show outcomes. The arrows below describe calls inferred from source, including host callbacks. [`TestSpritePalettePreviewIsIsolated`](../../../../internal/smsengine/gui/editor/palettes_test.go) supplies a supporting automated check.

```mermaid
sequenceDiagram
    User->>Workspace: Preview dropdown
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
| R01 | Code | Pass the open-menu state to the canvas when deciding whether to draw a ghost. | editor | Implemented | Current trace and supporting check above. |
| R02 | Workflow | Suppress placement feedback while the palette menu owns the pointer. | Sprites | Implemented | S03–S04. The ghost disappeared while the menu owned input. No dismissal leaked a canvas edit. |

## File review

**Reviewer notes**

**Feedback log**

See the [artist comparison](../141-sprite-source-header/workflow.md#artist-comparison) for the original feedback and scope of the retest. No separate per-control endorsement is assumed.
