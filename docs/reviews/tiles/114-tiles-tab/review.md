# M114 · Tiles tab

[Checklist](../../../milestones/tiles-control-checklist.md#m114) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** S10–S15 accepted except for Map placement. S22–S23 show the current icons and starting palette. S20–S21 show the split preview before the icon revision. S18–S19 show the first icon layout. S16–S17 show the earlier placement controls. S01–S07 document the previous layout.

[Full-set canvas design and review questions](full-set.md) · [Interactive prototype](full-set.html) · [Compact view](design/tiles-848.png)

## Process

Paint a white corner on tile 2, visit Map, return through Tiles and add a second corner. Check that the two strokes remain independent through saving and discarding changes.

## Starting point

Linux Xvfb at 1160 × 820 and 848 × 620. Build from `7647486` with local backdrop, hover and clean Save changes. Use disposable copies A and B of [gopickuproom](../../../../romkit/examples/gopickuproom), a private library and configuration. Start with A clean, no history, Palette 0, Pencil and ink 1. Select the second thumbnail. Its gold pattern has a white highlight on the left and empty corners.

### Full-sheet follow-up

S08 (1160 × 820) and S09 (848 × 620) use the local build of `3adb58a` with the reviewed changes through Floating labels. Open an isolated copy of Grimoires with a private library. Use the 2 × 2 Broken pillar sheet to distinguish it from Default Tile Set. Make two disposable test marks separated by a Map visit. Hover and reselect Tiles, undo and redo, save, make a third mark and discard it. Expect only the first two marks on disk, no extra cells or patterns and no changes to the other set. Check active sheet identity before and after navigation.

### Group workflow follow-up

Keep the toolbar, canvas and set cards. The right inspector switches between Colors and Groups with vertical scrolling at compact width. Map reuses its filter, search and placement preview. S10 (1160 × 820) and S11 (848 × 620) use the same clean copy as S08 and S09 with local group changes. Select one tile on Broken pillar, fill then undo, slice into four, review the order, cancel and retry. Expect a single history entry for the batch. Check visibility in Map, saving and return after cancellation. Group metadata belongs to the sheet. Navigation and hover should leave assets untouched.

S12 and S13 compare the bundled Review · Player poses in a copy of gopickuproom at both widths. Use the library importer to add Player to the fixture. Select Idle, Step L, Stride and Step R in order. Check matching 3 × 4 bounds and bottom-center alignment, scrolling and no saved changes.

S14 on the standard Grimoires fixture checks a pixel fill and a one-cell crop on Broken pillar with no groups. Cancel a crop and retry. Undo, redo and save the new bounds. S15 repeats the compact pose comparison with the final row in view.

S16 and S17 check Map in standard and compact Grimoires. Hover a picture, select it, paint directly, then undo and redo the stroke.

S18 and S19 use fresh Grimoires copies. Check the six icons beside the group preview, the active layer across group changes and the placement history. Brush settings alone must leave the room clean.

S20 and S21 repeat the desktop checks in fresh Grimoires copies with a split preview, icon-only toolbar rows, transform and reset actions. Verify that rotating a rectangular group swaps its dimensions and that Reset restores the source.

S22 and S23 open fresh copies of Grimoires. Verify the starting palette, rotation direction, Reset and the history buttons in the Map toolbar.

## Control

The **Tiles** tab is first in the top navigation. Click it from Map and while it is already active. The target is the tab, with Pencil providing the observable edits.

## Expected behavior

Returning restores the active tile and earlier stroke. Hover, switching tabs and reselecting Tiles leave the project and history unchanged. One Undo removes only the second stroke. Redo restores it until another stroke replaces that branch. Save advances the clean position only on success. Confirmed discard restores that position.

## Validation method

Compare the selected pattern, preview, dirty indicator and history buttons at each transition. Compare manifests byte for byte before Save and after discard. Decode saved tile pixels and compare unrelated slots and map data. S01 checks navigation and toolbar history. S02 checks failure, retry, save point and reopen. S03 and S04 document an interrupted attempt. S05–S07 repeat the compact checks and exercise both discard routes. GIFs are paced Xvfb window captures with a ring at the pointer. The final frame holds twice as long. These checks do not measure response time or a person's first attempt.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | S08 and S09 preserve the selected sheet, zoom, ink and first mark on return. See the remaining design suggestions separately. |
| Undo | Pass | S01 removes the second corner only. S05 removes the later stroke. |
| Redo | Pass | S01 restores both corners. S05 rejects the old branch. |
| Save | Pass | S02 covers failure, retry and save position. S05 and S06 verify reopened pixels. |
| Discard changes | Pass | S06 and S07 cover both cancellation and confirmation. |
| Runtime calls | Pass | Source trace checked against S01, S05–S07 and the targeted lifecycle test below. |
| Package imports | Pass | Direct edges verified with go list and the dependency audit. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Map opens the village. Returning highlights Tiles and the Broken pillar card. The heading names the sheet, dimensions and zoom. |
| Repeated work | A second stroke lands on the opposite corner without reselecting a set or adjusting zoom. |
| Undo unit | Ctrl+Z removes only the second mark. Ctrl+Y restores it. |
| Repeated activation | Clicking the active tab preserves the canvas and selected ink. |
| Cancellation and focus | Escape dismisses the close warning with the third mark intact. Confirming a second close removes only that mark. |

In S08 and S09 each of the 39 manifest snapshots matched the input before Save or the saved bytes afterward. Both libraries stayed empty. The two changed pixels were index 0 of pattern 310 and index 63 of pattern 313. Both were ink 10 originally. The catalog, map and all other patterns were identical. Save also omitted four false [loop flags](../../../../internal/romkit/sound/library.go) and wrote zero for two omitted [hitbox coordinates](../../../../internal/romkit/actor/library.go). These are equivalent Go defaults. No other JSON values changed.

## Scenarios

### S01 — Return from Map at 1160 × 820

**Steps** Paint (0, 0) on tile 2. Open Map, hover over Tiles and return. Click Tiles again, paint (7, 0), then use toolbar Undo and Redo. Expect the first corner to survive.

![The gold tile keeps its first corner across navigation and the second toggles independently](S01.gif)

**Result** Pass. The hint described editing tile sets and importing artwork. The canvas kept tile 2, the preview and outline agreed, and the file stayed identical to the clean copy.

### S02 — Fail a save and retry at 1160 × 820

**Steps** With both corners painted, deny the test account write access to disposable A's directory. Use Ctrl+S, restore permission, click Save and cross the saved position with Ctrl+Z then Ctrl+Y. Try reopening A.

![Save fails, retry succeeds and history crosses the save point before Open folder](S02.gif)

**Result** Partial. The failed write preserved the original file and both edits. Retry saved the two corners. Undo and Redo switched between dirty and clean without changing the saved bytes. The folder dialog was still open in the last frame. S05 and S06 complete the reopen check.

All 198 patterns were compared. Only offsets 0 and 7 of the second pattern changed from 0 to 1. The catalog, room data and palettes matched. Outside Tiles the only difference was serialization of previously omitted zero coordinates on sprite parts and entity hitboxes.

### S03 — First compact attempt at 848 × 620

**Steps** Resize and try the Map → Tiles route followed by a third stroke and branching.

![The folder dialog remains in front of the workspace during the first compact attempt](S03.gif)

**Result** Partial. The previous dialog captured the inputs. This attempt supplies no tab or history evidence. S05 repeats it on a fresh launch.

### S04 — Interrupted replacement attempt at 848 × 620

**Steps** Attempt replacement with B, cancel, then repeat and try the close route.

![The first replacement attempt leaves the folder field active and the workspace clean](S04.gif)

**Result** Partial. The scripted path entry appended to the existing path. The intended third stroke had never landed. Closing the clean workspace exited without a dirty prompt. The last frame precedes exit. This was a setup error. S06 and S07 repeat these checks with a visible dirty indicator.

### S05 — Reopen and branch at 848 × 620

**Steps** Restart A, select tile 2 and check both saved corners. Visit Map and return through Tiles. Paint bottom left, undo, paint bottom right and try Redo.

![The two saved corners persist while the lower right replaces the undone lower left](S05.gif)

**Result** Pass. The same tile returned at compact width. Only the lower right corner was added. Redo could not reapply the lower left. The disk copy remained unchanged.

### S06 — Cancel and confirm replacement at 848 × 620

**Steps** Choose B, click Open and cancel discard. Escape the folder dialog. Verify the lower right corner, then repeat and confirm discard. Reopen A and select tile 2.

![Cancelling preserves the third corner and confirmed replacement restores just the saved pair](S06.gif)

**Result** Pass. Cancellation kept the edit and Unsaved indicator. After confirmation, A had only the saved corners. A and B both matched their respective disk baselines.

### S07 — Cancel and confirm close at 1160 × 820

**Steps** Restart A, select tile 2, visit Map and return. Add a lower left corner. Request normal window close, cancel, then repeat and confirm. Restart and inspect tile 2.

![The extra lower left survives cancellation and disappears after confirmed close and restart](S07.gif)

**Result** Pass. Escape preserved the third corner. Confirmation closed the window. Restart showed both saved corners and the manifest matched S02.

### S08 — Return to Broken pillar at 1160 × 820

**Steps** Open Broken pillar, zoom to 8×, pick ink F and mark the upper left corner. Visit Map, hover Tiles, return and click Tiles again. Mark the lower right, undo, redo and save. Mark the lower left, cancel close with Escape, then close again and confirm with Enter. Reopen the project, select Broken pillar and zoom in.

![Standard full-sheet navigation with two saved corners and a discarded third mark](S08.gif)

**Result** Pass. Compare frames 5 and 8–9. The sheet, ink F, first mark and zoom persist. Frames 10–13 show the second stroke, undo, redo and save. Frame 20 shows both saved corners. Restart initially opened Default Tile Set.

### S09 — Return to Broken pillar at 848 × 620

**Steps** Repeat S08 at 10× using the initial ink 1. Check the active sheet when the toolbar has collapsed into overflow. Compare the saved sheet with the reopened result.

![Compact full-sheet navigation, save and discard](S09.gif)

**Result** Pass. Compare frames 4 and 7–8. Both the heading and selected preview identify Broken pillar. Frames 9–12 show the second stroke, undo, redo and save. The third mark survived cancellation but was absent after reopening in frame 19.

### S10 — Slice, filter and place at 1160 × 820

**Steps** Select Broken pillar and one tile, fill and undo. Open Groups, slice with prefix Pose and cancel. Slice with Walk, confirm, undo and redo. Mark Walk 1 as pose-only and save. Search Map for Walk. Preview Walk 2, cancel, retry, toggle Skip blanks and apply. Undo, redo and undo placement. Return to Tiles, name the whole rectangle Pair, select Walk 2 and try cropping. Check pattern uses, undo Pair and reopen.

![Standard group workflow through restart](S10.gif)

**Result** Pass. Frames 11–18 show cancellation and one-step batch history. Frames 20–26 show four groups in Tiles and three in Map, then cancellation back to Map. The crop was blocked. Frame 42 lists Walk 2 and Pair with their shared cell and room use. Frame 47 shows four saved groups after restart.

### S11 — Repeat grouping at 848 × 620

**Steps** Repeat S10 with the narrow inspector and the compact toolbar. Compare the list, selection and placement destination.

![Compact group workflow and placement](S11.gif)

**Result** Pass. The batch, pose flag and group coordinates matched S10. Frames 24–29 show the filtered list, cancellation and retry. Frame 40 rejects cropping through a group. The draft Pair is absent on reload. Scroll the inspector to reveal the remaining rows.

### S12 — Compare four player poses at 1160 × 820

**Steps** Open Player, choose Groups and select all four named rows in order.

![Four poses with a common bottom-center origin](S12.gif)

**Result** Pass. The 12 × 4 sheet stays fixed as the 3 × 4 selection advances across it. All four previews share a scale and bottom-center origin. The file stayed unchanged.

### S13 — First compact pose comparison at 848 × 620

**Steps** Repeat S12 and scroll down before selecting the final two rows.

![Compact first attempt with a repeated middle row](S13.gif)

**Result** Partial. Scrolling reached the end earlier than anticipated. The pointer selected Step L twice and missed Step R. S15 corrects the target.

### S14 — Fill pixels and set explicit bounds at 1160 × 820

**Steps** On a fresh Broken pillar copy, fill a pixel selection and use Undo, Redo, Undo. Select the bottom right tile, open Groups and choose Set bounds. Cancel, retry and confirm. Undo, redo, save and reopen.

![Fill a pixel rectangle and keep one tile](S14.gif)

**Result** Pass. The first crop left the sheet intact on cancellation. The saved sheet contains exactly one cell with pattern 313 and palette 1. Reopening confirmed the 1 × 1 matrix. S10 and S11 cover rejected crops.

### S15 — Reach the last compact pose at 848 × 620

**Steps** Repeat S13, targeting Stride and Step R at their visible positions after scrolling.

![Compact player pose selection through Step R](S15.gif)

**Result** Pass. Frames 4, 5, 7 and 8 select Idle, Step L, Stride and Step R. Selection and scrolling left the manifest unchanged.

### S16 — Paint Trees in one stroke at 1160 × 820

**Steps** Open Map in a disposable Grimoires project. Hover Trees, select the picture, drag across the path and release. Undo and redo.

![Hover Trees, select its preview and paint a row in Map](S16.gif)

**Result** Pass. The name appeared on hover and the brush showed Trees. Four complete trees appeared during the drag. One Undo restored the path and cleared Unsaved. Redo restored all four.

### S17 — Stamp Forest arch at 848 × 620

**Steps** Open Map in a fresh copy of Grimoires. Hover Forest arch, select it and click once in the room. Undo and redo.

![Compact Map with the Forest arch preview and placement](S17.gif)

**Result** Pass. The picture, name and preview were visible. One click painted the arch. Undo restored the original artwork and Redo restored the arch. Neither scenario saved the project.

### S18 — Paint Trees as scenery at 1160 × 820

**Steps** Hover Base, switch to Scenery, choose Trees, try both palettes and set priority 1. Paint once, undo and redo.

![Choose scenery, palettes and priority before painting Trees](S18.gif)

**Result** Pass. Icons showed both layer hints, palette samples and the priority direction. Scenery stayed active when Trees replaced Whole set. Changing the palette updated the preview. Only painting marked the room unsaved. Undo restored the path and Redo restored Trees.

### S19 — Switch back to Base at 848 × 620

**Steps** Choose Scenery, select Forest arch, choose palette 0, try priority 1 then 0 and return to Base. Paint, undo and redo.

![Compact Brush layer and priority changes with Forest arch](S19.gif)

**Result** Pass. All six controls fit beside the preview with two rows of pictures below. The arch appeared on Base. Undo and Redo reversed and restored the placement with the same brush settings.

### S20 — Transform Village hall at 1160 × 820

**Steps** Choose Village hall, Scenery, palette 1 and priority 1. Try both flips, rotate left then right, reset, stamp the group, undo and redo.

![Standard split preview and two icon-only rows with Village hall](S20.gif)

**Result** Pass. The artwork occupied the left half. The name, tile set and size appeared on the right. Rotation changed 10 × 9 to 9 × 10 tiles. Reset restored the orientation and original palette and kept Scenery and priority 1. Undo and Redo removed and restored the placement.

### S21 — Check the compact toolbar at 848 × 620

**Steps** Choose Forest arch, Scenery, palette 1 and priority 1. Rotate, reset and select Base. Click in the room, undo and redo.

![Compact group preview with Forest arch and all eleven square buttons](S21.gif)

**Result** Pass. The preview, two icon-only rows and one complete row of group pictures fit without inspector scrolling. The arch rotated in the preview. Reset restored it before painting. Undo and Redo kept the chosen settings.

### S22 — Review history, rotation and Reset at 1160 × 820

**Steps** Open Map. Check Palette 0, choose Village hall, switch to palette 1, rotate left then right and reset. Paint once and use the toolbar for Undo and Redo. Switch to Tiles and return.

![Open Map with palette 0 and exercise all five icons](S22.gif)

**Result** Pass. Palette 0 was active on entry. The square and arrow icons turned the group in opposite directions. Reset restored source colors. The hooked arrows removed and restored the building. The placement remained after changing tabs.

### S23 — Check the same buttons at 848 × 620

**Steps** Open Map. Pick Forest arch, choose palette 1, rotate right then left, reset and place. Click Undo and Redo.

![Compact Map palette and five icon checks](S23.gif)

**Result** Pass. The first frame showed palette 0. Reset brought back the source banks and the P0 + P1 indicator. Undo restored the roof and Redo restored the arch. Neither recording saved changes.

## Code and packages

The sequence follows source and tests. The recordings show visible results. The [navigation manifest](../../../../internal/smsengine/gui/editor/shell/ui/navigation.yaml) supplies the label and hint. [State.Click](../../../../internal/smsengine/gui/editor/shell/shell.go) calls [selectTab](../../../../internal/smsengine/gui/editor/workspace.go) through the workspace callback. [activeEditor](../../../../internal/smsengine/gui/editor/editor.go) returns the existing view. [Activate and Deactivate](../../../../internal/smsengine/gui/editor/tiles/lifecycle.go) resume the session and release transient input.

```mermaid
sequenceDiagram
  actor User
  participant S as Shell
  participant W as Workspace
  participant T as Tiles view
  participant H as History
  participant P as Project
  User->>S: Click Tiles from Map
  S->>W: selectTab callback
  alt Already active
    W-->>User: Keep current view
  else From Map
    W->>W: Deactivate Map and change tab
    W->>T: Activate existing session
    T-->>User: Show active sheet, zoom and ink
  end
  User->>W: Paint a corner
  W->>H: Begin Tiles
  W->>T: Update pointer and stroke
  W->>H: Finish on release
  W->>H: Restore on Undo or Redo
  H->>W: PrepareRestore through projectState
  W->>T: Restore tile state
  alt Save
    W->>P: SaveConfig
    opt Success
      W->>H: MarkSaved
    end
  else Replace or close with edits
    W->>S: Confirm discard
    S-->>W: Cancel, open project or terminate
  end
```

[View.Update](../../../../internal/smsengine/gui/editor/tiles/view.go) routes input to the [canvas](../../../../internal/smsengine/gui/editor/tiles/canvas.go) and [stroke handling](../../../../internal/smsengine/gui/editor/tiles/pixels.go). [History routing](../../../../internal/smsengine/gui/editor/history.go) uses [Session.Restore](../../../../internal/smsengine/history/history.go). [Save](../../../../internal/smsengine/gui/editor/assets.go) marks the saved position after a successful write. [UpdateDialog](../../../../internal/smsengine/gui/editor/shell/dialog.go) handles the two discard routes.

Direct imports below are relative to `internal`. Editor subpackages are abbreviated. The callbacks above do not introduce reverse imports.

```mermaid
flowchart LR
  W["smsengine/gui/editor"] --> T["editor/tiles"]
  W --> M["editor/maps"]
  W --> S["editor/shell"]
  W --> H["smsengine/history"]
  W --> P["editor/project"]
  W --> V["editor/view"]
  T --> V
  T --> H
  T --> K["romkit/tile"]
  M --> V
  S --> V
  S --> U["frontend/ui"]
  T --> U
```

The [new regression test](../../../../internal/smsengine/gui/editor/project_history_test.go) switches tabs with both a completed edit and a pending Redo. It compares complete tile snapshots and checks that navigation adds no history. The GUI runs separately cover real Pencil clicks. These checks passed on Linux Xvfb.

```sh
env EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor ./internal/smsengine/gui/editor/{shell,tiles} ./internal/smsengine/history
go list -json ./internal/smsengine/gui/editor/{tiles,shell,maps} ./internal/smsengine/gui/editor
python3 .agents/skills/verify-frontend/scripts/deps.py
```

For S08 and S09 the [sheet view](../../../../internal/smsengine/gui/editor/tiles/sheet.go#L111) passes released edits to [PaintSheet](../../../../internal/romkit/tile/sheet_paint.go). The [layout](../../../../internal/smsengine/gui/editor/tiles/layout.go#L48) adds workspace around the sheet without adding cells. The dependency audit, focused workspace and tileset tests, and full editor/tiles, editor/project, romkit and romkit/tile package tests passed.

### Group and export paths

[OpenRooms](../../../../internal/smsengine/gui/editor/maps/rooms.go) sets bank 0 when the project opens. The [group browser](../../../../internal/smsengine/gui/editor/maps/groups.go) reports the effective bank or mixed source banks after selection and Reset. [Palette tests](../../../../internal/smsengine/gui/editor/maps/groups_test.go) check startup, reactivation and source banks. [History arrows](../../../../internal/frontend/ui/action_icons.go) and [rotation icons](../../../../internal/frontend/tilepreview/transform.go) are shared across editors. The Map Reset icon is local to the brush controls.

The [inspector manifest](../../../../internal/smsengine/gui/editor/maps/ui/inspector.yaml) defines layer, palette and priority hints. [Brush icons](../../../../internal/smsengine/gui/editor/maps/brush_icons.go) and [input](../../../../internal/smsengine/gui/editor/maps/inspector.go) share the same bounds. The [shared toolbar](../../../../internal/frontend/ui/toolbar.go) centers six icon-only choices and five transforms under the split preview. [Layout tests](../../../../internal/smsengine/gui/editor/room_tools_test.go) check the split, size, spacing and bounds at both widths. Changing these settings updates the current brush. Select keeps its own target. The stroke in the diagram below captures the brush on press.

The [inspector](../../../../internal/smsengine/gui/editor/tiles/groups.go) collects a selection or name. [Tile operations](../../../../internal/romkit/tile/group.go) validate a new sheet before the editor commits it. The [Map picker](../../../../internal/smsengine/gui/editor/maps/groups.go) selects a sheet rectangle. The [brush](../../../../internal/smsengine/gui/editor/maps/placement.go) captures that rectangle on press. The [stamp](../../../../internal/romkit/tilemap/stamp.go) resolves patterns and transforms, checks bounds and paints cells. The former Tiles → To Map action was retired. Use the [centered Map preview](../120-map-centered-preview/review.md) for a group or the [Import destination](../119-base/review.md) for artwork.

```mermaid
sequenceDiagram
  actor User
  participant Map as maps.Editor
  participant Model as tilemap
  participant Workspace as editor.workspace
  User->>Map: Choose a group picture
  Map-->>User: Show group preview
  User->>Map: Press and drag in room
  Map->>Model: SheetStamp and Paint at each anchor
  alt Cancel
    Map->>Map: Restore original layers and dirty state
  else Release
    Map->>Workspace: Check budget and install any stored patterns
    Workspace-->>Map: Success or error
    Map->>Map: Finish one room edit or roll back
  end
```

The four Player frames measure 24 × 32 pixels. At the bottom center their common origin is (12, 32) relative to the top left. For [sprite parts](../../../../internal/romkit/actor/library.go), offsets would start at (−12, −32). Resolve stored patterns, transformed cells and palette compatibility before creating sprites. [Animation frames](../../../../internal/romkit/actor/animation.go) reference sprites and own duration. This review implements pose comparison and assesses reuse. It does not create sprite or animation assets.

[Placement tests](../../../../internal/romkit/tileset/group_test.go) compared IDs, palettes and transforms for Coin, Furniture’s Chest and the full Study. Study plus Pickup Room required 463 editable slots, exceeding 448. An empty destination accepted Study. Great hall exceeded the room dimensions. [Workspace tests](../../../../internal/smsengine/gui/editor/sheet_test.go) checked both blank policies and Map cancellation. Skip blanks treats an all-zero tile as blank. Turn it off to paint intentional solid ink zero.

[Build checks](../../../../internal/romkit/rombuild/sheet_export_test.go) preserved fixed and sprite slots and verified transformed references. A disposable Pickup Room with a new unused sheet-only pattern produced the same 32 KiB ROM as the original on both builds. Neither write changed the manifest. SHA-256 was `057a9168a5836371fc1969e4eec60ea48e79fa5e4cd5130ff7ca779f3df8168a`, kit checksum `1d0c`. Genesis Plus GX v1.7.4 20221128 in NTSC showed the same room on frames 100 and 200 across reset with silent audio. This covers startup and reset only. Projects without rooms retain direct pattern access.

The generator consistency check, frontend dependency audit, Go tests for frontend, uigen, SMS Engine, ROMKit root, tile, tileset, artwork and rombuild, and go vet passed. The first group captures precede minor label refinements. “Used in Map” now reads “Show in Map” and “All tiles” now reads “All tile sets”.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep navigation in the workspace and painting in Tiles. Test selection and history across tab changes. | Workspace | Implemented | [TestTilesTabPreservesSelectionAndHistory](../../../../internal/smsengine/gui/editor/project_history_test.go) passed. |
| R02 | Workflow | Keep the current tile number, thumbnail outline and preview visible on return. | Tiles | Implemented | F02 supersedes individual thumbnails. [S08](S08.gif) and [S09](S09.gif) show the sheet outline, name, active pattern and zoom after navigation. |
| R03 | Workflow | Confirm the folder dialog has closed before sending canvas inputs. | Review procedure | Implemented | S03 exposed the issue. S05–S06 repeated the checks. The [skill](../../../../.agents/skills/validate-tiles-control/SKILL.md#run-and-record) now calls for a visible state check. |
| R04 | Workflow | Choose a project directory using the Import picker interaction. | Shell | Implemented | [Open folder S01–S07](../114-open-folder/review.md) cover native and built-in pickers, typed paths and discard protection. |
| R05 | Workflow | Replace the individual thumbnail strip with a tile set list like the Palettes list. | Tiles browser | Implemented | [Running editor](full-set.md#running-editor) · [S08](S08.gif) and [S09](S09.gif) · F02 · [M115](../../../milestones/tiles-control-checklist.md#m115) · Switch sets and return from Map. Verify the active set and canvas position. |
| R06 | Workflow | Remove Size and its 4 × 4 limit. Show the full set with zoom and drag to pan. | Tiles canvas | Implemented | [Running editor](full-set.md#running-editor) · [S08](S08.gif) and [S09](S09.gif) · F02 · [M116](../../../milestones/tiles-control-checklist.md#m116) · Reach and paint a distant tile without changing layout or creating navigation history. |
| R07 | Workflow | Select a rectangle of pixels or whole tiles and paint it in one action. | Tiles tools | Implemented | [FillSheet](../../../../internal/romkit/tile/sheet_paint.go#L106) and [linked-occurrence checks](../../../../internal/smsengine/gui/editor/tiles/groups_test.go) passed. [Pixels](S14.gif) and [tiles](S10.gif). |
| R08 | Code | Persist cell positions, blanks, pattern references and transforms independently of build allocation. | ROMKit tile model | Implemented | F04 · [Save and reload regression](../../../../internal/romkit/tile/sheet_edit_test.go#L114) passed with repeated blanks, matching IDs, horizontal flip, rotation, palette and rendered pixels. Build allocation remains R09. |
| R09 | Code | Remove unused and redundant patterns during build while preserving referenced graphics. | ROMKit build | Implemented | [Build export](../../../../internal/romkit/rombuild/sheet_export.go) and [ROM checks](#group-and-export-paths). |
| R10 | Workflow | Use a minimum 32 × 24 tile canvas and grow each dimension to fit the set. | Tiles canvas | Implemented | F05 · [Layout regression](../../../../internal/smsengine/gui/editor/tiles/layout_test.go#L36) passed at both widths for 1 × 1, 2 × 2, 32 × 24, 40 × 3 and 4 × 30. See [S08](S08.gif) and [S09](S09.gif). |
| R11 | Code | Track saved bounds independently of the visible canvas. Preserve every cell inside the rectangle. | ROMKit tile model | Implemented | [Growth and undo](../../../../internal/smsengine/gui/editor/tiles/groups_test.go) and [3 × 2 reload](../../../../internal/romkit/tile/group_test.go) passed. [One-cell reopen](S14.gif). |
| R12 | Workflow | Name a tile rectangle and return to the same drawing by choosing its group. | Tiles inspector | Implemented | [Group editor](../../../../internal/smsengine/gui/editor/tiles/groups.go) verified in [S10](S10.gif) and [S11](S11.gif). |
| R13 | Workflow | Offer Whole set and named groups in the Map picker for each tile set. | Map | Implemented | [Map picker](../../../../internal/smsengine/gui/editor/maps/groups.go), [fixture checks](#group-and-export-paths) and direct painting in [S16](S16.gif) and [S17](S17.gif). |
| R14 | Workflow | Compare player poses with a shared origin and assess reuse in Sprites and Animations. | Sprites | Implemented | [Pose comparison](S12.gif), [compact](S15.gif) and [reuse assessment](#group-and-export-paths). |
| R15 | Workflow | Set the saved bounds explicitly to include blank margins. | Tiles canvas | Implemented | [Bounds and margin tests](../../../../internal/romkit/tile/group_test.go), [blocked crop](S10.gif) and [saved crop](S14.gif). |
| R16 | Workflow | Slice regularly spaced frames into named groups in one operation. | Tiles inspector | Implemented | [Frame planning](../../../../internal/romkit/tile/group.go) and [batch undo](S10.gif). |
| R17 | Workflow | Show uses of a pattern before a shared edit. | Tiles inspector | Implemented | [Pattern uses](../../../../internal/smsengine/gui/editor/tiles/sheet.go) in [S11 frame 42](S11.gif) and [linked groups test](../../../../internal/smsengine/gui/editor/tiles/groups_test.go). |
| R18 | Workflow | Allow pose-only groups to be hidden in the Map picker. | Map | Implemented | [Pose visibility test](../../../../internal/smsengine/gui/editor/maps/groups_test.go) and [filtered Walk results](S11.gif). |

## File review

The top row shows the previous icons. The bottom row shows the new ones. From left to right they are Undo, Redo, Rotate left, Rotate right and Reset. These enlarged crops come from the two Map toolbars.

![Previous and current history, rotation and reset icons](map-icons.png)

Check [Village hall](S22.gif) and [Forest arch](S23.gif) at actual size. Are history, rotation and reset easy to tell apart? Is the starting palette clear? Add feedback under Reviewer notes.

**Reviewer notes**

1. The Open Folder button must open be like the file picker in import artwork.
2. Instead of showing just one tile let's remove the Size button that allows up to only 4x4 tiles and display a default size SMS window size, users will use zoom and drag actions to draw in specific tiles. The tile canvas now will display the complete tileset. The under toolbar that displayed each tile now will have tileset itens like the Palette workspace that has a list of palettes.
3. Like we did in the backdrop it should be possible to select pixels or tiles and paint them in just one action.
4. Since now the tileset tiles position is relevant for displaying for edition we will keep saving tiles that aren't painted or are equivalent by flips or rotations. But each tile in the tile set will reference it's internal unique pattern so when building we will still remove duplications or unsed tiles and tile patterns.
5. When the tile set is bigger than the default SMS window size then expand it to the tileset dimensions.
6. It is clear which seet ad cell the user is returned to. Restarting should open the Default Tile Set as it does now.

**Feedback log**

**F01 · Reviewer notes 1 · Implemented · R04**

> The Open Folder button must open be like the file picker in import artwork.

**F02 · Reviewer notes 2 · Verified in S08 and S09 · R02, R05 and R06**

> Instead of showing just one tile let's remove the Size button that allows up to only 4x4 tiles and display a default size SMS window size, users will use zoom and drag actions to draw in specific tiles. The tile canvas now will display the complete tileset. The under toolbar that displayed each tile now will have tileset itens like the Palette workspace that has a list of palettes.

**F03 · Reviewer notes 3 · Implemented · R07**

> Like we did in the backdrop it should be possible to select pixels or tiles and paint them in just one action.

**F04 · Reviewer notes 4 · Storage and build verified · R08 and R09**

> Since now the tileset tiles position is relevant for displaying for edition we will keep saving tiles that aren't painted or are equivalent by flips or rotations. But each tile in the tile set will reference it's internal unique pattern so when building we will still remove duplications or unsed tiles and tile patterns.

**F05 · Reviewer notes 5 · Layout verified · R10**

> When the tile set is bigger than the default SMS window size then expand it to the tileset dimensions.

The suggestions above track the requested outcomes and verification steps. The working interpretation of SMS size is 256 × 192 pixels, or 32 × 24 tiles. The minimum canvas is a viewing area. Explicit blank cells within a saved set retain their positions. See [Sheet and SheetCell](../../../../internal/romkit/tile/sheet.go) for the current distinction between cell layout, pattern identity and hardware slots.

**F06 · Chat, full-set design 1 · Implemented · R11**

> A tile set with a single tile (even if the canvas show 32x24 I can draw in one tile and save just that one).

**F07 · Chat, full-set design 2 · Implemented · R11**

> A tile set with less than 32x24 tiles, but always a matrix will be saved (there will be no holes in the tileset matrix).

**F08 · Chat, full-set design 3 · Implemented · R12 and R13**

> If someone draws a tile set with two or more tiles than it should be possible to group these tiles in a way that we can use the groups in the map after (map still allow choosing tilesets but it will not display single tiles, it will display tile groups or whatever is the best name).

**F09 · Chat, full-set design 4 · Implemented · R13 and R14**

> The main idea is that a tileset can be a whole map that will be imported "as is" in the map workspace, or some kind of sheet with multiple drawing that will be grouped individually for usage, like a tileset with all player drawings for animation each group will be a player in a different position or for example sheets with furniture or items.

The [prototype](full-set.html) explores F06–F09. F11 requested the optional additions. See S10–S15.

**F10 · Reviewer note 6 · S08 and S09**

> It is clear which seet ad cell the user is returned to. Restarting should open the Default Tile Set as it does now.

Retained Default Tile Set on restart and the selected sheet on tab changes.

**F11 · Chat · R07, R09 and R11–R18**

> reviewed, please also implement the suggestions.

Implemented R07, R09 and R11–R18. See the [suggestion table](#suggestions) and [new recordings](#scenarios).


**F12 · Chat · R13 · Implemented, awaiting review**

> all changes are good except by map placement:
>
> 1. We need to have pictures and hovering them will show the group name.
> 2. Placement should be exactly it was before for one tile but now the whole group will be placed.
> 3. If a group is selected them his preview will appear where today is showed only tile info.
> 4. Tile info isn't necessary anymore in map we will only use groups.

S16 and S17 supersede the Map placement portions of S10 and S11.

**F13 · Chat · R13 · Implemented, awaiting review**

> ok let's go with that, if possible let's use icons for them, and also add icons for palette 0/1 and priority 0/1. Also the previous and next group arrows can be removed.

Base and Scenery now share Brush with Palette and Priority. The separate Painting panel and previous and next buttons were removed. Left and Right still browse pictures.

**F14 · Chat · R13 · Implemented, awaiting review**

> the layer, priority and palette buttons should be the same configurations of the icon_only buttons in the map workspace top toolbar.
>
> Reorganize theses buttons and use half of the space for the preview, another half for the name and group info in the preview.
>
> the buttons will be moved bellow the preview.
>
> review also the flips, rotations and reset also to make them the standard config.

The Brush uses the Map toolbar's icon-only format, including Reset. The shared transform row in Select uses the same sizing.

**F15 · Chat · R13 · Implemented, awaiting review**

> the palette button is not indicating a value (0 or 1) when opening the map workspace the first time there should be a predefined value.
>
> We need to review the icons for the buttons:
>
> 1. Undo
> 2. Redo
> 3. Rotate Left
> 4. Rotate Right
> 5. Reset

Palette 0 is the initial brush default. The comparison in File review shows the icon changes.
