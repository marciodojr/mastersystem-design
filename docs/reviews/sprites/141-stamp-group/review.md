# M141 · Stamp group

[Checklist](../../../milestones/sprites-control-checklist.md#m141) · [Roadmap](../../../roadmaps/v1.22.0.md#141-patterns-and-preview-colors)

**Review status** Pass on scripted checks. Artist comments are recorded separately.

S15–S18 cover the approved replacement behavior after the baseline review. S01–S14 record the earlier placement behavior.

## Process

Place twice, undo one stamp, adjust a part. Replace exact matches and preserve partial overlaps. Reject unsupported artwork, invalid offsets and part 65 without partial edits.

## Starting point

Use revision `5dcc9e96` and a clean, disposable Pickup Room with Player marker selected in Fit. Start with an empty history and a private library. Use the expanded [fixture and recovery procedure](../141-sprite-source-header/workflow.md) for scrolling and color comparisons.

## Control

Stamp group in the group placement workflow. Use the pointer, wheel and keyboard where supported.

## Expected behavior

Place twice, undo one stamp, adjust a part. Replace exact matches and preserve partial overlaps. Reject unsupported artwork, invalid offsets and part 65 without partial edits. Preserve tile artwork and game palette assignments. Only confirmed asset edits may enter project history.

## Validation method

Compare real window states in paced Xvfb captures. The [shared workflow](../141-sprite-source-header/workflow.md) lists the fixture variants, disk comparisons, recovery runs and limits of the artist evidence. Pair this control with **Create Spark** for the project boundary.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | Map Brush with sprite offsets and ordinary parts. Consume a successful stamp once and select precisely the appended indices. |
| Use and usability | Pass | S13–S14. The second stamp selected only the appended pair. One empty click left four parts. Retry wrote the same four offsets at both sizes. |
| Undo | Pass | Undo removed one pair or reversed a drag. |
| Redo | Pass | Redo recovered the same group references. A new tile after Undo replaced that branch. |
| Save | Pass | Denied write kept A unchanged. Retry preserved the Spark offsets. |
| Discard changes | Pass | Cancel kept the branch. Both discard routes recovered the saved Spark. |
| Runtime calls | Pass | The Editor.place path below agrees with S13–S14. |
| Package imports | Pass | Direct edges checked with `go list`. See the shared workflow. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S13–S14. The second stamp selected only the appended pair. One empty click left four parts. Retry wrote the same four offsets at both sizes. |
| Repeated work | Create Spark and place it twice to the right and left. Undo and redo the last stamp and move one part. Deny Save, then retry. |
| Undo unit | One complete stamp or one released move. Undo removed one pair or reversed a drag. |
| Repeated activation | The rapid pair produced one change. A fresh thumbnail rearms placement. |
| Cancellation and focus | Clear stamp S03–S06 separate field, overview and canvas Escape. |

## Scenarios

### S01 — Wrong group at 848 × 620

**Steps** Create Spark and place it twice to the right and left. Undo and redo the last stamp and move one part. Deny Save, then retry.

![Wrong group at 848 × 620](S01.gif)

**Result** Partial. Pickup 29 had no visible pixels. Undo reversed creation. The retry wrote just two parts.

### S02 — Original repeated stamp at 1160 × 820

**Steps** Create Spark and place it twice to the right and left. Undo and redo the last stamp and move one part. Deny Save, then retry.

![Original repeated stamp at 1160 × 820](S02.gif)

**Result** Partial. Two stamps added four parts to the original two. Undo removed the last pair and Redo restored it. The retry saved six parts. The stamp remained armed, contrary to the later artist decision.

### S03 — Original repeated stamp at 848 × 620

**Steps** Create Spark and place it twice to the right and left. Undo and redo the last stamp and move one part. Deny Save, then retry.

![Original repeated stamp at 848 × 620](S03.gif)

**Result** Partial. Two stamps added four parts to the original two. Undo removed the last pair and Redo restored it. The retry saved six parts. The stamp remained armed, contrary to the later artist decision.

### S04 — Clean close at 848 × 620

**Steps** Try moving the missing part after the rejected stamp and undo. Close the clean project.

![Clean close at 848 × 620](S04.gif)

**Result** Partial. No dirty edit remained to trigger a discard prompt. The recording ended on close.

### S05 — Branch and discard at 848 × 620

**Steps** Move a part, undo, place tile 1 and attempt Redo. Close, cancel, repeat and discard. Reopen A and filter for Spark.

![Branch and discard at 848 × 620](S05.gif)

**Result** Pass. The new edit cut off Redo. Cancel retained the branch. Discard left both manifests intact and the saved six-part Spark returned.

### S06 — Branch and discard at 1160 × 820

**Steps** Move a part, undo, place tile 1 and attempt Redo. Open project B, cancel, repeat and discard. Reopen A and filter for Spark.

![Branch and discard at 1160 × 820](S06.gif)

**Result** Pass. The new edit cut off Redo. Cancel retained the branch. Discard left both manifests intact and the saved six-part Spark returned.

### S07 — Single use at 848 × 620

**Steps** Choose Spark again, double-click an adjacent anchor, click empty space, undo and redo.

![Single use at 848 × 620](S07.gif)

**Result** Partial. The new pair stayed selected and the empty click did nothing. The selected toolbar button lacked its glyph.

### S08 — Single use at 1160 × 820

**Steps** Choose Spark again, double-click an adjacent anchor, click empty space, undo and redo.

![Single use at 1160 × 820](S08.gif)

**Result** Partial. The new pair stayed selected and the empty click did nothing. The selected toolbar button lacked its glyph.

### S09 — Move a subset at 848 × 620

**Steps** Clear with Esc, drag from empty space across the first pair, move it one cell left, undo and redo.

![Move a subset at 848 × 620](S09.gif)

**Result** Pass. Only the boxed pair moved. Undo and Redo each moved both parts in a single step.

### S10 — Move a subset at 1160 × 820

**Steps** Clear with Esc, drag from empty space across the first pair, move it one cell left, undo and redo.

![Move a subset at 1160 × 820](S10.gif)

**Result** Pass. Only the boxed pair moved. Undo and Redo each moved both parts in a single step.

### S11 — Adjust one part at 848 × 620

**Steps** Ctrl+click the lower part to exclude it. Cancel a drag with Esc, retry, then save.

![Adjust one part at 848 × 620](S11.gif)

**Result** Pass. The upper tile moved alone. The saved offsets match the four-part reference in the workflow.

### S12 — Adjust one part at 1160 × 820

**Steps** Ctrl+click the lower part to exclude it. Cancel a drag with Esc, retry, then save.

![Adjust one part at 1160 × 820](S12.gif)

**Result** Pass. The upper tile moved alone. The saved offsets match the four-part reference in the workflow.

### S13 — Final stamp and recovery at 848 × 620

**Steps** Rearm Spark and double-click beside the pair. Click empty space, undo, redo, box the first pair and move it. Toggle one part off, move the other and retry a denied Save.

![Final stamp and recovery at 848 × 620](S13.gif)

**Result** Pass. The second stamp selected only the appended pair. One empty click left four parts. Retry wrote the same four offsets at both sizes.

### S14 — Final stamp and recovery at 1160 × 820

**Steps** Rearm Spark and double-click beside the pair. Click empty space, undo, redo, box the first pair and move it. Toggle one part off, move the other and retry a denied Save.

![Final stamp and recovery at 1160 × 820](S14.gif)

**Result** Pass. The second stamp selected only the appended pair. One empty click left four parts. Retry wrote the same four offsets at both sizes.

### S15 — Replace and add in one stamp at 848 × 620

**Steps** Place tile 1 at (0, 0) and (0, 8) on Player marker. Choose Blue gem parts and double-click the upper cell. Click an empty spot, undo, redo and save.

![Replace and add in one stamp at 848 × 620](S15.gif)

**Result** Pass. One stamp replaced the upper tile and appended the right tile. The selection skipped the lower neighbor. The saved slots were 188, 1 and 189, in that order.

### S16 — Replace and add in one stamp at 1160 × 820

**Steps** Place tile 1 at (0, 0) and (0, 8) on Player marker. Choose Blue gem parts and double-click the upper cell. Click an empty spot, undo, redo and save.

![Replace and add in one stamp at 1160 × 820](S16.gif)

**Result** Pass. One stamp replaced the upper tile and appended the right tile. The selection skipped the lower neighbor. The saved slots were 188, 1 and 189, in that order.

### S17 — Preserve the sparkle at 848 × 620

**Steps** In Edit, choose Blue gem and its two-cell group. With Snap on, stamp at the origin. Undo and redo.

![Preserve the sparkle at 848 × 620](S17.gif)

**Result** Pass. The gem matched (0, 0). The existing sparkle at (6, −4) remained alongside the new sparkle at (8, 0). The preview showed three total parts and the selection covered only the two stamped cells.

### S18 — Preserve the sparkle at 1160 × 820

**Steps** In Edit, choose Blue gem and its two-cell group. With Snap on, stamp at the origin. Undo and redo.

![Preserve the sparkle at 1160 × 820](S18.gif)

**Result** Pass. The gem matched (0, 0). The existing sparkle at (6, −4) remained alongside the new sparkle at (8, 0). The preview showed three total parts and the selection covered only the two stamped cells.

## Code and packages

The [placement preview and click handler](../../../../internal/smsengine/gui/editor/sprites/canvas.go) share [Sprite.Place](../../../../internal/romkit/actor/stamp.go). An exact match keeps its index. A new offset appends a part. [`TestSpriteOverwrite`](../../../../internal/smsengine/gui/editor/sprite_source_test.go) checks drag cancellation, selection membership, both Snap settings, Undo, Redo and reopening the saved pose.

Static trace from [dispatch](../../../../internal/smsengine/gui/editor/workspace.go) and [actor routing](../../../../internal/smsengine/gui/editor/actors.go) to [`Editor.place`](../../../../internal/smsengine/gui/editor/sprites/canvas.go). [History](../../../../internal/smsengine/gui/editor/history.go) captures revisions and [Save](../../../../internal/smsengine/gui/editor/assets.go) writes confirmed data. The recordings show outcomes. The arrows below describe calls inferred from source, including host callbacks. [`TestSpriteEditPlacedParts`](../../../../internal/smsengine/gui/editor/sprite_source_test.go) supplies a supporting automated check.

```mermaid
sequenceDiagram
    User->>Workspace: Stamp group
    Workspace->>Sprites: Editor.place
    Sprites->>ROMKit: Validate complete pose
    alt Invalid or unavailable
        Sprites-->>Workspace: Keep source for retry
    else Success
        Sprites->>Sprites: editPlaced and Changed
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
| R01 | Code | Share editPlaced across creation and stamp. Validate the entire part set before editing. | sprites | Implemented | Current trace and supporting check above. |
| R02 | Workflow | Consume a successful stamp once and select precisely the appended indices. | Sprites | Implemented | S13–S14. The second stamp selected only the appended pair. One empty click left four parts. Retry wrote the same four offsets at both sizes. |
| R03 | Workflow | Select every painted index, including exact replacements. Preserve partially overlapping parts. | Sprites | Implemented | S15–S18 and TestSpriteOverwrite. |

## File review

**Reviewer notes**

**Feedback log**

The artist approved direct replacement at matching offsets, dragging to move and preserving partially overlapping parts. The new recordings follow the original M141 checks.

See the [artist comparison](../141-sprite-source-header/workflow.md#artist-comparison) for the original feedback and scope of the retest. No separate per-control endorsement is assumed.
