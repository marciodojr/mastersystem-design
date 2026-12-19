# M117 · Primary swatches

[Checklist](../../../milestones/tiles-control-checklist.md#m117) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Paint a two-row color chart using every primary swatch, then check that picking a different ink leaves Redo available and the saved chart intact.

## Starting point

Linux X11 EGL under Xvfb, b6900443 plus preceding local M117 changes. Use private settings, library and disposable gotiles A with nested gopickuproom B. Start from the [Painting fixture](../117-painting-header/review.md) with three cells sharing one pattern, mirrored middle. Also set offset 4 of the source pattern to red so each of the 16 marks changes a pixel. Background, slot 0, Pencil at 1 px, left ink 1, right ink 0, no selection and clean history. Zoom five steps.

## Control

Tiles → Editor → Painting → primary swatches. Left-click indices 0 through F. Each swatch also supports secondary assignment via right-click, covered separately. No direct shortcut per index.

## Expected behavior

Picking updates the left ink and its marker without changing the right ink, history or project. Paint each index at its matching position in the third cell’s first two rows. At release each mark should be a separate edit. Background zero should show palette entry zero. Saving should isolate the edited cell with offsets 0–15 equal to 0–15. Keep all other indices, neighboring cells and palettes unchanged.

## Validation method

S11 isolates event delivery at 848 × 620. Pick 3, inject a 400 ms click entirely inside a deliberate pause of the disposable editor, then repeat on the same pixel without pausing. Compare the X server button state with sampled input, gesture starts and the saved index. This tests a possible failure mechanism only.

S01 at 1160 × 820 checks the complete chart, denied Save and retry, and Close. S02 at 848 × 620 checks the same chart, normal Save and replacement with B. Undo the final mark, choose ink 3 twice, then redo. Save, make a draft, undo and branch. Attempt Redo, cancel discard, confirm and reopen A.

Recordings use paced X11 states at 800 ms per frame. Rings indicate pointer targets. After each stroke sample both ink previews and all 192 displayed pixel centers. Convert each SMS color channel to RGB with levels 0, 85, 170 and 255. Check raw stored indices separately, since matching RGB alone cannot prove index identity. Compare each recorded A manifest with the starting or saved bytes, check the complete expected JSON and compare B with its source.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | [Combined swatch follow-up](../../../milestones/117-colors-and-previews.md) · The left ink and all 16 saved indices matched at both sizes. S03 and S04 of the combined check also repeated the 3/4 transition with fixed press durations. Earlier misses remain recorded below. |
| Undo | Pass | One Undo removed F only. Earlier marks remained. |
| Redo | Pass | Picking 3 twice left Redo available for F. A new stroke replaced the undone branch. |
| Save | Pass | Denied Save left A intact. Retry and normal Save preserved the actual canvas indices, including the two original values in S02. |
| Discard changes | Pass | Escape retained the branch. Close and replacement removed it after confirmation. Each reopened chart matched its save point. |
| Runtime calls | Pass | The recorded desktop behavior and direct input tests exercise the paths below. The sequence is source-derived. |
| Package imports | Pass | Direct dependencies verified with go list. Palette matching remains in ROMKit. |

### Interaction checks

| Check | Observation |
|---|---|
| Immediate feedback | A bottom bar marks the left ink and a side bar marks the right ink. At zero both appear on the same swatch. Some press frames still show the prior preview. The settled left preview matched all 16 picks. |
| Repeated work | Swatch presses assign the index and applicable bank immediately. The handler does not schedule a project write or palette conversion. |
| Undo unit | Each completed stroke is an edit. Picking is outside drawing history. TestSheetSearchAndPaintShareHistory checks ordering across search and drawing. |
| Repeated activation | Repeated choices and held input preserved the secondary ink and revision. Direct one-frame presses passed at both sizes. See S02 for the desktop discrepancy. |
| Cancellation and focus | A pick has no open draft. Undo and Redo still address the drawing. TestPencilGestureSwitchAndModal covers interrupted Pencil strokes. |

## Scenarios

### S01 — Paint all indices and retry Save at 1160 × 820

**Steps** Hover zero. Left-click each swatch in reading order and paint one pixel at its corresponding position in the third cell. Undo F, pick 3 twice, then redo. Deny directory writes for Save and restore access for the retry. Paint (18,5), undo, branch at (17,5) and try Redo. Cancel Close, then close with discard and reopen A.

![Wide primary swatches, chart, history, denied save and retry](S01.gif)

**Result** Pass. The first 16 stored indices were exactly 0 through F. The left preview changed and the right remained zero. All 52 disk snapshots and 22 chart checks matched. The source pattern, reflected neighbor and palettes stayed unchanged.

### S02 — Check compact painting and replacement at 848 × 620

**Steps** Repeat S01 using ordinary Save. After branching, open B, cancel the discard prompt and then confirm on a second attempt. Reopen A.

![Compact first attempt with two unchanged chart pixels and replacement](S02.gif)

**Result** Partial. Frames 11 and 13 show the correct left inks but unchanged canvas pixels. Offsets 3 and 4 retained indices 4 and 2 respectively through Save and reopen. The other 14 indices matched. All 58 disk snapshots and 22 chart checks agreed with that observed result. No evidence isolates whether the two presses reached the editor.

### S03 — Repeat compact input with longer presses at 848 × 620

**Steps** Repeat S02 in a fresh copy. Increase the swatch hold from 350 to 700 ms and the canvas hold from 400 to 850 ms. Pause after release. Use two software rendering threads. These changes prevent assigning a cause to any difference between runs.

![Compact repeat with deliberate clicks and raw index verification](S03.gif)

**Result** Pass through discard. The saved chart contained all 16 indices in order. All 55 disk snapshots and 21 chart checks matched. The capture process terminated after B opened. S04 verifies reopening the same saved project.

### S04 — Reopen the compact retry at 848 × 620

**Steps** Launch A from S03 in a new session. Zoom five steps, compare the chart and switch to selection mode.

![Reopening the saved chart from the compact retry](S04.gif)

**Result** Pass. The reopened chart matched all 192 displayed pixel centers. All four snapshots matched the S03 save. The discarded branch was absent.

### S05 — Trace primary strokes at 1160 × 820

**Steps** Use a temporary build that logs the selected index, gesture state and revision at the Tiles input boundary. Pick 3 and paint (19,0), then pick 4 and paint (20,0). Hover the top and bottom rows. Save and check Sprite zero.

![Wide input check with first tooltip adjustment](S05.gif)

**Result** Partial. Both canvas presses started gestures with the intended indices. Release advanced the revision from 0 to 1 and then 2. The saved offsets were 3 and 4. The first tooltip placement cleared the grid but covered the active ink previews.

### S06 — Trace primary strokes at 848 × 620

**Steps** Repeat S05 at compact size with the original 350 ms swatch and 400 ms canvas press durations.

![Compact input check with first tooltip adjustment](S06.gif)

**Result** Partial. The trace and saved indices matched S05. The active previews still needed clearance.

### S07 — Verify the final tooltip placement at 1160 × 820

**Steps** Repeat S05 with an uninstrumented build and place the tooltip above the visible Painting body.

![Wide Background and Sprite hints above both ink previews and the grid](S07.gif)

**Result** Pass. Both rows and both ink previews stayed visible in Background and Sprite views. Sprite zero was labeled Transparent. Both edits were saved with the intended indices.

### S08 — Verify the final tooltip placement at 848 × 620

**Steps** Repeat S07 at compact size. Check both previews, both swatch rows, the Sprite zero checkerboard and the saved indices.

![Compact Background and Sprite hints with the complete grid visible](S08.gif)

**Result** Partial. Hint placement passed. The left ink changed to 3, but the first target retained index 4. The second mark saved correctly. No input trace was enabled for this run.

### S09 — Sample desktop presses at 848 × 620

**Steps** In a diagnostic build sample the mouse at workspace dispatch and log the resulting Tiles gesture and revision. Alternate 3 and 4 ten times on pixel (19,0), then save. Use 350 ms for swatches and 400 ms for canvas presses.

![First compact alternating ink diagnostic](S09.gif)

**Result** Pass. The workspace sampled 10 swatch presses and 10 canvas presses. Each canvas press began a gesture with the expected ink. Each release advanced the revision once. All ten sampled pixels alternated green and blue. The longest gap between input samples during the sequence was 616 ms.

### S10 — Repeat desktop sampling at 848 × 620

**Steps** Run S09 concurrently in a second isolated display and project copy. Compare the number of canvas presses, gesture starts and releases with the expected indices.

![Second compact alternating ink diagnostic](S10.gif)

**Result** Pass. All ten gestures, release revisions and painted indices matched S09. The longest gap between samples during this sequence was 771 ms.

[ReadInput](../../../../internal/frontend/ui/input.go) samples the current button state on each focused [workspace update](../../../../internal/smsengine/gui/editor/workspace.go). A press shorter than a sampling gap could be missed. Neither S02 nor S08 had a trace to establish that cause. The diagnostic builds used temporary Go overlays for logging. No production input change was made. Keep usability partial until the intermittent misses are resolved.

### S11 — Pause the editor during a click at 848 × 620

**Steps** Select 3, pause the test process, press and release at (19,0), resume, repeat normally on that pixel and save.

![Paused and ordinary presses on the same pixel](S11.gif)

**Result** Pass. X11 reported the left button down and then up during the pause. The first sampled press arrived 125 ms after the observed release. Both presses started gestures. The first painted green and advanced revision to 1. Repainting the same value kept revision 1. Saved offset 3 was 3. A sampling gap alone did not reproduce S02 or S08.

## Code and packages

[Painting](../../../../internal/smsengine/gui/editor/tiles/ui/inspector.yaml) uses [pixelInput](../../../../internal/smsengine/gui/editor/tiles/canvas.go) and [inspect](../../../../internal/smsengine/gui/editor/tiles/inspector.go). The selected bank follows the swatch row in Background. [inkSlot](../../../../internal/smsengine/gui/editor/tiles/slot_controls.go) uses slot 1 in Sprite view. [DrawInk](../../../../internal/frontend/tilepreview/transparency.go) uses a checkerboard for Sprite zero.

```mermaid
sequenceDiagram
    actor Artist
    participant Tiles
    participant Inspector
    participant ROMKit
    Artist->>Tiles: Left press in Painting
    Tiles->>Inspector: Hit test visible swatch
    alt Inside swatch
        Inspector->>Inspector: Set primary index and Background bank
        Inspector-->>Artist: Left preview and primary marker
    else Gap or clipped
        Inspector->>Inspector: Keep ink choices
    end
    Note over Tiles,Inspector: Picking ends without history or persistence
    Artist->>Tiles: Pencil press on canvas
    Tiles->>Tiles: Capture index and slot
    opt Different Background slot
        Tiles->>ROMKit: Resolve brush color
    end
    alt Compatible stroke released
        Tiles->>ROMKit: PaintSheet
        ROMKit-->>Tiles: Updated sheet for one edit
    else Palette conflict
        Tiles->>Tiles: Restore sheet and report conflict
    end
```

[startStroke](../../../../internal/smsengine/gui/editor/tiles/pixels.go) captures the selected ink. [resolveInk](../../../../internal/smsengine/gui/editor/tiles/sheet.go) keeps indices in the same bank. Across banks [BrushInk](../../../../internal/romkit/tile/ink.go) handles empty cells and matching colors. [CaptureHistory](../../../../internal/smsengine/gui/editor/tiles/history.go), [Save](../../../../internal/smsengine/gui/editor/assets.go) and [discard checks](../../../../internal/smsengine/gui/editor/workspace_dialog.go) operate on edits independently of swatch choices.

```mermaid
flowchart LR
    T[gui/editor/tiles] --> I[frontend/interaction]
    T --> U[frontend/ui]
    T --> P[frontend/tilepreview]
    T --> H[smsengine/history]
    T --> R[romkit/tile]
    P --> U
    P --> R
```

The [inspector](../../../../internal/smsengine/gui/editor/tiles/inspector_test.go), [palette](../../../../internal/smsengine/gui/editor/tiles/palette_choices_test.go) and [history](../../../../internal/smsengine/gui/editor/sheet_test.go) checks passed. Run from the repository root.

```sh
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor -run 'TestPrimarySwatch|TestDrawingInspector|TestMixedSheetBrushAndFill|TestSingleBankFollowsAssignmentAndUndo|TestPickMirroredInk|TestPencilThickness|TestSheetSearchAndPaintShareHistory|TestSearchSaveOnlyPersistsArtwork|TestPencilGestureSwitchAndModal'
```

The permanent tests check all indices in both slots and Sprite view at both sizes, plus a compact workspace sequence alternating indices 3 and 4. The Tiles test checks the active stroke on press, revision on release and stored index. The workspace test dispatches separate press and release frames and checks the resulting project.

Two earlier temporary overlay tests passed at both sizes. The first repeated each index with held input in both Background rows and in Sprite view, checked secondary ink and bank, captured history and revision, then checked each matching-slot stroke. The second alternated single-frame swatch and canvas presses through two complete passes, checking each resulting index immediately. These tests bypass the desktop input adapter.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep the all-index and rapid swatch-to-canvas tests. Add a desktop check that distinguishes a missed press from a wrong index before changing input handling. | gui/editor/tiles | Implemented | [All-index input test](../../../../internal/smsengine/gui/editor/tiles/primary_swatches_test.go) and [compact workspace test](../../../../internal/smsengine/gui/editor/sheet_test.go) passed. See S05–S10 for desktop evidence. |
| R02 | Workflow | Position swatch hints outside the two-row grid so all 16 colors stay visible. | Tiles | Implemented | [Painting](../../../../internal/smsengine/gui/editor/tiles/inspector.go) positions the hint above the visible panel body. S07 and S08 verify both rows and Sprite zero. |

## File review

Review the tooltip placement in S07 and S08 and the input checks in S09 and S10.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement them.” Added permanent input checks and moved hints above the panel body. See S05–S10. No production mouse handling changed.

F02 · Chat · “implement that so” · Rechecked both mouse buttons with workspace and gesture tracing. The left ink and all 16 saved indices matched at both sizes. S03 and S04 of the combined check also repeated the 3/4 transition with fixed press durations. See the [M117 integration record](../../../milestones/117-colors-and-previews.md). The original missed press was not reproduced.
