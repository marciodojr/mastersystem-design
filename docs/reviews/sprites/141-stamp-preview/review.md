# M141 · Stamp preview

[Checklist](../../../milestones/sprites-control-checklist.md#m141) · [Roadmap](../../../roadmaps/v1.22.0.md#141-patterns-and-preview-colors)

**Review status** Pass on scripted checks. Artist comments are recorded separately.

The original runs below precede direct replacement. See [Stamp group S15–S18](../141-stamp-group/review.md) for the current preview and results when cells overlap.

## Process

Check gaps, orientation, peak scanline and total cost with existing parts. Hover on an invalid destination.

## Starting point

Use revision `5dcc9e96` and a clean, disposable Pickup Room with Player marker selected in Fit. Start with an empty history and a private library. Use the expanded [fixture and recovery procedure](../141-sprite-source-header/workflow.md) for scrolling and color comparisons.

## Control

Stamp preview in the group placement workflow. Use the pointer, wheel and keyboard where supported.

## Expected behavior

Check gaps, orientation, peak scanline and total cost with existing parts. Hover on an invalid destination. Preserve tile artwork and game palette assignments. Only confirmed asset edits may enter project history.

## Validation method

Compare real window states in paced Xvfb captures. The [shared workflow](../141-sprite-source-header/workflow.md) lists the fixture variants, disk comparisons, recovery runs and limits of the artist evidence. Pair this control with **Create Spark** for the project boundary.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | Map Brush with sprite offsets and ordinary parts. Keep transparent margins in the bottom-left anchor and include existing parts in cost. |
| Use and usability | Pass | S05–S06. A valid preview showed two diagonal cells, four total parts and a peak of two. The rejected target added nothing. |
| Undo | Pass | Undo reached creation directly after browsing. |
| Redo | Pass | Redo recovered the same group references. A new tile after Undo replaced that branch. |
| Save | Pass | Denied write kept A unchanged. Retry preserved the Spark offsets. |
| Discard changes | Pass | Cancel kept the branch. Both discard routes recovered the saved Spark. |
| Runtime calls | Pass | The placement path below agrees with S05–S06. |
| Package imports | Pass | Direct edges checked with `go list`. See the shared workflow. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S05–S06. A valid preview showed two diagonal cells, four total parts and a peak of two. The rejected target added nothing. |
| Repeated work | On Spark, compare the empty lower-left anchor of the current pose with a clear spot two cells to its right. Try overlap. |
| Undo unit | View only. Undo reached creation directly after browsing. |
| Repeated activation | Each input updates the view only. The shared double-click runs cover the subsequent commit. |
| Cancellation and focus | Clear stamp S03–S06 separate field, overview and canvas Escape. |

## Scenarios

### S01 — Empty group at 848 × 620

**Steps** Try the diagonal stamp check after the compact picker scrolled.

![Empty group at 848 × 620](S01.gif)

**Result** Partial. The selected Pickup 29 was empty. Placement stayed blocked. See the valid wide run and compact Stamp group retest.

### S02 — Stamp preview at 1160 × 820

**Steps** On Spark, compare the empty lower-left anchor of the current pose with a clear spot two cells to its right. Try overlap.

![Stamp preview at 1160 × 820](S02.gif)

**Result** Pass. A valid preview showed two diagonal cells, four total parts and a peak of two. The rejected target added nothing.

### S03 — Occupied part at 848 × 620

**Steps** Rearm Spark. Click its L, then hover beside it, stamp, undo and redo.

![Occupied part at 848 × 620](S03.gif)

**Result** Pass. Clicking the occupied tile selected it. The adjacent preview retained the gaps and showed four parts with peak two. Undo and Redo removed and restored the new pair.

### S04 — Occupied part at 1160 × 820

**Steps** Rearm Spark. Click its L, then hover beside it, stamp, undo and redo.

![Occupied part at 1160 × 820](S04.gif)

**Result** Pass. Clicking the occupied tile selected it. The adjacent preview retained the gaps and showed four parts with peak two. Undo and Redo removed and restored the new pair.

### S05 — Overlap and retry at 848 × 620

**Steps** Choose Spark after creation. Click the empty lower-left anchor of the original pose, then move two cells right and retry.

![Overlap and retry at 848 × 620](S05.gif)

**Result** Pass. The overlapping artwork blocked the first click. The group remained available for retry. The valid preview reported four total parts with a peak of two. The new pair alone was selected.

### S06 — Overlap and retry at 1160 × 820

**Steps** Choose Spark after creation. Click the empty lower-left anchor of the original pose, then move two cells right and retry.

![Overlap and retry at 1160 × 820](S06.gif)

**Result** Pass. The overlapping artwork blocked the first click. The group remained available for retry. The valid preview reported four total parts with a peak of two. The new pair alone was selected.

## Code and packages

Static trace from [dispatch](../../../../internal/smsengine/gui/editor/workspace.go) and [actor routing](../../../../internal/smsengine/gui/editor/actors.go) to [`placement`](../../../../internal/smsengine/gui/editor/sprites/canvas.go). [History](../../../../internal/smsengine/gui/editor/history.go) captures revisions and [Save](../../../../internal/smsengine/gui/editor/assets.go) writes confirmed data. The recordings show outcomes. The arrows below describe calls inferred from source, including host callbacks. [`TestStampAtomicChecksAndCost`](../../../../internal/smsengine/gui/editor/../../../romkit/actor/stamp_test.go) supplies a supporting automated check.

```mermaid
sequenceDiagram
    User->>Workspace: Stamp preview
    Workspace->>Sprites: placement
    alt Cancelled or unavailable
        Sprites-->>Workspace: No project edit
    else View update
        Sprites-->>Workspace: Render current choice
    end
    opt Separate confirmed edit
        Workspace->>History: Create Spark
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
| R01 | Code | Keep placement in sprites and exercise it through TestStampAtomicChecksAndCost. | sprites | Implemented | Current trace and supporting check above. |
| R02 | Workflow | Keep transparent margins in the bottom-left anchor and include existing parts in cost. | Sprites | Implemented | S05–S06. A valid preview showed two diagonal cells, four total parts and a peak of two. The rejected target added nothing. |

## File review

**Reviewer notes**

**Feedback log**

See the [artist comparison](../141-sprite-source-header/workflow.md#artist-comparison) for the original feedback and scope of the retest. No separate per-control endorsement is assumed.
