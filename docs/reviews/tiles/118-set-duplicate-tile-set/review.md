# M118 · Set · Duplicate tile set (`duplicate`)

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Create an editable variation of a drawing without altering the original, then save it and discard a later change.

## Starting point

Revision feb2d48f with local changes through Rename tile set. Private Xvfb, settings and library. Copy gotiles into A and gopickuproom into A/B. A starts clean in Tiles with empty history, no selection and Default Tile Set, ID 1. Use a 3 × 2 sheet with rows [pattern, blank, horizontal flip] and [90° rotation, blank, pattern]. Step and Idle occupy the last two bottom cells. Keep the original manifest bytes.

## Control

Tiles → Editor → Project tile sets → Duplicate tile set. The fifth button opens a proposed copy name for the active set. Ctrl+A replaces the draft, Enter submits it and Escape cancels.

## Expected behavior

Duplicate a collection and edit the copy.

A unique name creates and selects one independent copy. Check fresh identities, palette references, pixels, transforms and groups. Painting one blank should leave the source and the other blank intact. Undo painting and duplication separately. Reject invalid names without creating a set.

## Validation method

Record paced X11 frames and compare manifests. S01 at 1160 × 820 checks hover, blank rejection and cancellation, default copy, Undo and Redo, painting, denied Save and retry. Branch after Undo and discard via Close. S02 at 848 × 620 uses a padded custom name, normal Save and discard by opening B. Check each reopened copy and use a workspace test for conflicts and repeated input.

S03 and S04 isolate copying from history navigation. Accept the default, paint the top middle blank immediately, save, reopen, select the copy and verify all six cells against the source.

S05 and S06 repeat blank rejection and cancellation, then correct a blank draft with a padded name. Undo and redo duplication before painting. Confirm the copy is selected and compare the saved project against an independently constructed result.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S05 and S06 show cancellation, valid correction and the trimmed name. |
| Undo | Pass | The second-set regression restores source 2 from copy 3. Stroke Undo retains the copy. |
| Redo | Pass | S05 and S06 select the duplicate again and the next stroke changes only that drawing. |
| Save | Pass | The denied write preserved the file. Retry and normal saves persisted exactly the drawing actually edited. |
| Discard changes | Pass | Cancel and confirm via Close in S01 and Open in S02. Reopening retained the saved state. |
| Runtime calls | Pass | The workspace probe checked revision count, active IDs and complete project snapshots. |
| Package imports | Pass | Compared direct imports with go list for editor and editor/tiles. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The pencil-adjacent copy icon opens a focused field with “Default Tile Set Copy”. Enter selects the new card and opens a tab. |
| Repeated work | Typing elm and pausing leaves one card. The name field edits a draft. Only confirmation calls DuplicateSet. The probe counted one revision for a successful copy. |
| Undo unit | Undo removes the copy or the later stroke separately. A new stroke clears Redo. TestSheetSearchAndPaintShareHistory covers search and drawing in both orders. TestDuplicateTileSetHistory checks the active set after each history action. |
| Repeated activation | Two clicks and two Enter events in the probe produced one accepted copy. Another deliberate invocation produced another set. The field replaces the button row while open. No dedicated duplicate shortcut was found. |
| Cancellation and focus | Escape drops the draft and preserved Redo in the probe. S05 and S06 replace the previous error with cancellation feedback. Deactivate blurs the field and Activate refocuses the preserved draft by source inspection. |

## Scenarios

### S01 — Duplicate, undo, redo and draw at 1160 × 820

**Steps** Hover Duplicate, click, select all, clear and submit. Press Escape. Reopen and accept the default. Undo and redo duplication. Paint the top middle blank, undo and redo painting. Deny directory writes for Save, restore access and retry. Undo the stroke, branch with another pixel and try Redo. Cancel Close, press M, then close with discard and reopen A.

![Default copy, history, painting, Save retry and close](S01.gif)

**Result** Fail. The blank warning persists after cancellation. Redo returns the copy card but the original stays selected. The saved pixel at (4, 4) within the blank belongs to set 1. Set 2 stayed blank there. Failed Save left the file intact. Retry and discard preserved the saved change to set 1.

### S02 — Name the copy and switch projects at 848 × 620

**Steps** Repeat rejection and cancellation. Enter elm with two spaces on each side. Undo and redo duplication. Paint, undo, redo and save. Branch after Undo. Open B, cancel discard and press M. Retry, discard and inspect B. Reopen A and select the copy.

![Custom name, original selected after Redo and project replacement](S02.gif)

**Result** Fail. The error persists during the new draft. The card and file use elm but the success message includes extra spaces. The same pixel lands in set 1 after Redo. The later branch was discarded and B remained unchanged.

### S03 — Paint immediately at 1160 × 820

**Steps** Accept the proposed name. Without invoking history, paint the top middle blank, save, reopen A and select the second card. Open Duplicate again and cancel.

![Independent painting on the new copy at the wide size](S03.gif)

**Result** Pass. Only the copy gained a pixel at (4, 2) in its top middle cell. Its other blank and the complete original stayed intact.

### S04 — Paint immediately at 848 × 620

**Steps** Repeat S03 in the compact layout and inspect both saved sheets.

![Independent painting on the new copy at the compact size](S04.gif)

**Result** Pass. Only the copy gained a pixel at (4, 3) in its top middle cell. The original, transformed cells, group positions and palette references were preserved.

### S05 — Draw after Redo at 1160 × 820

**Steps** Reject a blank name, cancel and reopen. Reject another blank and correct it to elm with surrounding spaces. Confirm, undo and redo duplication. Paint the upper middle blank and undo and redo the stroke. Save, reopen, select elm and inspect its next Duplicate draft.

![Correct the name and paint after duplication history at 1160 × 820](S05.gif)

**Result** Pass. Escape reports cancellation. Correction shows “Name available” and confirmation reports elm without padding. Undo selects the original and Redo selects elm. The saved copy alone gained one pixel at (4, 2) inside the target cell. All other cells, groups, transforms, palettes and the complete original matched the expected project.

### S06 — Draw after Redo at 848 × 620

**Steps** Reject a blank name, cancel and reopen. Reject another blank and correct it to elm with surrounding spaces. Confirm, undo and redo duplication. Paint the upper middle blank and undo and redo the stroke. Save, reopen, select elm and inspect its next Duplicate draft.

![Correct the name and paint after duplication history at 848 × 620](S06.gif)

**Result** Pass. Escape reports cancellation. Correction shows “Name available” and confirmation reports elm without padding. Undo selects the original and Redo selects elm. The saved copy alone gained one pixel at (4, 3) inside the target cell. All other cells, groups, transforms, palettes and the complete original matched the expected project.

## Code and packages

[Sheet list](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go) dispatches to [setAction](../../../../internal/smsengine/gui/editor/tiles/browser.go). [updateSetName](../../../../internal/smsengine/gui/editor/tiles/sets.go) submits the source ID and draft. [DuplicateSet](../../../../internal/romkit/tile/catalog.go) uses [CopySetWithSheet](../../../../internal/romkit/tile/library.go), validates the name and gives copied patterns fresh IDs. The storage fallback for capacity pressure was outside this fixture.

[Workspace history](../../../../internal/smsengine/gui/editor/history.go) records the active sheet ID and whether the Duplicate draft was open in the [checkpoint](../../../../internal/smsengine/history/checkpoint.go). When either side identifies duplication, [PrepareSheetRestore](../../../../internal/smsengine/gui/editor/tiles/history.go) selects the target drawing by ID after pruning tabs. Other operations keep the existing [reloadSheet](../../../../internal/smsengine/gui/editor/tiles/sheet.go) behavior. [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go) receives the current sheet ID. The sequence traces source calls. The active IDs and saved pixels were measured separately.

```mermaid
sequenceDiagram
    participant B as Browser
    participant T as Tiles editor
    participant P as Tile project
    participant W as Workspace
    B->>T: setAction(duplicate)
    T->>T: Focus proposed name and retain source ID
    alt Escape
        T->>T: Drop draft and acknowledge cancellation
    else Enter
        W->>T: Capture source ID and duplication flag
        T->>P: DuplicateSet(source, draft)
        P->>P: CopySetWithSheet and validate name
        alt Invalid
            P-->>T: Report error and retain draft
            T->>P: ValidateSetName on correction
        else Accepted
            P->>P: Append set and remap sheet IDs
            T->>T: chooseSet(copy) and markDirty
            T-->>W: Publish edit and capture copy ID
            opt Undo then Redo
                W->>T: Restore project without copy
                T->>T: Select source by ID
                W->>T: Restore project with copy
                T->>T: Select copy by ID
            end
            T->>P: PaintSheet(active ID, pixels)
            alt Save
                W->>T: Snapshot current project
                W->>W: Write or report failure
            else Discard
                W->>W: Close or replace without saving
            end
        end
    end
```

```mermaid
flowchart LR
    W[smsengine/gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> P[romkit/tile]
    T --> I[frontend/interaction]
    T --> U[frontend/ui]
```

### Supporting checks

- [TestDuplicateTileSetHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) verifies source 2 → copy 3 → Undo 2 → Redo 3 at both sizes without allocating a hardware slot. It checks blank and conflicting names, cancellation with Redo available, a single changed pixel and stroke Undo. TestNewTileSetHistory also passed.

- Before the fix, a temporary workspace probe at both sizes duplicated set 2 with a named group. A padded case-insensitive conflict was rejected. Correcting it to Fox left the warning visible until submission. The new active ID was 3. [Workspace history](../../../../internal/smsengine/gui/editor/history.go) restored exact project data but selected ID 1 after both Undo and Redo.
- [Dock activation](../../../../internal/smsengine/gui/editor/tiles/set_actions_test.go), [draft handling](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go), [search history](../../../../internal/smsengine/gui/editor/sheet_test.go), [fresh IDs](../../../../internal/romkit/tile/catalog_test.go), [group duplication](../../../../internal/romkit/tile/group_test.go), [Save and replacement](../../../../internal/smsengine/gui/editor/project_history_test.go) and [Close](../../../../internal/smsengine/gui/editor/import_discard_test.go) tests passed.
- Compared every captured manifest with the initial or saved bytes and reconstructed the complete expected saved project for each observed target. IDs 1 and 2 stayed with the original, 3 and 4 belong to the copy, and 5 isolates the painted blank. Both sheets retained Step, Idle and their transforms. The only changed project section was tiles. The private library stayed empty.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Restore the source on Undo and the duplicate on Redo. Retain the active set ID independently of the tile slot for this operation. Add a second-set regression that paints after Redo and compares both sheets. | editor/tiles and smsengine/history | Implemented | [History restore](../../../../internal/smsengine/gui/editor/history.go), TestDuplicateTileSetHistory and S05–S06 verify the active ID and painted pixels. |
| R02 | Workflow | Reuse Rename’s validation feedback for Duplicate. Clear stale errors on correction or Escape, keep invalid corrections flagged and report the stored name. | editor/tiles | Implemented | [Duplicate feedback](../../../../internal/smsengine/gui/editor/tiles/sets.go) verified by S05–S06 and the conflict regression. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · “implement” approved R01 and R02. Both implemented and verified.
