# M114 · Set backdrop pilot

[Checklist](../../../milestones/tiles-control-checklist.md#m114) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure) · [File review](#file-review)

**Review status** Approved · All seven checks passed. All three [suggestions](#suggestions) are implemented.

## Process

Import a small transparent image as a tile set. Fill the transparent pixels and incomplete tile edges with green, then correct one white pixel with orange. Check what survives cancelling the draft, applying the import, stepping through history, saving, and discarding later work.

## Starting point

- Reviewed 2026-12-15 on Linux at `7647486` with the local hover labels and separate backdrop indicator. Built `./cmd/smsengine` and ran it in a private Xvfb session with `EGL_PLATFORM=x11`. Used a temporary library, configuration directory and two disposable copies A and B of [gopickuproom](../../../../romkit/examples/gopickuproom). A opened clean with 198 tiles, no imported sheet and no previous edit.
- Create the test image with `magick -size 9x9 xc:none -fill white -draw 'rectangle 1,1 5,4 point 8,8' PNG32:mark.png`. The two opaque marks distinguish transparency, padding and paint. A test double for the native file picker returned this path. The system picker itself was outside the review.
- Open Tiles → Import artwork in A. Choose `mark.png`, Original size, Palette 0, Set only and the Indexed view. Leave **Reuse flips and rotations** enabled. The 9 × 9 source occupies a 16 × 16 sheet. The initial backdrop is 00 (navy). Ink 01 is white, 04 green and 11 orange.

## Control

**Set backdrop** sits in the importer's expanded Palette panel. Its [control ID](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) is `background`. With artwork loaded, click the button or move focus to it with Tab and press Space. At compact width scroll the panel into view. The outlined palette entry selects the ink. The button's index and swatch identify the assigned backdrop.

## Expected behavior

Choosing ink alone leaves the backdrop unchanged. Hovering describes what pressing the button will do with the selected ink. Activation copies that ink into the draft backdrop and refreshes the conversion. Later painting uses the new ink independently. Cancel must leave project history intact. Apply must create one reversible Tiles edit, with no room placement for Set only. Only a successful Save advances the saved position. Discard must restore the last saved data.

For the first saved sheet the expected indices at zero-based coordinates are 04 at transparent (0, 0) and padded (15, 15), 11 at corrected (2, 2) and 01 at untouched (8, 8). All other white pixels must remain white.

## Validation method

**S22–S23 plan** — Repeat S21 on fresh copies with the revised icon-only toolbar. Keep the inspector and canvas fixed. At 848 × 620 select pixels and at 1160 × 820 select whole tiles. With backdrop 04 and ink 11, Fill should paint the region 11 and Erase selection should replace it with 04. Each action must clear the selection and reverse in one draft step. Check the tooltips, Apply, project Undo and Redo and the saved indices. Earlier recordings show the former bucket behavior.

**S21 plan** — At 46dff0b with local typing-history changes, open a fresh copy of A at 848 × 620 with an isolated library. Import mark.png at Original size, choose Palette 1, assign 04 and pick 11. Check the swatch and hover hint, correct (2, 2), undo and redo locally, apply, undo and redo in the project, save and reopen. Expect the same indices as S04 with alternate colors, no write before Save and no room or palette changes.

Run S01–S11 in order. S12 and S13 are separate follow-ups with the new overlay in the working tree. Compare the editor, dirty indicator, history controls and `smsengine.json` against copies taken before editing and after each successful save. Follow each sheet cell's `tileId` to its slot in `tiles.catalog.slots`. Read the corresponding `tiles.tiles` entry at `(y % 8) * 8 + x % 8` for each pixel. These cells have no flips. Compare all 256 indices with the source mask, assigned backdrop and correction. Also compare earlier slots, room layers and palettes.

The GIFs show real application windows driven by xdotool. Each captured state holds for one second and the last for two. A yellow ring marks the measured pointer. These recordings show discrete steps. Timing, discoverability and a maintainer's first attempt still need human review.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S01 and S05 cover pointer and keyboard. S21 completes the compact correction sequence. S22 and S23 verify the revised tools. F10 confirms the distinction between ink and backdrop is clear. |
| Undo | Pass | S03, S04, S06 and S11 cover project history. S14 and S15 reverse draft edits. |
| Redo | Pass | S19 confirms that Redo opens the imported sheet. S20 keeps Patterns active. S10 rejects stale Redo. |
| Save | Pass | S04 and S08 verify persistence and retry. S14 and S16 show disabled Save on clean projects. |
| Discard changes | Pass | S06–S09 cover cancellation, replacement and close after Apply. |
| Runtime calls | Pass | Source trace, focused tests and [Window close S05–S07](../114-window-close/review.md#scenarios) verify draft cancellation, discard and exit. No runtime instrumentation. |
| Package imports | Pass | All eleven selected direct imports checked with `go list`. The reusable packages passed the dependency checks. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | S01 and S05 show the assigned swatch and converted preview. Picking another ink leaves the assignment intact. |
| Repeated work | [Assignment](../../../../internal/smsengine/gui/editor/import_input.go#L376) takes a snapshot on activation. Dragging a selection previews its bounds without assigning a new backdrop (S17–S18). |
| Undo unit | S14 and TestImportSelectionHistory separate assignment from fill. S19 covers project history after Apply. |
| Repeated activation | [record](../../../../internal/smsengine/gui/editor/import_draft.go#L30) skips unchanged assignments regardless of elapsed time. A different assignment records a new step. This is a source check. |
| Cancellation and focus | S05 uses Tab and Space. Window close S05–S07 distinguish returning to a draft, dropping it and exiting. |

## Scenarios

### S01 — Assign green and paint orange at 1160 × 820

**Steps** Select 04, hover, activate Set backdrop, then select 11 and hover again. Paint (2, 2). Expect the new ink to affect only the painted pixel.

![The button stays at 04 while the hint offers ink 11 and an orange pixel appears](S01.gif)

**Result** Pass. Picking 04 left the button at 00 until activation. The field turned green. The second hint offered 11 while the caption and swatch stayed at 04.

### S02 — Cancel the corrected draft at 1160 × 820

**Steps** Cancel S01 before Apply. Expect a clean project with nothing to undo.

![Cancelling the draft returns to the original Tiles workspace](S02.gif)

**Result** Pass. The workspace returned without the import or an available Undo. A's manifest matched its initial bytes.

### S03 — Apply, Undo and Redo at 1160 × 820

**Steps** Repeat S01 and Apply. Click toolbar Undo once and Redo once. Expect the entire import to disappear and return as one edit, without writing to disk.

![Apply reveals a sheet, Undo removes it and Redo displays pattern 199](S03.gif)

**Result** Partial. The dirty indicator appeared, cleared, then reappeared. The file remained unchanged. Apply revealed the 2 × 2 sheet. Redo returned to Patterns with tile 199 selected. S04 confirms the pixels survived. See S19 for the verified fix.

### S04 — Save, cross the save point and reopen at 1160 × 820

**Steps** Save via the toolbar. Use Ctrl+Z and Ctrl+Y, then reopen A through Open folder and find tile 199. Expect the first saved sheet with the S01 colors.

![Saving, moving through history and reopening A to inspect the corrected tile](S04.gif)

**Result** Pass. The editor went clean, dirty, then clean. The saved bytes stayed fixed across Undo and Redo. The reopened tile showed green and orange. All 256 saved indices matched. The four cell IDs were 199, 200, 200 and 201. The two identical green tiles shared one slot.

The first save also wrote explicit zero coordinates for previously omitted sprite part and entity hitbox offsets. Those were the only differences outside `tiles`. The original 198 tiles and their slot records remained intact.

### S05 — Assign from the keyboard at 848 × 620

**Steps** Start a new import named `second`. Choose Original size, scroll to the palette, select 11, Tab five times to the button, then press Space and Apply. Expect an orange backdrop and an unsaved edit.

![Scrolling to Palette, focusing Set backdrop and assigning 11 with Space](S05.gif)

**Result** Pass. The caption and preview changed to 11 and the applied sheet was orange. The automation initially clicked Keep aspect ratio and scrolled back to find Original size. This was an input error in the run. No user difficulty was inferred from it.

### S06 — Cancel project replacement at 848 × 620

**Steps** With `second` unsaved, select B in Open folder. Cancel the discard prompt and Escape from the folder browser. Expect the edit and its history to survive. Try Ctrl+Z and Ctrl+Y.

![Cancelling replacement keeps the orange import available to Undo and Redo](S06.gif)

**Result** Pass. A retained the orange edit. Undo removed it and Redo restored it. A's manifest still matched S04.

### S07 — Confirm project replacement at 848 × 620

**Steps** Select B again, confirm Discard changes, then reopen A. Expect only the saved sheet.

![Switching to B and reopening A after discarding the second import](S07.gif)

**Result** Pass. A reopened with 201 tiles. Its manifest matched S04 byte for byte. B's manifest matched its initial copy.

### S08 — Recover from a failed save at 1160 × 820

**Steps** Restart with A from S04. Import `retry` with backdrop 11 and Apply. Temporarily remove the test user's directory write permission on disposable A, press Ctrl+S, restore permission and retry. Expect the failed attempt to preserve the edit and old file.

![The first save reports permission denied and the second succeeds with the orange sheet intact](S08.gif)

**Result** Pass. The failure left Unsaved visible and the S04 file intact. Retry saved 204 tiles. All 256 indices on the second sheet matched an orange background and the original white marks. Its cell IDs were 202, 203, 203 and 204. The first sheet and earlier slots were unchanged.

### S09 — Cancel and confirm window close at 1160 × 820

**Steps** Apply `third` with backdrop 04. Request a normal window close, cancel with Escape, then close again and confirm discard. Restart A. Expect cancellation to retain the green edit and confirmation to drop it.

![Two close prompts and a restart after discarding the green import](S09.gif)

**Result** Pass. The green edit survived Escape. The second close exited the application. A's manifest still matched S08 on restart.

### S10 — Replace an undone import at 1160 × 820

**Steps** Apply `fourth` with 04, undo it, then import `fourth` with 11 and Apply. Hover Redo and try Ctrl+Y. Expect the obsolete green branch to be unavailable.

![The replacement orange sheet remains after attempting to redo the old green branch](S10.gif)

**Result** Pass. Redo was unavailable and Ctrl+Y left the orange sheet in place.

### S11 — Cancel a draft over an earlier edit at 1160 × 820

**Steps** Keep S10 unsaved. Begin `fifth` with 04, cancel the draft, then undo once. Expect Undo to target `fourth`.

![Cancel returns to the earlier orange edit and one Undo removes that edit](S11.gif)

**Result** Pass. The orange import survived Cancel. One Undo removed it. A's file still matched S08.

### S12 — Identify pixel sources at 1160 × 820

**Steps** Use the same image in a fresh draft named `inspect`, Original size and backdrop 00. In Indexed, toggle the checkerboard beside Grid. Hover over transparent, padded and white pixels. Toggle it off to restore the indexed colors.

![Checkerboard transparency, diagonal padding and the pixel origin readout](S12.gif)

**Result** Pass. The footer showed Transparent at (1, 0), Padding at (14, 15) and Opaque at (2, 1). Both background samples used 00. The opaque white pixel used 01.

### S13 — Identify pixel sources at 848 × 620

**Steps** Resize the same draft. Toggle the overlay on, inspect all three pixel types and turn it off. Expect the same legend and a readable footer.

![Compact Indexed view showing the three pixel sources](S13.gif)

**Result** Pass. The footer showed Transparent at (0, 0), Padding at (14, 14) and Opaque at (2, 1). The toolbar and readout fit at compact width.

### S14 — Select and fill three tiles at 1160 × 820

**Steps** Try Save on clean A after S08. Import the fixture as `backdropwalk` at Original size. Assign 04, undo and redo the assignment, then choose ink 11. Drag with whole-tile selection from top left through top right to bottom right. Fill once. Press Ctrl+Z and Ctrl+Y.

![Three tiles selected with one drag, filled green, undone and redone](S14.gif)

**Result** Pass. Clean Save left the file intact. The three selected cells turned green, including the two white marks. Undo restored the marks together. Redo reapplied the fill. The [selection test](../../../../internal/smsengine/gui/editor/import_test.go) also checks the unselected cell sharing a pattern.

### S15 — Select across a tile boundary at 848 × 620

**Steps** Undo the tile fill. Select pixels across the first white row, press Escape and repeat. Click Fill selection with backdrop. Use the draft history arrows.

![A pixel selection clears on Escape and a repeated stroke fills in one edit](S15.gif)

**Result** Pass. Escape cleared the highlight without closing the draft. The fill used backdrop 04 while the ink stayed 11. Undo and Redo restored and removed the white row together.

### S16 — Save the corrected sheet at 1160 × 820

**Steps** Apply S15. Check the manifest before saving. Save, move back and forward through project history and try Save again at the saved position.

![Project Save and history after applying the pixel selection](S16.gif)

**Result** Pass. Apply left disk unchanged. The saved sheet had cells 205, 206, 206 and 207. All 256 indices matched, including the remaining three white rows and the white pixel at (8, 8). Undo after Save enabled Save. Redo disabled it and clicking it left the manifest unchanged. S19 revisits the view change seen here.

### S17 — Shrink a whole-tile rectangle at 1160 × 820

**Steps** Use the 9 × 9 source at Original size with backdrop 04. Drag from top left to bottom right, move back to the top row before releasing, fill and undo.

![The preview shrinks from four tiles to two before the fill](S17.gif)

**Result** Pass. The preview changed from 2 × 2 to 2 × 1 tiles. The bottom white marker survived the fill. Undo restored the top white area.

### S18 — Reverse a pixel rectangle at 848 × 620

**Steps** Switch to pixel selection. Drag from bottom right to top left across a tile boundary, shrink the region, release, fill and undo.

![A reverse drag selects the full pixel rectangle, then the bucket fills it](S18.gif)

**Result** Pass. The preview shrank from 11 × 5 to 10 × 4 pixels. Release selected 40 pixels. The white rectangle disappeared on fill and returned with one Undo.

### S19 — Restore the imported sheet at 1160 × 820

**Steps** Import the S04 image as `redosheet` at Original size with backdrop 04. Correct (2, 2) with ink 11. Apply, click toolbar Undo and then Redo. Expect the same complete 2 × 2 sheet that Apply showed.

![Apply shows the complete sheet, Undo removes it and Redo reopens the sheet with the orange correction](S19.gif)

**Result** Pass. Redo restored the Sheet view, including the orange correction and the white marker on the bottom right tile. This resolves the S03 view discrepancy.

### S20 — Redo a single pattern edit at 1160 × 820

**Steps** Switch the restored sheet to Patterns. Paint the top left pixel white. Use Ctrl+Z and Ctrl+Y. Expect the pattern editor to remain active.

![An individual pattern stays open as its top left corner changes from white to green and back](S20.gif)

**Result** Pass. The pixel went green, white, green, white across the four frames. Neither history action switched to Sheet.

### S21 — Correct and reopen a Palette 1 sheet at 848 × 620

**Steps** Open mark.png through the picker double. Select Original size, scroll to Palette 1 and reveal Set backdrop. Pick 04, assign it, pick 11 and hover Set backdrop. Paint (2, 2) with Pencil. Undo and redo with the draft arrows. Hover Fill selection with no selection. Apply to Set only, press Ctrl+Z and Ctrl+Y, save, restart and zoom into mark.

![Palette 1 assignment, separate ink correction, draft and project history, Save and reopened sheet](S21.gif)

**Result** Pass. Frames 8–11 show blue 04 staying assigned after green 11 is picked. The hint names 11 as the next assignment. Frames 12–14 show the green pixel disappear and return without changing the backdrop. Frame 15 shows Fill selection unavailable. Frames 16–18 show the whole sheet removed and restored. The manifest remained byte-identical through frame 18. Save in frame 19 wrote cells 199, 200, 200 and 201, all using Palette 1. Frames 20–24 retained the saved bytes. All 256 indices matched the expected mask, including white at (8, 8), green at (2, 2) and blue at (0, 0) and (15, 15). The original 198 tiles and slots, rooms and palettes were unchanged. As in S04, the only changes outside tiles were explicit zero coordinates in the actor library.

### S22 — Fill and erase pixels at 848 × 620

**Steps** Choose Original size and Palette 1. Assign blue 04 and pick green 11. Select (1, 1) through (4, 4), hover the bucket and fill. Select the same rectangle, hover the dashed X and erase. Undo and redo the erase. Apply, undo and redo the import, then save.

![Compact pixel selection filled green and erased to blue, with both history levels](S22.gif)

**Result** Pass. Frames 13–15 show the ink hint and green square. Frames 18–22 show the backdrop hint, blue square, green on Undo and blue on Redo. The white column at x = 5 and marker at (8, 8) survived. The manifest stayed unchanged through frame 25. All 256 saved indices matched.

### S23 — Fill and erase a tile at 1160 × 820

**Steps** Repeat S22 with the top left whole tile. Include both white artwork and transparent pixels. Leave the other three tiles untouched.

![Whole tile filled with ink and erased to the assigned backdrop](S23.gif)

**Result** Pass. Frames 12–14 show the green tile. Frames 17–21 show erase and recovery in one step. The original manifest survived through frame 24. Save stored three identical blue cells sharing tile 199 and a fourth cell with the white marker in tile 200. All 256 indices matched. Both runs preserved the original 198 tiles and slots, room data and palettes.

## Code and packages

**S14–S16.** [Input](../../../../internal/smsengine/gui/editor/import_input.go) routes drag and shortcut events to [draft editing](../../../../internal/smsengine/gui/editor/import_draft.go). [Shell rendering](../../../../internal/smsengine/gui/editor/shell/shell.go) reads the unsaved indicator and [dispatch](../../../../internal/smsengine/gui/editor/shell.go) rechecks it before writing. TestImportSelectionHistory and TestCleanWorkspaceSaveIgnored cover these changes.


**S12 and S13.** [Conversion](../../../../internal/romkit/artwork/convert.go) retains pixel origins in the review. The [overlay](../../../../internal/smsengine/gui/editor/import_origins.go) draws those origins and keeps corrections visible. Toggle input returns before replanning. TestReviewPixelOrigins compares conversion results and TestImportComparison checks the draft and history.

**Call sequence.** This is a source trace checked against visible outcomes and tests. The GIFs cannot identify individual Go calls. The save and discard branches start after separate edits.

```mermaid
sequenceDiagram
  actor User
  participant W as Workspace
  participant P as Project
  participant T as Tiles
  participant H as History
  participant D as Shell dialog
  User->>W: Pick ink, click or focus and activate
  W->>W: updateImport assigns background from ink
  W->>P: previewImport and planImport call ReviewArtwork
  P-->>W: Converted pixels and placement plan
  W-->>User: drawImport shows assigned index and next action
  opt Local selection edit before Apply
    User->>W: Drag pixels or tiles
    W->>W: Preview rectangle from anchor and add region on release
    User->>W: Fill selection or Erase selection
    W->>W: Choose current ink for Fill or assigned backdrop for Erase
    W->>W: Record local corrections in draft history
    W->>P: Preview corrected sheet
    User->>W: Draft Undo or Redo
    W->>W: Move draft history and refresh preview
  end
  alt Cancel or close with a changed draft
    W->>D: Ask before discarding affected changes
    alt Cancel warning
      D-->>W: Keep draft and project history
    else Confirm import discard
      D-->>W: closeImport without a project edit
    else Confirm window close
      D-->>W: Exit without saving
    end
  else Apply
    W->>P: Recompute and compare with Matches
    alt Invalid or stale
      W-->>User: Reject before commit
    else Valid
      W->>T: PrepareRestore
      W->>H: Checkpoint
      W->>T: Commit and RevealImportedSet
      W->>H: RecordImport with set ID on the after checkpoint
      User->>W: Undo or Redo
      W->>H: Restore
      H->>W: PrepareRestore via projectState
      W->>T: Prepare and restore target state
      opt Redo of an import
        W->>T: RevealImportedSet with the restored set ID
      end
      alt Save
        W->>P: SaveConfig
        P-->>W: Result
        opt Successful write
          W->>H: MarkSaved
        end
      else Replace or close while dirty
        W->>D: Confirm discard
        D-->>W: Cancel, open folder callback or terminate
      end
    end
  end
```

- **S01, S02, S05 and S11.** [Focus order and activation](../../../../internal/smsengine/gui/editor/import_focus.go) feed [updateImport](../../../../internal/smsengine/gui/editor/import_input.go). A swatch changes `ink` and returns. The `background` case assigns `background = ink` and refreshes the preview. [drawImport](../../../../internal/smsengine/gui/editor/import_draw.go) reads the assigned value for the caption and chip, and the selected ink for the hint.
- **S03 and S04.** [previewImport, planImport and applyImport](../../../../internal/smsengine/gui/editor/import.go) use [ReviewArtwork and Matches](../../../../internal/smsengine/gui/editor/project/import.go). [Sampling](../../../../internal/romkit/artwork/sample.go) handles transparency. [ConvertWithSource](../../../../internal/romkit/artwork/convert.go) fills native padding. The project calls `tileset.PlanImport` before the editor can commit. The stale-source rejection is covered by [TestImportCancelFailureAndSourceChange](../../../../internal/smsengine/gui/editor/import_test.go).
- **S03, S04 and S10.** Apply calls [RevealImportedSet](../../../../internal/smsengine/gui/editor/tiles/run.go). [Workspace restore](../../../../internal/smsengine/gui/editor/history.go) calls [Session.Restore](../../../../internal/smsengine/history/history.go), which calls back through `projectState` to [Tiles PrepareRestore](../../../../internal/smsengine/gui/editor/tiles/history.go). For S19, [RecordImport](../../../../internal/smsengine/history/history.go) marks only the after checkpoint. The workspace reveals that set after restoring its data. S20 has no import marker.
- **S04 and S06–S09.** [Workspace save](../../../../internal/smsengine/gui/editor/assets.go) marks history saved after [SaveConfig](../../../../internal/smsengine/gui/editor/project/project.go) succeeds. [UpdateDialog](../../../../internal/smsengine/gui/editor/shell/dialog.go) handles cancellation, replacement and close. S09 exercised a committed edit. [requestClose](../../../../internal/smsengine/gui/editor/workspace.go#L120) checks project and draft changes independently. [Window close S05–S07](../114-window-close/review.md#scenarios) and the [discard tests](../../../../internal/smsengine/gui/editor/import_discard_test.go) cover both sizes and both warning types.

**Direct package imports.** Arrows run from importer to dependency. The editor's subpackages are abbreviated. The reverse history callback above goes through an interface. The [diagram checks](../../../milestones/114-tiles-review.md#validate-the-diagrams) confirmed each selected edge. No frontend or Ebitengine dependency appeared under project, artwork or tileset.

```mermaid
flowchart LR
  W["smsengine/gui/editor"] --> T["editor/tiles"]
  W --> E["edit"]
  W --> P["editor/project"]
  W --> S["editor/shell"]
  W --> H["smsengine/history"]
  W --> U["frontend/ui"]
  W --> A["romkit/artwork"]
  T --> U
  T --> H
  P --> A
  P --> L["romkit/tileset"]
```

**Supporting checks.** The focused tests and the frontend dependency audit passed. The [folder test](../../../../internal/smsengine/gui/editor/editor_toolbar_test.go) covers a Map edit. S06 and S07 supply the Tiles evidence.

```sh
env EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor -run '^Test(ImportBackdropIndependentOfInk|ImportOriginalCropAndPadding|WorkspaceSavePoints|FolderDialogRequiresDiscardConfirmation|ImportCancelFailureAndSourceChange)$'
CGO_ENABLED=0 go test -count=1 ./internal/smsengine/gui/editor/project -run '^TestBackdropSheetRoundTrip$'
env EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor -run '^TestImportRedoRevealsSheetOnlyForImport$'
go test -count=1 -run '^TestNativeCropPadding$' ./internal/romkit/artwork
python3 .agents/skills/verify-frontend/scripts/deps.py
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep backdrop presentation in the editor and conversion in artwork. | Editor and ROMKit | Implemented | S01 and S12. [Editor drawing](../../../../internal/smsengine/gui/editor/import_draw.go) uses the [conversion result](../../../../internal/romkit/artwork/convert.go). |
| R02 | Code | Cover S04 on both palette slots after saving and reopening. | Editor project | Implemented | [TestBackdropSheetRoundTrip](../../../../internal/smsengine/gui/editor/project/import_test.go) passed without a display. It checks palette assignments and all 256 indices per sheet. |
| R03 | Workflow | Restore the whole imported sheet on Redo while preserving ordinary pattern editing. | Tiles and workspace history | Implemented | S03 identified the issue. S19 and S20 cover [the fix](../../../../internal/smsengine/gui/editor/history.go) and [regression test](../../../../internal/smsengine/gui/editor/import_test.go). |

## File review

The maintainer confirmed the color choices in [S22](S22.gif) frames 13–22 and [S23](S23.gif) frames 12–21. See F10.

**Reviewer notes**

1. It is standard practice in modern editor applications to keep the undo history intact after saving, rather than clearing it.
2. If there is nothing to save then the save button must be disabled.
3. While using the backdrop there is no option to undo or redo in toolbar.
4. Backdrop should work when draging.
5. Backdrop should work on multiple tiles at once to speedup painting.
6. Yes, now the difference when choosing colors and which tool is using is clear.

**Feedback log**

**F08 · Chat follow-up · Implemented**

> yes, let's track explicitly the suggestions also let's implement the backdrop suggestions.

R01–R03 above record the outcomes. The new review check requires an explicit decision on each suggestion before advancing.

Source for F01–F05 is the reviewer notes above.

**F01 · S04 · Project history · Verified**

> It is standard practice in modern editor applications to keep the undo history intact after saving, rather than clearing it.

Keep history across Save. S04 crossed the saved position with Undo and Redo. The focused TestWorkspaceSavePoints rerun passed. Retain this behavior.

**F02 · S04 and S08 · Save availability · Implemented in S14 and S16**

> If there is nothing to save then the save button must be disabled.

Disable Save whenever the project is clean. Check opening, editing, successful Save, Undo away from the save point, Redo back to it and a failed write. Verify the disabled button performs no write.

**F03 · S01 · Import toolbar · Implemented in S14 and S15**

> While using the backdrop there is no option to undo or redo in toolbar.

Provide Undo and Redo while editing the draft. Test backdrop assignment and a correction separately. Cancel should preserve prior project history and Apply should still create one project edit. S03 covers history only after Apply.

**F04 · S01 · Dragging · Implemented in S14 and S15**

> Backdrop should work when draging.

S14 and S15 record the earlier brush behavior. F06 supersedes the gesture for both tools.

**F05 · S01 and S04 · Multiple tiles · Implemented in S14**

> Backdrop should work on multiple tiles at once to speedup painting.

The current backdrop covers transparency and padding across the entire sheet. Use the same selection workflow for individual pixels and whole tiles.

**F04 and F05 · Follow-up in chat · Agreed workflow**

> dragging should be like in the map brush, a selection tool to apply backdrop in the selected tiles all at once is also a nice feature. I think the selection could allow pixel or entire tile selection then after selecting it should be possible to apply the backdrop. This will cover both the "Support dragging" and "Support multiple tiles" simultaneously items.

**F06 · Chat follow-up to F04 and F05 · Rectangular selection**

> instead of stroke when dragging the new selection tools we need a region instead of a stroke.

The [selection tools](../../../../internal/smsengine/gui/editor/import_draft.go) now preview the inclusive rectangle between the start and current corner. Release adds the region. See S17 and S18.

**F07 · Chat review of S17 and S18 · Accepted**

> ok it good to me let's move forward.

Rectangular drag selection is accepted in both modes. The [Tiles tab review](../114-tiles-tab/review.md) followed this decision.

**F09 · Chat · S21–S23 · Implemented**

> for the review question, I'm not sure of the difference between pencil and set backdrop in a selection what is the current behaviour?

> let's do that.

The approved split keeps Pencil for individual ink corrections and Set backdrop for global transparency and padding. [Input dispatch](../../../../internal/smsengine/gui/editor/import_input.go) sends ink for Fill and the current backdrop index for Erase to the same [draft operation](../../../../internal/smsengine/gui/editor/import_draft.go). Both clear the selection. The single-pixel eraser removes a correction. [TestImportSelectionHistory](../../../../internal/smsengine/gui/editor/import_test.go), S22 and S23 cover the change. Earlier bucket recordings are historical.

**F10 · Reviewer note 6 · S22 and S23 · Accepted**

> Yes, now the difference when choosing colors and which tool is using is clear.

The reviewer confirmed that the tools make their color sources clear. Keep Fill selection using the selected ink and Erase selection using the assigned backdrop. No further changes requested.

**Validation follow-up**

- F04 and F05 share the accepted rectangle behavior in S17 and S18. S14 and S15 show draft Undo and Redo. S16 and S19 cover Save and project history. S14 shows the earlier drag behavior.
- R02 verifies both palette slots after reopening. S21 covers the full Palette 1 correction at compact size. S05 covers keyboard assignment and S18 covers compact selection.
- [Window close S05–S07](../114-window-close/review.md#scenarios) cover corrected drafts with and without underlying project edits.
