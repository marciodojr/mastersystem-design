# M118 · Room cell

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Retired after M118 feedback

S01 and S02 document the former control at feb2d48f. The code diagrams describe that version. S03–S05 cover the replacement. Generator owns its sample scene, Editor opens the sheet and Map owns playable rooms.

## Process

Pick a visible terrain tile in Room, locate it in Sheet, paint one pixel, and check the assembled scene. Save that edit and discard a later branch.

## Starting point

Revision feb2d48f on Linux X11 EGL under Xvfb, with an isolated home and library per run. A is a disposable gotiles project with the previous Room review’s default terrain insertion saved. B is an untouched nested gopickuproom copy. Start clean on Default Tile Set in Pencil with no selection. Generated has five patterns. The top row references slots 4, 3, 3, 3, 3, 3, 3 and 5, counted from zero.

## Control

Tiles → Editor → Room → left-click a cell in the assembled layout. Room requires a preview layout. The preview has no separate cell shortcut.

## Expected behavior

Picking should identify the owning set and pattern while staying in Room. Sheet should make that pattern easy to locate. Repeated picks and margin clicks should leave artwork and history alone. A subsequent stroke should change only its intended pattern in one undo unit. Save and reopen should preserve that edit and the layout. Cancelling discard should keep the draft and confirming should drop only unsaved work.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 compare cell picks with the layout, switch to Sheet, paint and revisit Room. Check Undo, Redo, Save, failure and retry, branching, cancellation, Close or project replacement, and reopen. Compare manifest snapshots and the rendered views. The GIFs use discrete X11 captures at 800 ms with pointer rings.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Partial | Both sizes found the right set and pattern. Re-picking in the same set reset Sheet from 7× to 1×. The user has to translate “Slot 4” into the third tile of Generated. Sheet gives no visible indication of that target. |
| Undo | Pass | One Undo removed the mark from all six references. No extra Undo was needed for picking. |
| Redo | Pass | Picking the same pattern between Undo and Redo preserved Redo. A new stroke after another Undo replaced the pending edit. |
| Save | Pass | Save changed only pattern index 3, pixel offset 27, from ink 8 to 1. S01 includes a denied write and successful retry. |
| Discard changes | Pass | Cancelling kept the branch. Confirming Close or project replacement left only the saved mark on reopen. |
| Runtime calls | Pass | The temporary input test checked the active set, slot and sheet cell through UpdateAt. The existing missing-slot test checked rejection. |
| Package imports | Pass | Verified the selected direct dependencies below with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Frames 4–6 show the pointer and the change from Default Tile Set to Generated. The Room title changes from Slot 1 to 5 and then 6. No hover label identifies the cell. |
| Repeated work | Frames 7–9 show Slot 4 for two occurrences and the margin click. Each valid click calls openSheet, which rebuilds the sheet even for the same set. The temporary test repeated the same cell with no change in revision. |
| Undo unit | The pick changes the selected index. Only the later Pencil stroke creates an artwork edit. |
| Repeated activation | Press, hold and release left the same slot active. After a pause, switching to Sheet retained the pattern internally. |
| Cancellation and focus | The margin click left the previous pick intact. Escape cancelled each discard prompt and M reached Select pixels. |

## Scenarios

### S01 — Locate a shared pattern and close at 1160 × 820

**Steps** Open Room. Hover and pick the first and last cells of the top row, then columns 1 and 6. Click the left margin. Return to Sheet and zoom from 1× to 7×. Use the known layout to find the third tile. Paint sheet pixel (19, 3) white. Return to Room, undo, pick column 3 and redo. Deny writes, try Save, restore access and retry with Ctrl+S. Return to Sheet. Click seven screen pixels right of the first stroke, undo, click seven screen pixels left of it and try Redo. Inspect Room. Cancel Close once, confirm discard, reopen and pick column 2.

![Wide desktop showing Room picks, Sheet edit, repeated references, save retry and Close](S01.gif)

**Result** Partial. Frames 10–12 show Generated without a marker. Frame 13 confirms tile (2, 0) by Pencil hover. The room changed only at the six expected occurrences, covering 486 screen pixels at 9×. Frame 20 reports the denied save. Frame 21 saves the single change. Only the original saved mark survived Close.

### S02 — Locate the same pattern and replace the project at 848 × 620

**Steps** Repeat the top-row picks and margin click at 5× Room scale. Return to Sheet, zoom, paint (19, 3), undo in Room, pick and redo. Save normally. Repeat the same screen offsets and try Redo. Open B, cancel discard and retry with confirmation. Reopen A and pick column 2.

![Compact desktop showing the same cell mapping, history, save and project replacement](S02.gif)

**Result** Partial. Frames 10–12 have the same missing marker. The 5× scene changed at exactly 150 screen pixels across the same six cells. Frame 20 saved the single change. Reopening A after replacement restored the saved artwork.

### S03 — Open an older project and generate artwork at 1160 × 820

**Steps** Load a copy of A with its previous tileLayout. Open Generated, visit Generator, inspect the sample scene and choose Open in Editor. Undo, redo, save and reopen. Check the previously saved sheet.

![Wide Generator preview and direct editing of the generated sheet](S03.gif)

**Result** Pass. Generated 2 opened directly on the drawing canvas. The saved file had three sets, no tileLayout and unchanged original tiles and sheets. The original Generated set reopened.

### S04 — Check the first compact launch attempt

**Steps** Request 848 × 620 and repeat the generation and save sequence using compact coordinates.

![Window retained its initial dimensions and the compact click missed Open in Editor](S04.gif)

**Result** Fail. Startup restored 1160 × 820 after the resize request. The click missed Open in Editor. The check for a third set caught the error. S05 reissued the resize after startup.

### S05 — Verify the compact editor at 848 × 620

**Steps** Resize after startup, open the previous Generated sheet, generate another candidate, open it in Editor, undo, redo, save and reopen A.

![Compact Generator preview, generated sheet, history and reopen](S05.gif)

**Result** Pass. The two original sheets and their patterns matched on disk. Only Generator showed the sample scene. The older file saved without tileLayout and reopened with three sets.

## Code and packages

[Canvas input](../../../../internal/smsengine/gui/editor/tiles/canvas.go) routes a press to [clickRoomPreview](../../../../internal/smsengine/gui/editor/tiles/preview.go) after scrollbar handling. The layout stores zero-based pattern indices. [SetForSlot](../../../../internal/romkit/tile/catalog.go) resolves the owner. [chooseSet](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go) opens the sheet and [locateCell](../../../../internal/smsengine/gui/editor/tiles/sheet.go) records the first matching tile ID. A room entry alone cannot distinguish multiple sheet cells with the same ID.

```mermaid
sequenceDiagram
    actor Artist
    participant T as Tiles input
    participant R as Room preview
    participant P as Tile project
    participant S as Sheet
    Artist->>T: Click a room cell
    T->>R: clickRoomPreview after scroll handling
    alt Inside layout with a live slot
        R->>P: SetForSlot(layout index)
        P-->>R: Owning set
        R->>S: chooseSet and openSheet
        R->>S: locateCell by tile ID
        R-->>T: Stay in Room, no edit
    else Missing slot
        R-->>T: Report error and keep selection
    else Margin
        R-->>T: Keep selection
    end
    Artist->>T: Return to Sheet
    T->>S: Show current sheet
```

The sequence follows the source and observed state changes. A later stroke crosses the [history boundary](../../../../internal/smsengine/gui/editor/tiles/history.go). [Save](../../../../internal/smsengine/gui/editor/assets.go) reads the [project and layout snapshot](../../../../internal/smsengine/gui/editor/tiles/run.go). Arrows below are direct package imports.

```mermaid
flowchart LR
    E[gui/editor] --> T[gui/editor/tiles]
    E --> H[smsengine/history]
    T --> H
    T --> I[frontend/interaction]
    T --> U[frontend/ui]
    T --> V[frontend/tilepreview]
    T --> P[romkit/tile]
    V --> P
    V --> U
```

### Supporting checks

A temporary Go overlay ran TestRoomCellReview at editor sizes 1160 × 720 and 848 × 520. Six picks including a repeated click and a margin press ended on set 2, active cell 2 and slot index 3. Returning to Sheet preserved that state. Apart from Selected, the history snapshot was identical. The [existing tests](../../../../internal/smsengine/gui/editor/tiles/preview_test.go) for view switching, slot picking and missing slots, clamped pan and removal references passed. The previous [Room review](../118-room/review.md) covers layout absence.

### Sheet zoom and saved data

In both runs frame 12 shows 7×. After the same-set pick in frame 18, the sheet returned at 1× (S01 frame 23, S02 frame 22). The two screen offsets intended for adjacent pixels instead landed on (24, 0) and (10, 0), confirmed by the Pencil readouts. The second edit appeared in twelve room cells, all in the lower three rows. It disappeared after discard. The [same-tab path](../../../../internal/smsengine/gui/editor/tiles/sheet_tabs.go) returns only the sprite setting. Opening that sheet again resets its camera.

All 90 manifest snapshots matched the initial bytes before successful Save or the saved bytes thereafter. Comparing decoded manifests showed no change beyond the single saved ink. Both copies of B matched their original file.

### Compatibility checks after retirement

At feb2d48f plus these changes, disposable copies of all ten example projects produced byte-identical ROMs with the before and after CLI builds. Grimoires produced a 65,536-byte image with SHA-256 `0aad07d41216a0b8d368f21b6eae4ba3901fb7b9af5e680a8dbbd5973056ead5`. The [ROM verification script](../../../../.agents/skills/validate-rom/scripts/check.py) used Genesis Plus GX v1.7.4 20221128, NTSC Master System II, BIOS disabled, and the forest crossing route below.

```sh
python3 .agents/skills/validate-rom/scripts/check.py --banked --expect-kib 64 "$rom" --out "$out" \
  --route 'wait:100 up:32 wait:6 right:128 wait:6 right:24 wait:28 left:24 wait:28 reset:100' \
  --capture 100 272 273 274 275 276 324 376 476
```

All nine frames and the 44.1 kHz stereo recording matched byte for byte, including the transition, return and reset. These checks used emulation only.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Reuse the active sheet when picking another occurrence in that set. Add a permanent test for cross-set picking, repeated picks, zoom, pan, missing slots and unchanged edit history. | gui/editor/tiles | Rejected | F01 retired the control. S01 frame 23 and S02 frame 22 show the zoom reset. Keep 7× and preserve the viewport when the target is already visible. |
| R02 | Workflow | Show the owning set and sheet coordinates on Room hover. On return to Sheet, reveal the picked tile and briefly outline it without changing the drawing selection. | gui/editor/tiles | Rejected | F01 retired the control. Frames 4–12 require knowing that Slot 4 is tile (2, 0). Verify repeated references point to the same tile at both widths. |

## File review

The original navigation issue is superseded by the decision below.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “let’s do that” approved removing the Room switch, cell picker and its navigation controls. The [editor canvas](../../../../internal/smsengine/gui/editor/tiles/canvas.go) stays on the sheet. [Generator](../../../../internal/smsengine/gui/editor/tiles/generation.go) retains the sample preview. [Manifest regression](../../../../internal/romkit/rombuild/patterns_test.go) covers loading an obsolete slot, planning patterns, saving without the field, reopening and rejecting unrelated unknown fields.
