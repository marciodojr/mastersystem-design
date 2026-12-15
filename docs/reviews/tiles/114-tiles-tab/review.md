# M114 · Tiles tab

[Checklist](../../../milestones/tiles-control-checklist.md#m114) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Feedback received. The recorded runs cover the previous layout. The requested changes are open for implementation and new recordings.

[Full-set canvas design and review questions](full-set.md) · [Interactive prototype](full-set.html) · [Compact view](design/tiles-848.png)

## Process

Paint a white corner on tile 2, visit Map, return through Tiles and add a second corner. Check that the two strokes remain independent through saving and discarding changes.

## Starting point

Linux Xvfb at 1160 × 820 and 848 × 620. Build from `7647486` with local backdrop, hover and clean Save changes. Use disposable copies A and B of [gopickuproom](../../../../romkit/examples/gopickuproom), a private library and configuration. Start with A clean, no history, Palette 0, Pencil and ink 1. Select the second thumbnail. Its gold pattern has a white highlight on the left and empty corners.

## Control

The **Tiles** tab is first in the top navigation. Click it from Map and while it is already active. The target is the tab, with Pencil providing the observable edits.

## Expected behavior

Returning restores the active tile and earlier stroke. Hover, switching tabs and reselecting Tiles leave the project and history unchanged. One Undo removes only the second stroke. Redo restores it until another stroke replaces that branch. Save advances the clean position only on success. Confirmed discard restores that position.

## Validation method

Compare the selected pattern, preview, dirty indicator and history buttons at each transition. Compare manifests byte for byte before Save and after discard. Decode saved tile pixels and compare unrelated slots and map data. S01 checks navigation and toolbar history. S02 checks failure, retry, save point and reopen. S03 and S04 document an interrupted attempt. S05–S07 repeat the compact checks and exercise both discard routes. GIFs are paced Xvfb window captures with a ring at the pointer. The final frame holds twice as long. These checks do not measure response time or a person's first attempt.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Partial | S01 and S05 retain the selected pattern at both sizes. F02 replaces the single-tile workflow. Repeat on the full set. |
| Undo | Pass | S01 removes the second corner only. S05 removes the later stroke. |
| Redo | Pass | S01 restores both corners. S05 rejects the old branch. |
| Save | Pass | S02 covers failure, retry and save position. S05 and S06 verify reopened pixels. |
| Discard changes | Pass | S06 and S07 cover both cancellation and confirmation. |
| Runtime calls | Pass | Source trace checked against S01, S05–S07 and the targeted lifecycle test below. |
| Package imports | Pass | Direct edges verified with go list and the dependency audit. |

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
    T-->>User: Show selected tile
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

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Keep navigation in the workspace and painting in Tiles. Test selection and history across tab changes. | Workspace | Implemented | [TestTilesTabPreservesSelectionAndHistory](../../../../internal/smsengine/gui/editor/project_history_test.go) passed. |
| R02 | Workflow | Keep the current tile number, thumbnail outline and preview visible on return. | Tiles | Open | F02 replaces the individual thumbnail strip. Recheck the active set and canvas location on return from Map at both widths. |
| R03 | Workflow | Confirm the folder dialog has closed before sending canvas inputs. | Review procedure | Implemented | S03 exposed the issue. S05–S06 repeated the checks. The [skill](../../../../.agents/skills/validate-tiles-control/SKILL.md#run-and-record) now calls for a visible state check. |
| R04 | Workflow | Choose a project directory using the Import picker interaction. | Shell | Implemented | [Open folder S01–S07](../114-open-folder/review.md) cover native and built-in pickers, typed paths and discard protection. |
| R05 | Workflow | Replace the individual thumbnail strip with a tile set list like the Palettes list. | Tiles browser | Implemented · [screens](full-set.md#running-editor) | F02 · [M115](../../../milestones/tiles-control-checklist.md#m115) · Switch sets and return from Map. Verify the active set and canvas position. |
| R06 | Workflow | Remove Size and its 4 × 4 limit. Show the full set with zoom and drag to pan. | Tiles canvas | Implemented · [screens](full-set.md#running-editor) | F02 · [M116](../../../milestones/tiles-control-checklist.md#m116) · Reach and paint a distant tile without changing layout or creating navigation history. |
| R07 | Workflow | Select a rectangle of pixels or whole tiles and paint it in one action. | Tiles tools | Open | F03 · [M116](../../../milestones/tiles-control-checklist.md#m116) · Verify Escape, one Undo, Redo and unchanged cells outside the rectangle. |
| R08 | Code | Persist cell positions, blanks, pattern references and transforms independently of build allocation. | ROMKit tile model | Open | F04 · [M118](../../../milestones/tiles-control-checklist.md#m118) · Round-trip asymmetric, duplicate, flipped and rotated cells. Compare positions, IDs and rendered pixels. |
| R09 | Code | Remove unused and redundant patterns during build while preserving referenced graphics. | ROMKit build | Open | F04 · [M123](../../../milestones/tiles-control-checklist.md#m123) · Compare pattern counts, rendered output and references. Verify building leaves the editor file intact. |
| R10 | Workflow | Use a minimum 32 × 24 tile canvas and grow each dimension to fit the set. | Tiles canvas | Open | F05 · [M116](../../../milestones/tiles-control-checklist.md#m116) · Check small, exact, wide, tall and oversized sets. Avoid allocating art for empty viewport space. |
| R11 | Code | Track saved bounds independently of the visible canvas. Preserve every cell inside the rectangle. | ROMKit tile model | Open | F06–F07 · [M116](../../../milestones/tiles-control-checklist.md#m116) and [M118](../../../milestones/tiles-control-checklist.md#m118) · Reopen one tile, then a 3 × 2 sheet with four blanks. Undo growth at the top and left. |
| R12 | Workflow | Name a tile rectangle and return to the same drawing by choosing its group. | Tiles inspector | Open | F08 · [M118](../../../milestones/tiles-control-checklist.md#m118) · [Group storage and publication](../../../guides/use-asset-library.md#open-a-design-review-sheet) preserve names and rectangles. Creating and selecting a group in the editor still needs implementation and review. |
| R13 | Workflow | Offer Whole set and named groups in the Map picker for each tile set. | Map | Open | F08–F09 · [M120](../../../milestones/tiles-control-checklist.md#m120) · Place one tile, a chest and a full room. Compare blank policies and reject an oversized group. |
| R14 | Workflow | Compare player poses with a shared origin and assess reuse in Sprites and Animations. | Sprites | Open | F09 · [M123](../../../milestones/tiles-control-checklist.md#m123) · Test the [pose proposal](full-set.md#additions-worth-considering) with four aligned frames. |
| R15 | Workflow | Set the saved bounds explicitly to include blank margins. | Tiles canvas | Open | [Design proposal](full-set.md#proposed-editing-rules) · Test a mostly empty room and a crop that would split a group. |
| R16 | Workflow | Slice regularly spaced frames into named groups in one operation. | Tiles inspector | Open | [Design proposal](full-set.md#additions-worth-considering) · Preview the order of four frames and cancel or undo the batch. |
| R17 | Workflow | Show uses of a pattern before a shared edit. | Tiles inspector | Open | [Design proposal](full-set.md#additions-worth-considering) · Compare the preview with affected cells in two groups and a room. |
| R18 | Workflow | Allow pose-only groups to be hidden in the Map picker. | Map | Open | [Design proposal](full-set.md#additions-worth-considering) · Verify a mixed sheet can still supply shared drawings to both destinations. |

## File review

In S01 and S05, could you tell which tile was active when you returned from Map? Which cue did you use? Did clicking Tiles again behave as expected?

**Reviewer notes**

1. The Open Folder button must open be like the file picker in import artwork.
2. Instead of showing just one tile let's remove the Size button that allows up to only 4x4 tiles and display a default size SMS window size, users will use zoom and drag actions to draw in specific tiles. The tile canvas now will display the complete tileset. The under toolbar that displayed each tile now will have tileset itens like the Palette workspace that has a list of palettes.
3. Like we did in the backdrop it should be possible to select pixels or tiles and paint them in just one action.
4. Since now the tileset tiles position is relevant for displaying for edition we will keep saving tiles that aren't painted or are equivalent by flips or rotations. But each tile in the tile set will reference it's internal unique pattern so when building we will still remove duplications or unsed tiles and tile patterns.
5. When the tile set is bigger than the default SMS window size then expand it to the tileset dimensions.

**Feedback log**

**F01 · Reviewer notes 1 · Implemented · R04**

> The Open Folder button must open be like the file picker in import artwork.

**F02 · Reviewer notes 2 · Open · R02, R05 and R06**

> Instead of showing just one tile let's remove the Size button that allows up to only 4x4 tiles and display a default size SMS window size, users will use zoom and drag actions to draw in specific tiles. The tile canvas now will display the complete tileset. The under toolbar that displayed each tile now will have tileset itens like the Palette workspace that has a list of palettes.

**F03 · Reviewer notes 3 · Open · R07**

> Like we did in the backdrop it should be possible to select pixels or tiles and paint them in just one action.

**F04 · Reviewer notes 4 · Open · R08 and R09**

> Since now the tileset tiles position is relevant for displaying for edition we will keep saving tiles that aren't painted or are equivalent by flips or rotations. But each tile in the tile set will reference it's internal unique pattern so when building we will still remove duplications or unsed tiles and tile patterns.

**F05 · Reviewer notes 5 · Open · R10**

> When the tile set is bigger than the default SMS window size then expand it to the tileset dimensions.

The suggestions above track the requested outcomes and verification steps. The working interpretation of SMS size is 256 × 192 pixels, or 32 × 24 tiles. The minimum canvas is a viewing area. Explicit blank cells within a saved set retain their positions. See [Sheet and SheetCell](../../../../internal/romkit/tile/sheet.go) for the current distinction between cell layout, pattern identity and hardware slots.

**F06 · Chat, full-set design 1 · Open · R11**

> A tile set with a single tile (even if the canvas show 32x24 I can draw in one tile and save just that one).

**F07 · Chat, full-set design 2 · Open · R11**

> A tile set with less than 32x24 tiles, but always a matrix will be saved (there will be no holes in the tileset matrix).

**F08 · Chat, full-set design 3 · Open · R12 and R13**

> If someone draws a tile set with two or more tiles than it should be possible to group these tiles in a way that we can use the groups in the map after (map still allow choosing tilesets but it will not display single tiles, it will display tile groups or whatever is the best name).

**F09 · Chat, full-set design 4 · Open · R13 and R14**

> The main idea is that a tileset can be a whole map that will be imported "as is" in the map workspace, or some kind of sheet with multiple drawing that will be grouped individually for usage, like a tileset with all player drawings for animation each group will be a player in a different position or for example sheets with furniture or items.

The [prototype](full-set.html) explores F06–F09. R15–R18 are optional additions proposed for review. None of these rows records a passing editor run.
