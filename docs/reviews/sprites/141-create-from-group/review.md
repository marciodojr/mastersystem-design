# M141 · Create from group

[Checklist](../../../milestones/sprites-control-checklist.md#m141) · [Roadmap](../../../roadmaps/v1.22.0.md#141-patterns-and-preview-colors)

**Review status** Pass on scripted checks. Artist comments are recorded separately.

## Process

Use + with and without a valid selection. Check the anchor, starter part, saved references and later group edits.

## Starting point

Use revision `5dcc9e96` and a clean, disposable Pickup Room with Player marker selected in Fit. Start with an empty history and a private library. Use the expanded [fixture and recovery procedure](../141-sprite-source-header/workflow.md) for scrolling and color comparisons.

## Control

Create from group in the group placement workflow. Use the pointer, wheel and keyboard where supported.

## Expected behavior

Use + with and without a valid selection. Check the anchor, starter part, saved references and later group edits. Preserve tile artwork and game palette assignments. Only confirmed asset edits may enter project history.

## Validation method

Compare real window states in paced Xvfb captures. The [shared workflow](../141-sprite-source-header/workflow.md) lists the fixture variants, disk comparisons, recovery runs and limits of the artist evidence. Pair this control with **Create Spark** for the project boundary.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | Map Brush with sprite offsets and ordinary parts. After creation enter Edit, clear the stamp and select the entire new pose. |
| Use and usability | Pass | S05–S06. Edit showed both selected parts and the dashed selection icon. The second click did not create a copy. Undo removed one sprite and Redo restored it. |
| Undo | Pass | Undo removed the new sprite. |
| Redo | Pass | Redo recovered the same group references. A new tile after Undo replaced that branch. |
| Save | Pass | Denied write kept A unchanged. Retry preserved the Spark offsets. |
| Discard changes | Pass | Cancel kept the branch. Both discard routes recovered the saved Spark. |
| Runtime calls | Pass | The EditLibrary path below agrees with S05–S06. |
| Package imports | Pass | Direct edges checked with `go list`. See the shared workflow. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S05–S06. Edit showed both selected parts and the dashed selection icon. The second click did not create a copy. Undo removed one sprite and Redo restored it. |
| Repeated work | Try + without a stamp, choose Ember Spark and double-click +. Undo and redo. |
| Undo unit | One new library sprite. Undo removed the new sprite. |
| Repeated activation | The rapid pair produced one change. A fresh thumbnail rearms placement. |
| Cancellation and focus | Clear stamp S03–S06 separate field, overview and canvas Escape. |

## Scenarios

### S01 — Original Create at 848 × 620

**Steps** Try + without a stamp, choose Ember Spark and double-click +. Undo and redo.

![Original Create at 848 × 620](S01.gif)

**Result** Partial. One named pose contained only slots 207 and 210, with the bottom-left cell empty. The stamp stayed armed.

### S02 — Original Create at 1160 × 820

**Steps** Try + without a stamp, choose Ember Spark and double-click +. Undo and redo.

![Original Create at 1160 × 820](S02.gif)

**Result** Partial. One named pose contained only slots 207 and 210, with the bottom-left cell empty. The stamp stayed armed.

### S03 — Single use at 848 × 620

**Steps** Choose Spark again, double-click +, click empty space, undo and redo.

![Single use at 848 × 620](S03.gif)

**Result** Partial. The new pair stayed selected and the empty click did nothing. The selected toolbar button lacked its glyph.

### S04 — Single use at 1160 × 820

**Steps** Choose Spark again, double-click +, click empty space, undo and redo.

![Single use at 1160 × 820](S04.gif)

**Result** Partial. The new pair stayed selected and the empty click did nothing. The selected toolbar button lacked its glyph.

### S05 — Final Create at 848 × 620

**Steps** Choose Ember Spark from Fit. Double-click +, hover Select parts, click empty canvas, undo and redo.

![Final Create at 848 × 620](S05.gif)

**Result** Pass. Edit showed both selected parts and the dashed selection icon. The second click did not create a copy. Undo removed one sprite and Redo restored it.

### S06 — Final Create at 1160 × 820

**Steps** Choose Ember Spark from Fit. Double-click +, hover Select parts, click empty canvas, undo and redo.

![Final Create at 1160 × 820](S06.gif)

**Result** Pass. Edit showed both selected parts and the dashed selection icon. The second click did not create a copy. Undo removed one sprite and Redo restored it.

### S07 — Panned canvas at 848 × 620

**Steps** In Edit, select Ember Spark and navigate away from the marker using the overview. Click +.

![Panned canvas at 848 × 620](S07.gif)

**Result** Pass. The new sprite appeared in the middle of the viewport with both parts selected. The old pan did not hide the pose.

### S08 — Panned canvas at 1160 × 820

**Steps** In Edit, select Ember Spark and navigate away from the marker using the overview. Click +.

![Panned canvas at 1160 × 820](S08.gif)

**Result** Pass. The new sprite appeared in the middle of the viewport with both parts selected. The old pan did not hide the pose.

## Code and packages

Static trace from [dispatch](../../../../internal/smsengine/gui/editor/workspace.go) and [actor routing](../../../../internal/smsengine/gui/editor/actors.go) to [`EditLibrary`](../../../../internal/smsengine/gui/editor/sprites/editor.go). [History](../../../../internal/smsengine/gui/editor/history.go) captures revisions and [Save](../../../../internal/smsengine/gui/editor/assets.go) writes confirmed data. The recordings show outcomes. The arrows below describe calls inferred from source, including host callbacks. [`TestSpriteGroupWorkflow`](../../../../internal/smsengine/gui/editor/sprite_workspace_test.go) supplies a supporting automated check.

```mermaid
sequenceDiagram
    User->>Workspace: Create from group
    Workspace->>Sprites: EditLibrary
    Sprites->>ROMKit: Validate complete pose
    alt Invalid or unavailable
        Sprites-->>Workspace: Keep source for retry
    else Success
        Sprites->>Sprites: EditPlaced and Changed
        Workspace->>History: Capture one revision
        Workspace->>Project: Save on request or discard branch
    end
```

```mermaid
flowchart LR
    editor --> sprites
    sprites --> groupgrid
    sprites --> actorview
    sprites --> actor[romkit/actor]
    editor --> history
    editor --> project
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Share EditPlaced across creation and stamp. Validate the entire part set before editing. | sprites | Implemented | Current trace and supporting check above. |
| R02 | Workflow | After creation enter Edit, clear the stamp and select the entire new pose. | Sprites | Implemented | S05–S06. Edit showed both selected parts and the dashed selection icon. The second click did not create a copy. Undo removed one sprite and Redo restored it. |

## File review

**Reviewer notes**

**Feedback log**

See the [artist comparison](../141-sprite-source-header/workflow.md#artist-comparison) for the original feedback and scope of the retest. No separate per-control endorsement is assumed.
