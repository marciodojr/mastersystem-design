# M118 · Groups · Scroll

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Find the last named picture in a long Groups list, select it and make it pose only. Verify that browsing never changes artwork or consumes history.

## Starting point

Revision feb2d48f with local sheet editor and Groups changes through Cancel removal. Private Linux X11 sessions under Xvfb with isolated settings and library. Disposable gotiles A and gopickuproom B. A opens clean with no selection or history. Its 8 × 10 sheet repeats an asymmetric tile with a mirrored last column. Each cell has a named group from Item 01 through Item 80 in row order. Whole set precedes them.

## Control

Tiles → Editor → Groups → thumbnail list. Use the inspector wheel outside the pictures to reveal the list. Scroll over the pictures or drag its scrollbar to reach the last row. Click Item 80 to select it.

## Expected behavior

The list should stop at each end and leave the outer inspector stable while the list can scroll. The last thumbnail should select the bottom right cell. Scrolling alone should preserve the selection, the project and history. Only the Pose only action should change Item 80, in one edit.

## Validation method

S03 and S04 repeat the last-picture check using only the initially visible grid at wide and compact sizes. Verify the wheel, thumb drag, selection and retained group preview.

S01 at 1160 × 820 uses the wheel, a denied Save, retry and Close. S02 at 848 × 620 checks compact clipping and the scrollbar, then replaces A with B. Inspect hover, selection, limits, Undo, scrolling before Redo, Save, branching, cancelling discard, discard and reopening. Compare original and saved manifests and record paced X11 states with pointer rings.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S03–S04 reach Item 80 inside the grid alone. Fractional input tests pass in Tiles and Map. |
| Undo | Pass | One Undo reverses Pose only after browsing. |
| Redo | Pass | Scrolling after Undo preserves Redo. Removing Item 80 after another Undo clears the previous branch. |
| Save | Pass | S01 denied Save preserves the original. Retry and S02 save change only Item 80’s pose flag. |
| Discard changes | Pass | S01 closes and S02 switches projects after cancelling discard once. Both reopen with Item 80. |
| Runtime calls | Pass | Two input probes and desktop captures cover wheel, drag, selection, edits and persistence. |
| Package imports | Pass | Direct edges verified with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S01 shows Item 80 on hover and its mirrored preview on click. S04 keeps the preview visible while scrolling the single exposed row. |
| Repeated work | Whole steps clamp at either end. Eight quarter steps now move two rows in the shared browser test. |
| Undo unit | Wheel, scrollbar and selection add no project edits. Pose only undoes in one step. |
| Repeated activation | S01 scrolls beyond both limits. S02 drags and releases the thumb before clicking the last picture. No dedicated keyboard scroll shortcut. |
| Cancellation and focus | No draft to cancel. Selection survives scrolling away and back. Cancelling discard restores Tiles input. |

## Scenarios

### S01 — Wheel to the last picture at 1160 × 820

**Steps** Fold Painting, expand Groups and scroll down seven steps. Hover and click the last picture. Scroll up to the start and back. Make Item 80 pose only. Undo, scroll and redo. Deny Save, restore permissions and retry. Undo, remove Item 80 and try Redo. Cancel Close, then discard and reopen. Select the last picture again.

![Wide wheel navigation, selection, saved visibility and close](S01.gif)

**Result** Pass for whole steps. Item 80 remained selected while browsing. The saved project differed only in the final group’s pose flag. The removal was discarded.

### S02 — Reach the clipped last row at 848 × 620

**Steps** Open Groups and inspect the initially exposed row. Scroll down over the controls outside the pictures. Drag the thumb to the bottom and release. Hover and select Item 80. Scroll outside the pictures to return to Pose only. Repeat the edit, history and save checks. Undo and remove the group. Cancel opening B, then accept discard. Reopen A and repeat the selection by wheel.

![Compact inspector scrolling, thumb drag and project replacement](S02.gif)

**Result** Partial. The last picture was selectable after exposing the list. Scrolling the outer panel was also necessary to see the preview again. The saved pose remained intact after project replacement. All 68 captured project snapshots matched their expected save state. B remained byte-identical.

### S03 — Reach Item 80 without scrolling the inspector at 1160 × 820

**Steps** Open Groups. Wheel over the pictures to the bottom, hover and select Item 80. Scroll to the top, drag the thumb to the bottom, release and select the last picture again.

![Wheel and scrollbar reach the last picture at 1160 × 820](S03.gif)

**Result** Pass. Both routes selected Item 80. The preview and controls stayed visible. The 8 × 7 default grid stayed intact. All ten project snapshots matched the original bytes.

### S04 — Reach Item 80 without scrolling the inspector at 848 × 620

**Steps** Open Groups. Wheel over the pictures to the bottom, hover and select Item 80. Scroll to the top, drag the thumb to the bottom, release and select the last picture again.

![Wheel and scrollbar reach the last picture at 848 × 620](S04.gif)

**Result** Pass. Both routes selected Item 80. The preview and controls stayed visible. The single exposed row showed the final picture without moving the inspector. All ten project snapshots matched the original bytes.

## Code and packages

[ReadInput](../../../../internal/frontend/ui/input.go) samples floating-point wheel values. The [Tiles editor](../../../../internal/smsengine/gui/editor/tiles/editor.go) calls [groupInput](../../../../internal/smsengine/gui/editor/tiles/group_browser.go) before routing unhandled input to the [inspector](../../../../internal/smsengine/gui/editor/tiles/inspector.go). The [shared browser](../../../../internal/smsengine/gui/editor/groupgrid/grid.go) owns the first visible row and scrollbar drag. [CanvasWheelAt](../../../../internal/frontend/interaction/canvas.go) checks the clipped region and separates scrolling from zoom. [Map](../../../../internal/smsengine/gui/editor/maps/inspector.go) uses the same wheel handler.

The handlers below were traced in source. Desktop captures verify selection and file changes. A temporary test exercises fractional input directly. The package graph shows direct imports checked with go list.

```mermaid
sequenceDiagram
    participant A as Artist
    participant T as Tiles
    participant G as Shared group grid
    participant I as Inspector
    participant W as Workspace
    A->>T: Wheel or drag
    T->>G: Filter, clamp and route pointer
    alt Scrollbar drag
        G->>G: Set row from thumb position
    else Wheel inside overflowing list
        G->>G: Accumulate wheel input and clamp to visible rows
        Note over G: Keep partial steps until a row is reached
    else Outside grid or all items fit
        T->>I: Offer unhandled wheel to panel
    end
    A->>T: Click last picture
    T->>G: Index with current row
    G-->>T: Filtered slot
    T-->>A: Focus group ID and its rectangle
    Note over T,W: Browsing ends without a history entry
    opt Pose only
        A->>T: Change visibility
        T-->>W: Publish one tile edit
        W->>T: Restore on Undo or Redo
        A->>W: Save or discard edits
    end
```

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> G[editor/groupgrid]
    G --> I[frontend/interaction]
    G --> U[frontend/ui]
    T --> I
    T --> U
    U --> I
```

### Supporting checks

The [grid regressions](../../../../internal/smsengine/gui/editor/groupgrid/grid_test.go) cover quarter steps, reversal, both limits, zoom, filter reset, wheel handoff, short tracks and default geometry. The [compact Tiles test](../../../../internal/smsengine/gui/editor/tiles/group_browser_test.go) selects the last of 64 groups after fractional input without moving the inspector. The [Map test](../../../../internal/smsengine/gui/editor/room_view_test.go) routes quarter steps both ways through UpdateMap and selects the final group. UI, groupgrid, Tiles, Map and workspace tests passed.

#### Original findings before the fix

Temporary TestReviewWheel passed eight consecutive WheelY values of −0.25 into an overflowing 8 × 7 grid and paused 350 ms. Each was consumed. The first row stayed at offset zero instead of advancing two rows. The probe logged this discrepancy and asserted integer limits, last-slot indexing and wheel handoff for 56 items. This is synthetic input evidence. No physical touchpad was tested.

[TestGroupBrowserControls](../../../../internal/smsengine/gui/editor/tiles/group_browser_test.go), TestDefaultGridAndZoom, [TestShowInMapHistory and TestSheetSearchAndPaintShareHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) passed.

Temporary TestCompactScrollProbe opened Groups in an 848 × 520 editor area. The visible area was 26 pixels tall, enough for one complete 24-pixel row. After twelve downward wheel steps the offset stopped at four. Item 80 began at y=498, below the clip ending at y=380. S02 demonstrates the outer-panel workaround.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Accumulate fractional wheel movement in the shared browser. Reset unusable remainder at limits and test both directions, handoff and zoom. | editor/groupgrid | Implemented | [Shared wheel handling](../../../../internal/smsengine/gui/editor/groupgrid/grid.go) and the fractional input tests above. |
| R02 | Workflow | Base the scroll limit and thumb on fully visible rows when the inspector clips the grid. Keep the 8 × 7 default when it fits. | editor/tiles and editor/groupgrid | Implemented | S03–S04 verify visible row limits and the [short scrollbar](../../../../internal/frontend/ui/scrollbar.go). |

## File review

The compact grid now scrolls independently while the preview remains visible.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement it” · Both fixes verified in S03–S04 and permanent automated tests.
