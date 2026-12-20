# M118 · Repeated stroke

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Paint twice on the same mirrored occurrence, retrace a mark and grow the sheet. Save the expanded drawing and discard a later branch.

## Starting point

Revision feb2d48f with local changes through Independent drawing. Linux Xvfb with EGL_PLATFORM=x11 and private settings and library. Copy gotiles into A and gopickuproom into A/B. Start clean in Tiles with no selection, empty history and one-pixel Pencil index 1. A contains a 3 × 2 sheet with an asymmetric pattern, blank and horizontal flip above a quarter turn, blank Step and flipped Idle. The four painted positions share ID 1. Blank ID 2 is sheet-only. Record A before launch.

## Control

Tiles → Editor → Sheet → Pencil. Press and release on Idle at displayed pixel (19, 11), paint the adjacent pixel and repeat it. Draw in the outer grid to the right.

## Expected behavior

The first stroke should isolate Idle once. The next should reuse its private reference. Retracing should do nothing. Each distinct release should undo independently. Adding a column should create one blank above one painted tile. Keep all prior references except Idle, both transforms, the groups, palettes and the single allocated slot. Only Save should write disk.

## Validation method

S01 at 1160 × 820 checks denied Save, retry and Close. S02 at 848 × 620 checks Open. Use paced X11 frames with pointer rings. Check hover, held and released feedback, Undo and Redo after retracing and growth, branching, cancelling discard, discard and reopening. Compare complete manifests and probe allocation and cancellation independently.

S03 and S04 press twice at the same screen position just past the right edge. Check whether the first new mark stays under the pointer and whether a stationary repeat creates another column. Undo once and inspect the dimensions.

S05 and S06 repeat stationary clicks on the right, bottom, left and top edges, then check Undo and Redo at 1160 × 820 and 848 × 620.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S05 and S06 verify stationary retracing on all four edges. S01–S04 retain the original failure evidence. |
| Undo | Pass | Retracing added no step. Undo removed the second distinct pixel, then in a separate check reversed growth. Undo in S03 and S04 removed the accidental fifth column. |
| Redo | Pass | Redo restored the second pixel and later the growth. A different mark after Undo replaced the previous redo branch. |
| Save | Pass | S01 retained Unsaved after a denied write and succeeded on retry. Both complete runs reopened at 4 × 2 with the expected artwork. |
| Discard changes | Pass | Cancelling Close or Open kept the branch and accepted M. Discard and reopen restored the saved four columns. |
| Runtime calls | Pass | The input probe checked all eight orientations, revisions, identities, cancellation and allocation. Source inspection explains the coordinate shift. |
| Package imports | Pass | Direct edges checked with go list for editor, editor/tiles and romkit/tile. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Idle showed the two new marks and their distinct coordinates. The new mark stays under the yellow pointer ring in S05 and S06. |
| Repeated work | In the probe, ten retraces produced no new revision or stored entry. Twenty stationary held samples followed by deactivation committed nothing. |
| Undo unit | One release per changed stroke. TestSheetSearchAndPaintShareHistory covers both focus orders. |
| Repeated activation | Repeating in bounds was harmless. After the fix, a second stationary click after growth adds no edit. Pencil has no separate confirmation shortcut. Save retry succeeded. |
| Cancellation and focus | The probe discarded an unfinished growth stroke on deactivation. TestPencilGestureSwitchAndModal covers switching tools and modal input. |

## Scenarios

### S01 — Repeat a mirrored mark and save at 1160 × 820

**Steps** Zoom in, hover and paint (19, 11) in Idle. Paint (20, 11) twice. Undo and redo. Click (25, 11) to the right, undo and redo growth. Deny folder writes for the first Save and restore access before retrying. Undo, paint (19, 12) and try Redo. Close, cancel, press M, then close and discard. Reopen A and zoom.

![Two distinct marks, retrace, growth, Save retry and Close](S01.gif)

**Result** Partial. The mirrored occurrence kept both marks after Redo. The sheet grew to 4 × 2, with a blank above the new mark. At 10× the right edge of the original blue artwork moved left by 80 screen pixels. The saved four-column project survived discard.

### S02 — Repeat and replace the project at 848 × 620

**Steps** Repeat through growth and Redo. Save normally and create the same branch. Open B, cancel, press M, repeat Open and discard. Check input in B, reopen A and zoom.

![Compact Pencil edits, growth, history and project replacement](S02.gif)

**Result** Partial. The same original edge moved left by 72 screen pixels at 9×. The saved project matched S01. B remained intact.

### S03 — Click twice without moving at 1160 × 820

**Steps** Zoom to 5× and hover just beyond the right edge. Press, pause and release twice without moving the pointer. Inspect the result and undo once.

![Fixed pointer paints two columns in the wide window](S03.gif)

**Result** Fail. The first mark was at (31, 11). The next landed at (39, 11). The sheet grew from three to four to five columns. One Undo returned to four. A retrace should have left one mark and a single Undo should have restored three columns.

### S04 — Click twice without moving at 848 × 620

**Steps** Repeat at 7×. Watch the yellow ring as the first mark moves left after release.

![Fixed pointer paints two columns in the compact window](S04.gif)

**Result** Fail. The two clicks landed at (27, 11) and (35, 11). The same extra column appeared. Both repeat-only runs used temporary copies and left disk unchanged.

### S05 — Repeat on all four edges at 1160 × 820

**Steps** Zoom to 7×. Click twice without moving just beyond the right edge. Move away, undo, redo and undo again. Repeat below the drawing, then to its left and above it.

![Repeated clicks, Undo and Redo on four edges at 1160 × 820](S05.gif)

**Result** Pass. Each pair produced one white mark and a single expansion. One Undo restored the original sheet. Redo put the mark at the same screen position. All 384 original pixel centers stayed fixed. The sampled Redo and first-growth images matched, as did both Undo images. The project file stayed byte-identical.

### S06 — Repeat on all four edges at 848 × 620

**Steps** Zoom to 6×. Click twice without moving just beyond the right edge. Move away, undo, redo and undo again. Repeat below the drawing, then to its left and above it.

![Repeated clicks, Undo and Redo on four edges at 848 × 620](S06.gif)

**Result** Pass. Each pair produced one white mark and a single expansion. One Undo restored the original sheet. Redo put the mark at the same screen position. All 384 original pixel centers stayed fixed. The sampled Redo and first-growth images matched, as did both Undo images. The project file stayed byte-identical.

## Code and packages

[UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) routes the pointer through [cell and pixelInput](../../../../internal/smsengine/gui/editor/tiles/canvas.go). [startStroke](../../../../internal/smsengine/gui/editor/tiles/pixels.go) captures displayed pixels. The [gesture](../../../../internal/edit/gesture.go) finishes on release. [finishPaint](../../../../internal/smsengine/gui/editor/tiles/sheet.go) calls [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go). [EditSheet](../../../../internal/romkit/tile/sheet_edit.go) reverses the transform and isolates a shared pattern once. The next stroke writes into that private pattern. Growth uses [sheet-only storage](../../../../internal/romkit/tile/sheet_storage.go).

The original shift came from [layoutForMode](../../../../internal/smsengine/gui/editor/tiles/layout.go). Growing from three columns to four reduces the left drawing margin from 15 tiles to 14. Retaining the old numeric scroll offset moved the artwork by eight logical pixels.

[recordGrowth and reloadSheet](../../../../internal/smsengine/gui/editor/tiles/sheet.go) now account for the changed margin and any prepended rows or columns. The editor uses the same canvas positioning logic as zoom. The [tile checkpoint](../../../../internal/smsengine/history/checkpoint.go) keeps per-sheet growth in memory. [History restoration](../../../../internal/smsengine/gui/editor/tiles/history.go) uses the difference to reverse or replay the shift without writing view data into the project.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant G as Gesture
    participant P as Tile project
    W->>T: Pointer mapped through current inset
    T->>G: Begin Pencil
    G-->>T: Preview displayed pixels
    alt Cancel
        G-->>T: Restore scratch copy
    else Unchanged retrace
        G-->>T: Release without publishing
    else Changed release
        T->>P: PaintSheet and EditSheet
        alt Shared occurrence
            P->>P: Store one independent pattern
        else Private occurrence
            P->>P: Update existing pattern
        end
        opt Outside mark
            P->>P: Expand rectangle and add missing cells
        end
        alt Invalid result
            P-->>T: Reject and reload
        else Valid
            P-->>T: Validated project
            T->>T: Adjust for new inset and origin at current zoom
            T-->>W: Publish one history edit through callback
            W->>T: Undo or Redo snapshot
            W->>W: Save or retain dirty state for retry
            W->>W: Discard later branch on Close or Open
        end
    end
```

```mermaid
flowchart LR
    W[smsengine/gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> E[edit]
    T --> U[frontend/ui]
    T --> P[romkit/tile]
```

### Supporting checks

- Compared the 56 captured project snapshots for S01 and S02 against original and saved bytes. The complete saved object matched the expected 4 × 2 sheet. Idle retained its flip, got ID 3 and stored the two marks at offsets 28 and 27. ID 4 was blank and ID 5 held the new mark at offset 25. Next ID was 6. The hardware tile array, slots, original neighbors, groups, palettes, B and private libraries stayed intact.
- The temporary Go probe verified a single split across all eight orientations, one revision per distinct mark, cancellation before growth and no extra hardware slots. Focused [stroke](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go), [growth history](../../../../internal/smsengine/gui/editor/tiles/groups_test.go), [workspace history](../../../../internal/smsengine/gui/editor/sheet_test.go), [orientation](../../../../internal/romkit/tile/sheet_edit_test.go) and [growth validation](../../../../internal/romkit/tile/sheet_paint_test.go) tests passed. The new screen-coordinate regression covers all four edges at both sizes in fit and zoomed views.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Workflow | Keep the painted pixel under the pointer when a stroke grows the sheet. Preserve zoom and account for changes to margins and the sheet origin. | editor/tiles | Implemented | [Canvas positioning](../../../../internal/smsengine/gui/editor/tiles/canvas.go) verified in [S05](S05.gif) and [S06](S06.gif). |
| R02 | Code | Add a permanent screen-coordinate regression that checks the second click, revision count, transformed neighbors, private reference and allocated slots. | editor/tiles | Implemented | [TestSheetRepeatedGrowthAtPointer](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) reproduced the shift before the fix. All 16 combinations now pass. |

## File review

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement” · Anchored automatic painting growth and history restoration. Verified with the screen-coordinate regression and S05–S06 on Linux Xvfb.
