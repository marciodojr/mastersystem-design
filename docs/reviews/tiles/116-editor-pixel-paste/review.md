# M116 · Pixel Paste

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

## Process

Paste a disconnected highlight over its source, then move the experiment to the last tile. Save only the expanded sheet and discard a later deletion.

## Starting point

Revision `703806e3` plus local boundary tests and Pixel Copy fixes. Linux Xvfb with X11 EGL, isolated home and private library. Use [Pixel Copy](../116-editor-pixel-copy/review.md)’s disposable gotiles A with nested gopickuproom B and a mirrored middle cell. Set source pattern offset 45 to ink 0. Begin clean in Pencil with empty history and clipboard. Zoom five steps.

## Control

Tiles → Editor → Ctrl+V (`tile.browser.paste`). Reuse the [M115 menu review](../115-menu-paste/review.md) and its decision to allow overlap, preserve gaps and grow the destination.

## Expected behavior

Paste needs a selection and a snapshot. A single destination pixel supplies the top-left origin. Copy six positions spanning two cells, with one gap in the top row and a detached zero below. An overlapping paste must read original values. At (21,7) the last three colored pixels require another column. The selected zero at (21,9) alone requires another row. Expect 4 × 2 tiles, including empty cells, and a single Undo for growth and paint. Identical retries must preserve history.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 capture paced X11 frames. Try Paste before copying, select x = 5–10 at y = 3, Ctrl-click (7,3) out and (5,5) in, copy and deselect. Try Paste again. Paste at (6,3), undo and branch at (21,7). Repeat, undo and redo. Save after denied write and retry in S01, normally in S02. Clear the sheet after saving, cancel then confirm discard by closing or opening B, reopen A and compare complete manifests.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Overlap, gaps and expansion worked at both sizes. S03–04 verified both missing prerequisite hints (R02). |
| Undo | Pass | Frame 16 restored the seam. Frame 20 removed both new dimensions and the ink in one step. |
| Redo | Pass | Frame 21 restored the expanded sheet after a repeated paste. |
| Save | Pass | All 70 on-disk snapshots matched the initial or expected saved manifest. The transition occurred at frame 23 in S01 and 22 in S02. |
| Discard changes | Pass | Cancel preserved the cleared drawing. Confirm and reopen restored the saved paste in both runs. B stayed byte-identical to the example. |
| Runtime calls | Pass | Source trace below checked against desktop results and focused Go tests. |
| Package imports | Pass | Verified direct dependencies with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Frames 14 and 18 showed “Sheet updated.” S01–02 retained old messages in frames 5 and 12. S03–04 showed the matching hints. |
| Repeated work | The second destination reused the snapshot after deselection and Undo. |
| Undo unit | One command covered all six selected positions and both dimensions. |
| Repeated activation | Frame 19 showed “Pixels already match”. One Undo still removed the expansion. |
| Cancellation and focus | Escape cleared selection without losing the clipboard. Search kept focus in S03–04, but desktop input inserted the shortcut letter. The handler excludes confirmation dialogs by inspection. |

S03 and S04 repeat the shortcut checks after R02 at wide and compact sizes. Expect a copy hint before Copy, a destination hint after deselecting, no canvas action in Search and successful Paste after selecting a destination.

S05 and S06 repeat S03 and S04 after filtering the desktop shortcut letter. Verify that the query stays “def” in frames 18 and 19.

## Scenarios

### S01 — Overlap and save retry at 1160 × 820

**Steps** Follow the validation method. Deny directory writes, save, restore permissions and retry. Delete all pixels, cancel Close, then close with discard and reopen A.

![Wide paste, growth, save retry and discard](S01.gif)

**Result** Pass. The overlapping row used the copied values across the mirrored seam. The denied save left A intact. The saved third tile ended in indices 2, 3, 4, preserving the gap at x = 23. The fourth began its last row with 5, 3, 2. All four lower cells were blank.

### S02 — Expansion and project replacement at 848 × 620

**Steps** Repeat the same paste sequence, save normally and clear all pixels. Cancel opening B, then confirm replacement and reopen A.

![Compact paste, growth and project replacement](S02.gif)

**Result** Pass. The compact editor restored the same 4 × 2 matrix. B opened with its own artwork. No deletion reached disk.

### S03 — Paste hints and Search at 1160 × 820

**Steps** Try Ctrl+V before copying and after deselecting the copied shape. Select the corner, paste twice, undo and press Ctrl+V in Search after typing “def”.

![Wide paste hints and stray shortcut character](S03.gif)

**Result** Partial. Both prompts appeared. Repeat Paste left one growth edit to undo. Search received “defv” instead of “def” in frame 19.

### S04 — Paste hints and Search at 848 × 620

**Steps** Repeat S03 in the compact layout, checking both status text and the focused query.

![Compact feedback and extra letter in Search](S04.gif)

**Result** Partial. Both messages fit. Frame 19 reproduced the extra “v”. Neither run wrote the project.

### S05 — Search after desktop input fix at 1160 × 820

**Steps** Repeat S03 with desktop shortcut filtering. Compare the query before and after Ctrl+V.

![Wide hints, paste, undo and unchanged search query](S05.gif)

**Result** Pass. Both hints appeared. Paste grew the matrix, one Undo restored its size and Search kept “def”.

### S06 — Compact Search after desktop input fix at 848 × 620

**Steps** Repeat S04 with the same build. Compare the status bar, dimensions and focused query.

![Compact paste hints and unchanged search query](S06.gif)

**Result** Pass. The compact layout showed both hints. Frames 18 and 19 retained “def”. All 80 snapshots across S03–06 matched the original on-disk project.

## Code and packages

The [shortcut](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) dispatches through [command eligibility](../../../../internal/smsengine/gui/editor/tiles/commands.go). [Paste](../../../../internal/smsengine/gui/editor/tiles/paste.go) skips holes and records outside coordinates even for zero ink. [Sheet painting](../../../../internal/romkit/tile/sheet_paint.go) grows the matrix. The [editor](../../../../internal/smsengine/gui/editor/tiles/sheet.go) commits the result and Paste reselects the shape.

```mermaid
sequenceDiagram
    participant UI as Tiles shortcut
    participant E as Tiles editor
    participant P as tile.Project
    alt Missing clipboard or selection on idle canvas
        UI->>E: Report prerequisite hint and return
    else Enabled
        UI->>E: Execute tile.browser.paste
    end
    opt Command executed
    E->>E: pastePixels from selection.Min and clipboard mask
    alt Changed pixels or outside coordinates
        E->>P: PasteSheet
        P-->>E: Updated project or error
        E->>E: reviewSheet and commit on success
    else Identical
        E->>E: Report Pixels already match
    end
    opt Successful or identical
        E->>E: selectPatch
    end
    end
```

```mermaid
flowchart LR
    W[gui/editor] --> E[gui/editor/tiles]
    W --> T[romkit/tile]
    E --> T
    E --> C[command]
    E --> H[smsengine/history]
    W --> H
    E --> I[frontend/interaction]
    W --> I
```

Focused Go checks passed in the Tiles editor, parent editor and tile packages for shape growth, destination origin, clipboard snapshots, mirrored seams, zero extent and workspace history.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Add a shortcut regression where only a detached zero requires the new row. Assert the retained gap, selected mask and single Undo after repeating Paste. | gui/editor/tiles | Implemented | [TestPasteShortcutDetachedZeroGrowsRow](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) passed. S03 and S04 show one Undo after repeat. |
| R02 | Workflow | On the canvas, show “Copy pixels or tiles first” for an empty clipboard and “Select where to paste” for a missing destination. Leave text input alone. | Tiles Editor | Implemented | [Canvas hints](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) and [desktop shortcut filtering](../../../../internal/frontend/ui/input.go) verified in [S05](S05.gif) and [S06](S06.gif). |

## File review

See S05 and S06 for the revised prompts and Search behavior.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implemented that.” Interpreted as a request to implement both suggestions. Added the shortcut regression and prerequisite hints. S03–04 exposed an extra typed letter in Search. S05–06 verified the fix.
