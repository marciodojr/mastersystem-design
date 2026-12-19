# M117 · Optional transform · `flip_vertical`

[Checklist](../../../milestones/tiles-control-checklist.md#m117) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

## Process

Compare the toolbar and optional Selection panel by flipping a drawing top to bottom. Save a flip of only the mirrored middle tile, then discard a reversal.

## Starting point

Linux X11 EGL on Xvfb at b6900443 with the local shared transform commands and hints. Use the [three-gem fixture](../116-editor-select-tiles/review.md) with private settings and library, disposable gotiles A and nested gopickuproom B. One shared pattern in a 3 × 1 sheet, middle cell horizontally mirrored. Start clean in Pencil with empty history and no selection. Use the normal build for S01 and S02. For S03 and S04 a temporary Go build overlay sets only generatedTileTransforms.Visible to true.

## Control

Tiles → Editor → Selection → second Transform icon, flip_vertical. Compare with Flip vertically in the toolbar. No default shortcut.

## Expected behavior

Hide the row by default. With the row enabled, reverse the displayed rows of the whole sheet or just the selection on each click. Each changed flip commits one edit. Preserve the middle cell’s horizontal transform and isolate its vertically flipped pixels on Save. Leave the neighbors, source pattern, palette, map and B untouched.

## Validation method

S01 and S02 open Selection at 1160 × 820 and 848 × 620 to check the hidden default. S03 and S04 repeat with the optional row enabled. Compare hints and opposing flips, undo twice, select the middle tile, flip to branch, try Redo, undo and redo. Save, reverse and cancel discard before confirming and reopening. S03 checks denied writes, retry and Close. S04 checks project replacement. Compare all 192 displayed pixel centers at unobstructed checkpoints, complete saved JSON and per-frame file snapshots. GIFs use discrete X11 captures at 800 ms per frame with pointer rings.

S05 at 1160 × 820 repeats the selected hover with a longer pause because S03 frame 13 did not capture the hint. Compare the toolbar and panel, then select disconnected tiles and check the warning and rejection.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 and S02 hide the row. The optional icon and toolbar agree on the whole sheet and the selected tile. |
| Undo | Pass | Two Undos stepped through the whole-sheet flips. One Undo restored the middle cell after the local flip. |
| Redo | Pass | The local flip replaced the old branch. Undo and Redo replayed the local edit alone. |
| Save | Pass | Only the middle cell received a new stored pattern. S03 covered write failure and retry. |
| Discard changes | Pass | Escape retained the reversal. Confirming discard restored the saved flip after reopening A. |
| Runtime calls | Pass | Input tests and recordings agree with the shared vertical command path. |
| Package imports | Pass | Direct dependencies checked with go list. |

### Interaction checks

| Check | Observation |
|---|---|
| Immediate feedback | The red highlights switched rows. The selected flip affected only the middle occurrence. |
| Repeated work | Each changed flip committed one revision. Mask rejection left pixels and revision unchanged in the direct test. |
| Undo unit | A single Undo reversed a single flip. The seam test checked one revision per flip. |
| Repeated activation | Two successive presses restored the pixels in two revisions. Holding and releasing added no edits. No default shortcut competes with the click. |
| Cancellation and focus | There is no pending transform after the click. Escape cancelled discard and kept the reversal. Shared search history tests passed. |

## Scenarios

### S01 — Inspect the default row at 1160 × 820

**Steps** Collapse Painting, expand Selection and hover at the expected second icon position.

![Wide default inspector](S01.gif)

**Result** Pass. Groups directly followed the selection details. No transform row appeared and the file stayed unchanged.

### S02 — Inspect the default row at 848 × 620

**Steps** Repeat S01 at compact width and check for extra space before Groups.

![Compact default inspector](S02.gif)

**Result** Pass. The hidden row reserved no space. The project stayed unchanged.

### S03 — Compare whole and local flips at 1160 × 820

**Steps** Use the temporary build. Open Selection, hover the second transform and zoom. Hover and click the toolbar flip, then click the inspector flip. Undo twice. Choose Select tiles, click the middle tile and flip it in the inspector. Try Redo, undo and redo. Deny writes to A, try Save, restore access and press Ctrl+S. Flip again, cancel Close, close with discard and reopen A.

![Wide flip comparison, save retry and discard on Close](S03.gif)

**Result** Pass. The second flip restored every displayed pixel. The selected hint appeared in frame 14. The local edit preserved both neighbors. The failed save retained the dirty drawing and retry saved only the local flip.

### S04 — Compare whole and local flips at 848 × 620

**Steps** Repeat S03 through Redo. Save normally and reverse the middle tile. Open B, cancel discard, repeat and confirm. Reopen A.

![Compact flip comparison and discard on project replacement](S04.gif)

**Result** Pass. The compact hint identified the selection. The saved middle pattern had its rows reversed and retained the horizontal transform on its cell. Project B stayed byte-identical to the example.

### S05 — Compare selected and gapped hints at 1160 × 820

**Steps** Use the temporary build, select the middle tile and pause over each vertical flip icon. Ctrl-click the two outside tiles and remove the middle tile from the selection. Hover and click the inspector flip.

![Selected and disconnected tile hints](S05.gif)

**Result** Pass. Both icons showed “Flip selection vertically.” With the middle tile excluded, the hint explained the rectangle requirement and the status bar rejected the flip. The drawing and file remained unchanged.

## Code and packages

The [inspector configuration](../../../../internal/smsengine/gui/editor/tiles/ui/inspector.yaml) hides the row by default. The [generator](../../../../internal/uigen/tile_modes.go) resolves flip_vertical to tile.editor.flip_vertical. The [Selection panel](../../../../internal/smsengine/gui/editor/tiles/inspector.go) checks the clipped button before dispatch. It uses the [toolbar](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) for the icon and hint. The [editor command](../../../../internal/smsengine/gui/editor/tiles/commands.go) invokes [applyPixels](../../../../internal/smsengine/gui/editor/tiles/pixels.go). A changed region reaches [finishPixels](../../../../internal/smsengine/gui/editor/tiles/sheet.go).

The diagram traces the source paths exercised by pointer input and command tests.

```mermaid
sequenceDiagram
    participant A as Artist
    participant I as Selection panel
    participant C as Editor commands
    participant P as Pixel operations
    participant S as Sheet
    alt Row hidden
        I-->>A: Omit transform controls
    else Hover enabled vertical flip
        I-->>A: Show shared toolbar hint
    else Press inside visible bounds
        A->>I: Click second icon
        I->>C: Execute tile.editor.flip_vertical
        opt Editor ready
            C->>P: applyPixels with flip_vertical
            alt Mask contains gaps
                P-->>A: Request a rectangle without gaps
            else Displayed pixels change
                P->>P: Read opposite row at same column
                P->>S: finishPixels then finishPaint
            end
        end
    end
```

Direct package imports relevant to this control follow. Generation occurs before the desktop process starts.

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

The permanent TestOptionalInspectorFlips regression covers both axes at both widths. The vertical case uses a 1 × 3 sheet with a vertically mirrored middle occurrence. It compared inspector presses with the toolbar command across rows 5 through 12. Both routes rejected a gapped mask and agreed on the rectangular selection. The existing vertical seam and hint tests, horizontal inspector regression, shared search history and save tests passed. The full Tiles package passed. Direct imports were checked with go list.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Extend the [horizontal inspector regression](../../../../internal/smsengine/gui/editor/tiles/inspector_test.go) into a table covering both axes. Check the second icon against the vertical command across a vertically mirrored seam, including rejection of gaps. | gui/editor/tiles | Implemented | [TestOptionalInspectorFlips](../../../../internal/smsengine/gui/editor/tiles/inspector_test.go) passed for both icons at both widths, including repeated presses, history revisions and gap rejection. |
| R02 | Workflow | Keep the optional row hidden by default and retain the shared whole-sheet, selection and gap hints. | Tiles | Implemented | Kept the [hidden default](../../../../internal/smsengine/gui/editor/tiles/ui/inspector.yaml) and [shared hints](../../../../internal/smsengine/gui/editor/tiles/toolbar.go). TestOptionalInspectorFlips verifies both at both widths. See [S01](S01.gif), [S02](S02.gif) and [S05](S05.gif). |

## File review

S03 and S04 show the toolbar and optional row at both sizes. S05 shows the guidance for disconnected selections.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement them” · Extended the permanent regression to both axes and verified the existing hidden default and contextual hints. The visible behavior is unchanged.
