# M118 · Groups · Zoom to

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure) · [Approved layout](design.md)

**Review status** Awaiting file review

## Process

Inspect Northwest tree up close, edit one pixel, then return to the whole canvas and verify the saved drawing.

## Starting point

Revision feb2d48f with local changes through Named group and the new Zoom to control. Linux X11 under Xvfb, private settings, library and disposable gopickuproom A with nested gotiles B. A starts clean with no selection or history. The 32 × 25 sheet includes Northwest tree at (3, 1), size 8 × 8.

## Control

Tiles → Groups → Zoom to, between Find group and Grid. A named selection enables the four-corners button. The arrow returns to Fit canvas. F also resets the view.

## Expected behavior

Frame and return without changing the selection, project or history. The camera stays local to the open view. Clear selection to paint without losing Return. Only the stroke should undo and redo. Save must keep group metadata intact. Discard must restore the saved mark.

## Validation method

S01 and S02 are the approved prototype runs. S03 and S04 repeat those actions in the production build at 1160 × 820 and 848 × 620. Try disabled Zoom to, select the tree, frame and return. Frame again, clear selection, paint, return, undo, redo and save. S03 denies the first write. Branch after undo, try Redo, cancel discard then discard by Close or replacement with B. Reopen A and frame the tree again. Compare artwork and manifests. Record discrete X11 frames at 800 ms intervals.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S03 and S04 match the approved framed and full views pixel for pixel. |
| Undo | Pass | After Return, one Undo removes the stroke. |
| Redo | Pass | Redo restores the mark. Painting elsewhere after Undo replaces the redo branch. |
| Save | Pass | The denied write preserved A. Each successful save changed one pixel relative to a clean editor save. |
| Discard changes | Pass | Cancel kept the alternate edit. Discard via Close or opening B preserved the saved A bytes. |
| Runtime calls | Pass | Desktop runs and focused tests exercise the paths below. |
| Package imports | Pass | Verified the direct edges below with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The four corners become a highlighted arrow at the same position. Hover explains both states. |
| Repeated work | Return keeps Northwest tree selected for another inspection. |
| Undo unit | Framing and returning add no history entries. The pixel stroke is one entry. |
| Repeated activation | The second click fits the canvas. Manual pan or zoom ends framing. |
| Cancellation and focus | Clicking Zoom to leaves search. Escape clears the selection and keeps Return available for drawing. |

## Scenarios

### S01 — Wide prototype at 1160 × 820

**Steps** Select Northwest tree, inspect both hints, frame the group and return.

![Wide layout prototype](S01.gif)

**Result** Pass. The tree fits at 5× and the manifest remains unchanged.

### S02 — Compact prototype at 848 × 620

**Steps** Repeat S01 with the compact search field and check Grid remains accessible.

![Compact layout prototype](S02.gif)

**Result** Pass. The tree fits at 2× and the manifest remains unchanged.

### S03 — Production edit and close at 1160 × 820

**Steps** Try Zoom to without a group. Frame and return twice, clearing selection and painting during the second visit. Undo, redo, deny Save, retry and undo. Paint an alternative and try Redo. Cancel Close, then close with discard and reopen A.

![Wide production run including denied save and close](S03.gif)

**Result** Pass. Only pattern 22, pixel offset 40 changed from index 3 to 1 compared with a clean save. The group still frames at 5× after reopening.

### S04 — Production edit and replace at 848 × 620

**Steps** Repeat the drawing and history checks with a writable folder. Cancel opening B, then open B with discard. Reopen A and inspect the same group.

![Compact production run including project replacement](S04.gif)

**Result** Pass. Only pattern 29, pixel offset 7 changed from index 4 to 1 compared with a clean save. B remained byte-identical to gotiles.

## Code and packages

[Group browser](../../../../internal/smsengine/gui/editor/tiles/group_browser.go) and [selection](../../../../internal/smsengine/gui/editor/tiles/groups.go) share the active group lookup. [Canvas](../../../../internal/smsengine/gui/editor/tiles/canvas.go) owns Fit and manual navigation.

```mermaid
sequenceDiagram
    participant Input as groupInput
    participant Action as toggleGroupZoom
    participant View as Tiles camera
    Input->>Action: Click in Zoom bounds
    Action->>Action: activeGroup and returningToCanvas
    alt Return
        Action->>View: zoomCanvas with delta zero
        View->>View: zoomAt clears framing and offsets
    else Named group
        Action->>View: Set integer scale and centerSelection
        Action->>View: Remember group ID
    else No named selection
        Action-->>Input: Leave view unchanged
    end
```

```mermaid
flowchart LR
    E[smsengine/gui/editor] --> T[editor/tiles]
    E --> H[smsengine/history]
    T --> G[editor/groupgrid]
    T --> U[frontend/ui]
    T --> I[frontend/interaction]
    T --> P[romkit/tile]
    G --> U
    G --> P
```

### Supporting checks

[Group browser tests](../../../../internal/smsengine/gui/editor/tiles/group_browser_test.go) cover both sizes, Whole set, search, a corner tile, the 1× minimum, tab switching, F and wheel input. The generator check and tests for uigen, editor, tiles, groupgrid and maps passed. A temporary editor test saved an untouched gopickuproom for comparison. This accounted for ordinary actor library normalization. Group metadata matched in both saves.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Reuse Fit and group centering with temporary state in the sheet view. | editor/tiles | Implemented | The group zoom tests verify camera reset and clean history. |
| R02 | Workflow | Keep the return action in the same slot after clearing selection to paint. | editor/tiles | Implemented | S03 and S04 show the return arrow after Escape. |

## File review

Is the return arrow easy to find after pressing Escape and painting?

**Reviewer notes**

**Feedback log**

F01 · Chat · “yes” approved the [proposed layout](design.md). Production recordings are ready for review.
