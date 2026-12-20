# M118 · Groups · Show in Map

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Make an animation pose available as a Map brush while preserving its artwork and identity.

## Starting point

Revision feb2d48f with local sheet editor and Cancel bounds changes. Isolated X11 under Xvfb with private settings, library and disposable gotiles A and gopickuproom B. A opens clean with empty history and no selection. Its 3 × 2 sheet has one pose-only group Gem, ID 1, covering the mirrored tile at (1, 1).

## Control

Tiles → Editor → Groups → Show in Map (visible). Select exactly Gem and click the visibility button. Without a matching selection the control is disabled. The reverse action is Pose only.

## Expected behavior

One click makes Gem available alongside Whole set in Map. Preserve ID, name, bounds, pixels, sheet, map and palette data. Undo restores pose-only status and Redo restores visibility. Save should omit only the true poseOnly flag. Discard should restore saved visibility.

## Validation method

S01 at 1160 × 820 uses denied Save, retry and Close. S02 at 848 × 620 uses project replacement. Hover before and after selection, click, undo, redo, save and inspect Map. Return to Tiles, undo, redo, undo and cancel discard before accepting it. Reopen and inspect both workspaces. Compare each captured manifest against original bytes or the expected saved project. Discrete X11 frames paced at 800 ms with pointer rings.

S03 (wide) and S04 (compact) create a disposable map first, compare the picker before and after showing Gem, and verify that the visible group can be selected without placing it.

S05 (wide) and S06 (compact) repeat Show, Pose only and Show before Undo and Redo. Check the selected name and visibility in both status messages.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | The exact selection exposes Show in Map. S03–S04 compare the brush picker with a map present. |
| Undo | Pass | S01–S02 restore the pose flag in one step. |
| Redo | Pass | S01–S02 restore visibility. A temporary dispatch test also checks branching. |
| Save | Pass | S01 denied write and retry. Both sizes reopen on the same Gem with Pose only available. |
| Discard changes | Pass | S01 close and S02 replacement restore saved visibility. B remains untouched. |
| Runtime calls | Pass | Desktop tests and temporary dispatch checks below. |
| Package imports | Pass | Direct edges verified with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Gem loses its Pose suffix. The button switches to Pose only. S05–S06 show the group name and new visibility instead of the original “Sheet updated.” |
| Repeated work | Hover does not edit the project. A held click produced one revision in the temporary test. |
| Undo unit | Each visibility toggle adds one step. A new toggle after Undo clears Redo. |
| Repeated activation | The action reverses immediately. A second distinct click intentionally toggles back. No dedicated shortcut. |
| Cancellation and focus | This commits on click without a draft. Undo reverses it. Cancelling discard leaves the current project editable. |

## Scenarios

### S01 — Save and close at 1160 × 820

**Steps** Hover without a selection, select Gem and click Show in Map. Undo and redo. Deny a write and retry after restoring permissions. Inspect Map, return to Tiles and undo, redo and undo again. Cancel Close, then discard and reopen.

![Wide visibility change, save retry and close](S01.gif)

**Result** Pass for persistence. The failed save preserved the original. The retry removed only poseOnly. Reopened Gem offered Pose only. Map offered Create map because A had no room. S03 covers the picker.

### S02 — Save and replace at 848 × 620

**Steps** Repeat at compact width with a successful save. Undo after returning to Tiles. Cancel opening B, then accept discard, inspect B and reopen A.

![Compact visibility change and project replacement](S02.gif)

**Result** Pass for persistence. A reopened with visible Gem and B was unchanged. Across S01–S02 all 66 captured file snapshots matched the expected save state. S04 covers the compact picker.

### S03 — Compare the Map picker at 1160 × 820

**Steps** Create and save a disposable room. Hover Whole set, return to Tiles, show Gem and save. Open Map and hover and select Gem.

![Wide Map gains a named Gem brush alongside Whole set](S03.gif)

**Result** Pass. Gem appeared as the second thumbnail. Hover identified Gem and its tile set. The brush preview showed the mirrored 1 × 1 artwork. The saved room stayed identical.

### S04 — Select the brush at 848 × 620

**Steps** Repeat S03, then hover Whole set after selecting Gem to check that hover preserves the brush.

![Compact picker and Gem preview](S04.gif)

**Result** Pass. The compact picker retained both choices and the brush remained Gem. All 38 snapshots across the two map runs matched the expected save states. Only the pose flag changed after the room baseline.

### S05 — Named visibility feedback at 1160 × 820

**Steps** Select the mirrored Gem pose. Click Show in Map, Pose only and Show in Map again. Undo and redo without saving.

![Named Gem visibility messages at 1160 × 820](S05.gif)

**Result** Pass. “Gem is available in Map.” and “Gem is hidden from Map.” both fit. Undo restored the Pose label and Redo removed it. The manifest remained unchanged.

### S06 — Named visibility feedback at 848 × 620

**Steps** Select the mirrored Gem pose. Click Show in Map, Pose only and Show in Map again. Undo and redo without saving.

![Named Gem visibility messages at 848 × 620](S06.gif)

**Result** Pass. “Gem is available in Map.” and “Gem is hidden from Map.” both fit. Undo restored the Pose label and Redo removed it. The manifest remained unchanged.

## Code and packages

The [Tiles panel](../../../../internal/smsengine/gui/editor/tiles/groups.go) matches the exact selection to a group, preferring the focused ID. The visible action toggles PoseOnly on a cloned list. [WithGroups](../../../../internal/romkit/tile/group.go) validates the result before [commitSheet](../../../../internal/smsengine/gui/editor/tiles/sheet.go) marks the change. The [workspace](../../../../internal/smsengine/gui/editor/assets.go) registers a callback and owns Save. [History](../../../../internal/smsengine/gui/editor/history.go) restores snapshots. [TilesChanged](../../../../internal/smsengine/gui/editor/maps/tiles.go) refreshes the [picker](../../../../internal/smsengine/gui/editor/maps/room.go). [groupChoices](../../../../internal/smsengine/gui/editor/maps/groups.go) includes Whole set regardless of named group visibility.

The sequence follows the code. Recordings verify the UI and files. The direct imports below were checked with go list. The callback does not require Tiles to import Map.

```mermaid
sequenceDiagram
    participant A as Artist
    participant T as Tiles
    participant R as ROMKit tile
    participant W as Workspace
    participant M as Map
    W->>T: Register Map.TilesChanged
    A->>T: Show in Map
    alt No matching group
        T-->>A: Disabled
    else Selected pose
        T->>R: WithGroups on copied list
        alt Invalid groups
            R-->>T: Reject
            T-->>A: Report error
        else Valid
            R-->>T: Updated project
            T->>T: Commit one revision
            T-->>M: Registered change callback
            M->>M: SyncPicker and filter pose-only entries
            A->>W: Undo or Redo
            W->>T: Restore tile state
            A->>W: Save or discard unsaved change
        end
    end
```

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> M[editor/maps]
    W --> H[smsengine/history]
    T --> H
    T --> R[romkit/tile]
    M --> R
    T --> P[romkit/projectassets]
    M --> P
    W --> P
    M --> G[editor/groupgrid]
    T --> G
```

### Supporting checks

A temporary workspace test used openGroupSelection and real dispatch. Pose only followed by Show in Map produced two revisions. A held press across 350 ms gave one visibility change. Undo, Redo, Undo and a new activation cleared the old branch and matched complete expected projects. [TestMapGroupChoices](../../../../internal/smsengine/gui/editor/maps/groups_test.go) and TestSheetSearchAndPaintShareHistory also passed.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep a workspace regression that checks the picker after Show in Map, Undo and Redo, including the group ID, unchanged artwork and Whole set. | gui/editor | Implemented | [TestShowInMapHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) verifies the picker, complete tile project, map layers and status through both toggles and history. |
| R02 | Workflow | Replace “Sheet updated.” with “Gem is available in Map.” using the selected name. Use “Gem is hidden from Map.” for the reverse action. | gui/editor/tiles | Implemented | [Group visibility handler](../../../../internal/smsengine/gui/editor/tiles/groups.go) verified at both sizes in S05–S06. |

## File review

The named status confirms the result while the button offers the reverse action.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement the suggestions” · Added the workspace regression and both named confirmations. Verified in S05–S06.
