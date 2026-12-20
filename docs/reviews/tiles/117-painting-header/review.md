# M117 · Painting header

[Checklist](../../../milestones/tiles-control-checklist.md#m117) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

## Process

Set up two inks and a 2 px Pencil, fold Painting away for drawing space in the inspector, and recover the same tools during an edit.

## Starting point

Linux Xvfb with X11 EGL, b6900443 plus the local Preview scroll cue. Use private settings, library and copies of gotiles A and nested gopickuproom B. Use the [Preview fixture](../117-preview-header/review.md) with three linked cells, mirrored middle, no selection, clean history, Background and Pencil. Zoom five steps.

## Control

Tiles → Editor → Painting header (colors). Left-click its marker or title inside the inspector. No dedicated shortcut.

## Expected behavior

One press folds or unfolds the panel without changing the selected inks, brush size, history or project. A released left stroke at (20,4) should set offsets 36, 37, 44 and 45 in the third cell to index 3. Right ink 5 should produce a distinct 2 × 2 draft. Saving should isolate the edited cell and leave both palettes and neighbors unchanged.

## Validation method

S01 at 1160 × 820 checks denied Save, retry and Close. S02 at 848 × 620 checks normal Save and replacement with B. Choose 3 and 5, increase width, toggle twice, draw, undo, toggle between Undo and Redo and save. Branch after undoing a secondary stroke. Cancel then confirm discard. Reopen and compare A and B to expected manifests.

The recordings use paced X11 frames (800 ms each). The pointer ring identifies the target. Sample the center of each displayed pixel in the zoomed sheet. Compare the complete saved manifest to the initial JSON with only the expected private pattern, third-cell reference and next ID changed. Compare B byte for byte with its source.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Both marker and title worked. S02 exposes all five headers when Painting folds. The original title hid both inks and width. See S03–S05 for the revised header. |
| Undo | Pass | One Undo removes the four green pixels together. |
| Redo | Pass | Two toggles preserved Redo. The new green branch prevented replay of the yellow stroke. |
| Save | Pass | Both manifests matched the expected edit. S01 preserved the original bytes during denial. |
| Discard changes | Pass | Escape returned to the green branch. Confirming discard restored only the saved mark on reopen. |
| Runtime calls | Pass | Desktop captures and a temporary input test exercise the header. The sequence below follows the source. |
| Package imports | Pass | Checked direct dependencies with go list. The inspector owns visibility. |

### Interaction checks

| Check | Observation |
|---|---|
| Immediate feedback | The marker changes and following headers move into the space. Hover describes the next action. |
| Repeated work | The handler recomputes layout immediately. There is no queued work, file access or palette update on this path. |
| Undo unit | The workspace records the Pencil gesture. TestSheetSearchAndPaintShareHistory covers interleaved search and painting. |
| Repeated activation | Six consecutive presses, each with a held frame and release, toggled once per press at both sizes. No shortcut duplicates the action. |
| Cancellation and focus | Header clicks end immediately. TestPencilGestureSwitchAndModal covers cancellation of an unfinished drawing gesture. |

## Scenarios

### S01 — Keep the brush through a failed save at 1160 × 820

**Steps** Left-click green 3, right-click yellow 5 and click + once. Fold with the marker and reopen with the title. Paint at (20,4), undo, toggle twice, then redo. Deny the first save by removing directory write access. Restore access and retry. Right-click (18,5), undo, left-click (17,5) and attempt Redo. Cancel Close, then confirm Close and reopen A.

![Wide Painting settings, drawing, history, retry and Close](S01.gif)

**Result** Pass. The header restored L 3, R 5 and 2 px. The retry saved only the intended four green pixels in a new private pattern. All 34 disk checks and ten unobstructed 192-pixel canvas checks matched.

### S02 — Recover both inks in a compact inspector at 848 × 620

**Steps** Repeat the same ink, brush and history sequence. Save normally. After branching, open B and cancel the discard prompt. Repeat and confirm. Relaunch A and zoom in.

![Compact Painting header, two inks, branch, discard and reopen](S02.gif)

**Result** Pass. Folding Painting revealed all five headers. The secondary stroke painted four yellow pixels. All 40 disk checks and ten unobstructed 192-pixel canvas checks matched, including after reopening. B remained byte-identical in both runs.

### S03 — Reopen from the summary at 1160 × 820

**Steps** With R02 applied, choose green 3, yellow 5 and 2 px. Collapse Painting and click the width. Collapse again and click the green swatch.

![The summary shows both inks and 2 px. Both clicks reopen the full panel.](S03.gif)

**Result** Pass. Both targets reopened Painting with the same settings. The project file stayed unchanged.

### S04 — Compact capture attempt at 1160 × 820

**Steps** Request a compact window and replay the summary check using compact coordinates.

![The window stayed wide, so compact coordinates missed the intended controls](S04.gif)

**Result** Partial. The initial resize did not take effect. The frames remained 1160 × 820. This run supplies no compact evidence. Retry after startup in S05.

### S05 — Reopen from the summary at 848 × 620

**Steps** Wait for startup, resize again and repeat S03 at compact width.

![Compact header showing the two colors and brush width](S05.gif)

**Result** Pass. Both swatches and the width fit on one line. Clicking the width or primary swatch reopened the panel. All settings and file contents were preserved.

## Code and packages

The [manifest](../../../../internal/smsengine/gui/editor/tiles/ui/inspector.yaml) labels colors as Painting. [pixelInput](../../../../internal/smsengine/gui/editor/tiles/canvas.go) routes inspector input to [inspect and inspectorLayout](../../../../internal/smsengine/gui/editor/tiles/inspector.go). The left-click branch returns before swatches or brushStepper can run. [DrawExpansion](../../../../internal/frontend/ui/expansion.go) draws the marker and supplies the hover hint.

```mermaid
sequenceDiagram
    actor Artist
    participant Tiles
    participant Inspector
    participant UI
    Artist->>Tiles: Press inside inspector
    Tiles->>Inspector: inspect with click state
    Inspector->>Inspector: Resolve visible header bounds
    alt Left click in visible Painting header
        Inspector->>Inspector: Toggle closed flag and clamp scroll
        Inspector-->>Tiles: Return before ink and size controls
    else Held press or clipped header
        Inspector-->>Tiles: No visibility change
    end
    Note over Tiles,Inspector: No project mutation or history entry
    Tiles->>UI: DrawExpansion on next draw
    UI-->>Artist: Marker, title and hover action
```

A separate [Pencil stroke](../../../../internal/smsengine/gui/editor/tiles/pixels.go) uses tipBounds. [CaptureHistory](../../../../internal/smsengine/gui/editor/tiles/history.go) includes the project, preview layout and selected tile. [Save](../../../../internal/smsengine/gui/editor/assets.go) commits the gesture before taking the snapshot. [Discard checks](../../../../internal/smsengine/gui/editor/workspace_dialog.go) consult pending changes.

```mermaid
flowchart LR
    E[gui/editor] --> T[gui/editor/tiles]
    T --> I[frontend/interaction]
    T --> U[frontend/ui]
    T --> P[frontend/tilepreview]
    P --> U
    P --> R[romkit/tile]
    T --> R
    T --> H[smsengine/history]
    E --> H
```

The [inspector tests](../../../../internal/smsengine/gui/editor/tiles/inspector_test.go) and [workspace history tests](../../../../internal/smsengine/gui/editor/sheet_test.go) passed. Run the focused checks from the repository root.

```sh
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor ./internal/frontend/ui -run 'TestDrawingInspector|TestInspectorHeaderTogglesOncePerPress|TestPencilThickness|TestExpansionMatchesImportArtwork|TestSheetSearchAndPaintShareHistory|TestSearchSaveOnlyPersistsArtwork|TestPencilGestureSwitchAndModal'
```

A temporary overlay also exercised Painting with Sprite mode, a whole-tile selection, inks 3 and 5 and width 2. After six press cycles per size, captured history, revision, dirty state, mode, selection, inks and width were unchanged.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Parameterize the Preview header regression test to include Painting with a nondefault width. | gui/editor/tiles | Implemented | [TestInspectorHeaderTogglesOncePerPress](../../../../internal/smsengine/gui/editor/tiles/inspector_test.go) passed for both headers at both sizes. |
| R02 | Workflow | Show two small ink swatches and the brush width on the right of the collapsed Painting header. | Tiles | Implemented | [drawPaintingSummary](../../../../internal/smsengine/gui/editor/tiles/inspector.go) shares ink rendering and width formatting with the expanded panel. See S03 and S05. |

## File review

Review the collapsed summaries in S03 and S05.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement the sugestions.” Both implemented. See the shared header regression test and S03–S05.
