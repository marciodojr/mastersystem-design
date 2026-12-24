# M141 · Tile number and enlarged preview

[Checklist](../../../milestones/sprites-control-checklist.md#m141) · [Roadmap](../../../roadmaps/v1.22.0.md#141-patterns-and-preview-colors)

**Review status** Pass on scripted checks. Artist comments are recorded separately.

S01–S02 show the earlier workaround. S03–S10 cover its replacement with a single click and the distinction between the grid and free placement.

## Process

Predict the next part by index and pixels. Compare with Tiles → Sprite and the placed result.

## Starting point

Use revision `5dcc9e96` and a clean, disposable Pickup Room with Player marker selected in Fit. Start with an empty history and a private library. Use the expanded [fixture and recovery procedure](../141-sprite-source-header/workflow.md) for scrolling and color comparisons.

## Control

Tile number and enlarged preview in the source inspector. Use the pointer, wheel and keyboard where supported.

## Expected behavior

Predict the next part by index and pixels. Compare with Tiles → Sprite and the placed result. Preserve tile artwork and game palette assignments. Only confirmed asset edits may enter project history.

## Validation method

Compare real window states in paced Xvfb captures. The [shared workflow](../141-sprite-source-header/workflow.md) lists the fixture variants, disk comparisons, recovery runs and limits of the artist evidence. Pair this control with **Place tile 210** for the project boundary.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | Map Brush and Tiles group grid. Label the next tile and indicate when the canvas will replace a part. |
| Use and usability | Pass | S03–S04 and S09–S10. The hover hint distinguishes adding a part from replacing one. The canvas click changes the reference in one edit. |
| Undo | Pass | Undo removed the added L without undoing the choice. |
| Redo | Pass | Redo restored one tile. Moving it after deletion took another step. |
| Save | Pass | The saved marker contained tile 210 at the origin. |
| Discard changes | Pass | A discarded tile 1 branch did not overwrite saved Spark or B. |
| Runtime calls | Pass | The tilePictures path below agrees with S01–S02. |
| Package imports | Pass | Direct edges checked with `go list`. See the shared workflow. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S03–S04 and S09–S10. The hover hint distinguishes adding a part from replacing one. The canvas click changes the reference in one edit. |
| Repeated work | With 210 placed beside the marker, select the original and click 210 again. Delete the original over the canvas and drag the L into its place. Undo twice, redo twice and save. |
| Undo unit | View only. Undo removed the added L without undoing the choice. |
| Repeated activation | Each input updates the view only. The shared double-click runs cover the subsequent commit. |
| Cancellation and focus | A picker gesture stays in the panel. Escape cancels an uncommitted canvas drag. |

## Scenarios

### S01 — Tile number and enlarged preview at 848 × 620

**Steps** With 210 placed beside the marker, select the original and click 210 again. Delete the original over the canvas and drag the L into its place. Undo twice, redo twice and save.

![Tile number and enlarged preview at 848 × 620](S01.gif)

**Result** Pass. Choosing artwork did not replace a part. The saved marker contained only tile 210 at (0, 0). Delete and move were separate edits.

### S02 — Tile number and enlarged preview at 1160 × 820

**Steps** With 210 placed beside the marker, select the original and click 210 again. Delete the original over the canvas and drag the L into its place. Undo twice, redo twice and save.

![Tile number and enlarged preview at 1160 × 820](S02.gif)

**Result** Pass. Choosing artwork did not replace a part. The saved marker contained only tile 210 at (0, 0). Delete and move were separate edits.

### S03 — Direct replacement at 848 × 620

**Steps** In Edit, choose tile 1 and click the Player marker with Snap on. Undo and redo. Add a second tile below for the group check.

![Direct replacement at 848 × 620](S03.gif)

**Result** Pass. The first click replaced the existing pattern in place. Undo restored the original marker and Redo restored the coin.

### S04 — Direct replacement at 1160 × 820

**Steps** In Edit, choose tile 1 and click the Player marker with Snap on. Undo and redo. Add a second tile below for the group check.

![Direct replacement at 1160 × 820](S04.gif)

**Result** Pass. The first click replaced the existing pattern in place. Undo restored the original marker and Redo restored the coin.

### S05 — Check grid placement at 848 × 620

**Steps** Select Blue gem. Choose tile 1, try to disable Snap, click inside the gem, undo, then click near the sparkle.

![Check grid placement at 848 × 620](S05.gif)

**Result** Partial. The input toggled Grid. Snap stayed enabled. The last click added a tile at (0, −8), preserving both original parts.

### S06 — Check grid placement at 1160 × 820

**Steps** Select Blue gem. Choose tile 1, try to disable Snap, click inside the gem, undo, then click near the sparkle.

![Check grid placement at 1160 × 820](S06.gif)

**Result** Partial. The run left Snap enabled. The saved gem remained unchanged.

### S07 — Check the entry tab at 848 × 620

**Steps** Attempt to return to Blue gem and repeat with Snap off in a disposable project.

![Check the entry tab at 848 × 620](S07.gif)

**Result** Partial. The run landed on a palette assignment dialog. It supplied no Sprites evidence.

### S08 — Check the entry tab at 1160 × 820

**Steps** Attempt to return to Blue gem and repeat with Snap off in a disposable project.

![Check the entry tab at 1160 × 820](S08.gif)

**Result** Partial. The run interacted with Palettes in the temporary copy. The sprite was unchanged.

### S09 — Free placement and repair at 848 × 620

**Steps** Explicitly enter Sprites and select Blue gem. Switch off the magnet and place tile 1 inside the gem. Undo, click the top-left pixel of the sparkle and save.

![Free placement and repair at 848 × 620](S09.gif)

**Result** Pass. A new offset inside the gem added a part. After Undo, the exact click replaced only the sparkle. The saved gem kept tile 188 at (0, 0) and tile 1 at (6, −4).

### S10 — Free placement and repair at 1160 × 820

**Steps** Explicitly enter Sprites and select Blue gem. Switch off the magnet and place tile 1 inside the gem. Undo, click the top-left pixel of the sparkle and save.

![Free placement and repair at 1160 × 820](S10.gif)

**Result** Pass. A new offset inside the gem added a part. After Undo, the exact click replaced only the sparkle. The saved gem kept tile 188 at (0, 0) and tile 1 at (6, −4).

## Code and packages

The [placement preview and click handler](../../../../internal/smsengine/gui/editor/sprites/canvas.go) share [Sprite.Place](../../../../internal/romkit/actor/stamp.go). An exact match keeps its index. A new offset appends a part. [`TestSpriteOverwrite`](../../../../internal/smsengine/gui/editor/sprite_source_test.go) checks drag cancellation, selection membership, both Snap settings, Undo, Redo and reopening the saved pose.

Static trace from [dispatch](../../../../internal/smsengine/gui/editor/workspace.go) and [actor routing](../../../../internal/smsengine/gui/editor/actors.go) to [`tilePictures`](../../../../internal/smsengine/gui/editor/sprites/groups.go). [History](../../../../internal/smsengine/gui/editor/history.go) captures revisions and [Save](../../../../internal/smsengine/gui/editor/assets.go) writes confirmed data. The recordings show outcomes. The arrows below describe calls inferred from source, including host callbacks. [`TestSpriteTilePickerWorkflow`](../../../../internal/smsengine/gui/editor/sprite_workspace_test.go) supplies a supporting automated check.

```mermaid
sequenceDiagram
    User->>Workspace: Tile number and enlarged preview
    Workspace->>Sprites: tilePictures
    alt Cancelled or unavailable
        Sprites-->>Workspace: No project edit
    else View update
        Sprites-->>Workspace: Render current choice
    end
    opt Separate confirmed edit
        Workspace->>Sprites: Click a placement anchor
        Sprites->>ROMKit: Place one tile
        Workspace->>History: Record a changed pose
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
| R01 | Code | Keep tilePictures in sprites and exercise it through TestSpriteTilePickerWorkflow. | sprites | Implemented | Current trace and supporting check above. |
| R02 | Workflow | Label the next tile explicitly and document the multi-step replacement. | Sprites | Implemented | S01–S02. Choosing artwork did not replace a part. The saved marker contained only tile 210 at (0, 0). Delete and move were separate edits. |
| R03 | Workflow | Allow a direct tile repair without deleting or reordering the part. | Sprites | Implemented | S03–S10 and TestSpriteOverwrite. |

## File review

**Reviewer notes**

**Feedback log**

The artist approved direct replacement at matching offsets, dragging to move and preserving partially overlapping parts. The new recordings follow the original M141 checks.

See the [artist comparison](../141-sprite-source-header/workflow.md#artist-comparison) for the original feedback and scope of the retest. No separate per-control endorsement is assumed.
