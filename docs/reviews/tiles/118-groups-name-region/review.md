# M118 · Groups · Name region

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Name a rectangle that includes a drawing and deliberate blank margins. Reopen it and verify its location within the sheet and the position of each cell within the group.

## Starting point

Revision feb2d48f with local changes through Pattern summary. Private Linux X11 sessions under Xvfb with isolated library, settings, gotiles A and gopickuproom B. Reuse the saved 4 × 3 fixture from Set bounds. A starts clean with empty history and no selection. Two rows repeat the same asymmetric pattern with a mirrored middle occurrence. The last column and row are blank stored cells. Pair (ID 1) covers two tiles starting at (1, 1).

## Control

The checklist calls this Name region. In Tiles → Editor, select a whole-tile rectangle, open Groups and click Create group. Enter confirms Group name. Escape cancels.

## Expected behavior

Reject “pair” without changing Pair. Save “badge” as ID 2 at (1, 1), size 3 × 2, including all four blank cells. Local (0, 0) is mirrored, (1, 0) is original and all other cells are blank. Keep the entire sheet, slot count, transforms, group references and palette assignments intact. One Undo removes the new group. Redo restores it.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 try Create group without selection. Drag from the mirrored tile through the blank bottom right. Reject a duplicate, cancel, retry and save after Undo and Redo. S01 denies the first write. Undo, create a different group, try Redo, cancel discard and then discard via Close or replacement with B. Reopen and reselect the rectangle. Compare full manifests and local cell coordinates. GIFs show discrete 800 ms X11 states.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | The full rectangle survives with blank margins. S03–S04 verify cancellation and creation feedback. |
| Undo | Pass | One Undo removes badge and keeps Pair, the selection and the sheet. |
| Redo | Pass | Redo restores badge. After creating crest instead, Redo leaves crest selected. |
| Save | Pass | The denied write preserves the original. Successful saves only append the expected group. |
| Discard changes | Pass | Close and replacement both drop crest. Reopening restores badge at its saved position. |
| Runtime calls | Pass | Desktop frames cover naming and reopening. Temporary checks verify repeated activation and the rendered pixels. |
| Package imports | Pass | Direct package dependencies checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The disabled action leaves the sheet clean. A valid selection shows 3 × 2. Success shows badge in the preview and “Created badge · 3 × 2 tiles.” in the status bar. |
| Repeated work | Two rapid Create group clicks and a 350 ms typing pause left one focused draft without a revision. |
| Undo unit | Enter created one revision. TestSheetSearchAndPaintShareHistory covers shared search and paint ordering. |
| Repeated activation | The rapid-click check added a single badge on Enter. No separate Create group shortcut exists. Both scenarios retry after a duplicate. |
| Cancellation and focus | Escape restores the browser and preserves the selection. “Group creation cancelled.” replaces the error in S03–S04. After cancelling discard, M switches to pixel selection. |

## Scenarios

### S01 — Name overlapping artwork at 1160 × 820

**Steps** Try Create group without a selection. Drag from tile (1, 1) through (3, 2). Hover Create group, submit pair and cancel. Create badge. Undo and redo. Deny Save and retry. Undo and name the region crest. Try Redo, cancel Close, press M and close again. Discard, reopen and select the same rectangle.

![Wide duplicate rejection, retry, denied save and reopen](S01.gif)

**Result** Partial. Frames 11–12 show the duplicate error persisting after Escape. The retry names the full rectangle. The saved and reopened drawing retains its mirrored tile and blank margins.

### S02 — Replace and reopen at 848 × 620

**Steps** Repeat the duplicate and retry sequence. Undo, redo and save directly. Undo and create crest. Try Redo. Open B, cancel, use M and retry. Accept discard and verify input in B. Reopen A and select the same rectangle.

![Compact naming, replacement and reopened preview](S02.gif)

**Result** Partial. Duplicate validation behaves the same at compact size, including the stale error. Reopening identifies the selected rectangle as badge, 3 × 2 tiles.

### S03 — Cancel and retry at 1160 × 820

**Steps** Select the mirrored tile and blank margins. Try pair, press Escape, then create badge. Undo, redo and save.

![Wide cancellation and named confirmation](S03.gif)

**Result** Pass. Escape replaced the duplicate error with “Group creation cancelled.” The same selection produced “Created badge · 3 × 2 tiles.” Only the new group was added to the saved file.

### S04 — Compact feedback at 848 × 620

**Steps** Submit the duplicate on the same rectangle, cancel and retry with badge. Undo, redo and save.

![Compact cancellation and named confirmation](S04.gif)

**Result** Pass. Both messages fit the status bar. All 36 captured manifest snapshots across S03 and S04 matched the original or expected saved bytes.

## Code and packages

```mermaid
sequenceDiagram
    participant T as Tiles
    participant R as ROMKit tile
    participant W as Workspace
    participant G as Group grid
    T->>T: selectedRegion and groupAction
    T->>T: updateSetName on Enter
    T->>R: GroupFrames with region size as frame
    alt Duplicate
        R-->>T: Validation error
        T->>T: Keep draft until corrected or cancelled
    else Valid
        R-->>T: One named rectangle
        T->>R: WithGroups
        R-->>T: Validated project copy
        T->>T: Focus new ID and commitSheetWithStatus
        W->>T: Snapshot for Save
        W->>T: Reopen saved project
        T->>G: Paint selected bounds from sheet pixels
    end
```

[Groups](../../../../internal/smsengine/gui/editor/tiles/groups.go) converts an aligned selection to tile coordinates. [Name input](../../../../internal/smsengine/gui/editor/tiles/sets.go) handles Enter and Escape. [GroupFrames and WithGroups](../../../../internal/romkit/tile/group.go) validate the name and bounds, assign the next ID and preserve other groups. [Commit](../../../../internal/smsengine/gui/editor/tiles/sheet.go) updates the drawing and history. The [workspace](../../../../internal/smsengine/gui/editor/assets.go) saves the project.

The [group browser](../../../../internal/smsengine/gui/editor/tiles/group_browser.go) passes the original rectangle to [Source.Paint](../../../../internal/smsengine/gui/editor/groupgrid/source.go). Local tile (0, 0) maps to sheet tile (1, 1). Each local row advances by the sheet width of four cells. The six source indices are 5, 6, 7, 9, 10 and 11. No crop or new pattern is required.

```mermaid
flowchart LR
    W[smsengine/gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    W --> P[editor/project]
    T --> I[frontend/interaction]
    T --> R[romkit/tile]
    T --> G[editor/groupgrid]
    G --> R
    G --> M[romkit/tilemap]
```

### Supporting checks

All 78 recorded manifest snapshots matched the original or saved bytes at the expected save boundary. The full saved project differed only by the new group. B remained byte-identical.

Nine existing tests passed across Tiles, workspace, group grid, ROMKit tile and tilemap. These cover name validation, history, geometry, preview colors and linked placements. A temporary workspace test verified the rapid-click case above.

A temporary rendering test loaded both saved manifests using ReadProject and Graphics. It rendered each saved group at 24 × 16 pixels through Source.Paint. All 384 pixels per preview matched the expected horizontal mirror, original and four blank cells. The first test harness attempted to decode the embedded artwork as a standalone tile file. Switching to the project reader resolved that fixture error.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep a permanent regression for a saved group with a nonzero origin, a mirrored tile and blank margins. Compare the full local preview after reload. | gui/editor | Implemented | [TestNamedRegionPreviewAfterReopen](../../../../internal/smsengine/gui/editor/sheet_test.go) checks the full project and all 384 pixels after reopening. |
| R02 | Workflow | Replace the stale error after Escape with “Group creation cancelled.” Confirm success with the name and size, for example “Created badge · 3 × 2 tiles.” | gui/editor/tiles | Implemented | [TestGroupNameCreateAndRename](../../../../internal/smsengine/gui/editor/tiles/groups_test.go) and S03–S04 verify both messages. |

## File review

Does the preview make the blank margins clear?

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement.” · Added the save and reopen regression and both status messages. Full editor, Tiles and group grid packages passed.
