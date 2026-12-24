# M141 · Preview menu scrolling

[Checklist](../../../milestones/sprites-control-checklist.md#m141) · [Roadmap](../../../roadmaps/v1.22.0.md#141-patterns-and-preview-colors)

**Review status** Pass on scripted checks. Artist comments are recorded separately.

## Process

Reach a named palette beyond eight rows. Reopen on the current choice without moving the canvas.

## Starting point

Use revision `5dcc9e96` and a clean, disposable Pickup Room with Player marker selected in Fit. Start with an empty history and a private library. Use the expanded [fixture and recovery procedure](../141-sprite-source-header/workflow.md) for scrolling and color comparisons.

## Control

Preview menu scrolling in the toolbar preview menu. Use the pointer, wheel and keyboard where supported.

## Expected behavior

Reach a named palette beyond eight rows. Reopen on the current choice without moving the canvas. Preserve tile artwork and game palette assignments. Only confirmed asset edits may enter project history.

## Validation method

Compare real window states in paced Xvfb captures. The [shared workflow](../141-sprite-source-header/workflow.md) lists the fixture variants, disk comparisons, recovery runs and limits of the artist evidence. Pair this control with **Palette assignment** for the project boundary.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | Map palette rows and toolbar dropdown. Reveal the active palette on reopen using Map’s row handling. |
| Use and usability | Pass | S01–S02. The last palette was visible on reopen. The pose and scrollbars stayed fixed. |
| Undo | Pass | Undo in Palettes restored Alternate. Preview made no extra step. |
| Redo | Pass | The assignment alone can replay. See TestGamePaletteAssignmentHistory. |
| Save | Pass | No preview choice entered A. Palette project writes use the shared save path. |
| Discard changes | Pass | Returning to A uses its saved slot 1. Overrides belong to the open project. |
| Runtime calls | Pass | The PaletteRows path below agrees with S01–S02. |
| Package imports | Pass | Direct edges checked with `go list`. See the shared workflow. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S01–S02. The last palette was visible on reopen. The pose and scrollbars stayed fixed. |
| Repeated work | Open the eight-row menu, scroll to Twilight, choose it and reopen. Press Esc. |
| Undo unit | View only. Undo in Palettes restored Alternate. Preview made no extra step. |
| Repeated activation | Each input updates the view only. The shared double-click runs cover the subsequent commit. |
| Cancellation and focus | Escape releases the menu before canvas input. See Preview dropdown S03–S04. |

## Scenarios

### S01 — Preview menu scrolling at 848 × 620

**Steps** Open the eight-row menu, scroll to Twilight, choose it and reopen. Press Esc.

![Preview menu scrolling at 848 × 620](S01.gif)

**Result** Pass. The last palette was visible on reopen. The pose and scrollbars stayed fixed.

### S02 — Preview menu scrolling at 1160 × 820

**Steps** Open the eight-row menu, scroll to Twilight, choose it and reopen. Press Esc.

![Preview menu scrolling at 1160 × 820](S02.gif)

**Result** Pass. The last palette was visible on reopen. The pose and scrollbars stayed fixed.

## Code and packages

Static trace from [dispatch](../../../../internal/smsengine/gui/editor/workspace.go) and [actor routing](../../../../internal/smsengine/gui/editor/actors.go) to [`PaletteRows`](../../../../internal/smsengine/gui/editor/maps/palettes.go). [History](../../../../internal/smsengine/gui/editor/history.go) captures revisions and [Save](../../../../internal/smsengine/gui/editor/assets.go) writes confirmed data. The recordings show outcomes. The arrows below describe calls inferred from source, including host callbacks. [`TestSpritePalettePreviewIsIsolated`](../../../../internal/smsengine/gui/editor/palettes_test.go) supplies a supporting automated check.

```mermaid
sequenceDiagram
    User->>Workspace: Preview menu scrolling
    Workspace->>MapRows: PaletteRows
    alt Cancelled or unavailable
        MapRows-->>Workspace: No project edit
    else View update
        MapRows-->>Workspace: Render current choice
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
| R01 | Code | Keep PaletteRows in maps and exercise it through TestSpritePalettePreviewIsIsolated. | maps | Implemented | Current trace and supporting check above. |
| R02 | Workflow | Reveal the active palette on reopen using Map’s row handling. | Sprites | Implemented | S01–S02. The last palette was visible on reopen. The pose and scrollbars stayed fixed. |

## File review

**Reviewer notes**

**Feedback log**

See the [artist comparison](../141-sprite-source-header/workflow.md#artist-comparison) for the original feedback and scope of the retest. No separate per-control endorsement is assumed.
