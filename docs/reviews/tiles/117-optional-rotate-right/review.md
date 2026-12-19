# M117 · Optional transform · `rotate_right`

[Checklist](../../../milestones/tiles-control-checklist.md#m117) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Turn one mirrored drawing clockwise. Compare Selection with the toolbar, save one turn and discard the next.

## Starting point

Linux Xvfb with X11 EGL at b6900443 with local M117 shared command and hint changes. Reuse the [three-gem fixture](../116-editor-select-tiles/review.md) with private settings and library, disposable gotiles A and nested gopickuproom B. The 3 × 1 sheet uses one pattern with the middle occurrence horizontally mirrored. Start clean in Pencil with no selection and empty history. S01 and S02 use the normal build. S03 and S04 use a temporary Go overlay enabling only generatedTileTransforms.Visible.

## Control

Tiles → Editor → Selection → fourth Transform icon, rotate_right. Compare with the toolbar Rotate right command. No default shortcut.

## Expected behavior

Hide the optional row by default. Reject a non-square sheet or a selection with holes. Each valid click rotates a square once, mapping displayed (x,y) to (n−1−y,x) for side n. Save only the rotated middle occurrence, retaining its transform, both neighbors, the source pattern, palette and map.

## Validation method

S01 and S02 check default visibility at 1160 × 820 and 848 × 620. S03 and S04 compare the enabled row and toolbar at those sizes. Reject the full sheet, select the middle tile, turn via the toolbar, undo and repeat via the inspector. Test Redo after branching, Undo and Redo. Save and rotate again. S03 exercises denied writes, retry and discard on Close. S04 discards through project replacement. Cancel discard before confirming, reopen A and compare the displayed pixels, per-frame project snapshots, saved JSON and B. GIFs use discrete X11 captures at 800 ms with pointer rings.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 and S02 hide the row. Both enabled routes identify the direction on the rectangular sheet and turn only the selected tile clockwise. |
| Undo | Pass | Undo restored the original drawing after each route. |
| Redo | Pass | The inspector edit replaced the undone toolbar branch. Redo left the drawing at one turn. Undo and Redo then replayed that edit. |
| Save | Pass | Only the middle cell received a private pattern. S03 also checked a denied write and successful retry. |
| Discard changes | Pass | Escape retained the second turn. Both discard routes restored the saved quarter-turn on reopen. |
| Runtime calls | Pass | The shared command path agrees with the observed input and revision tests. |
| Package imports | Pass | Checked direct imports with go list. |

### Interaction checks

| Check | Observation |
|---|---|
| Immediate feedback | Rectangular artwork showed “Rotate right · Select a square without gaps”. Selecting the middle tile changed the hint to “Rotate selection 90° right”. |
| Repeated work | A failed square check returned before changing any pixels. Four changed turns restored the original drawing in the regression test. |
| Undo unit | Each changed turn contributed one revision. One Undo restored the original selection pixels. |
| Repeated activation | Holding and releasing did not duplicate a turn. No default shortcut competes with the press. |
| Cancellation and focus | There is no pending turn after activation. Escape cancelled discard and kept both turns. Shared search and paint history tests passed. |

## Scenarios

### S01 — Check the wide default at 1160 × 820

**Steps** Open A, fold Painting and expand Selection. Hover where the fourth transform would appear.

![Wide inspector with the row hidden](S01.gif)

**Result** Pass. Groups followed the selection details directly. The project remained unchanged.

### S02 — Check the compact default at 848 × 620

**Steps** Repeat S01 and check the space between Selection and Groups.

![Compact inspector with the row hidden](S02.gif)

**Result** Pass. No transform row or unused space appeared. The file remained unchanged.

### S03 — Save a clockwise turn at 1160 × 820

**Steps** Use the temporary build. Open Selection and hover the fourth transform. Zoom five steps. Hover the toolbar rotation and try the inspector rotation on the full sheet. Select the middle tile, hover and activate the toolbar rotation, then undo. Repeat via the inspector. Try Redo, undo and redo. Deny write access to A, try Save, restore access and press Ctrl+S. Rotate again, cancel Close, then close with discard and reopen A.

![Wide clockwise comparison, failed save, retry and discard on Close](S03.gif)

**Result** Pass. The rectangular sheet remained unchanged. Frames 11 and 14 show the same clockwise turn. The denied save kept the dirty drawing and retry saved only the middle occurrence. Reopening restored the saved quarter-turn.

### S04 — Replace the project at 848 × 620

**Steps** Repeat S03 through Redo. Save normally and rotate again. Open B, cancel discard, repeat and confirm. Reopen A.

![Compact clockwise comparison, history, save and project replacement](S04.gif)

**Result** Pass. Both hints fit near the right edge. The saved drawing preserved the horizontal transform, isolated the rotated pixels and left the neighboring cells untouched. B stayed byte-identical to the example.

## Code and packages

The [inspector manifest](../../../../internal/smsengine/gui/editor/tiles/ui/inspector.yaml) hides the row by default. The [generator](../../../../internal/uigen/tile_modes.go) resolves the fourth control to tile.editor.rotate_right. The [Selection panel](../../../../internal/smsengine/gui/editor/tiles/inspector.go) checks the clipped hit area and uses the same [icon and contextual hint](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) as the toolbar. [Command dispatch](../../../../internal/smsengine/gui/editor/tiles/commands.go) checks editor readiness. For the selected region, [applyPixels](../../../../internal/smsengine/gui/editor/tiles/pixels.go) reads source (y,n−1−x) for destination (x,y). A changed rotation calls [finishPixels](../../../../internal/smsengine/gui/editor/tiles/sheet.go).

This sequence traces the code behind the observed clicks and revision checks.

```mermaid
sequenceDiagram
    participant A as Artist
    participant S as Selection panel
    participant C as Editor commands
    participant P as Pixel operations
    participant D as Sheet
    alt Optional panel hidden
        S-->>A: Omit transform row
    else Hover fourth icon
        S-->>A: Show Rotate right hint for current region
    else Press inside visible button
        A->>S: Rotate right
        S->>C: Execute tile.editor.rotate_right
        opt Editor ready
            C->>P: applyPixels with rotate_right
            alt Region fails canRotate
                P-->>A: Request a square without gaps
            else Selected square changes
                P->>P: Rotate displayed pixels clockwise
                P->>D: finishPixels then finishPaint
            end
        end
    end
```

Relevant direct imports verified with go list follow.

```mermaid
flowchart LR
    E[smsengine/gui/editor] --> T[editor/tiles]
    E --> H[smsengine/history]
    T --> H
    T --> U[frontend/ui]
    T --> P[frontend/tilepreview]
    T --> M[romkit/tilemap]
    P --> M
    T --> A[romkit/tile]
```

### Supporting checks

In each enabled run, all 192 displayed pixel samples matched at 14 checkpoints. Each saved manifest matched the expected single private pattern, middle cell reference and next pattern ID. The compact recording was encoded from its 32 captured frames after the original encoding process stopped.

The existing [inspector regression](../../../../internal/smsengine/gui/editor/tiles/inspector_test.go) checked the fourth icon on both widths, including press, hold, release, four turns, a non-square sheet and a gapped square. The [direction test](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) checked exact first-turn pixels for the whole square sheet and a mirrored selection. The [hint tests](../../../../internal/smsengine/gui/editor/tiles/layout_test.go), shared search history and save tests passed.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep the shared rotation regression and command path for both directions. | gui/editor/tiles | Implemented | Retained the [shared command path](../../../../internal/smsengine/gui/editor/tiles/commands.go). [TestOptionalInspectorRotations](../../../../internal/smsengine/gui/editor/tiles/inspector_test.go) passed for both directions at both widths. TestRotateRightDirectionAndHistory passed for the whole sheet and mirrored selection. |
| R02 | Workflow | Keep the row hidden by default and retain the direction-specific guidance in both locations. | Tiles | Implemented | Verified the [hidden default](../../../../internal/smsengine/gui/editor/tiles/ui/inspector.yaml) in [S01](S01.gif) and [S02](S02.gif). TestRotateRightHints passed. [S03](S03.gif) and [S04](S04.gif) show the same guidance in the toolbar and inspector. |

## File review

Both recommendations retain the existing behavior. The original recordings remain applicable.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement these.” · Retained the shared commands and regression coverage, hidden default and direction-specific hints. The focused rotation tests passed again. No production changes were needed.
