# M140 · Sprite name field

[Checklist](../../../milestones/sprites-control-checklist.md#m140) · [Milestone](../../../roadmaps/v1.22.0.md#140-sprite-library) · [Desktop setup](../139-sprites-tab/review.md#fixtures-and-checks)

**Review status** Pass after scripted checks and recovery tests.

## Process

Select, paste, edit, cancel, reject blank and confirm a long name. Check references by ID, not caption.

## Starting point

Base `88311863` with the [Find sprite changes](../140-find-sprite/review.md). Use disposable Pickup Room A and Second Room B, clean history and an isolated library. Player marker starts selected. Gold coin uses tile 1 at (0, 0). Blue gem uses tiles 188 and 189.

## Control

Inline sprite name over the canvas. Replace text, paste, press Enter or Esc.

## Expected behavior

Keep rejected input editable. Commit one nonblank name under the same ID. Cancel and an unchanged name add no history. Browsing alone must never dirty a project or write to disk.

## Validation method

The [library workflow](../140-delete-sprite/lifecycle.md) gives the setup, exact saved values, checks and limitations. Each pair below uses the compact window first. The [shared controls](../../../../internal/smsengine/gui/editor/actorview/ui/library.yaml) supply the commands. Compare the [reference workspaces](../../../milestones/108-editor-references.md#visual-review) at both sizes.

| Check | Result | Evidence or gap |
|---|---|---|
| Standard | Pass | The 36 px high inline field uses the shared selection and caret behavior. Like Open folder it accepts desktop copy and single-line paste. Names have a 96-character editing limit. |
| Use and usability | Pass | The focused draft survives a blank submission for correction. The before and after captures show why both clipboard handling and retry matter. |
| Undo | Pass | Esc and a rejected blank add no step. Undo restores Gold coin. |
| Redo | Pass | An unchanged confirmation preserves Redo. A changed caption restores under gold-coin. |
| Save | Pass | Failed Save preserves both files. Retry saves the long caption and both frame durations. |
| Discard changes | Pass | The saved coin retains the long name through both discard paths. See [replacement and close](../140-delete-sprite/review.md). |
| Runtime calls | Pass | [`TestSpriteNameRetryAndReferences`](../../../../internal/smsengine/gui/editor/sprite_library_test.go) and the recorded input below. |
| Package imports | Pass | Direct imports checked with `go list` and the [frontend audit](../../../../.agents/skills/verify-frontend/scripts/deps.py). |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The caret stays in the field after a blank submission. The footer explains how to recover. |
| Repeated work | Clipboard access occurs only on an explicit shortcut. |
| Undo unit | Editing the draft contributes a single step only on a changed confirmation. |
| Repeated activation | Ctrl+C and Ctrl+V round-trip Gold coin after replacement with x. Esc after focus returns cancels it. Empty input, embedded line breaks or an oversized paste cannot overwrite the asset. |
| Cancellation and focus | The X11 focus round trip followed by Esc keeps the original coin. |

## Scenarios

### S01 — Correct a referenced caption at 848 × 620

**Steps** Search for gold. Open Rename twice quickly, copy the name, type x, select all and paste. Change focus and return, cancel, reopen and submit a space. Correct it to ancient cavern treasure coin. Confirm, undo and redo. Try saving with A read-only and retry with writes enabled.

![Correct a referenced caption at 848 × 620](S01.gif)

**Result** Pass. Paste restored Gold coin and a blank kept the field active. The accepted name survived retry with the original ID, parts and references. The [final footer check](../140-delete-sprite/review.md) also verifies the shorter warning.

### S02 — Correct a referenced caption at 1160 × 820

**Steps** Search for gold. Open Rename twice quickly, copy the name, type x, select all and paste. Change focus and return, cancel, reopen and submit a space. Correct it to ancient cavern treasure coin. Confirm, undo and redo. Try saving with A read-only and retry with writes enabled.

![Correct a referenced caption at 1160 × 820](S02.gif)

**Result** Pass. Paste restored Gold coin and a blank kept the field active. The accepted name survived retry with the original ID, parts and references. The [final footer check](../140-delete-sprite/review.md) also verifies the shorter warning.

### S03 — Reproduce the lost draft before the fix at 848 × 620

**Steps** On Gold coin copy the selected text, type x, select all and paste. Replace with a space and press Enter.

![Reproduce the lost draft before the fix at 848 × 620](S03.gif)

**Result** Fail before the fix. The field still showed x after paste and closed on blank confirmation. S01 and S02 cover the successful retry.

### S04 — Reproduce the lost draft before the fix at 1160 × 820

**Steps** On Gold coin copy the selected text, type x, select all and paste. Replace with a space and press Enter.

![Reproduce the lost draft before the fix at 1160 × 820](S04.gif)

**Result** Fail before the fix. The field still showed x after paste and closed on blank confirmation. S01 and S02 cover the successful retry.

## Code and packages

[Input](../../../../internal/smsengine/gui/editor/actors.go) routes to the [browser](../../../../internal/smsengine/gui/editor/actor_browser.go). [EditLine](../../../../internal/smsengine/gui/editor/shell/clipboard.go) reads a single line on explicit paste. Selection and caret remain in the shared text control. The [sprite tool](../../../../internal/smsengine/gui/editor/sprites/editor.go) changes the revision for successful edits. [History](../../../../internal/smsengine/gui/editor/history.go) restores selection and parts. [Project save](../../../../internal/smsengine/gui/editor/assets.go) marks changes saved only after a successful write.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant B as Browser
    participant S as Sprites
    participant H as History
    participant P as Project
    W->>B: Draft typing or explicit paste
    B->>S: EditLibrary rename
    S-->>W: Select current name
    W->>W: EditLine in focused draft
    alt Escape or blank
        W->>W: Cancel or retain draft
    else Confirm valid change
        W->>S: FinishField under same ID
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
    W --> D["editor/shell"]
    D --> U
    D --> I["frontend/interaction"]
    D --> X["jezek/xgb"]
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Use the same desktop clipboard path as Open folder and validate before replacing a selection. | Editor | Implemented | [Regression check](../../../../internal/smsengine/gui/editor/sprite_library_test.go) and [browser](../../../../internal/smsengine/gui/editor/actor_browser.go). |
| R02 | Workflow | Leave a rejected name open, then reveal the confirmed name in the library. | Sprites | Implemented | [Compact](S01.gif) and [wide](S02.gif) checks. |

## File review

**Reviewer notes**

**Feedback log**

Scripted checks under Linux Xvfb. No unaided artist session or physical desktop trial. See the linked workflow for the recovery checks and comparison of saved files.
