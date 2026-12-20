# M117 · Preview header

[Checklist](../../../milestones/tiles-control-checklist.md#m117) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

## Process

Inspect a small mark at actual size. Hide the preview, bring it back between Undo and Redo and check whether its pixels follow the drawing.

## Starting point

Revision `b6900443`, Linux Xvfb with X11 EGL, isolated settings and library. Use disposable gotiles A with nested gopickuproom B and the [Wheel zoom fixture](../116-editor-wheel-zoom/review.md). Three cells share pattern 1 and the middle is mirrored. Start in Background with Pencil, ink 1, clean history and no selection. Zoom five steps.

## Control

Tiles → Editor → right inspector → Preview · 1:1 header. Click its marker or text. The sheet view displays the artwork at actual size. Use the third cell to check a known index. There is no dedicated keyboard binding.

## Expected behavior

The wide inspector starts open. The compact inspector starts closed and may require scrolling. Clicking the header changes only visibility and inspector scroll. With Preview open, painting at (20,4) should replace one red pixel with white. Undo restores red. Toggling must preserve Redo. Save should change only the third cell and its new sheet-only pattern, with index 1 at offset 36. Shared colors and palette assignments stay unchanged.

## Validation method

Record paced X11 frames at 1160 × 820 (S01) and 848 × 620 (S02). Hover and toggle, paint and undo, toggle twice and redo. Check the 1:1 image against the saved indices. Deny the first save in S01 and retry. Save normally in S02. Paint a draft, undo and branch, cancel then confirm discard via Close or opening B. Reopen A and compare complete manifests.

Compare all 192 RGB pixels at each of 12 checkpoints per run against the three cells, reversing the middle cell horizontally. Check A on disk after every frame and B after each run. GIFs sample the interaction every recorded step at 800 ms per frame.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Both marker and title toggle. At compact size scroll below Groups to reach Preview. User feedback pending. |
| Undo | Pass | One Undo restores red and the clean drawing. |
| Redo | Pass | Redo survives two toggles. A new stroke after Undo replaces the abandoned branch. |
| Save | Pass | Denied save leaves A intact. Retry and normal save produce the expected third-cell edit. |
| Discard changes | Pass | Escape keeps the branch. Confirming close or replacement drops it. Reopened A shows the saved mark alone. |
| Runtime calls | Pass | X11 runs and a temporary UpdateAt test exercise header input and rendering. Call order below follows source. |
| Package imports | Pass | Direct edges checked with go list. The header has no project write path. |

### Interaction checks

| Check | Observation |
|---|---|
| Immediate feedback | The plus or minus changes with visibility. Hover describes the next action. |
| Repeated work | Reopening brings the small preview into view without moving the drawing. |
| Undo unit | One Pencil stroke. Visibility remains local to the inspector. |
| Repeated activation | Six press, hold and release cycles per size toggled once each in the temporary test. |
| Cancellation and focus | Undo and Redo still reach the drawing after header clicks. Escape cancels the discard prompt. |

## Scenarios

### S01 — Toggle around Undo and retry Save at 1160 × 820

**Steps** Collapse with the marker, reopen with the title, paint (20,4), undo, hide and restore Preview, then redo. Deny Save and retry. Paint (18,5), undo, paint (17,5) and attempt Redo. Cancel Close, then confirm it and reopen A.

![Wide preview toggles, stroke history, failed save, retry and close](S01.gif)

**Result** Pass. All 12 image checks and 31 disk snapshots matched. The failed save preserved the original file. Only the intended third cell gained its own pattern on retry.

### S02 — Reveal Preview and replace the project at 848 × 620

**Steps** Scroll the inspector down and expand Preview. Repeat the toggle and drawing sequence, save normally and branch as in S01. Open B, cancel, then repeat and confirm. Relaunch A and reveal Preview.

![Compact inspector scroll, preview expansion, project replacement and reopening](S02.gif)

**Result** Pass. All 12 image checks and 45 disk snapshots matched. B remained byte-identical to the example in both runs. The compact header was initially difficult to find.

### S03 — Discover Preview at 848 × 620 after R02

**Steps** Open the same compact fixture with the scroll cue enabled. Zoom the drawing, scroll down in the inspector and expand Preview.

![The chevron disappears at the bottom and Preview opens](S03.gif)

**Result** Pass. The chevron was visible beneath Selection before scrolling. It disappeared when Preview became fully visible and stayed hidden after expansion.

## Code and packages

The [inspector](../../../../internal/smsengine/gui/editor/tiles/inspector.go) resolves the preview section and compact default. [Input routing](../../../../internal/smsengine/gui/editor/tiles/canvas.go) checks the clip and header bounds. The [shared expansion](../../../../internal/frontend/ui/expansion.go) draws the marker. The [sheet renderer](../../../../internal/smsengine/gui/editor/tiles/sheet.go) reads displayed pixels and cell palettes. Sheet mode bypasses the loose artwork Region, Repeat and Compare controls. Those checklist entries remain unverified.

```mermaid
sequenceDiagram
    participant User
    participant Tiles
    participant Inspector
    participant Sheet
    User->>Tiles: Click in inspector
    Tiles->>Inspector: Resolve layout and hit test
    alt Visible Preview header clicked
        Inspector->>Inspector: Toggle closed state and adjust scroll
        Inspector-->>User: Draw header and marker
        opt Expanded
            Inspector->>Sheet: drawSheetPreview
            Sheet-->>User: Display artwork at 1 to 1
        end
    else Outside header or held press
        Inspector->>Inspector: Leave Preview visibility unchanged
    end
    Note over Tiles,Sheet: Header does not edit history or save data
```

```mermaid
flowchart LR
    T[gui/editor/tiles] --> I[frontend/interaction]
    T --> U[frontend/ui]
    T --> P[frontend/tilepreview]
    T --> M[romkit/tile]
    P --> U
    P --> M
```

Focused checks passed. Run from the repository root with X11 EGL.

```sh
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/frontend/ui -run 'TestInspectorHeaderTogglesOncePerPress|TestDrawingInspector|TestSheetPreviewRendering|TestSheetPreviewIsPerTabAndReadOnly|TestExpansionMatchesImportArtwork|TestModesKeepSelectionAndPreviewState'
```

The repeated-click check now runs in the [inspector tests](../../../../internal/smsengine/gui/editor/tiles/inspector_test.go) with a 32 × 24 sheet in Sprite mode. After six toggles, selection, both inks, preview mode, captured history, edit revision and clean state matched their initial values.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep the temporary repeated-click test as a regression test at both sizes. | gui/editor/tiles | Implemented | TestInspectorHeaderTogglesOncePerPress verifies both sizes. |
| R02 | Workflow | Add a hint when more inspector sections are available below the visible area. | Tiles | Implemented | S03 shows the cue clearing at the bottom. |

## File review

Is the down chevron in S03 clear enough at compact size?

**Reviewer notes**

**Feedback log**

The reviewer requested both suggestions and asked about 1:1. The manual now explains actual-size rendering. The checklist now follows the sheet inspector and covers Groups in M118.
