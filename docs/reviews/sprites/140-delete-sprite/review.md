# M140 · Delete sprite

[Checklist](../../../milestones/sprites-control-checklist.md#m140) · [Milestone](../../../roadmaps/v1.22.0.md#140-sprite-library) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass after scripted checks and recovery tests.

## Process

Remove an unused pose. Try one used by a frame and one used directly by an entity. Check the reason and recovery.

## Starting point

Base `88311863` with the [Find sprite changes](../140-find-sprite/review.md). Use disposable Pickup Room A and Second Room B, clean history and an isolated library. Player marker starts selected. Gold coin uses tile 1 at (0, 0). Blue gem uses tiles 188 and 189.

## Control

Trash above the project cards.

## Expected behavior

Remove one unused pose per deliberate action. Identify a blocking animation or entity without changing the project. Browsing alone must never dirty a project or write to disk.

## Validation method

The [library workflow](../140-delete-sprite/lifecycle.md) gives the setup, exact saved values, checks and limitations. Each pair below uses the compact window first. The [shared controls](../../../../internal/smsengine/gui/editor/actorview/ui/library.yaml) supply the commands. Compare the [reference workspaces](../../../milestones/108-editor-references.md#visual-review) at both sizes.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | The Entities trash icon uses the shared 36 px action and visible-selection guard. ROMKit rejects references on activation. The compact warning now shows the ID directly and Log keeps the complete event. |
| Use and usability | Pass | An unused duplicate can be deleted. Animation and direct entity dependencies both prevent deletion. The browser stays usable immediately afterward. |
| Undo | Pass | One Undo restores moon with both parts. Neither blocked delete adds history. |
| Redo | Pass | S05 and S06 show that creating a new copy after Undo invalidates Redo. |
| Save | Pass | After Save and reopen the only missing ID is sprite-2. Blocked requests leave references unchanged. |
| Discard changes | Pass | Cancel keeps the pending removal. Discard restores the saved copy. See [replacement and close](../140-delete-sprite/review.md). |
| Runtime calls | Pass | [`TestSpriteFilteredDeletion`](../../../../internal/smsengine/gui/editor/sprite_library_test.go) and the recorded input below. |
| Package imports | Pass | Direct imports checked with `go list` and the [frontend audit](../../../../.agents/skills/verify-frontend/scripts/deps.py). |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The count falls by one on success and stays fixed on dependency warnings. |
| Repeated work | Dependency checks stop at the first blocking frame or entity. |
| Undo unit | A successful removal records one change including its selected survivor. |
| Repeated activation | A fast second click used to remove a neighbor. The guard consumes it. With a filter, prefer the next result, then the previous one. Clear a filter that lost its last result. |
| Cancellation and focus | Cancel in both discard prompts keeps the pending deletion. |

## Scenarios

### S01 — Remove only the unused copy at 848 × 620

**Steps** Try Delete on the renamed Gold coin and Player marker. Find moon and double-click Delete. Undo and redo.

![Remove only the unused copy at 848 × 620](S01.gif)

**Result** Partial. Both references block deletion and Undo restores the copy. The compact warning cuts off both IDs. S13 verifies the correction.

### S02 — Remove only the unused copy at 1160 × 820

**Steps** Try Delete on the renamed Gold coin and Player marker. Find moon and double-click Delete. Undo and redo.

![Remove only the unused copy at 1160 × 820](S02.gif)

**Result** Pass for removal and history. Both references block deletion. S13 and S14 check the final warning separately.

### S03 — Reproduce the double deletion at 848 × 620

**Steps** Before the fix, start with two copies of Blue gem, double-click Delete, then undo once.

![Reproduce the double deletion at 848 × 620](S03.gif)

**Result** Fail before the guard. The count drops from 22 to 20. Undo recovers just one. S01 and S02 verify the fix.

### S04 — Reproduce the double deletion at 1160 × 820

**Steps** Before the fix, start with two copies of Blue gem, double-click Delete, then undo once.

![Reproduce the double deletion at 1160 × 820](S04.gif)

**Result** Fail before the guard. The count drops from 22 to 20. Undo recovers just one. S01 and S02 verify the fix.

### S05 — Branch after Undo at 848 × 620

**Steps** Undo the removal of moon. Copy it instead, try Redo, undo the new copy and delete moon again.

![Branch after Undo at 848 × 620](S05.gif)

**Result** Pass. The new duplicate remains through Redo. Undo removes just that duplicate and the next delete acts on moon.

### S06 — Branch after Undo at 1160 × 820

**Steps** Undo the removal of moon. Copy it instead, try Redo, undo the new copy and delete moon again.

![Branch after Undo at 1160 × 820](S06.gif)

**Result** Pass. The new duplicate remains through Redo. Undo removes just that duplicate and the next delete acts on moon.

### S07 — Replace the project at 848 × 620

**Steps** Delete moon, open B, cancel, repeat and discard. Reopen A and search for moon.

![Replace the project at 848 × 620](S07.gif)

**Result** Pass. Cancel retains the unsaved removal. Discard opens Second Room. Reopening A finds the saved two-part moon.

### S08 — Replace the project at 1160 × 820

**Steps** Delete moon, open B, cancel, repeat and discard. Reopen A and search for moon.

![Replace the project at 1160 × 820](S08.gif)

**Result** Pass. Cancel retains the unsaved removal. Discard opens Second Room. Reopening A finds the saved two-part moon.

### S09 — Close and reopen at 848 × 620

**Steps** Delete moon. Request close, cancel, then request close and confirm discard. Start A and search again.

![Close and reopen at 848 × 620](S09.gif)

**Result** Pass. Cancel preserves the dirty deletion. The process exits on confirmation and moon returns after reopening.

### S10 — Close and reopen at 1160 × 820

**Steps** Delete moon. Request close, cancel, then request close and confirm discard. Start A and search again.

![Close and reopen at 1160 × 820](S10.gif)

**Result** Pass. Cancel preserves the dirty deletion. The process exits on confirmation and moon returns after reopening.

### S11 — Persist the deletion at 848 × 620

**Steps** Remove moon, save and restart A. Search again.

![Persist the deletion at 848 × 620](S11.gif)

**Result** Pass. The saved library has 21 poses. The search has no matching card. All other IDs, parts and references survive.

### S12 — Persist the deletion at 1160 × 820

**Steps** Remove moon, save and restart A. Search again.

![Persist the deletion at 1160 × 820](S12.gif)

**Result** Pass. The saved library has 21 poses. The search has no matching card. All other IDs, parts and references survive.

### S13 — Read the blocking IDs after the footer fix at 848 × 620

**Steps** On the saved coin try a blank name, cancel, then attempt to remove the coin and Player marker. Find moon and double-click Delete.

![Read the blocking IDs after the footer fix at 848 × 620](S13.gif)

**Result** Pass. The footer explains how to cancel a blank draft and names animation coin-spin and entity default-player on the blocked requests. Only moon disappears.

### S14 — Read the blocking IDs after the footer fix at 1160 × 820

**Steps** On the saved coin try a blank name, cancel, then attempt to remove the coin and Player marker. Find moon and double-click Delete.

![Read the blocking IDs after the footer fix at 1160 × 820](S14.gif)

**Result** Pass. The footer explains how to cancel a blank draft and names animation coin-spin and entity default-player on the blocked requests. Only moon disappears.

## Code and packages

[Input](../../../../internal/smsengine/gui/editor/actors.go) routes to the [browser](../../../../internal/smsengine/gui/editor/actor_browser.go). [RemoveSprite](../../../../internal/romkit/actor/library.go) guards frames and entities. The browser uses its pre-delete matches to find the next card. The [sprite tool](../../../../internal/smsengine/gui/editor/sprites/editor.go) changes the revision for successful edits. [History](../../../../internal/smsengine/gui/editor/history.go) restores selection and parts. [Project save](../../../../internal/smsengine/gui/editor/assets.go) marks changes saved only after a successful write.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant B as Browser
    participant S as Sprites
    participant H as History
    participant P as Project
    W->>B: Delete a visible card
    B->>S: EditLibrary
    S->>S: RemoveSprite checks frames and entities before removal
    alt Referenced
        S-->>W: Warn with dependency ID
    else Removed
        B->>B: Reveal a surviving match
    end
    opt Revision changed
        S-->>W: Changed
        W->>H: Finish one edit
        W->>P: SaveConfig on explicit Save
        P-->>W: Mark saved or retain dirty edits
    end
```

Selected direct package imports.

```mermaid
flowchart LR
    W["gui/editor"] --> A["editor/actorview"]
    W --> U["frontend/ui"]
    A --> U
    W --> S["editor/sprites"]
    S --> A
    S --> R["romkit/actor"]
    W --> H["smsengine/history"]
    H --> R
    W --> P["editor/project"]
    P --> R
    W --> I["frontend/interaction"]
    U --> I
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Preserve adjacent filtered matches and prevent a double deletion. | Editor | Implemented | [Regression check](../../../../internal/smsengine/gui/editor/sprite_library_test.go) and [browser](../../../../internal/smsengine/gui/editor/actor_browser.go). |
| R02 | Workflow | Name the blocking dependency in the compact footer and verify a valid deletion immediately afterward. | Sprites | Implemented | [Compact](S01.gif) and [wide](S02.gif) checks. See also [final compact warning](S13.gif). |

## File review

**Reviewer notes**

**Feedback log**

Scripted checks under Linux Xvfb. No unaided artist session or physical desktop trial. See the linked workflow for the recovery checks and comparison of saved files.
