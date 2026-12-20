# M118 · Groups · Confirm bounds

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Crop a sheet around a mirrored tile and its neighbor. Keep the named group on the mirrored tile and check its new position through history and persistence.

## Starting point

Linux X11 EGL under Xvfb at feb2d48f with the local sheet-only editor and Groups changes through Cancel slice. Each run uses private settings, library and disposable gotiles (A) and gopickuproom (B) copies. A opens clean with no selection or undo entry. Its 3 × 2 sheet repeats one asymmetric pattern. The middle column is horizontally mirrored. Group Gem, ID 1, occupies the bottom middle cell at (1, 1).

## Control

Tiles → Editor → Groups → Set bounds (frame) → Change saved bounds? (confirmFrame) → Set bounds. Select a whole-tile rectangle. Confirm by mouse or Enter. Escape cancels.

## Expected behavior

Reject a crop excluding Gem. A valid crop retains the bottom middle and right cells, including orientation and colors. Move Gem to (0, 0) without changing its identity. Confirmation is one edit. Undo restores all cells, Redo restores the crop and Save persists just the intended changes. Discard restores saved bounds without changing other assets.

## Validation method

S01 at 1160 × 820 uses pointer confirmation, denied Save and retry, then discard via Close. S02 at 848 × 620 uses Enter and discard via replacement with B. Both try an invalid rectangle, cancel a valid crop, retry, undo, redo, save and branch from Undo. Cancel discard before accepting it and reopen A. Compare snapshots with expected project data. Record discrete X11 states at 800 ms.

S03 retries the compact case without the EGL platform override. A separate temporary test exercises the crop command without drawing to isolate the failing layer.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S04–S07 show the proposed size and removal count at both widths. |
| Undo | Pass | S04–S05 restore all six cells in one step. |
| Redo | Pass | S04–S05 restore the pair. The branch in these recordings is a fill. See [Cancel bounds](../118-groups-cancel-bounds/review.md) for the crop retry. |
| Save | Pass | S04 retries a denied write. Both saved projects match the expected data exactly. |
| Discard changes | Pass | S04 closes and S05 switches projects. Both reopen with the saved pair. |
| Runtime calls | Pass | S01–S03 [traces](crash.txt) locate the failure. S04–S07 and the rendering regression exercise the corrected path. |
| Package imports | Pass | Direct imports checked with go list. |

### Interaction checks

| Check | Observation |
|---|---|
| Immediate feedback | S04–S05 identify Gem on rejection and show four removals for the valid crop. |
| Repeated work | S04–S07 keep the original canvas visible while hovering over confirmation. |
| Undo unit | One Undo reverses both the crop and group translation. |
| Repeated activation | S04–S05 cancel and retry, then accept once by click or Enter. |
| Cancellation and focus | Escape returns to the selection. Cancelling discard keeps the current project active. |

## Scenarios

S01–S03 document the original failure and end at the last available window state. The application terminated during the next click. The [trace excerpts](crash.txt) show each failure with machine paths and arguments omitted.

### S01 — Attempt pointer confirmation at 1160 × 820

**Steps** Fold Painting, zoom, choose tile selection and click the top middle tile. Expand Groups and click Set bounds. Clear the rejected selection. Drag across the bottom middle and right tiles and click Set bounds again.

![Wide selection, rejected crop and last visible state before the crash](S01.gif)

**Result** Fail. The second request retained Gem but the window exited before the pointer could confirm.

### S02 — Attempt keyboard confirmation at 848 × 620

**Steps** Repeat S01 at compact size with Enter planned for confirmation. Compare A and B with their initial files.

![Compact rejected crop and valid two-tile selection before the crash](S02.gif)

**Result** Fail. The editor exited before Enter was available. Both files remained unchanged.

### S03 — Retry at 848 × 620 without the EGL override

**Steps** Repeat the compact launch and selections with EGL_PLATFORM unset. Check the last window state, project files and stack.

![Compact fallback launch and crop reproduction](S03.gif)

**Result** Fail. The same index error occurred. The independent retry captured identical frames to S02, so its GIF uses 1 second per frame to distinguish the two recordings. The separate logs show the run times. Across all three runs, all 27 captured snapshots and the final manifests matched their original bytes.

### S04 — Confirm with the pointer at 1160 × 820

**Steps** Repeat S01, hover, cancel with Escape, retry and click Set bounds. Undo and redo. Deny write access, save, restore access and retry. Undo, select Gem, click the preview after the panel moves and press Enter to fill and try Redo. Cancel Close, then close with discard and reopen A.

![Confirm with the pointer at 1160 × 820](S04.gif)

**Result** Pass. Four removals were shown. The denied save left A unchanged. Retry saved cells 4 and 5 with Gem at (0, 0). Redo kept the new fill. Reopening restored the saved pair.

### S05 — Confirm with Enter at 848 × 620

**Steps** Repeat the crop and history checks with Enter. Save, undo and select Gem, click the preview after the panel moves and press Enter to fill. Try Redo. Open B, cancel discard, then repeat and accept. Reopen A.

![Confirm with Enter at 848 × 620](S05.gif)

**Result** Pass. The warning fit the compact dialog. The fill stayed active until discard. A reopened with the saved pair and B remained unchanged.

### S06 — Cancel a single removal at 1160 × 820

**Steps** Start with the saved pair and select Gem alone. Open Set bounds, hover over confirmation and press Escape.

![Cancel a single removal at 1160 × 820](S06.gif)

**Result** Pass. The dialog showed “2 × 1 → 1 × 1 tiles · 1 tile will be removed”. Both files stayed unchanged.

### S07 — Check compact singular wording at 848 × 620

**Steps** Repeat S06 in the smaller window. Inspect the warning and cancel with Escape.

![Check compact singular wording at 848 × 620](S07.gif)

**Result** Pass. The complete singular warning fit and the saved pair stayed intact.

## Code and packages

[Groups](../../../../internal/smsengine/gui/editor/tiles/groups.go) passes the selection to [FrameSheet](../../../../internal/romkit/tile/group.go). The returned project has two cells. The live [canvas](../../../../internal/smsengine/gui/editor/tiles/canvas.go) still draws the original six positions. [sheetPalette](../../../../internal/smsengine/gui/editor/tiles/sheet.go) reads the original cells throughout confirmation. Only an active palette preview reads the proposed palettes.

```mermaid
sequenceDiagram
    participant A as Artist
    participant E as Tiles editor
    participant R as ROMKit tile
    participant D as ConfirmDialog
    participant C as Canvas
    A->>E: Set bounds
    E->>R: FrameSheet on project copy
    alt Would remove Gem
        R-->>E: Reject with group name
        E-->>A: Report error without a pending crop
    else Valid bottom pair
        R-->>E: Two cells and translated Gem
        E->>D: Request confirmation and retain candidate
        E->>C: Draw original six cells
        C->>E: sheetPalette for each original index
        E-->>C: Original cell colors
        D-->>E: Accept or cancel
        E->>E: Commit once on acceptance or drop candidate
    end
```

The [input handler](../../../../internal/smsengine/gui/editor/tiles/editor.go) handles confirmation after the [canvas draws](../../../../internal/smsengine/gui/editor/tiles/draw.go). Relevant direct imports follow.

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> U[frontend/ui]
    U --> I[frontend/interaction]
    T --> I
    T --> R[romkit/tile]
    W --> P[romkit/projectassets]
    T --> P
```

### Supporting checks

Temporary TestConfirmBoundsReview bypassed drawing at both widths. It checked rejection, cancellation, retry, a single revision, retained cells 4 and 5, the exact mirrored pixels, Gem moving from (1, 1) to (0, 0), snapshot restoration and ROMKit Save and Load. TestFrameSheetAndGroups, TestSheetSearchAndPaintShareHistory and TestConfirmSliceBatchHistory passed. None exercised the failing draw call.

The permanent [rendering regression](../../../../internal/smsengine/gui/editor/tiles/sheet_render_test.go) compares pixels before and during an offset crop across different palette assignments. TestBoundsSummaryExcludesPadding checks partial rows. Tiles, editor, uigen and ROMKit tile tests passed, as did generated UI verification. All 88 follow-up snapshots matched the expected files before and after Save.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Only consult pending palettes during a palette preview. Draw the original sheet until a crop is accepted. Add a permanent rendering regression using offset cells with different palette assignments, then repeat the blocked lifecycle checks. | gui/editor/tiles | Implemented | S04–S05 and the rendering regression verify the fix. Palette preview isolation tests passed. |
| R02 | Workflow | Show the size change and how many cells will be removed before committing, for example “3 × 2 → 2 × 1 tiles” and “4 tiles will be removed”. | gui/editor/tiles | Implemented | S04–S07 show the [warning](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) at both widths with singular and plural counts. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement” · Restricted proposed palette reads to palette previews and added the removal count. Verified in S04–S07.
