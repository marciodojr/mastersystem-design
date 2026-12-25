# Sprites control checklist

[v1.22.0 roadmap](../roadmaps/v1.22.0.md) · [Review procedure](../roadmaps/v1.22.0.md#how-to-review-a-control) · [Inventory and original findings](../reviews/sprites/139-inventory/review.md)

All 23 M139 rows passed [scripted checks](../reviews/sprites/139-inventory/recovery.md) after the [redesign](../reviews/sprites/139-sprites-tab/left-rail.md#desktop-checks). All ten M140 controls passed the [sprite library workflow](../reviews/sprites/140-delete-sprite/lifecycle.md). All 26 M141 controls passed the [source and preview workflow](../reviews/sprites/141-sprite-source-header/workflow.md). All 11 M142 controls passed the [canvas navigation checks](../reviews/sprites/142-fit/navigation.md). All 19 M143 controls passed the [parts and origin checks](../reviews/sprites/143-canvas-bounds/parts.md). All 21 current M144 controls passed the [picker follow-up](../reviews/sprites/144-frame-picker/review.md) and [animation library and timeline checks](../reviews/sprites/144-timeline-row/workflow.md). All 13 M145 controls passed the [timing and playback checks](../reviews/sprites/145-timing/workflow.md). The linked files retain their original failures and scripted retests. Unaided artist observations remain separate. Each row starts a separate review. **Standard** compares the control with a named workspace reference; **Use** checks that an artist can complete the stated task and predict the result. A justified difference can pass Standard without copying another workspace. **Calls** and **Imports** cover the runtime and package diagrams. Replace each dash (not reviewed) with a linked Pass, Partial or Fail. Only eight passes close a row. Initial probes are leads, not completed reviews.

Exercise every applicable route in the record, including shortcuts, repeated values, transient fields, empty and unavailable states. Check shared controls in **both** modes. For view-only actions and readouts, perform the lifecycle on the edit they help make. For a failed or blocked action, verify no mutation, correct the cause and repeat successfully. Add a row if a new control appears.

## M139

Compare the [shell actions](../../internal/smsengine/gui/editor/shell/ui/actions.yaml), [shortcuts](../../internal/smsengine/gui/editor/shell/ui/shortcuts.yaml), [folder browser](../../internal/smsengine/gui/editor/file_browser.go) and [dialogs](../../internal/smsengine/gui/editor/shell/ui/dialogs.yaml) with [Tiles](tiles-control-checklist.md#m114). Start with a saved Pickup Room A and a different project B.

| Control | Task and observable result | Standard | Use | Undo | Redo | Save | Discard | Calls | Imports |
|---|---|---|---|---|---|---|---|---|---|
| Sprites tab | Return from Tiles and Map. Identify the mode, asset and selection before editing. | [Pass][sprites-tab] | [Pass][sprites-tab] | [Pass][sprites-tab] | [Pass][sprites-tab] | [Pass][sprites-tab] | [Pass][sprites-tab] | [Pass][sprites-tab] | [Pass][sprites-tab] |
| Animations switch | Find the timeline from a selected pose. Check icon, label, pending input and which pose will supply a frame. | [Pass][animations-switch] | [Pass][animations-switch] | [Pass][animations-switch] | [Pass][animations-switch] | [Pass][animations-switch] | [Pass][animations-switch] | [Pass][animations-switch] | [Pass][animations-switch] |
| Sprites switch | Return during preview. Check the destination icon, selected pose, viewport and play state. | [Pass][sprites-switch] | [Pass][sprites-switch] | [Pass][sprites-switch] | [Pass][sprites-switch] | [Pass][sprites-switch] | [Pass][sprites-switch] | [Pass][sprites-switch] | [Pass][sprites-switch] |
| Inspector wheel | Open all sections and reach the last one. Check routing over thumbnails and the timeline. | [Pass][inspector-wheel] | [Pass][inspector-wheel] | [Pass][inspector-wheel] | [Pass][inspector-wheel] | [Pass][inspector-wheel] | [Pass][inspector-wheel] | [Pass][inspector-wheel] | [Pass][inspector-wheel] |
| Inspector scrollbar | Drag and page by track. Verify clipped controls cannot receive input outside the inspector. | [Pass][inspector-scrollbar] | [Pass][inspector-scrollbar] | [Pass][inspector-scrollbar] | [Pass][inspector-scrollbar] | [Pass][inspector-scrollbar] | [Pass][inspector-scrollbar] | [Pass][inspector-scrollbar] | [Pass][inspector-scrollbar] |
| Floating labels | Identify each icon and truncated name. Check disabled reasons, shortcut hints, one label at a time and dismissal during drag or dialog. | [Pass][floating-labels] | [Pass][floating-labels] | [Pass][floating-labels] | [Pass][floating-labels] | [Pass][floating-labels] | [Pass][floating-labels] | [Pass][floating-labels] | [Pass][floating-labels] |
| Undo | Reverse a drag and a frame edit in order across modes. Compare the button and Ctrl+Z; check empty history and text focus. | [Pass][undo] | [Pass][undo] | [Pass][undo] | [Pass][undo] | [Pass][undo] | [Pass][undo] | [Pass][undo] | [Pass][undo] |
| Redo | Compare the button, Ctrl+Shift+Z and Ctrl+Y. Make a different edit after Undo; old Redo must disappear. | [Pass][redo] | [Pass][redo] | [Pass][redo] | [Pass][redo] | [Pass][redo] | [Pass][redo] | [Pass][redo] | [Pass][redo] |
| Save | Compare Ctrl+S and the button. Check clean, dirty, repeat, failed write, retry and crossing the save point. | [Pass][save] | [Pass][save] | [Pass][save] | [Pass][save] | [Pass][save] | [Pass][save] | [Pass][save] | [Pass][save] |
| Open folder | Pick B from dirty A. Compare native and built-in selection and cancellation without losing the pose. | [Pass][open-folder] | [Pass][open-folder] | [Pass][open-folder] | [Pass][open-folder] | [Pass][open-folder] | [Pass][open-folder] | [Pass][open-folder] | [Pass][open-folder] |
| Folder list | Browse and scroll nested directories with pointer and keyboard. Navigation alone must not replace A. | [Pass][folder-list] | [Pass][folder-list] | [Pass][folder-list] | [Pass][folder-list] | [Pass][folder-list] | [Pass][folder-list] | [Pass][folder-list] | [Pass][folder-list] |
| Up | Ascend one directory and try the root. Keep the unsaved animation. | [Pass][up] | [Pass][up] | [Pass][up] | [Pass][up] | [Pass][up] | [Pass][up] | [Pass][up] | [Pass][up] |
| Browser Open folder | Open the displayed directory, not the focused child. Check the replacement prompt and destination. | [Pass][browser-open-folder] | [Pass][browser-open-folder] | [Pass][browser-open-folder] | [Pass][browser-open-folder] | [Pass][browser-open-folder] | [Pass][browser-open-folder] | [Pass][browser-open-folder] | [Pass][browser-open-folder] |
| Browser Cancel | Cancel from a nested directory with the button or Escape. Keep the selected pose and unsaved edits. | [Pass][browser-cancel] | [Pass][browser-cancel] | [Pass][browser-cancel] | [Pass][browser-cancel] | [Pass][browser-cancel] | [Pass][browser-cancel] | [Pass][browser-cancel] | [Pass][browser-cancel] |
| Enter path | Switch from browsing to typing, including recovery after an invalid destination. | [Pass][enter-path] | [Pass][enter-path] | [Pass][enter-path] | [Pass][enter-path] | [Pass][enter-path] | [Pass][enter-path] | [Pass][enter-path] | [Pass][enter-path] |
| Project folder field | Edit and paste a path. Text shortcuts must not alter the selected part or history. | [Pass][project-folder-field] | [Pass][project-folder-field] | [Pass][project-folder-field] | [Pass][project-folder-field] | [Pass][project-folder-field] | [Pass][project-folder-field] | [Pass][project-folder-field] | [Pass][project-folder-field] |
| Open confirmation | Try Open and Enter with valid, empty and invalid paths; confirm the intended destination. | [Pass][open-confirmation] | [Pass][open-confirmation] | [Pass][open-confirmation] | [Pass][open-confirmation] | [Pass][open-confirmation] | [Pass][open-confirmation] | [Pass][open-confirmation] | [Pass][open-confirmation] |
| Path dialog Cancel | Escape or cancel after typing a different path. Keep the prior project and history. | [Pass][path-dialog-cancel] | [Pass][path-dialog-cancel] | [Pass][path-dialog-cancel] | [Pass][path-dialog-cancel] | [Pass][path-dialog-cancel] | [Pass][path-dialog-cancel] | [Pass][path-dialog-cancel] | [Pass][path-dialog-cancel] |
| Replacement Cancel | Decline the discard prompt after picking or typing B. Check the correct return target and keep A editable. | [Pass][replacement-cancel] | [Pass][replacement-cancel] | [Pass][replacement-cancel] | [Pass][replacement-cancel] | [Pass][replacement-cancel] | [Pass][replacement-cancel] | [Pass][replacement-cancel] | [Pass][replacement-cancel] |
| Replacement Discard changes | Open B, reopen A and compare the last saved pose and animation. | [Pass][replacement-discard-changes] | [Pass][replacement-discard-changes] | [Pass][replacement-discard-changes] | [Pass][replacement-discard-changes] | [Pass][replacement-discard-changes] | [Pass][replacement-discard-changes] | [Pass][replacement-discard-changes] | [Pass][replacement-discard-changes] |
| Window close | Compare clean, pending field and committed unsaved edit states. Inspect the prompt. | [Pass][window-close] | [Pass][window-close] | [Pass][window-close] | [Pass][window-close] | [Pass][window-close] | [Pass][window-close] | [Pass][window-close] | [Pass][window-close] |
| Close Cancel | Keep the unsaved pose, then undo it. Check Escape as well as the button. | [Pass][close-cancel] | [Pass][close-cancel] | [Pass][close-cancel] | [Pass][close-cancel] | [Pass][close-cancel] | [Pass][close-cancel] | [Pass][close-cancel] | [Pass][close-cancel] |
| Close Discard changes | Restart A. Verify only the saved data returns and B is untouched. | [Pass][close-discard-changes] | [Pass][close-discard-changes] | [Pass][close-discard-changes] | [Pass][close-discard-changes] | [Pass][close-discard-changes] | [Pass][close-discard-changes] | [Pass][close-discard-changes] | [Pass][close-discard-changes] |

[sprites-tab]: ../reviews/sprites/139-sprites-tab/review.md
[animations-switch]: ../reviews/sprites/139-animations-switch/review.md
[sprites-switch]: ../reviews/sprites/139-sprites-switch/review.md
[inspector-wheel]: ../reviews/sprites/139-inspector-wheel/review.md
[inspector-scrollbar]: ../reviews/sprites/139-inspector-scrollbar/review.md
[floating-labels]: ../reviews/sprites/139-floating-labels/review.md
[undo]: ../reviews/sprites/139-undo/review.md
[redo]: ../reviews/sprites/139-redo/review.md
[save]: ../reviews/sprites/139-save/review.md
[open-folder]: ../reviews/sprites/139-open-folder/review.md
[folder-list]: ../reviews/sprites/139-folder-list/review.md
[up]: ../reviews/sprites/139-up/review.md
[browser-open-folder]: ../reviews/sprites/139-browser-open-folder/review.md
[browser-cancel]: ../reviews/sprites/139-browser-cancel/review.md
[enter-path]: ../reviews/sprites/139-enter-path/review.md
[project-folder-field]: ../reviews/sprites/139-project-folder-field/review.md
[open-confirmation]: ../reviews/sprites/139-open-confirmation/review.md
[path-dialog-cancel]: ../reviews/sprites/139-path-dialog-cancel/review.md
[replacement-cancel]: ../reviews/sprites/139-replacement-cancel/review.md
[replacement-discard-changes]: ../reviews/sprites/139-replacement-discard-changes/review.md
[window-close]: ../reviews/sprites/139-window-close/review.md
[close-cancel]: ../reviews/sprites/139-close-cancel/review.md
[close-discard-changes]: ../reviews/sprites/139-close-discard-changes/review.md

## M140

Compare the [shared library](../../internal/smsengine/gui/editor/actorview/ui/library.yaml) with Entities and the Tiles project browser. Use long, similar names and distinct parts.

| Control | Task and observable result | Standard | Use | Undo | Redo | Save | Discard | Calls | Imports |
|---|---|---|---|---|---|---|---|---|---|
| Find sprite | Filter by name without retargeting. Compare an empty library with no matches, disabled actions, Esc and clearing the search. | [Pass][find-sprite] | [Pass][find-sprite] | [Pass][find-sprite] | [Pass][find-sprite] | [Pass][find-sprite] | [Pass][find-sprite] | [Pass][find-sprite] | [Pass][find-sprite] |
| Sprite browser resize | Drag the handle to reveal another row. Check limits and selection after resizing the window. | [Pass][sprite-browser-resize] | [Pass][sprite-browser-resize] | [Pass][sprite-browser-resize] | [Pass][sprite-browser-resize] | [Pass][sprite-browser-resize] | [Pass][sprite-browser-resize] | [Pass][sprite-browser-resize] | [Pass][sprite-browser-resize] |
| Sprite browser scrollbar | Reach the last card by thumb and track. Switch workspaces and return to a visible selection. | [Pass][sprite-browser-scrollbar] | [Pass][sprite-browser-scrollbar] | [Pass][sprite-browser-scrollbar] | [Pass][sprite-browser-scrollbar] | [Pass][sprite-browser-scrollbar] | [Pass][sprite-browser-scrollbar] | [Pass][sprite-browser-scrollbar] | [Pass][sprite-browser-scrollbar] |
| Sprite card | Distinguish two truncated names, select the intended pose and clear stale part selection. | [Pass][sprite-card] | [Pass][sprite-card] | [Pass][sprite-card] | [Pass][sprite-card] | [Pass][sprite-card] | [Pass][sprite-card] | [Pass][sprite-card] | [Pass][sprite-card] |
| Sprite browser wheel | Reach the first and last rows without moving the canvas. Check visibility after copy and delete. | [Pass][sprite-browser-wheel] | [Pass][sprite-browser-wheel] | [Pass][sprite-browser-wheel] | [Pass][sprite-browser-wheel] | [Pass][sprite-browser-wheel] | [Pass][sprite-browser-wheel] | [Pass][sprite-browser-wheel] | [Pass][sprite-browser-wheel] |
| Create sprite | Start empty and with a selected pattern. Identify the initial 8 × 8 part before adding another. | [Pass][create-sprite] | [Pass][create-sprite] | [Pass][create-sprite] | [Pass][create-sprite] | [Pass][create-sprite] | [Pass][create-sprite] | [Pass][create-sprite] | [Pass][create-sprite] |
| Copy sprite | Duplicate a multi-part pose. Move one part, then use Move pose to realign the copy without changing the original. | [Pass][copy-sprite] | [Pass][copy-sprite] | [Pass][copy-sprite] | [Pass][copy-sprite] | [Pass][copy-sprite] | [Pass][copy-sprite] | [Pass][copy-sprite] | [Pass][copy-sprite] |
| Rename sprite | Open the name field on a referenced sprite. Check the target and that opening alone does not commit. | [Pass][rename-sprite] | [Pass][rename-sprite] | [Pass][rename-sprite] | [Pass][rename-sprite] | [Pass][rename-sprite] | [Pass][rename-sprite] | [Pass][rename-sprite] | [Pass][rename-sprite] |
| Sprite name field | Select, paste, edit, cancel, reject blank and confirm a long name. Check references by ID, not caption. | [Pass][sprite-name-field] | [Pass][sprite-name-field] | [Pass][sprite-name-field] | [Pass][sprite-name-field] | [Pass][sprite-name-field] | [Pass][sprite-name-field] | [Pass][sprite-name-field] | [Pass][sprite-name-field] |
| Delete sprite | Remove an unused pose. Try one used by a frame and one used directly by an entity. Check the reason and recovery. | [Pass][delete-sprite] | [Pass][delete-sprite] | [Pass][delete-sprite] | [Pass][delete-sprite] | [Pass][delete-sprite] | [Pass][delete-sprite] | [Pass][delete-sprite] | [Pass][delete-sprite] |

[find-sprite]: ../reviews/sprites/140-find-sprite/review.md
[sprite-browser-resize]: ../reviews/sprites/140-sprite-browser-resize/review.md
[sprite-browser-scrollbar]: ../reviews/sprites/140-sprite-browser-scrollbar/review.md
[sprite-card]: ../reviews/sprites/140-sprite-card/review.md
[sprite-browser-wheel]: ../reviews/sprites/140-sprite-browser-wheel/review.md
[create-sprite]: ../reviews/sprites/140-create-sprite/review.md
[copy-sprite]: ../reviews/sprites/140-copy-sprite/review.md
[rename-sprite]: ../reviews/sprites/140-rename-sprite/review.md
[sprite-name-field]: ../reviews/sprites/140-sprite-name-field/review.md
[delete-sprite]: ../reviews/sprites/140-delete-sprite/review.md

## M141

Compare [pattern selection](../../internal/smsengine/gui/editor/sprites/editor.go) with the Map picker, and the [preview menu](../../internal/smsengine/gui/editor/sprite_palette.go) with Map and Palettes. Use more than 48 patterns and a partial final row.

| Control | Task and observable result | Standard | Use | Undo | Redo | Save | Discard | Calls | Imports |
|---|---|---|---|---|---|---|---|---|---|
| Sprite source header | Collapse the picker and identify the active source. Return after changing modes and resizing. | [Pass][sprite-source-header] | [Pass][sprite-source-header] | [Pass][sprite-source-header] | [Pass][sprite-source-header] | [Pass][sprite-source-header] | [Pass][sprite-source-header] | [Pass][sprite-source-header] | [Pass][sprite-source-header] |
| Groups | Switch from a single tile to named groups without editing the selected pose. Try a project with no groups. | [Pass][groups] | [Pass][groups] | [Pass][groups] | [Pass][groups] | [Pass][groups] | [Pass][groups] | [Pass][groups] | [Pass][groups] |
| Tiles | Switch back to the same pattern, tile set and scroll position. Confirm a click adds only one part. | [Pass][tiles] | [Pass][tiles] | [Pass][tiles] | [Pass][tiles] | [Pass][tiles] | [Pass][tiles] | [Pass][tiles] | [Pass][tiles] |
| Groups · tile set | Choose a set with no groups, then one with poses. Check that an unrelated stamp is cleared and Esc closes the list. | [Pass][groups-tile-set] | [Pass][groups-tile-set] | [Pass][groups-tile-set] | [Pass][groups-tile-set] | [Pass][groups-tile-set] | [Pass][groups-tile-set] | [Pass][groups-tile-set] | [Pass][groups-tile-set] |
| Find group | Match only group names in the chosen set. Clear the query and check the selection comes back into view. | [Pass][find-group] | [Pass][find-group] | [Pass][find-group] | [Pass][find-group] | [Pass][find-group] | [Pass][find-group] | [Pass][find-group] | [Pass][find-group] |
| Group borders | Compare with the Map Grid toggle beside search. Keep canvas Grid independent. | [Pass][group-borders] | [Pass][group-borders] | [Pass][group-borders] | [Pass][group-borders] | [Pass][group-borders] | [Pass][group-borders] | [Pass][group-borders] | [Pass][group-borders] |
| Group wheel | Scroll to the last group. Confirm that the inspector and canvas do not move while scrolling the grid. | [Pass][group-wheel] | [Pass][group-wheel] | [Pass][group-wheel] | [Pass][group-wheel] | [Pass][group-wheel] | [Pass][group-wheel] | [Pass][group-wheel] | [Pass][group-wheel] |
| Group scrollbar | Use thumb and track to reach hidden groups in the compact picker. | [Pass][group-scrollbar] | [Pass][group-scrollbar] | [Pass][group-scrollbar] | [Pass][group-scrollbar] | [Pass][group-scrollbar] | [Pass][group-scrollbar] | [Pass][group-scrollbar] | [Pass][group-scrollbar] |
| Group zoom | Zoom at a picture with Ctrl or Command and the wheel. Check the anchor and canvas zoom. | [Pass][group-zoom] | [Pass][group-zoom] | [Pass][group-zoom] | [Pass][group-zoom] | [Pass][group-zoom] | [Pass][group-zoom] | [Pass][group-zoom] | [Pass][group-zoom] |
| Group thumbnail | Choose similarly named groups in different sets, including Pose only. Compare dimensions and transparent margins with Tiles. | [Pass][group-thumbnail] | [Pass][group-thumbnail] | [Pass][group-thumbnail] | [Pass][group-thumbnail] | [Pass][group-thumbnail] | [Pass][group-thumbnail] | [Pass][group-thumbnail] | [Pass][group-thumbnail] |
| Stamp preview | Check gaps, orientation, peak scanline and total cost with existing parts. Hover on an invalid destination. | [Pass][stamp-preview] | [Pass][stamp-preview] | [Pass][stamp-preview] | [Pass][stamp-preview] | [Pass][stamp-preview] | [Pass][stamp-preview] | [Pass][stamp-preview] | [Pass][stamp-preview] |
| Create from group | Use + with and without a valid selection. Check the anchor, starter part, saved references and later group edits. | [Pass][create-from-group] | [Pass][create-from-group] | [Pass][create-from-group] | [Pass][create-from-group] | [Pass][create-from-group] | [Pass][create-from-group] | [Pass][create-from-group] | [Pass][create-from-group] |
| Stamp group | Reselect the group to place twice, undo one stamp, adjust a part. Replace exact matches and preserve partial overlaps. Reject unsupported artwork, invalid offsets and part 65 without partial edits. | [Pass][stamp-group] | [Pass][stamp-group] | [Pass][stamp-group] | [Pass][stamp-group] | [Pass][stamp-group] | [Pass][stamp-group] | [Pass][stamp-group] | [Pass][stamp-group] |
| Clear stamp | Use Escape with search focused, then on canvas and with the source collapsed. Verify the next click. | [Pass][clear-stamp] | [Pass][clear-stamp] | [Pass][clear-stamp] | [Pass][clear-stamp] | [Pass][clear-stamp] | [Pass][clear-stamp] | [Pass][clear-stamp] | [Pass][clear-stamp] |
| Pattern grid | Pick corners, slots 47 and 48 and an empty cell. Distinguish choosing for placement from replacing a selected part. | [Pass][pattern-grid] | [Pass][pattern-grid] | [Pass][pattern-grid] | [Pass][pattern-grid] | [Pass][pattern-grid] | [Pass][pattern-grid] | [Pass][pattern-grid] | [Pass][pattern-grid] |
| Tiles · tile set | Scroll the list, choose a set, then pick a thumbnail. Check the project slot, return to All tile sets and verify the choice stays visible. | [Pass][tiles-tile-set] | [Pass][tiles-tile-set] | [Pass][tiles-tile-set] | [Pass][tiles-tile-set] | [Pass][tiles-tile-set] | [Pass][tiles-tile-set] | [Pass][tiles-tile-set] | [Pass][tiles-tile-set] |
| Tile borders | Toggle the picker grid independently of the group and canvas grids. | [Pass][tile-borders] | [Pass][tile-borders] | [Pass][tile-borders] | [Pass][tile-borders] | [Pass][tile-borders] | [Pass][tile-borders] | [Pass][tile-borders] | [Pass][tile-borders] |
| Tile wheel | Reach the last row without moving the inspector or changing the selected pattern. | [Pass][tile-wheel] | [Pass][tile-wheel] | [Pass][tile-wheel] | [Pass][tile-wheel] | [Pass][tile-wheel] | [Pass][tile-wheel] | [Pass][tile-wheel] | [Pass][tile-wheel] |
| Tile scrollbar | Drag the thumb and page by track. Check the last partial row at minimum size. | [Pass][tile-scrollbar] | [Pass][tile-scrollbar] | [Pass][tile-scrollbar] | [Pass][tile-scrollbar] | [Pass][tile-scrollbar] | [Pass][tile-scrollbar] | [Pass][tile-scrollbar] | [Pass][tile-scrollbar] |
| Tile zoom | Zoom over a tile with Ctrl or Command and the wheel. Return from Groups and verify the zoom and position. | [Pass][tile-zoom] | [Pass][tile-zoom] | [Pass][tile-zoom] | [Pass][tile-zoom] | [Pass][tile-zoom] | [Pass][tile-zoom] | [Pass][tile-zoom] | [Pass][tile-zoom] |
| Tile number and enlarged preview | Predict the next part by index and pixels. Compare with Tiles → Sprite and the placed result. | [Pass][tile-number-and-enlarged-preview] | [Pass][tile-number-and-enlarged-preview] | [Pass][tile-number-and-enlarged-preview] | [Pass][tile-number-and-enlarged-preview] | [Pass][tile-number-and-enlarged-preview] | [Pass][tile-number-and-enlarged-preview] | [Pass][tile-number-and-enlarged-preview] | [Pass][tile-number-and-enlarged-preview] |
| Preview dropdown | Open, toggle closed, click outside, right-click and Escape. No input should pass through to the canvas. | [Pass][preview-dropdown] | [Pass][preview-dropdown] | [Pass][preview-dropdown] | [Pass][preview-dropdown] | [Pass][preview-dropdown] | [Pass][preview-dropdown] | [Pass][preview-dropdown] | [Pass][preview-dropdown] |
| Preview menu scrolling | Reach a named palette beyond eight rows. Reopen on the current choice without moving the canvas. | [Pass][preview-menu-scrolling] | [Pass][preview-menu-scrolling] | [Pass][preview-menu-scrolling] | [Pass][preview-menu-scrolling] | [Pass][preview-menu-scrolling] | [Pass][preview-menu-scrolling] | [Pass][preview-menu-scrolling] | [Pass][preview-menu-scrolling] |
| Named preview palette | Check grid, enlarged pattern, composition and swatches. Verify the override does not reassign game colors or leak into animation. | [Pass][named-preview-palette] | [Pass][named-preview-palette] | [Pass][named-preview-palette] | [Pass][named-preview-palette] | [Pass][named-preview-palette] | [Pass][named-preview-palette] | [Pass][named-preview-palette] | [Pass][named-preview-palette] |
| Map 1 option | Return to following slot 1. Change its assignment in Palettes and check which views follow. | [Pass][map-1-option] | [Pass][map-1-option] | [Pass][map-1-option] | [Pass][map-1-option] | [Pass][map-1-option] | [Pass][map-1-option] | [Pass][map-1-option] | [Pass][map-1-option] |
| Palette strip | Recognize index 0 as transparent and match the other 15 inks. Verify the strip is not mistaken for an ink editor. | [Pass][palette-strip] | [Pass][palette-strip] | [Pass][palette-strip] | [Pass][palette-strip] | [Pass][palette-strip] | [Pass][palette-strip] | [Pass][palette-strip] | [Pass][palette-strip] |

[sprite-source-header]: ../reviews/sprites/141-sprite-source-header/review.md
[groups]: ../reviews/sprites/141-groups/review.md
[tiles]: ../reviews/sprites/141-tiles/review.md
[groups-tile-set]: ../reviews/sprites/141-groups-tile-set/review.md
[find-group]: ../reviews/sprites/141-find-group/review.md
[group-borders]: ../reviews/sprites/141-group-borders/review.md
[group-wheel]: ../reviews/sprites/141-group-wheel/review.md
[group-scrollbar]: ../reviews/sprites/141-group-scrollbar/review.md
[group-zoom]: ../reviews/sprites/141-group-zoom/review.md
[group-thumbnail]: ../reviews/sprites/141-group-thumbnail/review.md
[stamp-preview]: ../reviews/sprites/141-stamp-preview/review.md
[create-from-group]: ../reviews/sprites/141-create-from-group/review.md
[stamp-group]: ../reviews/sprites/141-stamp-group/review.md
[clear-stamp]: ../reviews/sprites/141-clear-stamp/review.md
[pattern-grid]: ../reviews/sprites/141-pattern-grid/review.md
[tiles-tile-set]: ../reviews/sprites/141-tiles-tile-set/review.md
[tile-borders]: ../reviews/sprites/141-tile-borders/review.md
[tile-wheel]: ../reviews/sprites/141-tile-wheel/review.md
[tile-scrollbar]: ../reviews/sprites/141-tile-scrollbar/review.md
[tile-zoom]: ../reviews/sprites/141-tile-zoom/review.md
[tile-number-and-enlarged-preview]: ../reviews/sprites/141-tile-number-and-enlarged-preview/review.md
[preview-dropdown]: ../reviews/sprites/141-preview-dropdown/review.md
[preview-menu-scrolling]: ../reviews/sprites/141-preview-menu-scrolling/review.md
[named-preview-palette]: ../reviews/sprites/141-named-preview-palette/review.md
[map-1-option]: ../reviews/sprites/141-map-1-option/review.md
[palette-strip]: ../reviews/sprites/141-palette-strip/review.md

## M142

Compare both modes with [Map canvas navigation](../guides/smsengine-workspace.md#transform-a-map-cell) and the [shared canvas](../frontend-guide.md#shared-editor-canvas). Use a distant part and a visible anchor.

| Control | Task and observable result | Standard | Use | Undo | Redo | Save | Discard | Calls | Imports |
|---|---|---|---|---|---|---|---|---|---|
| Fit | Show the complete 256 × 256 board and both axes without changing the pose. | [Pass][canvas-fit] | [Pass][canvas-fit] | [Pass][canvas-fit] | [Pass][canvas-fit] | [Pass][canvas-fit] | [Pass][canvas-fit] | [Pass][canvas-fit] | [Pass][canvas-fit] |
| Edit | Zoom back to the fixed anchor after panning away. | [Pass][canvas-edit] | [Pass][canvas-edit] | [Pass][canvas-edit] | [Pass][canvas-edit] | [Pass][canvas-edit] | [Pass][canvas-edit] | [Pass][canvas-edit] | [Pass][canvas-edit] |
| Overview | Click near every corner and check that the last full tile is reachable without placing a part. | [Pass][canvas-overview] | [Pass][canvas-overview] | [Pass][canvas-overview] | [Pass][canvas-overview] | [Pass][canvas-overview] | [Pass][canvas-overview] | [Pass][canvas-overview] | [Pass][canvas-overview] |
| Grid | Toggle the guides without changing Snap. Check the icon, hit target and independent Entities setting. | [Pass][canvas-grid] | [Pass][canvas-grid] | [Pass][canvas-grid] | [Pass][canvas-grid] | [Pass][canvas-grid] | [Pass][canvas-grid] | [Pass][canvas-grid] | [Pass][canvas-grid] |
| Pointer zoom | Use Ctrl/Command+wheel from 1× to 8× and back. Keep the intended pixel under the pointer where bounds permit. | [Pass][canvas-pointer-zoom] | [Pass][canvas-pointer-zoom] | [Pass][canvas-pointer-zoom] | [Pass][canvas-pointer-zoom] | [Pass][canvas-pointer-zoom] | [Pass][canvas-pointer-zoom] | [Pass][canvas-pointer-zoom] | [Pass][canvas-pointer-zoom] |
| Vertical wheel | Reveal a part above the anchor, then reach both limits. Check routing over the list and open menu. | [Pass][canvas-vertical-wheel] | [Pass][canvas-vertical-wheel] | [Pass][canvas-vertical-wheel] | [Pass][canvas-vertical-wheel] | [Pass][canvas-vertical-wheel] | [Pass][canvas-vertical-wheel] | [Pass][canvas-vertical-wheel] | [Pass][canvas-vertical-wheel] |
| Horizontal wheel | Shift+wheel to a negative X position. Check bounds and no vertical drift. | [Pass][canvas-horizontal-wheel] | [Pass][canvas-horizontal-wheel] | [Pass][canvas-horizontal-wheel] | [Pass][canvas-horizontal-wheel] | [Pass][canvas-horizontal-wheel] | [Pass][canvas-horizontal-wheel] | [Pass][canvas-horizontal-wheel] | [Pass][canvas-horizontal-wheel] |
| Horizontal scrollbar | Click track and drag thumb to each end. Release outside without placing a part. | [Pass][canvas-horizontal-scrollbar] | [Pass][canvas-horizontal-scrollbar] | [Pass][canvas-horizontal-scrollbar] | [Pass][canvas-horizontal-scrollbar] | [Pass][canvas-horizontal-scrollbar] | [Pass][canvas-horizontal-scrollbar] | [Pass][canvas-horizontal-scrollbar] | [Pass][canvas-horizontal-scrollbar] |
| Vertical scrollbar | Repeat vertically. Resize until the axis fits and verify the thumb no longer takes input. | [Pass][canvas-vertical-scrollbar] | [Pass][canvas-vertical-scrollbar] | [Pass][canvas-vertical-scrollbar] | [Pass][canvas-vertical-scrollbar] | [Pass][canvas-vertical-scrollbar] | [Pass][canvas-vertical-scrollbar] | [Pass][canvas-vertical-scrollbar] | [Pass][canvas-vertical-scrollbar] |
| Middle-button pan | Start over a part, cross the viewport edge and release. Move the view, not the part. | [Pass][canvas-middle-button-pan] | [Pass][canvas-middle-button-pan] | [Pass][canvas-middle-button-pan] | [Pass][canvas-middle-button-pan] | [Pass][canvas-middle-button-pan] | [Pass][canvas-middle-button-pan] | [Pass][canvas-middle-button-pan] | [Pass][canvas-middle-button-pan] |
| Space + left drag | Pan from empty space and from a part. Check lost focus, release order and the next ordinary click. | [Pass][canvas-space-left-drag] | [Pass][canvas-space-left-drag] | [Pass][canvas-space-left-drag] | [Pass][canvas-space-left-drag] | [Pass][canvas-space-left-drag] | [Pass][canvas-space-left-drag] | [Pass][canvas-space-left-drag] | [Pass][canvas-space-left-drag] |

[canvas-fit]: ../reviews/sprites/142-fit/review.md
[canvas-edit]: ../reviews/sprites/142-edit/review.md
[canvas-overview]: ../reviews/sprites/142-overview/review.md
[canvas-grid]: ../reviews/sprites/142-grid/review.md
[canvas-pointer-zoom]: ../reviews/sprites/142-pointer-zoom/review.md
[canvas-vertical-wheel]: ../reviews/sprites/142-vertical-wheel/review.md
[canvas-horizontal-wheel]: ../reviews/sprites/142-horizontal-wheel/review.md
[canvas-horizontal-scrollbar]: ../reviews/sprites/142-horizontal-scrollbar/review.md
[canvas-vertical-scrollbar]: ../reviews/sprites/142-vertical-scrollbar/review.md
[canvas-middle-button-pan]: ../reviews/sprites/142-middle-button-pan/review.md
[canvas-space-left-drag]: ../reviews/sprites/142-space-left-drag/review.md

## M143

The [placement follow-up](../reviews/sprites/143-sprite-tabs/workflow.md) added three controls. The [scripted review](../reviews/sprites/143-canvas-bounds/parts.md) includes Escape with tiles and groups and the decision to retire right-click removal.

Compare selection and drag feedback with Tiles and Map. Check [sprite input](../../internal/smsengine/gui/editor/sprites/canvas.go), [part removal](../../internal/smsengine/gui/editor/sprites/ui/shortcuts.yaml) and [asset validation](../../internal/romkit/actor/library.go) together.

| Control | Task and observable result | Standard | Use | Undo | Redo | Save | Discard | Calls | Imports |
|---|---|---|---|---|---|---|---|---|---|
| Open sprite tabs | Open multiple cards, switch tabs and overflow the strip. Verify the active pose, camera, dirty dots and frame source after a rename, deletion and history restore. | [Pass][m143-open-sprite-tabs] | [Pass][m143-open-sprite-tabs] | [Pass][m143-open-sprite-tabs] | [Pass][m143-open-sprite-tabs] | [Pass][m143-open-sprite-tabs] | [Pass][m143-open-sprite-tabs] | [Pass][m143-open-sprite-tabs] | [Pass][m143-open-sprite-tabs] |
| Close sprite tab | Close active and inactive tabs. Reopen dirty poses from Project sprites and check that closing a tab preserves their edits. | [Pass][m143-close-sprite-tab] | [Pass][m143-close-sprite-tab] | [Pass][m143-close-sprite-tab] | [Pass][m143-close-sprite-tab] | [Pass][m143-close-sprite-tab] | [Pass][m143-close-sprite-tab] | [Pass][m143-close-sprite-tab] | [Pass][m143-close-sprite-tab] |
| Save sprite | Edit two poses and an animation. Save only the active pose. Check the disk file, undo across the save, retry after a dependency error and discard the remaining edits. | [Pass][m143-save-sprite] | [Pass][m143-save-sprite] | [Pass][m143-save-sprite] | [Pass][m143-save-sprite] | [Pass][m143-save-sprite] | [Pass][m143-save-sprite] | [Pass][m143-save-sprite] | [Pass][m143-save-sprite] |
| Canvas bounds | Stamp across each edge. Accept a top left of 120 and reject 121. Preserve existing overhangs. | [Pass][m143-canvas-bounds] | [Pass][m143-canvas-bounds] | [Pass][m143-canvas-bounds] | [Pass][m143-canvas-bounds] | [Pass][m143-canvas-bounds] | [Pass][m143-canvas-bounds] | [Pass][m143-canvas-bounds] | [Pass][m143-canvas-bounds] |
| Sprite details header | Check the collapsed count after stamping or removing parts. Reopen for pattern cost and swatches. | [Pass][m143-sprite-details-header] | [Pass][m143-sprite-details-header] | [Pass][m143-sprite-details-header] | [Pass][m143-sprite-details-header] | [Pass][m143-sprite-details-header] | [Pass][m143-sprite-details-header] | [Pass][m143-sprite-details-header] | [Pass][m143-sprite-details-header] |
| Snap | Place and move on either side of zero with Snap on and off. Check 8-pixel alignment independently of Grid. | [Pass][m143-snap] | [Pass][m143-snap] | [Pass][m143-snap] | [Pass][m143-snap] | [Pass][m143-snap] | [Pass][m143-snap] | [Pass][m143-snap] | [Pass][m143-snap] |
| Add part | Place a repeated pattern on empty canvas, then press and drag a new one. Count one edit. Try parts 64 and 65. | [Pass][m143-add-part] | [Pass][m143-add-part] | [Pass][m143-add-part] | [Pass][m143-add-part] | [Pass][m143-add-part] | [Pass][m143-add-part] | [Pass][m143-add-part] | [Pass][m143-add-part] |
| Select part | Click overlapping parts and an off-grid part with Snap on. Identify the target without inadvertently moving it. | [Pass][m143-select-part] | [Pass][m143-select-part] | [Pass][m143-select-part] | [Pass][m143-select-part] | [Pass][m143-select-part] | [Pass][m143-select-part] | [Pass][m143-select-part] | [Pass][m143-select-part] |
| Select parts | Compare the toolbar and Shift+M with Tiles. Box, toggle and drag a subset. Check the selection after a stamp, Undo, Redo and switching sprites. | [Pass][m143-select-parts] | [Pass][m143-select-parts] | [Pass][m143-select-parts] | [Pass][m143-select-parts] | [Pass][m143-select-parts] | [Pass][m143-select-parts] | [Pass][m143-select-parts] | [Pass][m143-select-parts] |
| Move part | Drag from a non-corner pixel across zero. Check grab offset, release outside, cancellation, lost focus and one Undo. | [Pass][m143-move-part] | [Pass][m143-move-part] | [Pass][m143-move-part] | [Pass][m143-move-part] | [Pass][m143-move-part] | [Pass][m143-move-part] | [Pass][m143-move-part] | [Pass][m143-move-part] |
| Delete key | Remove only the selected part. Check pointer inside and outside, text focus, no selection and the last remaining part. | [Pass][m143-delete-key] | [Pass][m143-delete-key] | [Pass][m143-delete-key] | [Pass][m143-delete-key] | [Pass][m143-delete-key] | [Pass][m143-delete-key] | [Pass][m143-delete-key] | [Pass][m143-delete-key] |
| Right-click removal | Right-click the selection, another part and empty space. Does each leave the pose intact and keep removal on Delete? | [Pass][m143-right-click-removal] | [Pass][m143-right-click-removal] | [Pass][m143-right-click-removal] | [Pass][m143-right-click-removal] | [Pass][m143-right-click-removal] | [Pass][m143-right-click-removal] | [Pass][m143-right-click-removal] | [Pass][m143-right-click-removal] |
| Part offset | Hover over negative, overlapping and unselected parts, then empty space. Verify the read-only footer follows the topmost part and dragging without retargeting selection. | [Pass][m143-part-offset] | [Pass][m143-part-offset] | [Pass][m143-part-offset] | [Pass][m143-part-offset] | [Pass][m143-part-offset] | [Pass][m143-part-offset] | [Pass][m143-part-offset] | [Pass][m143-part-offset] |
| Move pose | Drag all parts by one delta. Cancel with Escape, reject one part crossing the edge and undo a valid move in one step. | [Pass][m143-move-pose] | [Pass][m143-move-pose] | [Pass][m143-move-pose] | [Pass][m143-move-pose] | [Pass][m143-move-pose] | [Pass][m143-move-pose] | [Pass][m143-move-pose] | [Pass][m143-move-pose] |
| Sprite origin | Read the anchor below the canvas. Check that the value stays at (0, 0) across parts and cannot be edited by clicking the footer. | [Pass][m143-sprite-origin] | [Pass][m143-sprite-origin] | [Pass][m143-sprite-origin] | [Pass][m143-sprite-origin] | [Pass][m143-sprite-origin] | [Pass][m143-sprite-origin] | [Pass][m143-sprite-origin] | [Pass][m143-sprite-origin] |
| Origin marker | Align two different poses at the same contact point and check the preview does not jump. | [Pass][m143-origin-marker] | [Pass][m143-origin-marker] | [Pass][m143-origin-marker] | [Pass][m143-origin-marker] | [Pass][m143-origin-marker] | [Pass][m143-origin-marker] | [Pass][m143-origin-marker] | [Pass][m143-origin-marker] |
| Canvas instructions | Predict click, drag and removal from the status text. Recheck with Move pose enabled and with a field open. | [Pass][m143-canvas-instructions] | [Pass][m143-canvas-instructions] | [Pass][m143-canvas-instructions] | [Pass][m143-canvas-instructions] | [Pass][m143-canvas-instructions] | [Pass][m143-canvas-instructions] | [Pass][m143-canvas-instructions] | [Pass][m143-canvas-instructions] |
| Dimensions and parts | Compare 8 × 8, spaced and overlapping compositions. Check one part versus multiple and the effect of moving the whole pose. | [Pass][m143-dimensions-and-parts] | [Pass][m143-dimensions-and-parts] | [Pass][m143-dimensions-and-parts] | [Pass][m143-dimensions-and-parts] | [Pass][m143-dimensions-and-parts] | [Pass][m143-dimensions-and-parts] | [Pass][m143-dimensions-and-parts] | [Pass][m143-dimensions-and-parts] |
| Patterns and bytes | Place one pattern twice, then a distinct one. Expect 32 then 64 pattern bytes, not a count of hardware sprite slots. | [Pass][m143-patterns-and-bytes] | [Pass][m143-patterns-and-bytes] | [Pass][m143-patterns-and-bytes] | [Pass][m143-patterns-and-bytes] | [Pass][m143-patterns-and-bytes] | [Pass][m143-patterns-and-bytes] | [Pass][m143-patterns-and-bytes] | [Pass][m143-patterns-and-bytes] |

[m143-open-sprite-tabs]: ../reviews/sprites/143-open-sprite-tabs/review.md
[m143-close-sprite-tab]: ../reviews/sprites/143-close-sprite-tab/review.md
[m143-save-sprite]: ../reviews/sprites/143-save-sprite/review.md
[m143-canvas-bounds]: ../reviews/sprites/143-canvas-bounds/review.md
[m143-sprite-details-header]: ../reviews/sprites/143-sprite-details-header/review.md
[m143-snap]: ../reviews/sprites/143-snap/review.md
[m143-add-part]: ../reviews/sprites/143-add-part/review.md
[m143-select-part]: ../reviews/sprites/143-select-part/review.md
[m143-select-parts]: ../reviews/sprites/143-select-parts/review.md
[m143-move-part]: ../reviews/sprites/143-move-part/review.md
[m143-delete-key]: ../reviews/sprites/143-delete-key/review.md
[m143-right-click-removal]: ../reviews/sprites/143-right-click-removal/review.md
[m143-part-offset]: ../reviews/sprites/143-part-offset/review.md
[m143-move-pose]: ../reviews/sprites/143-move-pose/review.md
[m143-sprite-origin]: ../reviews/sprites/143-sprite-origin/review.md
[m143-origin-marker]: ../reviews/sprites/143-origin-marker/review.md
[m143-canvas-instructions]: ../reviews/sprites/143-canvas-instructions/review.md
[m143-dimensions-and-parts]: ../reviews/sprites/143-dimensions-and-parts/review.md
[m143-patterns-and-bytes]: ../reviews/sprites/143-patterns-and-bytes/review.md

## M144

These results describe the reviewed vertical timeline. The [animation workspace redesign](../reviews/sprites/animation-workspace/review.md) documents its replacement and separate verification.

The [approved bottom browser](../reviews/sprites/144-frame-picker/review.md) supersedes the original cycling check. Its tabs, search and cards have separate checks below.

Compare library actions with M140 and frame actions with the [Sound timeline reference](108-editor-references.md#visual-review). Use distinct sprite names and unequal durations.

| Control | Task and observable result | Standard | Use | Undo | Redo | Save | Discard | Calls | Imports |
|---|---|---|---|---|---|---|---|---|---|
| Find animation | Filter by name without retargeting. Compare an empty library with no matches, disabled actions, Esc and clearing the search. | [Pass][m144-find-animation] | [Pass][m144-find-animation] | [Pass][m144-find-animation] | [Pass][m144-find-animation] | [Pass][m144-find-animation] | [Pass][m144-find-animation] | [Pass][m144-find-animation] | [Pass][m144-find-animation] |
| Animation browser resize | Drag the handle to reveal another row. Check limits and selection after resizing the window. | [Pass][m144-animation-browser-resize] | [Pass][m144-animation-browser-resize] | [Pass][m144-animation-browser-resize] | [Pass][m144-animation-browser-resize] | [Pass][m144-animation-browser-resize] | [Pass][m144-animation-browser-resize] | [Pass][m144-animation-browser-resize] | [Pass][m144-animation-browser-resize] |
| Animation browser scrollbar | Reach the last card by thumb and track. Switch workspaces and return to a visible selection. | [Pass][m144-animation-browser-scrollbar] | [Pass][m144-animation-browser-scrollbar] | [Pass][m144-animation-browser-scrollbar] | [Pass][m144-animation-browser-scrollbar] | [Pass][m144-animation-browser-scrollbar] | [Pass][m144-animation-browser-scrollbar] | [Pass][m144-animation-browser-scrollbar] | [Pass][m144-animation-browser-scrollbar] |
| Animation card | Switch sequences during playback. Check selected frame, preview position and matching asset. | [Pass][m144-animation-card] | [Pass][m144-animation-card] | [Pass][m144-animation-card] | [Pass][m144-animation-card] | [Pass][m144-animation-card] | [Pass][m144-animation-card] | [Pass][m144-animation-card] | [Pass][m144-animation-card] |
| Animation browser wheel | Reach the last sequence. Check list position after switching modes and after deletion. | [Pass][m144-animation-browser-wheel] | [Pass][m144-animation-browser-wheel] | [Pass][m144-animation-browser-wheel] | [Pass][m144-animation-browser-wheel] | [Pass][m144-animation-browser-wheel] | [Pass][m144-animation-browser-wheel] | [Pass][m144-animation-browser-wheel] | [Pass][m144-animation-browser-wheel] |
| Create animation | Try without sprites, then start from a known pose. Identify the first frame, initial ticks and Loop state. | [Pass][m144-create-animation] | [Pass][m144-create-animation] | [Pass][m144-create-animation] | [Pass][m144-create-animation] | [Pass][m144-create-animation] | [Pass][m144-create-animation] | [Pass][m144-create-animation] | [Pass][m144-create-animation] |
| Copy animation | Change the copy's order and timing. Keep the original sequence intact and the intended sprite references shared. | [Pass][m144-copy-animation] | [Pass][m144-copy-animation] | [Pass][m144-copy-animation] | [Pass][m144-copy-animation] | [Pass][m144-copy-animation] | [Pass][m144-copy-animation] | [Pass][m144-copy-animation] | [Pass][m144-copy-animation] |
| Rename animation | Target a sequence assigned to a pickup. Check which name is about to change. | [Pass][m144-rename-animation] | [Pass][m144-rename-animation] | [Pass][m144-rename-animation] | [Pass][m144-rename-animation] | [Pass][m144-rename-animation] | [Pass][m144-rename-animation] | [Pass][m144-rename-animation] | [Pass][m144-rename-animation] |
| Animation name field | Cancel, reject blank and confirm. Check the entity still references the correct animation. | [Pass][m144-animation-name-field] | [Pass][m144-animation-name-field] | [Pass][m144-animation-name-field] | [Pass][m144-animation-name-field] | [Pass][m144-animation-name-field] | [Pass][m144-animation-name-field] | [Pass][m144-animation-name-field] | [Pass][m144-animation-name-field] |
| Delete animation | Remove a spare copy. Protect a sequence in use and identify the dependent entity. | [Pass][m144-delete-animation] | [Pass][m144-delete-animation] | [Pass][m144-delete-animation] | [Pass][m144-delete-animation] | [Pass][m144-delete-animation] | [Pass][m144-delete-animation] | [Pass][m144-delete-animation] | [Pass][m144-delete-animation] |
| Frame editing header | Expand at minimum size. Check duration summary, active frame and playback state on collapse. | [Pass][m144-frame-editing-header] | [Pass][m144-frame-editing-header] | [Pass][m144-frame-editing-header] | [Pass][m144-frame-editing-header] | [Pass][m144-frame-editing-header] | [Pass][m144-frame-editing-header] | [Pass][m144-frame-editing-header] | [Pass][m144-frame-editing-header] |
| Timeline header | Collapse and reopen a long sequence. Check selected frame, playback and scroll position. | [Pass][m144-timeline-header] | [Pass][m144-timeline-header] | [Pass][m144-timeline-header] | [Pass][m144-timeline-header] | [Pass][m144-timeline-header] | [Pass][m144-timeline-header] | [Pass][m144-timeline-header] | [Pass][m144-timeline-header] |
| Timeline row | Choose a middle frame by pose and ticks. Return from first to last in a sequence longer than the inspector. | [Pass][m144-timeline-row] | [Pass][m144-timeline-row] | [Pass][m144-timeline-row] | [Pass][m144-timeline-row] | [Pass][m144-timeline-row] | [Pass][m144-timeline-row] | [Pass][m144-timeline-row] | [Pass][m144-timeline-row] |
| Add frame | Start on a middle frame. Predict the new position, source pose and duration. Check the 127-frame and total-tick limits. | [Pass][m144-add-frame] | [Pass][m144-add-frame] | [Pass][m144-add-frame] | [Pass][m144-add-frame] | [Pass][m144-add-frame] | [Pass][m144-add-frame] | [Pass][m144-add-frame] | [Pass][m144-add-frame] |
| Remove | Delete first, middle and last in separate runs. Try the only remaining frame. Check selection and history. | [Pass][m144-remove] | [Pass][m144-remove] | [Pass][m144-remove] | [Pass][m144-remove] | [Pass][m144-remove] | [Pass][m144-remove] | [Pass][m144-remove] | [Pass][m144-remove] |
| Earlier | Move a frame and its duration together. Repeat at the first frame; expect no dirty flag or history. | [Pass][m144-earlier] | [Pass][m144-earlier] | [Pass][m144-earlier] | [Pass][m144-earlier] | [Pass][m144-earlier] | [Pass][m144-earlier] | [Pass][m144-earlier] | [Pass][m144-earlier] |
| Later | Move to the end, then repeat. Check no false edit, hidden selection or lost duration. | [Pass][m144-later] | [Pass][m144-later] | [Pass][m144-later] | [Pass][m144-later] | [Pass][m144-later] | [Pass][m144-later] | [Pass][m144-later] | [Pass][m144-later] |
| Bottom browser tabs | Switch between Animations and Sprites. Keep the active sequence, frame and independent browser positions. | [Pass][m144-picker-tabs] | [Pass][m144-picker-tabs] | [Pass][m144-picker-tabs] | [Pass][m144-picker-tabs] | [Pass][m144-picker-tabs] | [Pass][m144-picker-tabs] | [Pass][m144-picker-tabs] | [Pass][m144-picker-tabs] |
| Find frame sprite | Search without changing the sequence. Try zero matches, a hidden selection and Esc. | [Pass][m144-picker-search] | [Pass][m144-picker-search] | [Pass][m144-picker-search] | [Pass][m144-picker-search] | [Pass][m144-picker-search] | [Pass][m144-picker-search] | [Pass][m144-picker-search] | [Pass][m144-picker-search] |
| Frame sprite card | Pick a pose by ID without opening a document. Check duplicate names, scrolling and a missing source. | [Pass][m144-picker-card] | [Pass][m144-picker-card] | [Pass][m144-picker-card] | [Pass][m144-picker-card] | [Pass][m144-picker-card] | [Pass][m144-picker-card] | [Pass][m144-picker-card] | [Pass][m144-picker-card] |
| Replace frame | Change one selected row and keep its duration. Repeat with the same pose and check history. | [Pass][m144-picker-replace] | [Pass][m144-picker-replace] | [Pass][m144-picker-replace] | [Pass][m144-picker-replace] | [Pass][m144-picker-replace] | [Pass][m144-picker-replace] | [Pass][m144-picker-replace] | [Pass][m144-picker-replace] |

[m144-find-animation]: ../reviews/sprites/144-find-animation/review.md
[m144-animation-browser-resize]: ../reviews/sprites/144-animation-browser-resize/review.md
[m144-animation-browser-scrollbar]: ../reviews/sprites/144-animation-browser-scrollbar/review.md
[m144-animation-card]: ../reviews/sprites/144-animation-card/review.md
[m144-animation-browser-wheel]: ../reviews/sprites/144-animation-browser-wheel/review.md
[m144-create-animation]: ../reviews/sprites/144-create-animation/review.md
[m144-copy-animation]: ../reviews/sprites/144-copy-animation/review.md
[m144-rename-animation]: ../reviews/sprites/144-rename-animation/review.md
[m144-animation-name-field]: ../reviews/sprites/144-animation-name-field/review.md
[m144-delete-animation]: ../reviews/sprites/144-delete-animation/review.md
[m144-frame-editing-header]: ../reviews/sprites/144-frame-editing-header/review.md
[m144-timeline-header]: ../reviews/sprites/144-timeline-header/review.md
[m144-timeline-row]: ../reviews/sprites/144-timeline-row/review.md
[m144-add-frame]: ../reviews/sprites/144-add-frame/review.md
[m144-remove]: ../reviews/sprites/144-remove/review.md
[m144-earlier]: ../reviews/sprites/144-earlier/review.md
[m144-later]: ../reviews/sprites/144-later/review.md
[m144-picker-tabs]: ../reviews/sprites/144-frame-picker/tabs.md
[m144-picker-search]: ../reviews/sprites/144-frame-picker/search.md
[m144-picker-card]: ../reviews/sprites/144-frame-picker/card.md
[m144-picker-replace]: ../reviews/sprites/144-frame-picker/replace.md

## M145

Compare [playback and duration](../../internal/smsengine/gui/editor/animations/editor.go) with Sound transport feedback and the [ROMKit timing rules](../../internal/romkit/actor/animation.go). Use two poses lasting 3 and 9 ticks. The [horizontal track](../reviews/sprites/animation-workspace/review.md) adds Previous, Next, Last, Speed and the ruler to the original eight checks.

| Control | Task and observable result | Standard | Use | Undo | Redo | Save | Discard | Calls | Imports |
|---|---|---|---|---|---|---|---|---|---|
| Transport | Collapse the inspector sections and verify the transport remains accessible. Check Loop and playback state. | [Pass][m145-transport] | [Pass][m145-transport] | [Pass][m145-transport] | [Pass][m145-transport] | [Pass][m145-transport] | [Pass][m145-transport] | [Pass][m145-transport] | [Pass][m145-transport] |
| Duration | Find the selected frame's current value and unit. Pause mid-hold and compare the inspector with the active block. | [Pass][m145-duration] | [Pass][m145-duration] | [Pass][m145-duration] | [Pass][m145-duration] | [Pass][m145-duration] | [Pass][m145-duration] | [Pass][m145-duration] | [Pass][m145-duration] |
| Duration field | Enter, cancel and retry. Reject zero, malformed input and totals above 65,535 ticks. Test the exact limit. | [Pass][m145-duration-field] | [Pass][m145-duration-field] | [Pass][m145-duration-field] | [Pass][m145-duration-field] | [Pass][m145-duration-field] | [Pass][m145-duration-field] | [Pass][m145-duration-field] | [Pass][m145-duration-field] |
| Loop | Toggle repetition. Inspect ticks 0, 2, 3, 11 and 12: at 12 wrap to the first pose or hold the last. | [Pass][m145-loop] | [Pass][m145-loop] | [Pass][m145-loop] | [Pass][m145-loop] | [Pass][m145-loop] | [Pass][m145-loop] | [Pass][m145-loop] | [Pass][m145-loop] |
| Play | Start preview, check the Pause icon and hover hint and verify the cursor, selection and preview advance together. | [Pass][m145-play] | [Pass][m145-play] | [Pass][m145-play] | [Pass][m145-play] | [Pass][m145-play] | [Pass][m145-play] | [Pass][m145-play] | [Pass][m145-play] |
| Pause | Freeze mid-pose, select another frame and resume. Check rapid toggles and that no project edit is recorded. | [Pass][m145-pause] | [Pass][m145-pause] | [Pass][m145-pause] | [Pass][m145-pause] | [Pass][m145-pause] | [Pass][m145-pause] | [Pass][m145-pause] | [Pass][m145-pause] |
| First | Return to the beginning while playing and stopped on frame two. Compare the first visible pose, selection and next Play with the hint. | [Pass][m145-first] | [Pass][m145-first] | [Pass][m145-first] | [Pass][m145-first] | [Pass][m145-first] | [Pass][m145-first] | [Pass][m145-first] | [Pass][m145-first] |
| Previous | Step back one frame with the button and Left. Repeat at the beginning. | [Pass][m145-previous] | [Pass][m145-previous] | [Pass][m145-previous] | [Pass][m145-previous] | [Pass][m145-previous] | [Pass][m145-previous] | [Pass][m145-previous] | [Pass][m145-previous] |
| Next | Step forward with the button and Right. Repeat at the end and play from that pose. | [Pass][m145-next] | [Pass][m145-next] | [Pass][m145-next] | [Pass][m145-next] | [Pass][m145-next] | [Pass][m145-next] | [Pass][m145-next] | [Pass][m145-next] |
| Last | Reach the final pose with Last and End. Check the difference between selecting the block and finishing playback. | [Pass][m145-last] | [Pass][m145-last] | [Pass][m145-last] | [Pass][m145-last] | [Pass][m145-last] | [Pass][m145-last] | [Pass][m145-last] | [Pass][m145-last] |
| Speed | Cycle preview speed and verify half ticks, seeking and restarting without changing saved holds. | [Pass][m145-speed] | [Pass][m145-speed] | [Pass][m145-speed] | [Pass][m145-speed] | [Pass][m145-speed] | [Pass][m145-speed] | [Pass][m145-speed] | [Pass][m145-speed] |
| Ruler | Scrub across a boundary, release, change focus and zoom into a hold wider than the window. | [Pass][m145-ruler] | [Pass][m145-ruler] | [Pass][m145-ruler] | [Pass][m145-ruler] | [Pass][m145-ruler] | [Pass][m145-ruler] | [Pass][m145-ruler] | [Pass][m145-ruler] |
| Frame preview | Compare anchor, colors and timing with the edited sequence. Switch tabs and return without stale playback or a shifted origin. | [Pass][m145-frame-preview] | [Pass][m145-frame-preview] | [Pass][m145-frame-preview] | [Pass][m145-frame-preview] | [Pass][m145-frame-preview] | [Pass][m145-frame-preview] | [Pass][m145-frame-preview] | [Pass][m145-frame-preview] |

[m145-transport]: ../reviews/sprites/145-timing/transport.md
[m145-duration]: ../reviews/sprites/145-timing/duration.md
[m145-duration-field]: ../reviews/sprites/145-timing/duration-field.md
[m145-loop]: ../reviews/sprites/145-timing/loop.md
[m145-play]: ../reviews/sprites/145-timing/play.md
[m145-pause]: ../reviews/sprites/145-timing/pause.md
[m145-first]: ../reviews/sprites/145-timing/first.md
[m145-previous]: ../reviews/sprites/145-timing/previous.md
[m145-next]: ../reviews/sprites/145-timing/next.md
[m145-last]: ../reviews/sprites/145-timing/last.md
[m145-speed]: ../reviews/sprites/145-timing/speed.md
[m145-ruler]: ../reviews/sprites/145-timing/ruler.md
[m145-frame-preview]: ../reviews/sprites/145-timing/frame-preview.md

## M146

The [playable pickup](../reviews/sprites/146-playable-pickup/workflow.md) connects the 123 reviewed controls to the saved project and the game.

- [x] **[Artist task](../reviews/sprites/146-playable-pickup/workflow.md#artist-task).** Build, copy, animate, correct and reopen a pickup without a prescribed click sequence. Record assistance and retest the initial failures at both sizes.
- [x] **[References](../reviews/sprites/146-playable-pickup/workflow.md#shared-references).** Assign the animation in Entities, place it in Map and change a shared tile in Tiles. Check live references, tile slot remapping, history invalidation and rejection of conflicting restores.
- [x] **[Encoding](../reviews/sprites/146-playable-pickup/workflow.md#encoding-and-recovery).** Compare part coordinates minus origin, pattern indices, frame IDs and ticks with the [encoder](../../internal/romkit/actor/encode.go). Try a tile above 255 with and without an identical pattern in slots 0–255. Recover from the rejection.
- [x] **[Game](../reviews/sprites/146-playable-pickup/workflow.md#game).** Compare Map's initial estimate with playback under priority art, at eight and nine sprites on one scanline and around 64 total slots. Separate game allocation from VDP limits. Check transparency, contact point, timing and collection.
- [x] **[Regression](../reviews/sprites/146-playable-pickup/workflow.md#regression-checks).** Revisit affected neighbors and close or explicitly track every finding. Link the updated guides, test evidence and validation scope in the [roadmap](../roadmaps/v1.22.0.md#146-from-patterns-to-a-playable-pickup).
