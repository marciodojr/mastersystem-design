# M141 · Palette strip

[Checklist](../../../milestones/sprites-control-checklist.md#m141) · [Roadmap](../../../roadmaps/v1.22.0.md#141-patterns-and-preview-colors)

**Review status** Pass on scripted checks. Artist comments are recorded separately.

## Process

Recognize index 0 as transparent and match the other 15 inks. Verify the strip is not mistaken for an ink editor.

## Starting point

Use revision `5dcc9e96` and a clean, disposable Pickup Room with Player marker selected in Fit. Start with an empty history and a private library. Use the expanded [fixture and recovery procedure](../141-sprite-source-header/workflow.md) for scrolling and color comparisons.

## Control

Palette strip in Sprite details. Use the pointer, wheel and keyboard where supported.

## Expected behavior

Recognize index 0 as transparent and match the other 15 inks. Verify the strip is not mistaken for an ink editor. Preserve tile artwork and game palette assignments. Only confirmed asset edits may enter project history.

## Validation method

Compare real window states in paced Xvfb captures. The [shared workflow](../141-sprite-source-header/workflow.md) lists the fixture variants, disk comparisons, recovery runs and limits of the artist evidence. Pair this control with **Palette assignment** for the project boundary.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | Palettes preview with read-only sprite ink hints. Identify Colors in the collapsed header and explain each ink on hover. |
| Use and usability | Pass | S07–S08. Colors was readable with details closed. The label and swatch hints still worked after reopening. |
| Undo | Pass | Undo in Palettes restored Alternate. Preview made no extra step. |
| Redo | Pass | The assignment alone can replay. See TestGamePaletteAssignmentHistory. |
| Save | Pass | No preview choice entered A. Palette project writes use the shared save path. |
| Discard changes | Pass | Returning to A uses its saved slot 1. Overrides belong to the open project. |
| Runtime calls | Pass | The Editor.Render path below agrees with S07–S08. |
| Package imports | Pass | Direct edges checked with `go list`. See the shared workflow. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S07–S08. Colors was readable with details closed. The label and swatch hints still worked after reopening. |
| Repeated work | Collapse the source and open Sprite details. Look for a hint near the swatches. |
| Undo unit | View only. Undo in Palettes restored Alternate. Preview made no extra step. |
| Repeated activation | Each input updates the view only. The shared double-click runs cover the subsequent commit. |
| Cancellation and focus | Escape releases the menu before canvas input. See Preview dropdown S03–S04. |

## Scenarios

### S01 — Palette strip at 848 × 620

**Steps** Collapse the source and open Sprite details. Look for a hint near the swatches.

![Palette strip at 848 × 620](S01.gif)

**Result** Partial. The pointer was below the strip and gave no ink identification.

### S02 — Palette strip at 1160 × 820

**Steps** Collapse the source and open Sprite details. Look for a hint near the swatches.

![Palette strip at 1160 × 820](S02.gif)

**Result** Partial. The pointer was below the strip and gave no ink identification.

### S03 — Wrong mode at 848 × 620

**Steps** Return from Tiles and try to open Sprite details without choosing the rail mode.

![Wrong mode at 848 × 620](S03.gif)

**Result** Partial. The tab resumed Animations, so these clicks missed the strip.

### S04 — Wrong mode at 1160 × 820

**Steps** Return from Tiles and try to open Sprite details without choosing the rail mode.

![Wrong mode at 1160 × 820](S04.gif)

**Result** Partial. The tab resumed Animations, so these clicks missed the strip.

### S05 — Read the strip at 848 × 620

**Steps** Select Sprites explicitly. Collapse the source, open details, hover Preview, ink 0 and a colored ink and click the strip.

![Read the strip at 848 × 620](S05.gif)

**Result** Pass. The label pointed to the toolbar, ink 0 was transparent and the color hint identified a preview value. Clicking made no edit.

### S06 — Read the strip at 1160 × 820

**Steps** Select Sprites explicitly. Collapse the source, open details, hover Preview, ink 0 and a colored ink and click the strip.

![Read the strip at 1160 × 820](S06.gif)

**Result** Pass. The label pointed to the toolbar, ink 0 was transparent and the color hint identified a preview value. Clicking made no edit.

### S07 — Final compact label at 848 × 620

**Steps** After editing Spark, inspect the header, open details and hover the label and swatches.

![Final compact label at 848 × 620](S07.gif)

**Result** Pass. Colors was readable with details closed. The label and swatch hints still worked after reopening.

### S08 — Final compact label at 1160 × 820

**Steps** After editing Spark, inspect the header, open details and hover the label and swatches.

![Final compact label at 1160 × 820](S08.gif)

**Result** Pass. Colors was readable with details closed. The label and swatch hints still worked after reopening.

## Code and packages

Static trace from [dispatch](../../../../internal/smsengine/gui/editor/workspace.go) and [actor routing](../../../../internal/smsengine/gui/editor/actors.go) to [`Editor.Render`](../../../../internal/smsengine/gui/editor/sprites/editor.go). [History](../../../../internal/smsengine/gui/editor/history.go) captures revisions and [Save](../../../../internal/smsengine/gui/editor/assets.go) writes confirmed data. The recordings show outcomes. The arrows below describe calls inferred from source, including host callbacks. [`TestSpriteMapPreviewInks`](../../../../internal/smsengine/gui/editor/sprite_source_test.go) supplies a supporting automated check.

```mermaid
sequenceDiagram
    User->>Workspace: Palette strip
    Workspace->>Sprites: Editor.Render
    alt Cancelled or unavailable
        Sprites-->>Workspace: No project edit
    else View update
        Sprites-->>Workspace: Render current choice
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
| R01 | Code | Keep Editor.Render in sprites and exercise it through TestSpriteMapPreviewInks. | sprites | Implemented | Current trace and supporting check above. |
| R02 | Workflow | Identify Colors in the collapsed header and explain each ink on hover. | Sprites | Implemented | S07–S08. Colors was readable with details closed. The label and swatch hints still worked after reopening. |

## File review

**Reviewer notes**

**Feedback log**

See the [artist comparison](../141-sprite-source-header/workflow.md#artist-comparison) for the original feedback and scope of the retest. No separate per-control endorsement is assumed.
