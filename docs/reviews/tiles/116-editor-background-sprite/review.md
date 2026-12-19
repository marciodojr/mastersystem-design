# M116 · Background / Sprite

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Compare one drawing as background and sprite artwork, switch tile sets, then paint in Sprite and verify the same index in Background. Save a single mark and discard another.

## Starting point

At `79a99beb` with local selection, transform and Shift updates, open a disposable gotiles project A with a nested gopickuproom B, a private library and an isolated X11 EGL session under Xvfb. Start saved with no history or selection in Pencil, primary 1 and secondary 0. Repeat tile 1 across a 3 × 1 sheet using slots 0, 1, 0. Set its left half to 0 and right half to 4. Use the original palette and an alternate with inks 0, 1 and 4 set to yellow, green and red. Add a second one-cell set for tab checks.

## Control

Tiles → Editor → Background and Sprite, in the canvas header. Click either button while viewing a sheet. No default shortcut.

## Expected behavior

Background displays assigned colors including ink 0. Sprite displays palette 1 everywhere and marks 0 with a checkerboard. The canvas, 1:1 preview and active colors should agree. Preview choice belongs to the tab. Switching must leave project pixels, assignments, history and disk alone. One pencil click adds one edit. Background should show the saved index in its original slot.

## Validation method

S05 repeats compact preview inspection with Painting closed and Preview explicitly expanded. Compare the 1:1 pixels in both modes and return to Background.

Use paced desktop captures at 1160 × 820 and 848 × 620. S01 and S02 compare the two views and active colors, repeat a switch, reveal the 1:1 preview and change tabs. S03 and S04 interleave painting with switches, Undo, Redo and branching. Check a denied save and retry at full width, discard by close or replacement and reopen. Compare complete manifests and sampled colors.

Use colors 0, 63 and 48 for indices 0, 1 and 4 in Primary. Clone that palette as Alternate with the three indices set to 15, 12 and 3. Assign palette assets 1 and 2 to the sheet, leaving both game slots at 1. Tile 2 in Other is solid ink 2. This distinguishes the tile set’s second palette from the game slot.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01, S02 and S05 confirmed the swatches, view per tab and 1:1 colors. S08 and S09 verify the revised hint placement. |
| Undo | Pass | Changing views did not consume Undo. S03 and S04 removed the previous mark in Background. |
| Redo | Pass | Switching to Sprite retained Redo. Another mark replaced the undone branch. |
| Save | Pass | S03 retry and S04 normal save persisted one ink index. Reopened files started in Background. |
| Discard changes | Pass | Cancel retained the second mark. Confirmed close and replacement removed it. |
| Runtime calls | Pass | Desktop color samples, full manifests and focused tests support the source trace. |
| Package imports | Pass | Direct edges checked with go list. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | The canvas, swatches and open Preview changed together. Before R02 the floating hint covered part of the swatches in both layouts. |
| Repeated work | Clicking Sprite twice and pausing kept Sprite active. Repeated mode changes caused zero project revisions in the focused test. No disk writes were observed. |
| Undo unit | Each pencil edit produced one step. [TestSheetSearchAndPaintShareHistory](../../../../internal/smsengine/gui/editor/sheet_test.go) covers search focus and both edit orders. |
| Repeated activation | No key binding for these buttons. Repeated activation was idempotent. Switching tabs preserved the separate choices. |
| Cancellation and focus | The switch has no pending draft. S03 and S04 cancelled discard and retained the edit. S01 and S02 returned from Other with the original view active. |

## Scenarios

S06 and S07 retain the baseline from an older binary. S08 and S09 repeat the hover check with the updated build. Inspect both active inks with Background and Sprite selected. Expect no edits.

### S01 — Compare both palettes and tabs at 1160 × 820

**Steps** Hover over both buttons. Click Sprite twice, then Background and Sprite. Compare the Painting colors and Preview. Open Other in Project tile sets, return to Default Tile Set and press Undo.

![Mixed background colors become a sprite checkerboard and the second sheet retains its own mode](S01.gif)

**Result** Pass. Background showed black/blue, yellow/red and black/blue pairs. Sprite used red for index 4 in all three cells and a checkerboard for index 0. The primary swatch changed from white to green and secondary from black to checkerboard. Other opened in Background. Returning restored Sprite. Undo made no change.

### S02 — Compact tabs and active colors at 848 × 620

**Steps** Repeat S01, collapsing Painting after checking both active swatches. Check Preview visibility and switch to Other and back.

![Compact color switch and independent views in the tile set tabs](S02.gif)

**Result** Partial. Colors and tab behavior matched S01. Preview starts collapsed at this height. Closing Painting left Preview closed. S05 completes the 1:1 comparison.

### S03 — Paint across view changes and discard on close at 1160 × 820

**Steps** In Sprite, paint (1,2) with primary index 1. Switch to Background and undo. Return to Sprite, redo, undo, paint (2,3) and try Redo. Deny writes to A and click Save. Restore permissions, press Ctrl+S and add (2,5). Close, cancel, close again and confirm discard. Reopen A, zoom and choose Sprite.

![One mark seen in two palettes, failed Save, retry and reopening after discard](S03.gif)

**Result** Pass. Index 1 appeared green in Sprite and white in Background. Undo and Redo targeted the mark. Denied Save preserved the dirty state. After retry and discard, only (2,3) survived. The first cell retained slot 0.

### S04 — Painting and replacement at 848 × 620

**Steps** Repeat the S03 history branch and save normally. Add (2,5), open B and cancel discard. Repeat and confirm. Verify B, then reopen A and switch to Sprite.

![Compact undo and redo across palettes followed by project replacement](S04.gif)

**Result** Pass. Cancelling retained the second mark. Confirming opened B. A reopened with just the saved mark, white in Background and green in Sprite.

### S05 — Open the compact 1:1 preview at 848 × 620

**Steps** Collapse Painting, expand Preview, move off the buttons and inspect Background. Switch to Sprite and back, leaving the pointer clear after each click.

![Compact actual-size preview follows the two canvas views](S05.gif)

**Result** Pass. Every pixel of the 24 × 8 preview matched the assigned background colors, the Sprite checkerboard and palette 1, and the restored Background.

**Supporting checks** Matched the 192 pixels in each sampled actual-size preview at both widths. Checked every zoomed pixel at key history and reopen steps and sampled both active swatches. Compared all 77 manifest snapshots with original or saved bytes. The only saved change in S03 and S04 was a new independent first-cell reference to sheet-only pattern 3, index 1 at offset 26, and the next ID. Other cells, set and game palette assignments, palette colors and B remained unchanged.

Focused tests passed for preview, tabs, shared history and palettes in Tiles and workspace. The tilepreview package has no standalone tests. [TestSheetPreviewIsPerTabAndReadOnly](../../../../internal/smsengine/gui/editor/tiles/sheet_preview_test.go) verifies selection, history, rejected slot edits, per-tab state and restoration after a Sprite edit.

### S06 — Original hint position at 1160 × 820

**Steps** Zoom, hover both buttons, choose Sprite, hover both again and return to Background.

![Original wide hints extend over the active swatches](S06.gif)

**Result** Partial. The capture script launched an earlier binary. The hint overlapped Painting. S08 repeats this run with the rebuilt editor.

### S07 — Original hint position at 848 × 620

**Steps** Repeat S06 in the compact window and compare the active swatches during hover.

![Compact baseline with the old hint position](S07.gif)

**Result** Partial. The same earlier binary reproduced the overlap. S09 supersedes this run.

### S08 — Unobstructed active colors at 1160 × 820

**Steps** Repeat S06 with the rebuilt editor. Compare both swatches with and without the hints in each preview mode.

![Hints appear above the wide preview buttons and both active inks remain visible](S08.gif)

**Result** Pass. The hints appeared above the buttons. Painting showed white and black in Background, then green and checkerboard in Sprite. Hovering either button kept the swatches visible.

### S09 — Unobstructed active colors at 848 × 620

**Steps** Repeat S08 at compact width. Check the full Sprite hint and both active inks.

![Compact hints fit above the controls while Painting remains visible](S09.gif)

**Result** Pass. Both hints fit. Pixel comparisons of the swatch row found no changes between hover targets in either mode at both widths. All 20 follow-up manifest snapshots matched the starting project.

**Supporting checks** [TestSheetPreviewRendering](../../../../internal/smsengine/gui/editor/tiles/sheet_render_test.go) runs the inspector inside an isolated Ebitengine loop. It compares all 192 preview pixels and samples both active inks in Background, Sprite and Background again. A temporary Go overlay removing the checkerboard caused the test to fail at the first transparent pixel. The normal test passed with the checkerboard present.

## Code and packages

This trace follows source code and checked outcomes. Calls were not instrumented.

- [previewButtons](../../../../internal/smsengine/gui/editor/tiles/layout.go) positions both controls. [pixelInput and drawTileCanvas](../../../../internal/smsengine/gui/editor/tiles/canvas.go) update the current sheet’s sprite flag and render the appropriate palette. The switch stops before history.
- [switchTab](../../../../internal/smsengine/gui/editor/tiles/sheet_tabs.go) stores the flag with the camera. [openSheet, sheetPalette and drawSheetPreview](../../../../internal/smsengine/gui/editor/tiles/sheet.go) restore that state and resolve each displayed bank. [Painting](../../../../internal/smsengine/gui/editor/tiles/inspector.go) draws active inks with [checkerboard helpers](../../../../internal/frontend/tilepreview/transparency.go).
- Sprite painting keeps the selected index in resolveInk. finishPaint commits through [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go). The workspace owns [history](../../../../internal/smsengine/gui/editor/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard](../../../../internal/smsengine/gui/editor/workspace_dialog.go).

```mermaid
sequenceDiagram
    actor A as Artist
    participant T as Tiles
    participant P as tilepreview
    participant R as ROMKit tile
    participant W as Workspace
    A->>T: Choose Sprite
    T->>T: Set current sheet flag
    T->>P: Draw palette 1 with transparent zero
    T-->>A: Canvas, active inks and 1:1 preview
    A->>T: Switch tabs and return
    T->>T: Restore per-tab view without editing
    alt Assign slot in Sprite
        T-->>A: Slot editing unavailable
    else Paint in Sprite
        T->>R: PaintSheet with selected index
        R-->>T: Updated pixels and original slot
        W->>T: Observe edit revision
        A->>T: Switch to Background
        T->>P: Draw assigned colors including zero
        A->>W: Undo or Redo
        W->>T: Restore pixels in current view
        A->>W: Save and discard a later edit
    end
```

Selected direct imports verified with `go list -json ./internal/smsengine/gui/editor ./internal/smsengine/gui/editor/tiles`. The workspace observes edits through callbacks.

```mermaid
flowchart LR
    W[gui/editor] --> T[editor/tiles]
    W --> H[smsengine/history]
    T --> H
    T --> R[romkit/tile]
    T --> P[frontend/tilepreview]
    T --> U[frontend/ui]
    T --> I[frontend/interaction]
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Add a rendering regression for mixed palette assignments, transparent zero and both active inks. Check the actual-size image against expected colors in each mode. | editor/tiles | Implemented | [TestSheetPreviewRendering](../../../../internal/smsengine/gui/editor/tiles/sheet_render_test.go) passed and detected a deliberately omitted checkerboard in a temporary overlay. |
| R02 | Workflow | Use [PlaceHintAbove](../../../../internal/frontend/ui/hint.go) for these two header buttons so the artist can see both active inks while hovering. | Tiles canvas | Implemented | [Canvas hint placement](../../../../internal/smsengine/gui/editor/tiles/canvas.go) verified in S08 and S09. |

## File review

Do both hints leave the active inks easy to compare in S08 and S09?

**Reviewer notes**

**Feedback log**

F01 · Chat · “implement them.” · R01 and R02 implemented and verified. See the rendering test and S08–S09.

F02 · Chat · “continue” · Proceed to Select all following verification.
