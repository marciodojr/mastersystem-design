# M117 · Optional transform · `flip_horizontal`

[Checklist](../../../milestones/tiles-control-checklist.md#m117) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

## Process

Check the default Selection panel, then compare the optional inspector flip with the Editor toolbar. Mirror only the middle occurrence and discard a later reversal.

## Starting point

Linux Xvfb with X11 EGL, b6900443 plus local M117 inspector changes. Reuse the [three-gem fixture](../116-editor-flip-horizontal/review.md) in disposable A and B with private settings and library. One pattern, middle cell mirrored, clean Pencil, no selection or history. S01 and S02 use the normal build. S03 and S04 use a disposable Go build overlay changing only generatedTileTransforms.Visible to true.

## Control

Tiles → Editor → Selection → first Transform icon, flip_horizontal. Compare with Flip horizontally on the toolbar. No default shortcut.

## Expected behavior

Hide the row by default. When enabled, both routes should reverse displayed rows across the sheet or within the selected tile. Each changed click commits one edit. Retain the neighbors, palette, map and unrelated project. Save should isolate the middle cell and preserve its transform.

## Validation method

S01 and S03 use 1160 × 820, S02 and S04 use 848 × 620. Fold Painting and expand Selection. Check for the optional row. With it enabled, zoom five steps, compare whole-sheet toolbar and inspector flips, select the middle tile, flip to branch, try Redo, undo and redo. Save and reverse again. Exercise denied writes and retry in S03. Cancel and confirm discard on Close in S03 and project replacement in S04. Compare pixel centers, complete JSON snapshots, reopened artwork and project B. GIFs show discrete X11 frames at 800 ms with pointer rings.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 and S02 hide the row. S03 and S04 show matching artwork but the original inspector hint only said H. S05 and S06 verify the updated hints. |
| Undo | Pass | Two Undos stepped through the opposing full flips. One Undo restored the local selection’s pixels. |
| Redo | Pass | Branching with the local flip cleared the old Redo. Undo and Redo replayed the new edit. |
| Save | Pass | Only the middle cell received a private pattern. S03 exercised permission failure and retry. |
| Discard changes | Pass | Escape retained the unsaved reversal. Confirming discard and reopening restored the saved flip. |
| Runtime calls | Pass | Both routes reach applyPixels. Both now use the same editor command. |
| Package imports | Pass | Relevant direct dependencies verified with go list. |

### Interaction checks

| Check | Observation |
|---|---|
| Immediate feedback | The inspector flip reversed the toolbar edit. With a selection, only the middle highlights moved. |
| Repeated work | Each changed flip finishes one pixel edit. A nonrectangular mask returned without a revision in the direct test. |
| Undo unit | One click produced one revision. No extra history entry appeared for holding or releasing. |
| Repeated activation | Back-to-back presses followed by release restored the initial pixels in two revisions. There is no shortcut to duplicate the action. |
| Cancellation and focus | Escape cancelled discard without losing the reversal. The shared search and paint history tests passed. |

## Scenarios

### S01 — Inspect the default panel at 1160 × 820

**Steps** Open A, collapse Painting, expand Selection and hover where the first transform would appear.

![Wide default Selection panel](S01.gif)

**Result** Pass. Groups followed the selection information directly. The project stayed unchanged.

### S02 — Inspect the default panel at 848 × 620

**Steps** Repeat S01 at compact width and check the space above Groups.

![Compact default Selection panel](S02.gif)

**Result** Pass. There was no transform row or reserved gap. The file stayed unchanged.

### S03 — Compare routes at 1160 × 820

**Steps** Enable the row in the temporary build. Repeat S01, zoom and hover the toolbar flip. Click the toolbar flip, then the inspector flip. Undo twice. Select the middle tile, hover and click the inspector flip. Try Redo, undo and redo. Deny writes to A, try Save, restore access and retry with Ctrl+S. Flip again, cancel Close, then close with discard and reopen A.

![Wide flip comparison, branch, failed save, retry and discard](S03.gif)

**Result** Pass. The inspector reversed the toolbar flip. The selected flip preserved both neighbors. The denied save retained the dirty edit. Retry saved only the local flip and the reversal was discarded.

### S04 — Compare routes at 848 × 620

**Steps** Repeat the enabled comparison at compact width. Save normally, reverse the middle tile and open B. Cancel discard, repeat and confirm. Reopen A.

![Compact flip comparison, save and project replacement](S04.gif)

**Result** Pass. Both routes remained reachable. The saved middle cell retained its horizontal transform and used a new pattern with reversed rows. B stayed byte-identical to the example.

### S05 — Check contextual hints at 1160 × 820

**Steps** Enable the optional row in a temporary build. Hover the inspector flip and toolbar flip with no selection. Select the middle tile, hover the inspector flip, apply it and use Undo, Redo and Undo. Ctrl-click both neighbors and remove the middle tile. Hover and attempt the flip again.

![Wide sheet, selection and gap hints](S05.gif)

**Result** Pass. The first hint named the entire tile set, the next named the selection and the final hint explained that the rectangle must have no gaps. The invalid flip was rejected and the file stayed unchanged.

### S06 — Check contextual hints at 848 × 620

**Steps** Repeat S05 with the compact inspector. Check the full text at the right edge and the result of the rejected flip.

![Compact sheet, selection and gap hints](S06.gif)

**Result** Pass. All three descriptions fit. The selected flip supported Undo and Redo. The invalid flip left the artwork unchanged.

## Code and packages

The [inspector configuration](../../../../internal/smsengine/gui/editor/tiles/ui/inspector.yaml) defaults to hidden. The [Selection panel](../../../../internal/smsengine/gui/editor/tiles/inspector.go) adds 58 px when enabled. The [generator](../../../../internal/uigen/tile_modes.go) resolves the editor command for each optional action. The [toolbar](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) and inspector share icon rendering, contextual hints and [command dispatch](../../../../internal/smsengine/gui/editor/tiles/commands.go). [Pixel operations](../../../../internal/smsengine/gui/editor/tiles/pixels.go) handle the flip and [sheet commit](../../../../internal/smsengine/gui/editor/tiles/sheet.go).

```mermaid
sequenceDiagram
    participant A as Artist
    participant I as Selection panel
    participant T as Editor commands
    participant P as Pixel operations
    participant S as Sheet
    alt Optional row enabled and click inside clip
        A->>I: Press first transform
        I->>T: Execute tile.editor.flip_horizontal
    else Toolbar
        A->>T: Execute tile.editor.flip_horizontal
    end
    T->>P: Apply flip_horizontal when enabled
    alt Selection has holes
        P-->>A: Report rectangle requirement
    else Changed rectangular region
        P->>P: Reverse each displayed row
        P->>S: finishPixels then finishPaint
    end
```

Relevant direct package imports follow.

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

TestOptionalInspectorFlips compared inspector presses and toolbar commands across a mirrored seam at both widths, including held input, repeated flips and rejection of masks. The horizontal hint, selected pattern, mirrored seam, shared search history and save tests passed. Screen comparisons classified all 192 pixel centers by red or blue at unobstructed checkpoints. Manifest comparisons included the unchanged source pattern, palettes, map and neighbors.

The full Tiles, integrated editor and UI generator packages passed. Generated files and frontend dependencies were checked.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Route optional transforms through the existing editor commands and retain a regression comparing the horizontal flip with the toolbar across a mirrored seam. | gui/editor/tiles | Implemented | [Command routing](../../../../internal/smsengine/gui/editor/tiles/inspector.go) and [TestOptionalInspectorFlips](../../../../internal/smsengine/gui/editor/tiles/inspector_test.go) passed at both widths. |
| R02 | Workflow | Reuse the toolbar’s contextual hint for the optional horizontal flip, including the whole sheet, selection and invalid mask cases. | Tiles | Implemented | The shared [toolbar hints](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) cover all three states in [S05](S05.gif) and [S06](S06.gif). |

## File review

Do the new descriptions in S05 and S06 make the scope of a flip clear?

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement these” · Shared command dispatch and contextual hints. Added permanent mirrored seam coverage. The optional row remains hidden by default.
