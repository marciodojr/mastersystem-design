# M116 · Fill (`fill`)

[Checklist](../../../milestones/tiles-control-checklist.md#m116) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Fill two disconnected regions, undo, change ink without reselecting and save the replacement. Discard a later change.

## Starting point

Revision `3fe2faba` with local Fit, Fill hints, shared Brush size, panel padding and Pick color updates. Linux Xvfb with isolated home and library per run. Use a disposable gotiles sheet of 3 × 1 cells referencing gem 1 three times. Flip the middle cell horizontally. Start clean with no selection, empty history and primary index 1. Keep the original manifest and use a gopickuproom copy for replacement.

## Control

Tiles → Editor → Fill (`tile.editor.fill`). Click the bucket, press G or Enter for a solid fill. Shift+click paints the outline. An active selection is required.

## Expected behavior

Check that Fill requires a selection. Compare the bucket, G and Enter across separated areas. Recolor after Undo without reselecting. Each changed action should commit once. Repeats must be inert. Preserve the gap, mirrored middle gem, source pattern, palette and map. A border should leave the interiors untouched.

## Validation method

S01 at 1160 × 820 selects the two outer tiles. S02 at 848 × 620 selects two 4 × 4 pixel squares from (2,2) to (5,5) and (18,2) to (21,5), inclusive. Use Ctrl to add the second region. Try all routes without a selection, then outline, undo, fill, repeat, undo and recolor with ink 5. Try Redo, undo and redo the new color. Check a failed Save and retry in S01. Clear after Save, cancel and confirm discard through close or project replacement, then reopen. Use paced xdotool captures and compare complete saved projects.

S03 (wide) and S04 (compact) verify the new pixel hint on a single pixel, a 4 × 4 square, then two separated squares with 32 selected pixels in an 80-pixel rectangle. Check outline, solid fill, repeated G and Undo without writing the project.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 fills two tiles. S02 fills 32 separated pixels. The empty selection rejects all three routes. |
| Undo | Pass | One Undo removes both outlines or both solid fills. Both areas remain selected for recoloring. |
| Redo | Pass | Recoloring after Undo replaces the prior branch. Redo cannot restore ink 1. Undo and Redo now toggle ink 5. |
| Save | Pass | Both manifests match the expected pixels, occurrences and metadata. S01 retries a denied write. |
| Discard changes | Pass | Cancel returns to the cleared draft. Discard through close or replacement restores the saved yellow fill on reopen. |
| Runtime calls | Pass | The command trace agrees with the recordings and a temporary test comparing exact pixels and history. |
| Package imports | Pass | Direct dependencies checked with go list for editor and editor/tiles. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Hover explains how to enable Fill. The selection remains outlined after painting. The tile hint shows the count. S02 originally showed “Fill selection”. S03 and S04 now show the pixel count. |
| Repeated work | Each repeat captures and compares the bounding area, including gaps. Unchanged values skip the sheet commit. No timing measurement was made. |
| Undo unit | Both regions change in one edit. The selected areas and their units survive Undo. Shared search history passed separately. |
| Repeated activation | Bucket or Enter followed by G and a pause needs only one Undo. The temporary test also repeats each method immediately. |
| Cancellation and focus | Fill commits immediately. Undo reverses the action. M responds after cancelling discard. Text focus and confirmation dialogs block toolbar shortcuts. OS focus loss was not tested. |

## Scenarios

### S01 — Two separated tiles at 1160 × 820

**Steps** Hover and try the bucket, G and Enter with no selection. Choose Select tiles. Drag inside the first cell and Ctrl+drag inside the third. Hover Fill, Shift+click the bucket, undo, click the bucket and press G. Pause and undo. Choose yellow ink 5 and press Enter without reselecting. Try Redo, then Undo and Redo. Deny directory writes, click Save, restore access and press Ctrl+S. Press Delete. Cancel close, check M, close again, discard and reopen.

![Two outlined tiles, solid bucket fill, recoloring with Enter and save recovery](S01.gif)

**Result** Pass. The border follows each tile independently. Both interiors remain visible in outline mode. The final solid fill changes 128 pixels. The denied write preserves the initial file. The later Clear disappears on discard.

### S02 — Two separated pixel squares at 848 × 620

**Steps** Try the same three disabled routes. Press M and drag the first square. Ctrl+drag the second. Shift+click Fill, undo, press Enter and repeat with G. Pause, undo, choose ink 5 and press G. Check branching as in S01. Save, clear, start project replacement, cancel, check M, then replace and discard. Reopen the original.

![Separated pixel outlines, Enter and G, history and project replacement](S02.gif)

**Result** Pass. Each outline preserves its 2 × 2 interior. The two solid squares cover exactly 32 pixels. Their enclosing rectangle contains 80 pixels. The 48 pixels between the squares remain unchanged. The replacement project stays intact.

### S03 — Pixel counts at 1160 × 820

**Steps** Hover the disabled bucket. Press M, select one pixel, replace it with a 4 × 4 square and Ctrl+drag a second square. Hover after each change. Shift+click Fill, undo, click Fill, repeat with G, undo and hover again.

![Wide Fill hint for one pixel, a rectangle and separated squares](S03.gif)

**Result** Pass. The hint changes from 1 pixel to 16 and then 32 pixels. Both outlines preserve their interiors. One Undo removes the repeated solid fill and the count stays at 32.

### S04 — Pixel counts at 848 × 620

**Steps** Repeat S03 in the compact editor using Enter for the solid fill. Check the guidance and the gap after Undo.

![Compact Fill hint with shortcuts and retained selection](S04.gif)

**Result** Pass. Both regions stay selected. The count excludes the 48 pixels between the squares. Enter, Shift+click and G remain visible. Neither run changed the saved file.

## Code and packages

The [bucket and shortcut handler](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) sends G and Enter to [tile.editor.fill](../../../../internal/smsengine/gui/editor/tiles/commands.go). The command requires a ready canvas and a nonempty selection. [applyPixels](../../../../internal/smsengine/gui/editor/tiles/pixels.go) captures the displayed area with a mask for disconnected regions. selectedPixel maps coordinates to pixel or tile units. Shift uses [SelectionEdge](../../../../internal/edit/selection.go) to test neighbors. Only changed, included, occupied pixels reach the sheet. [finishPixels](../../../../internal/smsengine/gui/editor/tiles/sheet.go) calls [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go) once for the combined edit.

```mermaid
sequenceDiagram
    participant W as Workspace
    participant T as Tiles
    participant E as edit
    participant R as ROMKit
    W->>T: Bucket, G or Enter
    alt No active selection
        T-->>W: No edit
    else Ready and selected
        T->>T: Capture pixels and mask
        opt Shift held
            T->>E: SelectionEdge for candidate pixels
            E-->>T: Boundary membership
        end
        T->>T: Compare included pixels with primary ink
        alt Changed
            T->>R: PaintSheet for both areas
            R-->>T: Updated occurrences
            T-->>W: One revision
            W->>T: Undo keeps selection for new ink
        else Same ink
            T-->>W: No revision
        end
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

The expected manifest assigns sheet-only IDs 2 and 3 to the first and last occurrences and advances the next ID to 4. Start from gem 1 and write ink 5 to every pixel for S01 or local columns and rows 2–5 for S02. Preserve the original gem, the mirrored middle reference, palettes and maps. Compare every captured file to the opening bytes before successful Save and saved bytes afterward.

Run `EGL_PLATFORM=x11 go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/edit ./internal/romkit/tile -run 'Fill|SelectionShapeAndEdge|PixelRectangleAcrossSheetSeam|SharedSearchHistory|SheetEditOrientations'`. The [command checks](../../../../internal/smsengine/gui/editor/tiles/commands_test.go), [selection edge](../../../../internal/edit/selection_test.go) and [seam tests](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) passed. A temporary Go overlay also compared all 192 displayed indices after each activation route for both masks, repeated each command and checked the revision, history snapshot and restored selection.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep a permanent table-driven test comparing bucket, G, Enter and Shift+click on disconnected pixel and tile selections. Check gaps, interiors, repeat history and selection retention. | Tiles tests | Implemented | [TestDisconnectedFill](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go) passed for eight combinations of selection unit and activation route. |
| R02 | Workflow | Show the selected pixel count in the enabled Fill tooltip, with singular and plural wording. Preserve Enter, Shift+click and G. | Tiles toolbar | Implemented | [Fill hint](../../../../internal/smsengine/gui/editor/tiles/toolbar.go) and [hint tests](../../../../internal/smsengine/gui/editor/tiles/layout_test.go) verified in [S03](S03.gif) and [S04](S04.gif). |

## File review

S03 and S04 show the revised hint before Fill and after Undo.

**Reviewer notes**

**Feedback log**

F01 · Chat · “implement the suggestions” · R01 and R02 implemented and verified with permanent tests and both follow-up recordings.
