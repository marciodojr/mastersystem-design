# M116 · Pencil (`pencil`)

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Draw one continuous line across two neighboring tiles, save it and discard a later edit.

## Starting point

Revision `3fe2faba` with the local Fit and Fill updates. Linux Xvfb with separate home, library and disposable copies of gotiles and gopickuproom per run. On a clean 3 × 1 gotiles sheet use three references to gem 1, the middle one flipped horizontally. Start with empty history, no selection and primary index 1. Keep the original manifest.

## Control

Tiles → Editor → Pencil (`tile.editor.pencil`). Use the toolbar or B, then left-drag on the zoomed sheet. Release commits the stroke.

## Expected behavior

Drag across two tiles and verify one committed stroke. Draw at y = 7 from x = 2 through 11 inclusive, in either direction. Expect ten displayed pixels, no gaps, one Undo and no changes to the third copy, original pattern, palettes or map. Escape rolls back an active stroke. Retracing with the same ink should add no history.

## Validation method

S01 at 1160 × 820 uses the toolbar, a forward drag, denied Save, retry and window close. S02 at 848 × 620 uses B, a reverse drag and project replacement. Capture both with xdotool. Cancel the first stroke, repeat, retrace, pause, undo and redo. Compare full manifests before and after Save. Draw a dot, undo, draw elsewhere and try Redo. Cancel discard, check keyboard input, confirm discard and reopen. Compare the reopened project with the saved file.

S03 (wide) and S04 (compact) use the same fixture with the new size controls. Compare the [wide](size-wide.png) and [compact](size-compact.png) layout previews. Keep the toolbar and canvas fixed and put size choices below the inks in the scrollable Colors panel. Changing tip size affects the session only. Check both tooltips, a 3 × 3 click across the seam, Undo, Redo, Escape during a drag, Save and reopen with the default size.

S05 and S06 repeat S03 and S04 after replacing the presets with a Painting stepper. Increase to 3, decrease to 2, then return to 3. Confirm size changes are clean and the exact saved indices match the earlier runs.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 and S02 show a live continuous stroke. Hover shows Pencil and B. |
| Undo | Pass | One Undo removes all ten pixels even after retracing the line. |
| Redo | Pass | Redo restores the line. A replacement dot after Undo prevents the first dot returning. |
| Save | Pass | S01 retries a denied save. Both projects match the complete expected data after Save. |
| Discard changes | Pass | Cancel preserves the draft. Confirming close or replacement discards the dot and preserves the line on reopen. |
| Runtime calls | Pass | The static trace below agrees with the gesture, revision and notification tests. |
| Package imports | Pass | Direct edges checked using go list on editor and editor/tiles. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Each pointer sample extends the line before mouse-up. Escape removes the preview. |
| Repeated work | GridLine fills gaps between samples. A same-ink pass still visits the pixels but skips PaintSheet on release. The notification test checks one delivery for a committed drag. |
| Undo unit | One changed drag gives one revision. A temporary repeat test compared history snapshots. Shared search history was checked separately. |
| Repeated activation | Both runs immediately retrace the same pixels in reverse and pause. Undo removes the original stroke. Save can retry after failure. |
| Cancellation and focus | Escape cancels the held drag. M works after cancelling discard. Tool switching and modal interruption have separate tests. OS focus loss was not exercised. |

## Scenarios

### S01 — Toolbar Pencil and close at 1160 × 820

**Steps** Press M, hover and click Pencil. Drag from (2,7) through (8,7) to (11,7), press Escape while held and release. Repeat without Escape, retrace and pause. Undo and redo. Deny directory writes, click Save, restore access and use Ctrl+S. Click (22,7), undo, click (18,7) and try Redo. Cancel close, press M, close again, discard and reopen.

![Pencil across a mirrored seam, denied save, retry and close](S01.gif)

**Result** Pass. Escape restored the gems. One Undo removed the committed line. The failed write preserved the initial bytes. Retry persisted only the line. The later branch kept only the second dot until discard.

### S02 — Keyboard Pencil and project replacement at 848 × 620

**Steps** Press M, hover Pencil and press B. Reverse S01’s endpoints. Cancel, repeat, retrace, undo, redo and save. Repeat the dot sequence. Open the replacement project, cancel discard and press M. Retry, discard and reopen the first project.

![Reverse Pencil stroke with B, history and project replacement](S02.gif)

**Result** Pass. The reverse drag saved the same ten indices as S01. Reopening restored the line without either dot. The replacement project stayed unchanged.

### S03 — Initial preset design at 1160 × 820

**Steps** Hover Pencil, select the 3 px preset and click (7,3). Undo and redo. Cancel a wider drag with Escape. Save and reopen.

![Initial wide preset design](S03.gif)

**Result** Pass. The 3 × 3 square crosses the seam. The preset controls were superseded by S05.

### S04 — Initial preset design at 848 × 620

**Steps** Activate Pencil with B and repeat S03.

![Initial compact preset design](S04.gif)

**Result** Pass. Both tooltip and footprint fit. S06 shows the final control.

### S05 — Painting stepper at 1160 × 820

**Steps** Hover Pencil and select it. Use + twice, − once and + again. Hover the size. Click (7,3), undo and redo, then cancel a drag from (3,5) to (12,5). Save and reopen.

![Painting size controls, 3 px click and Escape at wide size](S05.gif)

**Result** Pass. The square covers x = 6–8 and y = 2–4. Only those indices were targeted. One Undo restores the gems. Escape cancels the second stroke. Reopening keeps the square and resets size to 1 px.

### S06 — Painting stepper at 848 × 620

**Steps** Use B and repeat S05 in the compact window. Check both size limits in the inspector test.

![Compact Painting stepper with hover hints and a single click](S06.gif)

**Result** Pass. The value and three hints fit. Both saved manifests matched the original plus the expected two independent occurrences. The untouched third gem retained its ID.

## Code and packages

The [Painting stepper](../../../../internal/smsengine/gui/editor/tiles/inspector.go) changes the session size only. Hover and painting share tipBounds. Each GridLine sample covers that square through the existing selection and growth checks. [Inspector tests](../../../../internal/smsengine/gui/editor/tiles/inspector_test.go) cover sizes 1–8, limits and clean history. TestPencilThickness covers a mirrored seam, secondary ink, cancellation, a disconnected mask, growth and the shared 8 px Eraser tip. The [Eraser follow-up](../116-editor-eraser/review.md) supersedes the Pencil-only size label in S05 and S06.


[Canvas input](../../../../internal/smsengine/gui/editor/tiles/canvas.go) converts the pointer to displayed coordinates. [UpdateAt](../../../../internal/smsengine/gui/editor/tiles/editor.go) samples the release position before ending the gesture. [Stroke handling](../../../../internal/smsengine/gui/editor/tiles/pixels.go) interpolates with [GridLine](../../../../internal/edit/grid.go) and restores the prior pixels on cancellation. [finishPixels](../../../../internal/smsengine/gui/editor/tiles/sheet.go) sends changed pixels to [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go). [EditSheet](../../../../internal/romkit/tile/sheet_edit.go) handles the mirrored occurrence.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant E as edit
    participant R as ROMKit
    W->>T: Pencil press and startStroke
    loop Pointer changes cell
        T->>E: GridLine from last sample
        E-->>T: Visit displayed pixels
    end
    alt Escape
        T->>T: Restore stroke snapshot
    else Release with no differences
        T->>T: Drop stroke without revision
    else Changed release
        T->>R: finishPixels calls PaintSheet
        R-->>T: Updated sheet
        T->>T: commitSheet and markDirty
        T-->>W: One history revision
        W->>T: Restore on Undo or Redo
        W->>W: Save or discard subsequent draft
    end
```

Direct imports are shown below. The workspace owns [history](../../../../internal/smsengine/gui/editor/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    T --> I[frontend/interaction]
    T --> U[frontend/ui]
    T --> E[internal/edit]
    T --> R[romkit/tile]
```

Compare the entire saved manifest to the initial one with just these changes. Give the first two cells sheet-only IDs 2 and 3 and advance the next ID to 4. Copy gem 1 into each new pattern. Set row 7 to ink 1 at stored columns 2–7 on the left and 4–7 in the mirrored cell (15 minus displayed x). The third cell retains ID 1. Compare every captured manifest to the initial bytes before successful Save and saved bytes afterward.

Run `EGL_PLATFORM=x11 go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/romkit/tile -run 'Pencil|SheetStroke|StrokeNotifies|FilteredStroke|SharedSearchHistory|SheetEditOrientations'`. The [sheet](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go), [gesture](../../../../internal/smsengine/gui/editor/tiles/commands_test.go) and [notification](../../../../internal/smsengine/gui/editor/tiles/changes_test.go) tests passed alongside a temporary Go overlay that repeated the seam stroke and compared revisions and complete history snapshots.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Extend TestSheetStroke to retrace with the same ink and assert unchanged revision and history before Undo. | Tiles tests | Implemented | [TestSheetStroke](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) passed with permanent retrace assertions. This covers the sheet commit path as well as the existing notification test. |
| R02 | Workflow | Expand the Pencil tooltip to “Pencil · Drag to draw · Esc cancels the stroke” and keep B. | Tiles toolbar | Implemented | [Pencil label](../../../../internal/smsengine/gui/editor/tiles/ui/toolbar.yaml) verified in [S05](S05.gif) and [S06](S06.gif). |

## File review

The final controls appear in S05 and S06.

**Reviewer notes**

**Feedback log**

F01 · Chat · “besides these suggestions also implement the possibility to increase pencil thickness to be able to paint muitiple pixels in one click.” · Implemented R01 and R02 plus square Pencil tips. S03–S06.

F02 · Chat · “change the Colors panel to Painting and add a stepper there” · Replaced the initial presets with a 1–8 px stepper in Painting. Verified in S05 and S06.
