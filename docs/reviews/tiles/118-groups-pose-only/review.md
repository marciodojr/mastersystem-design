# M118 · Groups · Pose only

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Hide a drawing from the Map brush picker, restore it and save the intended visibility without changing the artwork or existing room layers.

## Starting point

Revision feb2d48f plus local Tiles changes through Set bounds. Linux X11 under Xvfb with isolated settings and library. Disposable gotiles A starts clean with empty history and no selection. A 3 × 2 sheet repeats asymmetric art with a flipped middle column. Step and Idle occupy adjacent bottom cells. Both start visible. B is a separate gopickuproom copy.

## Control

Tiles → Editor → Groups → Pose only. Click with a named group selected. Show in Map reverses the change. No separate keyboard shortcut or draft.

## Expected behavior

Disable without a group. Commit only Step’s poseOnly flag immediately. Confirm visibility by name. Keep Step available in Tiles and Whole set in Map. Undo and Redo each change one flag. Save and reopen preserve the choice. Discard drops subsequent changes.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 try the disabled button, select Step, hover, hide, show, undo and redo. Save hidden after Undo, retrying a denied write in S01. Branch by hiding Idle and try Redo. Cancel discard, then discard through Close or project replacement respectively. Reopen and select Step. Compare all saved data. Check picker results, quick repeats and history separately in focused tests. GIFs show discrete X11 states at 800 ms intervals.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Both sizes show Step · Pose and Show in Map after hiding. S03–S04 verify the selection guidance. |
| Undo | Pass | Undo after Show restores the Pose suffix and reverse action. |
| Redo | Pass | Redo restores visibility. After Undo and a different edit to Idle, Redo leaves Idle hidden. |
| Save | Pass | S01 denied write leaves A untouched. Both successful saves differ only by Step’s poseOnly flag. |
| Discard changes | Pass | Close and replacement abandon the later change to Idle while retaining Step’s saved flag. |
| Runtime calls | Pass | Desktop evidence covers Tiles. Workspace tests exercise actual picker updates and room data. |
| Package imports | Pass | Direct edges below verified with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The preview adds “· Pose”, the button becomes Show in Map and the status names Step. The disabled tooltip now asks for a named group. |
| Repeated work | The disabled click leaves A clean. The click path calls WithGroups once per toggle. The temporary test observed three revisions after three clicks and a 350 ms pause. |
| Undo unit | One click per history step. TestSheetSearchAndPaintShareHistory covers the shared history in both orders. |
| Repeated activation | Three consecutive clicks hide, restore and hide. The final flag survives the pause. No separate shortcut is bound. |
| Cancellation and focus | The toggle commits immediately. Undo reverses it. After cancelling discard, M changes the selection tool in A. |

## Scenarios

### S01 — Hide Step and close at 1160 × 820

**Steps** Try the disabled button. Select the bottom middle tile. Hover, hide, pause and restore Step. Undo, redo and undo. Deny Save and retry. Select the bottom right tile, hide Idle and try Redo. Cancel Close, use M, close again and discard. Reopen A and select Step.

![Wide visibility changes, failed save, retry and close](S01.gif)

**Result** Pass. The hidden Step remains selectable. Save succeeds after restoring permissions. Reopening shows Step · Pose and Show in Map.

### S02 — Hide Step and replace the project at 848 × 620

**Steps** Repeat the visibility and history sequence, save directly and hide Idle. Try Redo. Open B, cancel discard and use M. Open B again and accept discard. Check B accepts input, then reopen A and select Step.

![Compact visibility changes and project replacement](S02.gif)

**Result** Pass. B opens with its own artwork. Step reopens hidden in A. Idle stays visible in the saved project.

### S03 — Disabled hint at 1160 × 820

**Steps** Open Groups with no selection and try Pose only. Select Step, hover again, hide it and restore it.

![Wide disabled and enabled Pose only hints](S03.gif)

**Result** Pass. The disabled button asks for a named group and leaves the project clean. Selecting Step restores the enabled hint. The status names Step when hiding it.

### S04 — Disabled hint at 848 × 620

**Steps** Try Pose only with no group selected, select the mirrored Step cell, hover and toggle visibility twice.

![Compact selection guidance and named status](S04.gif)

**Result** Pass. The full selection hint fits the compact window. Step remains selectable with its Pose suffix. Show in Map restores it.

## Code and packages

```mermaid
sequenceDiagram
    participant T as Tiles
    participant P as ROMKit tile
    participant W as Workspace
    participant M as Map
    T->>T: groupPanel resolves focused ID and bounds
    T->>P: WithGroups with one PoseOnly flag toggled
    P-->>T: Validated project copy
    T->>T: commitSheetWithStatus
    T->>W: Publish tile edit
    W->>M: TilesChanged
    M->>M: SyncPicker and syncGroups
    M->>M: Keep Whole set and exclude hidden groups
    opt Active brush no longer available
        M->>M: clearBrush
    end
```

[Group selection and visibility](../../../../internal/smsengine/gui/editor/tiles/groups.go) prefer the focused group ID when bounds match, then fall back to the first group matching the exact tile rectangle. [WithGroups](../../../../internal/romkit/tile/group.go) validates the list on a project copy. [Tiles](../../../../internal/smsengine/gui/editor/tiles/group_browser.go) retains hidden thumbnails. [Map refresh](../../../../internal/smsengine/gui/editor/maps/tiles.go) rebuilds [brush choices](../../../../internal/smsengine/gui/editor/maps/groups.go) by set and group ID. Visibility affects named brushes. It leaves existing placements and the whole matrix intact.

```mermaid
flowchart LR
    W[smsengine/gui/editor] --> T[editor/tiles]
    W --> M[editor/maps]
    W --> H[smsengine/history]
    T --> P[romkit/tile]
    M --> P
    M --> A[romkit/projectassets]
    T --> G[editor/groupgrid]
    M --> G
```

### Supporting checks

Across 64 captured states, A matched its original bytes before Save and the saved bytes afterward. The full saved project matched the original with only Step’s poseOnly set to true. B remained byte-identical.

[TestShowInMapHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) passed with a room present. Both toggle directions, Undo and Redo preserved the complete expected tile project, room layers and Whole set availability. [TestMapGroupChoices](../../../../internal/smsengine/gui/editor/maps/groups_test.go), TestGroupBrowserControls and TestSheetSearchAndPaintShareHistory also passed.

A temporary workspace test selected Run 2 as the active Map brush before toggling it in Tiles. After three quick clicks the brush was empty and the room layers were unchanged. Undo and Redo restored the expected flags. The earlier [wide](../118-groups-show-in-map/S03.gif) and [compact](../118-groups-show-in-map/S04.gif) recordings show the reverse action in a room. The new recordings focus on Tiles.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Extend TestShowInMapHistory to select the group as the active brush before hiding it. Assert the brush clears before selecting any replacement and the room layers stay identical. | gui/editor | Implemented | [TestShowInMapHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) passed with the active brush and layer assertions before picking Whole set. |
| R02 | Workflow | When disabled, explain “Select a named group to hide it from Map.” Keep the current enabled tooltip and named confirmation. | gui/editor/tiles | Implemented | [Selection hint](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) verified in S03–S04. |

## File review

Does the Pose suffix and Show in Map action make the saved state clear?

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement” · Added active brush coverage and disabled selection guidance. Verified both recommendations.
