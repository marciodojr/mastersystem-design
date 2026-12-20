# M117 · Swap in inspector

[Checklist](../../../milestones/tiles-control-checklist.md#m117) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Awaiting file review

## Process

Exchange the two Painting inks, draw with both mouse buttons and verify which changes survive a project save.

## Starting point

Linux X11 EGL under Xvfb, b6900443 with local M117 changes including swatch labels. Use the [secondary swatch fixture](../117-secondary-swatches/review.md) in isolated settings and library directories. Disposable gotiles A has three cells sharing one pattern, with the middle one mirrored. Nested gopickuproom B is the replacement project. Start clean with no selection or history, Background slot 0, Pencil at 1 px, L 1 and R 0. Zoom five steps.

## Control

Tiles → Editor → Painting → Swap, the opposing arrows beside the inks. Left-click the icon or press X.

## Expected behavior

Exchange both indices and their palette banks immediately. Preserve history, project data and selection. With L 0 and R 1, paint (16,0) and (17,0) respectively. Each release commits one stroke. Only the third cell should get a private pattern with offsets 0 and 1 set to 0 and 1. Preserve neighboring cells, other pixels, palette assignments and colors.

## Validation method

S01 at 1160 × 820 checks hover, icon activation, both buttons, Undo, X while Redo is available, Redo, denied Save and retry. S02 repeats at 848 × 620 with normal Save. In each, make a draft, undo it, branch and attempt Redo. Cancel then confirm discard through Close in S01 and Open B in S02. Reopen A and compare its chart and file with the save point.

Compare settled ink previews and all 192 pixel centers against the palette. Compare each recorded manifest with starting or saved bytes and verify the entire saved JSON against the expected changes. Record discrete X11 states at 800 ms per frame. Rings show pointer targets.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Both routes exchange L and R. The updated hint shows X above the Painting header at both sizes. See S05 and S06. |
| Undo | Pass | Undo retained the left mark and removed the right one without reverting the swap. |
| Redo | Pass | X restored L 1 and R 0 and Redo restored the right mark. A fresh branch replaced the undone draft. |
| Save | Pass | Denied Save left A unchanged. Retry and normal Save produced the expected JSON. |
| Discard changes | Pass | Escape kept the branch. Both discard routes restored the saved drawing on reopen. |
| Runtime calls | Pass | Source paths below agree with desktop frames and direct command tests. |
| Package imports | Pass | Verified direct imports with go list. |

### Interaction checks

| Check | Observation |
|---|---|
| Immediate feedback | Frames 3–5 show the opposing arrows, X hint and exchange of both previews and swatch markers. |
| Repeated work | The command exchanges two pairs of fields. It schedules no storage, palette conversion or delayed work. |
| Undo unit | Swapping leaves drawing history unchanged. S01 and S02 interleave X between Undo and Redo. TestSheetSearchAndPaintShareHistory covers focus changes between search and painting. |
| Repeated activation | Ten back-to-back icon and X pairs restored the initial banks and indices at each size in the temporary test below. A held desktop press produced one visible exchange. |
| Cancellation and focus | Swap has no draft. TestActiveColorsSwapShortcut checks rejection during a stroke and that focused search keeps X. TestPencilGestureSwitchAndModal checks stroke cancellation. |

## Scenarios

### S01 — Swap, paint and retry Save at 1160 × 820

**Steps** Hover and click Swap. Paint left and right at the start of cell three. Undo, press X and redo. Deny directory writes, try Save, restore writes and save again. Paint at (18,5), undo and paint at (17,5). Try Redo. Cancel Close, then close with discard and reopen A.

![Wide Swap workflow and Close](S01.gif)

**Result** Pass. Both painted indices matched. The permission error preserved the original file. Retry saved the private pattern for cell three. All 23 manifest snapshots and 11 full chart comparisons matched, including the branch after Escape and saved artwork on reopen.

### S02 — Swap and replace the project at 848 × 620

**Steps** Repeat the ink and history sequence. Save normally, then create the same branch. Open B, cancel discard, check the editor, repeat and confirm. Reopen A.

![Compact Swap workflow and project replacement](S02.gif)

**Result** Pass. All 29 manifest snapshots and 11 full chart comparisons matched. Escape retained the branch, confirmation loaded B and A reopened with only the saved changes. B remained byte-identical to its source.

### S03 — Check Swap hint clearance at 1160 × 820

**Steps** Hover Swap, click, hover again, press X and return to the icon. Inspect the title, previews and swatches.

![Swap hint at 1160 × 820 with the body as the anchor](S03.gif)

**Result** Pass. Placing the hint above the body cleared the grid and both previews. The title remained readable. The previews exchanged white and black, then returned to their initial order. All six file snapshots were unchanged.

### S04 — Check Swap hint clearance at 848 × 620

**Steps** Hover Swap, click, hover again, press X and return to the icon. Inspect the title, previews and swatches.

![Swap hint at 848 × 620 with the body as the anchor](S04.gif)

**Result** Partial. The grid and previews stayed visible but the hint covered part of the Painting title. The previews exchanged white and black, then returned to their initial order. All six file snapshots were unchanged.

### S05 — Check Swap hint clearance at 1160 × 820

**Steps** Hover Swap, click, hover again, press X and return to the icon. Inspect the title, previews and swatches.

![Swap hint at 1160 × 820 with the whole panel as the anchor](S05.gif)

**Result** Pass. Anchoring above the entire visible panel kept the title, previews and grid clear. X remained visible. The previews exchanged white and black, then returned to their initial order. All six file snapshots were unchanged.

### S06 — Check Swap hint clearance at 848 × 620

**Steps** Hover Swap, click, hover again, press X and return to the icon. Inspect the title, previews and swatches.

![Swap hint at 848 × 620 with the whole panel as the anchor](S06.gif)

**Result** Pass. The hint cleared the compact title, previews and both swatch rows. X remained visible. The previews exchanged white and black, then returned to their initial order. All six file snapshots were unchanged.

## Code and packages

The [Painting button](../../../../internal/smsengine/gui/editor/tiles/inspector.go) and [toolbarShortcut](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) use the same [command](../../../../internal/smsengine/gui/editor/tiles/commands.go). The [X binding](../../../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml) also supplies the hint. This sequence describes the source paths. The desktop runs observe values and outcomes.

```mermaid
sequenceDiagram
    actor Artist
    participant Tiles
    participant Registry
    alt Click icon
        Artist->>Tiles: inspect with left press
    else Press X
        Artist->>Tiles: toolbarShortcut
        opt Text focus or confirmation
            Tiles-->>Artist: Leave shortcut to focused control
        end
    end
    opt Icon hit or eligible shortcut
        Tiles->>Registry: Execute tile.editor.swap
        alt Editor ready
            Registry->>Tiles: Exchange indices and bank flags
            Tiles-->>Artist: Redraw L and R and markers
        else Active gesture or disabled command
            Registry-->>Tiles: Reject execution
        end
    end
    Note over Tiles,Registry: Swap ends without a project edit
    Artist->>Tiles: Paint using left or right button
    Tiles->>Tiles: startStroke captures corresponding ink and bank
```

The [registry](../../../../internal/command/registry.go) calls the registered handler. The callback creates no reverse import. Only the later [Pencil stroke](../../../../internal/smsengine/gui/editor/tiles/pixels.go) can change artwork in this sequence. [History](../../../../internal/smsengine/gui/editor/tiles/history.go) tracks the edit independently.

```mermaid
flowchart LR
    T[gui/editor/tiles] --> C[internal/command]
    T --> I[frontend/interaction]
    T --> U[frontend/ui]
    T --> H[smsengine/history]
    T --> R[romkit/tile]
```

A temporary Go overlay gave both inks index 2 with opposite banks on a three-cell sheet using both slots. At both sizes, ten icon and X cycles exchanged and restored the bank flags while preserving both indices, captured history and revision. The existing [Swap checks](../../../../internal/smsengine/gui/editor/tiles/commands_test.go) and [workspace history checks](../../../../internal/smsengine/gui/editor/sheet_test.go) passed alongside it. Repeat the permanent checks from the repository root.

```sh
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor -run 'TestSwapSameIndexAcrossBanks|TestActiveColorsSwapShortcut|TestSheetSearchAndPaintShareHistory|TestSearchSaveOnlyPersistsArtwork|TestPencilGestureSwitchAndModal'
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep the equal-index, opposite-bank regression in the permanent Swap tests. Verify both paths, both bank flags and unchanged history. | gui/editor/tiles | Implemented | [TestSwapSameIndexAcrossBanks](../../../../internal/smsengine/gui/editor/tiles/primary_swatches_test.go) checks both flags, indices, revision and history after each click and X press at both sizes. The full Tiles suite passed. |
| R02 | Workflow | Place the Swap hint above the Painting body using the swatch hint placement. Keep X visible. | Tiles | Implemented | The [inspector](../../../../internal/smsengine/gui/editor/tiles/inspector.go) uses PlaceHintAbove with the visible header and body. S05 and S06 confirm clearance after the S04 overlap. |

## File review

S05 and S06 show the final placement.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “implement the suggestions” · Added the permanent two-bank regression and moved the hint above Painting. See S03–S06.
