# M140 · Create sprite

[Checklist](../../../milestones/sprites-control-checklist.md#m140) · [Milestone](../../../roadmaps/v1.22.0.md#140-sprite-library) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass after scripted checks and recovery tests.

## Process

Start empty and with a selected pattern. Identify the initial 8 × 8 part before adding another.

## Starting point

Base `88311863` with the [Find sprite changes](../140-find-sprite/review.md). Use disposable Pickup Room A and Second Room B, clean history and an isolated library. Player marker starts selected. Gold coin uses tile 1 at (0, 0). Blue gem uses tiles 188 and 189.

## Control

Plus in the project browser. Choose Tiles or Groups first.

## Expected behavior

Start a new pose with the chosen pattern or group in one step. An unavailable source must leave the library intact. Browsing alone must never dirty a project or write to disk.

## Validation method

The [library workflow](../140-delete-sprite/lifecycle.md) gives the setup, exact saved values, checks and limitations. Each pair below uses the compact window first. The [shared controls](../../../../internal/smsengine/gui/editor/actorview/ui/library.yaml) supply the commands. Compare the [reference workspaces](../../../milestones/108-editor-references.md#visual-review) at both sizes.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | The shared Entities New icon uses a 36 px square and 4 px gap. Unlike an empty entity definition, a pose needs a drawable source. The disabled hint explains a missing group. |
| Use and usability | Pass | Blank starts with a transparent tile 0. Choosing the orange tile in A starts with one visible tile 1 at the origin. |
| Undo | Pass | One Undo removes the sole newly created pose, even after two rapid clicks. |
| Redo | Pass | Redo restores the same ID with one part at the origin. |
| Save | Pass | Blank saves tile 0. The two-part pose in A saves both tile 1 offsets after retry. |
| Discard changes | Pass | The created source remains after discarding deletion of its copy. See [replacement and close](../140-delete-sprite/review.md). |
| Runtime calls | Pass | [`TestSpriteLibraryDoubleClick`](../../../../internal/smsengine/gui/editor/sprite_library_test.go) and the recorded input below. |
| Package imports | Pass | Direct imports checked with `go list` and the [frontend audit](../../../../.agents/skills/verify-frontend/scripts/deps.py). |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The blank project shows one part even for transparent tile 0. Tile 1 shows an orange thumbnail. |
| Repeated work | The source is resolved before appending an entry. |
| Undo unit | Creation and the next stamp are separate edits. |
| Repeated activation | Two fast clicks create one pose. A later canvas click adds exactly one part. No group selected in Groups mode leaves the library unchanged. |
| Cancellation and focus | Undo removes a committed pose. An unavailable source cannot start one. |

## Scenarios

### S01 — Start without a sprite at 848 × 620

**Steps** Open an empty folder. Double-click Create, undo, redo and save. Delete the only card and undo.

![Start without a sprite at 848 × 620](S01.gif)

**Result** Pass. Blank goes from zero to one pose. The saved sprite-1 has a single tile 0 at (0, 0). The checkerboard is transparent. Undo restores the last deleted pose.

### S02 — Start without a sprite at 1160 × 820

**Steps** Open an empty folder. Double-click Create, undo, redo and save. Delete the only card and undo.

![Start without a sprite at 1160 × 820](S02.gif)

**Result** Pass. Blank goes from zero to one pose. The saved sprite-1 has a single tile 0 at (0, 0). The checkerboard is transparent. Undo restores the last deleted pose.

### S03 — Choose the starting pattern at 848 × 620

**Steps** In A try Create with no group selected. Switch to Tiles, choose tile 1, double-click Create, undo, redo and enter Edit. Hover the first part and add one next to it.

![Choose the starting pattern at 848 × 620](S03.gif)

**Result** Pass. The disabled attempt leaves 20 cards. One new card appears at the end. The readout shows (0, 0) before the second part extends it to 16 × 8.

### S04 — Choose the starting pattern at 1160 × 820

**Steps** In A try Create with no group selected. Switch to Tiles, choose tile 1, double-click Create, undo, redo and enter Edit. Hover the first part and add one next to it.

![Choose the starting pattern at 1160 × 820](S04.gif)

**Result** Pass. The disabled attempt leaves 20 cards. One new card appears at the end. The readout shows (0, 0) before the second part extends it to 16 × 8.

## Code and packages

[Input](../../../../internal/smsengine/gui/editor/actors.go) routes to the [browser](../../../../internal/smsengine/gui/editor/actor_browser.go). The source resolves before Changed. A rejected group returns early. The [sprite tool](../../../../internal/smsengine/gui/editor/sprites/editor.go) changes the revision for successful edits. [History](../../../../internal/smsengine/gui/editor/history.go) restores selection and parts. [Project save](../../../../internal/smsengine/gui/editor/assets.go) marks changes saved only after a successful write.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant B as Browser
    participant S as Sprites
    participant H as History
    participant P as Project
    W->>B: Create with a valid source
    B->>S: EditLibrary
    S->>S: Allocate ID and seed tile or resolved group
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
| R01 | Code | Guard a second activation and check the initial part against the chosen tile. | Editor | Implemented | [Regression check](../../../../internal/smsengine/gui/editor/sprite_library_test.go) and [browser](../../../../internal/smsengine/gui/editor/actor_browser.go). |
| R02 | Workflow | Reveal the new pose and show its starting part before stamping another. | Sprites | Implemented | [Compact](S01.gif) and [wide](S02.gif) checks. |

## File review

**Reviewer notes**

**Feedback log**

Scripted checks under Linux Xvfb. No unaided artist session or physical desktop trial. See the linked workflow for the recovery checks and comparison of saved files.
