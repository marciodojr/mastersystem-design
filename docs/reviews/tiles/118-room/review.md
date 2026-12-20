# M118 · Room

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Retired after M118 feedback

This report documents the former editor preview. The [follow-up recordings](../118-room-cell/review.md#scenarios) show the sheet-only editor and Generator sample scene. The controls and code paths described below have been retired.

## Process

Generate a candidate with a room layout, inspect the assembled room, switch to the sheet and return. Save the generated artwork and discard a later edit.

## Starting point

Linux Xvfb with X11 EGL, b6900443 plus local M117 and M118 changes. Start clean in Tiles Editor with the default Pencil, no selection and no preview layout. Use a disposable gotiles A and nested gopickuproom B with private library and settings.

## Control

Tiles → Editor → Room next to Sheet in the canvas header. Click to switch views when a generated layout exists. There is no dedicated shortcut for this editor button.

## Expected behavior

Hide Sheet and Room when the layout is absent. Inserting a candidate should append its patterns and a layout whose cells reference them. Switching views should preserve the project, selected artwork and history. Undoing insertion should remove the layout. Redo should restore it. Save and reopen should retain the layout. Discard should preserve the saved insertion.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 start without a layout, generate artwork, compare Sheet and Room, repeat activation and check Undo and Redo. Check denied Save and retry in S01, normal Save in S02 and a later branch. Cancel and confirm discard through Close or project replacement. Compare file snapshots, layout references and reopened views. GIFs show discrete X11 frames at 800 ms with pointer rings.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | The buttons appeared together after generation. Room displayed an assembled 8 × 4 scene. Sheet returned to the five patterns. |
| Undo | Pass | Undo removed the insertion and both buttons even after repeated view changes in S01. |
| Redo | Pass | Redo restored the layout and controls on the default set. After another insertion, Undo and a fresh insertion, Redo left three sets. |
| Save | Pass | The denied write left A unchanged. Both saves retained the original pattern and added five patterns and a layout. |
| Discard changes | Pass | Escape kept Generated 2. Close and project replacement with discard left only the saved pair of sets on reopen. |
| Runtime calls | Pass | Recorded transitions and the permanent input test exercised the layout guard and history restore below. |
| Package imports | Pass | Verified direct dependencies with go list for editor and tiles. |

### Interaction checks

| Check | Observation |
|---|---|
| Immediate feedback | The active button changed and the scene replaced the sheet. The compact header shortened the sheet description but kept both controls readable. |
| Repeated work | Returning to Room reproduced the scene at each size. |
| Undo unit | View changes added no history entry. The insertion was undone in one step. |
| Repeated activation | Clicking Room while active kept it open. Held input left the edit revision unchanged. |
| Cancellation and focus | No dialog opened on switching views. Escape cancelled discard and M selected pixels in the retained editor. |

## Scenarios

### S01 — Switch before saving at 1160 × 820

**Steps** Open the default Generator candidate in Editor. Hover Room, click it twice, return to Sheet and open Room again. Undo and redo. Deny writes, try Save and restore access. Retry with Ctrl+S. Select Generated and inspect Room. Insert again, undo, insert and try Redo. Cancel Close, then confirm discard. Reopen A and repeat the view changes.

![Wide Room and Sheet switches, history, denied save, retry and close](S01.gif)

**Result** Pass. Frames 8 and 10 show the same scene. Frames 16 and 17 show the layout controls disappearing and returning. Frame 18 reports permission denied. Frame 19 saved successfully. The saved scene returned after Close.

### S02 — Switch after saving at 848 × 620

**Steps** Generate and open the candidate. Save first, undo and redo, then select Generated and open Room. Insert another candidate, undo, insert again and try Redo. Open B, cancel discard and repeat with confirmation. Reopen A, choose Generated and switch between Room and Sheet.

![Compact editor with saved layout, project replacement and repeated Room activation](S02.gif)

**Result** Pass. Frames 7 and 8 show Undo and Redo across Save. Frame 11 shows the saved scene. Frame 22 retains the third set after cancellation. Only two sets remained after reopening A.

## Code and packages

[Generation](../../../../internal/smsengine/gui/editor/tiles/generation.go) offsets the candidate cells by the initial pattern count. [Canvas input and drawing](../../../../internal/smsengine/gui/editor/tiles/canvas.go) use the same layout guard. [Room rendering](../../../../internal/smsengine/gui/editor/tiles/preview.go) reads the project patterns at those indices.

```mermaid
sequenceDiagram
    actor Artist
    participant T as Tiles
    participant H as History
    participant E as Editor
    Artist->>T: Open in Editor
    T->>T: Append patterns and layout, show Sheet
    Artist->>T: Click Room
    T->>T: Set showRoom and drawRoom
    Artist->>H: Undo insertion
    H->>T: Restore without layout
    T->>T: Clear showRoom
    Artist->>H: Redo insertion
    H->>T: Restore layout on Sheet
    Artist->>E: Save
    E->>T: Snapshot
    T-->>E: Project and layout
    E->>E: Write tileLayout
```

[History](../../../../internal/smsengine/gui/editor/tiles/history.go) captures the layout independently of the active view. [Editor assets](../../../../internal/smsengine/gui/editor/assets.go) transfers the layout on save and load. The arrows below show selected direct Go imports.

```mermaid
flowchart LR
    E[gui/editor] --> T[gui/editor/tiles]
    E --> H[smsengine/history]
    T --> H
    E --> P[romkit/tile]
    T --> P
    T --> A[romkit/assetgen]
    T --> U[frontend/ui]
    T --> I[frontend/interaction]
    T --> V[frontend/tilepreview]
```

### Supporting checks

A temporary Go overlay exercised both widths with no layout, six press/hold/release cycles with a layout and restoration without one. History snapshots, edit revision and clean state stayed unchanged during switching. Six existing tests passed for generation, room slot selection and pan limits, shared history and save isolation. Both saved layouts used indices 1 through 5. Pattern 0 matched the starting project.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep a permanent regression for repeated Room and Sheet clicks at both widths, unchanged history and removal of the layout on restore. | gui/editor/tiles | Implemented | [TestRoomPreviewSwitchesWithoutEditing](../../../../internal/smsengine/gui/editor/tiles/preview_test.go) passed seven button presses at both widths and restored the empty layout. |
| R02 | Workflow | Change “Pixels” to “Sheet” in step 4 of the [generation guide](../../../guides/generate-assets.md) and explain when Room appears. | Documentation | Implemented | Step 4 now matches the header and return control in S01 and S02. |

## File review

Check whether returning to the default set after Redo is clear enough when the Room button reappears.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement the suggestions” · Added permanent input coverage and corrected the guide. Redo behavior remains unchanged.
