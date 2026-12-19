# Tiles control checklist

[Roadmap](../roadmaps/v1.19.0.md) · [Record template](114-tiles-review.md#control-record) · [Lifecycle procedure](114-tiles-review.md#lifecycle-procedure) · [Diagram checks](114-tiles-review.md#validate-the-diagrams)

Each row starts a separate review. Read the task together with the lifecycle procedure. Finish the edit, test Undo and Redo, save and reopen, then make another change, cancel the discard prompt and finally discard and reopen. If a task ends in cancellation or rejection, repeat it successfully to exercise persistence. For a view control, use it to make a meaningful edit and check it creates no history entry of its own.

**Use** covers behavior and usability at both sizes. **Calls** and **Imports** cover the runtime sequence and package diagram respectively. Replace each dash with a linked result in the control record. Use Partial or Fail while evidence is incomplete. Only seven passes close a row. Shared test runs may supply multiple rows when each has its own assertion.

The [M114 inventory](../reviews/tiles/114-inventory/inventory.md) maps the manifests, shortcuts and conditional states to these rows. Add missing controls as they are discovered. For repeated values, dynamic lists, alternate routes and conditional controls, list each case in the linked record. Check both single-row and wrapped layouts. A hidden control needs evidence of the condition that exposes it. Never infer a pass from another control with the same caption.

The [full-sheet follow-up](../reviews/tiles/114-tiles-tab/review.md#group-workflow-follow-up) covers the integrated workflow. The later milestones still need individual control reviews.

## M114

[Evidence and review results](114-tiles-review.md#initial-evidence)

Start with an asymmetric tile and two distinguishable strokes. Use separate disposable projects for replacement and closing.

| Control | Task and observable result | Use | Undo | Redo | Save | Discard | Calls | Imports |
|---|---|---|---|---|---|---|---|---|
| Tiles tab | Return from Map, identify the active set and tile and paint one pixel. See [feedback](../reviews/tiles/114-tiles-tab/review.md#suggestions). | [Pass][tab-review] | [Pass][tab-review] | [Pass][tab-review] | [Pass][tab-review] | [Pass][tab-review] | [Pass][tab-review] | [Pass][tab-review] |
| Undo | Reverse the last stroke, try empty history and interleave search. [Rapid typing approved (F04)](../reviews/tiles/114-undo/review.md#file-review). | [Pass][undo-recordings] | [Pass][undo-checks] | [Pass][undo-checks] | [Pass][undo-checks] | [Pass][undo-checks] | [Pass][undo-trace] | [Pass][undo-trace] |
| Redo | Reapply that stroke. Undo and branch to check the obsolete redo disappears. | [Pass][redo-recordings] | [Pass][redo-checks] | [Pass][redo-checks] | [Pass][redo-checks] | [Pass][redo-checks] | [Pass][redo-trace] | [Pass][redo-trace] |
| Save | Persist a stroke and revisit the save point through undo and redo. Keep history after saving. Verify Save is disabled while clean and enabled after a failed write. See [F01–F03](../reviews/tiles/114-save/review.md#file-review). | [Pass](../reviews/tiles/114-save/review.md#scenarios) | [Pass](../reviews/tiles/114-save/review.md#validation-method) | [Pass](../reviews/tiles/114-save/review.md#validation-method) | [Pass](../reviews/tiles/114-save/review.md#validation-method) | [Pass](../reviews/tiles/114-save/review.md#validation-method) | [Pass](../reviews/tiles/114-save/review.md#code-and-packages) | [Pass](../reviews/tiles/114-save/review.md#code-and-packages) |
| Open folder | Use a folder picker like Import. Cancel once, then switch from edited A to B. Verify discard and invalid paths. | [Pass](../reviews/tiles/114-open-folder/review.md#file-review) | [Pass](../reviews/tiles/114-open-folder/review.md) | [Pass](../reviews/tiles/114-open-folder/review.md) | [Pass](../reviews/tiles/114-open-folder/review.md#s08--cancel-a-switch-after-save-fails-at-848--620) | [Pass](../reviews/tiles/114-open-folder/review.md) | [Pass](../reviews/tiles/114-open-folder/review.md) | [Pass](../reviews/tiles/114-open-folder/review.md) |
| Project folder field | Enter the destination with text focus. Check editing keys do not affect tile history. | [Pass](../reviews/tiles/114-project-folder-field/review.md#file-review) | [Pass](../reviews/tiles/114-project-folder-field/review.md#validation-method) | [Pass](../reviews/tiles/114-project-folder-field/review.md#validation-method) | [Pass](../reviews/tiles/114-project-folder-field/review.md#validation-method) | [Pass](../reviews/tiles/114-project-folder-field/review.md#validation-method) | [Pass](../reviews/tiles/114-project-folder-field/review.md#code-and-packages) | [Pass](../reviews/tiles/114-project-folder-field/review.md#code-and-packages) |
| Open confirmation | Submit a valid destination and an empty path. Inspect the prompt or validation. | [Pass](../reviews/tiles/114-open-confirmation/review.md#file-review) | [Pass](../reviews/tiles/114-open-confirmation/review.md#validation-method) | [Pass](../reviews/tiles/114-open-confirmation/review.md#validation-method) | [Pass](../reviews/tiles/114-open-confirmation/review.md#validation-method) | [Pass](../reviews/tiles/114-open-confirmation/review.md#scenarios) | [Pass](../reviews/tiles/114-open-confirmation/review.md#code-and-packages) | [Pass](../reviews/tiles/114-open-confirmation/review.md#code-and-packages) |
| Folder Cancel | Return to A with its previous unsaved stroke. | [Pass](../reviews/tiles/114-folder-cancel/review.md#file-review) | [Pass](../reviews/tiles/114-folder-cancel/review.md#validation-method) | [Pass](../reviews/tiles/114-folder-cancel/review.md#validation-method) | [Pass](../reviews/tiles/114-folder-cancel/review.md#validation-method) | [Pass](../reviews/tiles/114-folder-cancel/review.md#validation-method) | [Pass](../reviews/tiles/114-folder-cancel/review.md#code-and-packages) | [Pass](../reviews/tiles/114-folder-cancel/review.md#code-and-packages) |
| Replacement Cancel | Back out of replacing A. Check the folder dialog and then the original edit. | [Pass](../reviews/tiles/114-replacement-cancel/review.md#file-review) | [Pass](../reviews/tiles/114-replacement-cancel/review.md#validation-method) | [Pass](../reviews/tiles/114-replacement-cancel/review.md#validation-method) | [Pass](../reviews/tiles/114-replacement-cancel/review.md#validation-method) | [Pass](../reviews/tiles/114-replacement-cancel/review.md#validation-method) | [Pass](../reviews/tiles/114-replacement-cancel/review.md#code-and-packages) | [Pass](../reviews/tiles/114-replacement-cancel/review.md#code-and-packages) |
| Replacement Discard changes | Open B and return to A. Only the last saved version should remain. | [Pass](../reviews/tiles/114-replacement-discard-changes/review.md#file-review) | [Pass](../reviews/tiles/114-replacement-discard-changes/review.md#validation-method) | [Pass](../reviews/tiles/114-replacement-discard-changes/review.md#validation-method) | [Pass](../reviews/tiles/114-replacement-discard-changes/review.md#validation-method) | [Pass](../reviews/tiles/114-replacement-discard-changes/review.md#validation-method) | [Pass](../reviews/tiles/114-replacement-discard-changes/review.md#code-and-packages) | [Pass](../reviews/tiles/114-replacement-discard-changes/review.md#code-and-packages) |
| Window close | Close once with a draft and once with a committed unsaved edit. Compare prompts. | [Pass](../reviews/tiles/114-window-close/review.md#file-review) | [Pass](../reviews/tiles/114-window-close/review.md#validation-method) | [Pass](../reviews/tiles/114-window-close/review.md#validation-method) | [Pass](../reviews/tiles/114-window-close/review.md#validation-method) | [Pass](../reviews/tiles/114-window-close/review.md#scenarios) | [Pass](../reviews/tiles/114-window-close/review.md#code-and-packages) | [Pass](../reviews/tiles/114-window-close/review.md#code-and-packages) |
| Close Cancel | Continue editing and undo the pending stroke. | [Pass](../reviews/tiles/114-close-cancel/review.md#file-review) | [Pass](../reviews/tiles/114-close-cancel/review.md#validation-method) | [Pass](../reviews/tiles/114-close-cancel/review.md#validation-method) | [Pass](../reviews/tiles/114-close-cancel/review.md#validation-method) | [Pass](../reviews/tiles/114-close-cancel/review.md#validation-method) | [Pass](../reviews/tiles/114-close-cancel/review.md#code-and-packages) | [Pass](../reviews/tiles/114-close-cancel/review.md#code-and-packages) |
| Close Discard changes | Restart A and compare its contents with the last successful save. | [Pass](../reviews/tiles/114-close-discard-changes/review.md#file-review) | [Pass](../reviews/tiles/114-close-discard-changes/review.md#validation-method) | [Pass](../reviews/tiles/114-close-discard-changes/review.md#validation-method) | [Pass](../reviews/tiles/114-close-discard-changes/review.md#validation-method) | [Pass](../reviews/tiles/114-close-discard-changes/review.md#validation-method) | [Pass](../reviews/tiles/114-close-discard-changes/review.md#code-and-packages) | [Pass](../reviews/tiles/114-close-discard-changes/review.md#code-and-packages) |
| Floating labels | Hover each target before using it. Move away, drag and open a modal. Check no mutation and no stale label. | [Pass](../reviews/tiles/114-floating-labels/review.md#file-review) | [Pass](../reviews/tiles/114-floating-labels/review.md#validation-method) | [Pass](../reviews/tiles/114-floating-labels/review.md#validation-method) | [Pass](../reviews/tiles/114-floating-labels/review.md#validation-method) | [Pass](../reviews/tiles/114-floating-labels/review.md#validation-method) | [Pass](../reviews/tiles/114-floating-labels/review.md#code-and-packages) | [Pass](../reviews/tiles/114-floating-labels/review.md#code-and-packages) |
| Set backdrop pilot (retired) | Assign ink 04, pick 11, apply and verify pixels using the worked example. See [F01–F10][backdrop-feedback]. | [Pass][backdrop] | [Pass][backdrop] | [Pass][backdrop] | [Pass][backdrop] | [Pass][backdrop] | [Pass][backdrop-code] | [Pass][backdrop-code] |

[undo-recordings]: ../reviews/tiles/114-undo/review.md#scenarios
[undo-checks]: ../reviews/tiles/114-undo/review.md#validation-method
[undo-trace]: ../reviews/tiles/114-undo/review.md#code-and-packages
[redo-recordings]: ../reviews/tiles/114-redo/review.md#scenarios
[redo-checks]: ../reviews/tiles/114-redo/review.md#validation-method
[redo-trace]: ../reviews/tiles/114-redo/review.md#code-and-packages
[tab-review]: ../reviews/tiles/114-tiles-tab/review.md#validation-method
[backdrop-feedback]: ../reviews/tiles/114-set-backdrop/review.md#file-review
[backdrop]: ../reviews/tiles/114-set-backdrop/review.md#validation-method
[backdrop-code]: ../reviews/tiles/114-set-backdrop/review.md#code-and-packages

## M115

Use a multi-set project with more sets than fit in the dock. Edit the located tile and check its stable ID.

| Control | Task and observable result | Use | Undo | Redo | Save | Discard | Calls | Imports |
|---|---|---|---|---|---|---|---|---|
| Project tile sets | Select a set from the bottom list and return from Map. | [Pass](../reviews/tiles/115-project-tile-sets/review.md#file-review) | [Pass](../reviews/tiles/115-project-tile-sets/review.md#validation-method) | [Pass](../reviews/tiles/115-project-tile-sets/review.md#validation-method) | [Pass](../reviews/tiles/115-project-tile-sets/review.md#validation-method) | [Pass](../reviews/tiles/115-project-tile-sets/review.md#validation-method) | [Pass](../reviews/tiles/115-project-tile-sets/review.md#code-and-packages) | [Pass](../reviews/tiles/115-project-tile-sets/review.md#code-and-packages) |
| Editor rail | Return from another mode and edit the intended tile. | [Pass](../reviews/tiles/115-editor-rail/review.md#file-review) | [Pass](../reviews/tiles/115-editor-rail/review.md#validation-method) | [Pass](../reviews/tiles/115-editor-rail/review.md#validation-method) | [Pass](../reviews/tiles/115-editor-rail/review.md#validation-method) | [Pass](../reviews/tiles/115-editor-rail/review.md#validation-method) | [Pass](../reviews/tiles/115-editor-rail/review.md#code-and-packages) | [Pass](../reviews/tiles/115-editor-rail/review.md#code-and-packages) |
| Toolbar wrapping | Use the second row and resize during editing. | [Pass](../reviews/tiles/115-more-actions/review.md#file-review) | [Pass](../reviews/tiles/115-more-actions/review.md#validation-method) | [Pass](../reviews/tiles/115-more-actions/review.md#validation-method) | [Pass](../reviews/tiles/115-more-actions/review.md#validation-method) | [Pass](../reviews/tiles/115-more-actions/review.md#validation-method) | [Pass](../reviews/tiles/115-more-actions/review.md#code-and-packages) | [Pass](../reviews/tiles/115-more-actions/review.md#code-and-packages) |
| Editor zoom and scrolling | Compare Ctrl+wheel, Shift+wheel, vertical scrolling and Fit at both sizes. | [Pass](../reviews/tiles/115-second-row-zoom-in/review.md#file-review) | [Pass](../reviews/tiles/115-second-row-zoom-in/review.md#validation-method) | [Pass](../reviews/tiles/115-second-row-zoom-in/review.md#validation-method) | [Pass](../reviews/tiles/115-second-row-zoom-in/review.md#validation-method) | [Pass](../reviews/tiles/115-second-row-zoom-in/review.md#validation-method) | [Pass](../reviews/tiles/115-second-row-zoom-in/review.md#code-and-packages) | [Pass](../reviews/tiles/115-second-row-zoom-in/review.md#code-and-packages) |
| Second row · Pixel grid | Check disabled input below 20× and toggle at 20× without changing tile boundaries. | [Pass](../reviews/tiles/115-second-row-pixel-grid/review.md#file-review) | [Pass](../reviews/tiles/115-second-row-pixel-grid/review.md#validation-method) | [Pass](../reviews/tiles/115-second-row-pixel-grid/review.md#validation-method) | [Pass](../reviews/tiles/115-second-row-pixel-grid/review.md#validation-method) | [Pass](../reviews/tiles/115-second-row-pixel-grid/review.md#validation-method) | [Pass](../reviews/tiles/115-second-row-pixel-grid/review.md#code-and-packages) | [Pass](../reviews/tiles/115-second-row-pixel-grid/review.md#code-and-packages) |
| Second row · Tile boundaries | Toggle tile edges independently of the pixel grid. Check the blue-gray unused space and that deselecting leaves no active tile outline. | [Pass](../reviews/tiles/115-second-row-tile-boundaries/review.md#file-review) | [Pass](../reviews/tiles/115-second-row-tile-boundaries/review.md#validation-method) | [Pass](../reviews/tiles/115-second-row-tile-boundaries/review.md#validation-method) | [Pass](../reviews/tiles/115-second-row-tile-boundaries/review.md#validation-method) | [Pass](../reviews/tiles/115-second-row-tile-boundaries/review.md#validation-method) | [Pass](../reviews/tiles/115-second-row-tile-boundaries/review.md#code-and-packages) | [Pass](../reviews/tiles/115-second-row-tile-boundaries/review.md#code-and-packages) |
| Active colors · Swap | Swap inks in the inspector, widen the window and paint. | [Pass](../reviews/tiles/115-second-row-swap-colors/review.md#file-review) | [Pass](../reviews/tiles/115-second-row-swap-colors/review.md#validation-method) | [Pass](../reviews/tiles/115-second-row-swap-colors/review.md#validation-method) | [Pass](../reviews/tiles/115-second-row-swap-colors/review.md#validation-method) | [Pass](../reviews/tiles/115-second-row-swap-colors/review.md#validation-method) | [Pass](../reviews/tiles/115-second-row-swap-colors/review.md#code-and-packages) | [Pass](../reviews/tiles/115-second-row-swap-colors/review.md#code-and-packages) |
| Search tile sets | Filter by name and clear the search. Check focus and empty results. Interleave painting and search, then undo and redo in chronological order. | [Pass](../reviews/tiles/115-search-tile-sets/review.md#validation-method) | [Pass](../reviews/tiles/115-search-tile-sets/review.md#validation-method) | [Pass](../reviews/tiles/115-search-tile-sets/review.md#validation-method) | [Pass](../reviews/tiles/115-search-tile-sets/review.md#validation-method) | [Pass](../reviews/tiles/115-search-tile-sets/review.md#validation-method) | [Pass](../reviews/tiles/115-search-tile-sets/review.md#code-and-packages) | [Pass](../reviews/tiles/115-search-tile-sets/review.md#code-and-packages) |
| Search · Enter | Press Enter with zero, one and multiple results. Keep focus and the current sheet until a card is picked. | [Pass](../reviews/tiles/115-search-enter/review.md#validation-method) | [Pass](../reviews/tiles/115-search-enter/review.md#validation-method) | [Pass](../reviews/tiles/115-search-enter/review.md#validation-method) | [Pass](../reviews/tiles/115-search-enter/review.md#validation-method) | [Pass](../reviews/tiles/115-search-enter/review.md#validation-method) | [Pass](../reviews/tiles/115-search-enter/review.md#code-and-packages) | [Pass](../reviews/tiles/115-search-enter/review.md#code-and-packages) |
| Sheet preview | Open a set and compare the artwork with the card. | [Pass](../reviews/tiles/115-sheet-preview/review.md#validation-method) | [Pass](../reviews/tiles/115-sheet-preview/review.md#validation-method) | [Pass](../reviews/tiles/115-sheet-preview/review.md#validation-method) | [Pass](../reviews/tiles/115-sheet-preview/review.md#validation-method) | [Pass](../reviews/tiles/115-sheet-preview/review.md#validation-method) | [Pass](../reviews/tiles/115-sheet-preview/review.md#code-and-packages) | [Pass](../reviews/tiles/115-sheet-preview/review.md#code-and-packages) |
| Rectangle selection | Drag across a tile boundary in both directions. | [Pass](../reviews/tiles/115-rectangle-selection/review.md#file-review) | [Pass](../reviews/tiles/115-rectangle-selection/review.md#validation-method) | [Pass](../reviews/tiles/115-rectangle-selection/review.md#validation-method) | [Pass](../reviews/tiles/115-rectangle-selection/review.md#validation-method) | [Pass](../reviews/tiles/115-rectangle-selection/review.md#validation-method) | [Pass](../reviews/tiles/115-rectangle-selection/review.md#code-and-packages) | [Pass](../reviews/tiles/115-rectangle-selection/review.md#code-and-packages) |
| Toggle selection | Ctrl-select disconnected tiles and check which cells receive an edit. | [Pass](../reviews/tiles/115-toggle-selection/review.md) | [Pass](../reviews/tiles/115-toggle-selection/review.md) | [Pass](../reviews/tiles/115-toggle-selection/review.md) | [Pass](../reviews/tiles/115-toggle-selection/review.md) | [Pass](../reviews/tiles/115-toggle-selection/review.md) | [Pass](../reviews/tiles/115-toggle-selection/review.md) | [Pass](../reviews/tiles/115-toggle-selection/review.md) |
| Arrow navigation | Exercise all four directions near row and page edges. | [Pass](../reviews/tiles/115-arrow-navigation/review.md) | [Pass](../reviews/tiles/115-arrow-navigation/review.md) | [Pass](../reviews/tiles/115-arrow-navigation/review.md) | [Pass](../reviews/tiles/115-arrow-navigation/review.md) | [Pass](../reviews/tiles/115-arrow-navigation/review.md) | [Pass](../reviews/tiles/115-arrow-navigation/review.md) | [Pass](../reviews/tiles/115-arrow-navigation/review.md) |
| Browser resize grip | Resize the dock and edit the final visible item. | [Pass](../reviews/tiles/115-browser-resize-grip/review.md) | [Pass](../reviews/tiles/115-browser-resize-grip/review.md) | [Pass](../reviews/tiles/115-browser-resize-grip/review.md) | [Pass](../reviews/tiles/115-browser-resize-grip/review.md) | [Pass](../reviews/tiles/115-browser-resize-grip/review.md) | [Pass](../reviews/tiles/115-browser-resize-grip/review.md) | [Pass](../reviews/tiles/115-browser-resize-grip/review.md) |
| Browser wheel | Scroll to the last row without changing pixels. | [Pass](../reviews/tiles/115-browser-wheel/review.md) | [Pass](../reviews/tiles/115-browser-wheel/review.md) | [Pass](../reviews/tiles/115-browser-wheel/review.md) | [Pass](../reviews/tiles/115-browser-wheel/review.md) | [Pass](../reviews/tiles/115-browser-wheel/review.md) | [Pass](../reviews/tiles/115-browser-wheel/review.md) | [Pass](../reviews/tiles/115-browser-wheel/review.md) |
| Dock · Set actions | Check all six right-aligned icons, hover labels and direct clicks. | [Pass](../reviews/tiles/115-set-actions/review.md) | [Pass](../reviews/tiles/115-set-actions/review.md) | [Pass](../reviews/tiles/115-set-actions/review.md) | [Pass](../reviews/tiles/115-set-actions/review.md) | [Pass](../reviews/tiles/115-set-actions/review.md) | [Pass](../reviews/tiles/115-set-actions/review.md) | [Pass](../reviews/tiles/115-set-actions/review.md) |
| Canvas context menu | Right-click inside and outside a selection. Check the target, unavailable actions and dismissal without a clipboard edit. | [Pass](../reviews/tiles/115-canvas-menu/review.md) | [Pass](../reviews/tiles/115-canvas-menu/review.md) | [Pass](../reviews/tiles/115-canvas-menu/review.md) | [Pass](../reviews/tiles/115-canvas-menu/review.md) | [Pass](../reviews/tiles/115-canvas-menu/review.md) | [Pass](../reviews/tiles/115-canvas-menu/review.md) | [Pass](../reviews/tiles/115-canvas-menu/review.md) |
| Menu · Cut (`cut`) | Cut a selected rectangle, verify identical neighbors stay unchanged and paste elsewhere. | [Pass](../reviews/tiles/115-menu-cut/review.md) | [Pass](../reviews/tiles/115-menu-cut/review.md) | [Pass](../reviews/tiles/115-menu-cut/review.md) | [Pass](../reviews/tiles/115-menu-cut/review.md) | [Pass](../reviews/tiles/115-menu-cut/review.md) | [Pass](../reviews/tiles/115-menu-cut/review.md) | [Pass](../reviews/tiles/115-menu-cut/review.md) |
| Menu · Copy (`copy`) | Copy via the menu and paste elsewhere. | [Pass](../reviews/tiles/115-menu-copy/review.md) | [Pass](../reviews/tiles/115-menu-copy/review.md) | [Pass](../reviews/tiles/115-menu-copy/review.md) | [Pass](../reviews/tiles/115-menu-copy/review.md) | [Pass](../reviews/tiles/115-menu-copy/review.md) | [Pass](../reviews/tiles/115-menu-copy/review.md) | [Pass](../reviews/tiles/115-menu-copy/review.md) |
| Menu · Paste (`paste`) | Paste via the menu and verify the target. | [Pass](../reviews/tiles/115-menu-paste/review.md) | [Pass](../reviews/tiles/115-menu-paste/review.md) | [Pass](../reviews/tiles/115-menu-paste/review.md) | [Pass](../reviews/tiles/115-menu-paste/review.md) | [Pass](../reviews/tiles/115-menu-paste/review.md) | [Pass](../reviews/tiles/115-menu-paste/review.md) | [Pass](../reviews/tiles/115-menu-paste/review.md) |

## M116

Use an asymmetric multi-tile area with a bounded region and two ink colors. Verify exact changed and unchanged indices.

| Control | Task and observable result | Use | Undo | Redo | Save | Discard | Calls | Imports |
|---|---|---|---|---|---|---|---|---|
| Saved area indicator | Paint once in an arbitrary tile. Extend up and left, undo and compare the shading and header tooltip count with the saved cells. | [Pass](../reviews/tiles/116-saved-area/review.md) | [Pass](../reviews/tiles/116-saved-area/review.md) | [Pass](../reviews/tiles/116-saved-area/review.md) | [Pass](../reviews/tiles/116-saved-area/review.md) | [Pass](../reviews/tiles/116-saved-area/review.md) | [Pass](../reviews/tiles/116-saved-area/review.md) | [Pass](../reviews/tiles/116-saved-area/review.md) |
| Full-set canvas | Check 32 × 24 minimum, larger dimensions, zoom and pan to the far corner. | [Pass](../reviews/tiles/116-full-set-canvas/review.md) | [Pass](../reviews/tiles/116-full-set-canvas/review.md) | [Pass](../reviews/tiles/116-full-set-canvas/review.md) | [Pass](../reviews/tiles/116-full-set-canvas/review.md) | [Pass](../reviews/tiles/116-full-set-canvas/review.md) | [Pass](../reviews/tiles/116-full-set-canvas/review.md) | [Pass](../reviews/tiles/116-full-set-canvas/review.md) |
| Paint pixel rectangle | Fill selected pixels across a tile boundary in one action. | [Pass](../reviews/tiles/116-paint-pixel-rectangle/review.md) | [Pass](../reviews/tiles/116-paint-pixel-rectangle/review.md) | [Pass](../reviews/tiles/116-paint-pixel-rectangle/review.md) | [Pass](../reviews/tiles/116-paint-pixel-rectangle/review.md) | [Pass](../reviews/tiles/116-paint-pixel-rectangle/review.md) | [Pass](../reviews/tiles/116-paint-pixel-rectangle/review.md) | [Pass](../reviews/tiles/116-paint-pixel-rectangle/review.md) |
| Paint tile rectangle | Fill selected tiles in one action without changing unselected copies. | [Pass](../reviews/tiles/116-paint-tile-rectangle/review.md) | [Pass](../reviews/tiles/116-paint-tile-rectangle/review.md) | [Pass](../reviews/tiles/116-paint-tile-rectangle/review.md) | [Pass](../reviews/tiles/116-paint-tile-rectangle/review.md) | [Pass](../reviews/tiles/116-paint-tile-rectangle/review.md) | [Pass](../reviews/tiles/116-paint-tile-rectangle/review.md) | [Pass](../reviews/tiles/116-paint-tile-rectangle/review.md) |
| Pencil (`pencil`) | Drag across two tiles and verify one committed stroke. | [Pass](../reviews/tiles/116-editor-pencil/review.md) | [Pass](../reviews/tiles/116-editor-pencil/review.md) | [Pass](../reviews/tiles/116-editor-pencil/review.md) | [Pass](../reviews/tiles/116-editor-pencil/review.md) | [Pass](../reviews/tiles/116-editor-pencil/review.md) | [Pass](../reviews/tiles/116-editor-pencil/review.md) | [Pass](../reviews/tiles/116-editor-pencil/review.md) |
| Eraser (`erase`) | Erase a known line and check the replacement index. | [Pass](../reviews/tiles/116-editor-eraser/review.md) | [Pass](../reviews/tiles/116-editor-eraser/review.md) | [Pass](../reviews/tiles/116-editor-eraser/review.md) | [Pass](../reviews/tiles/116-editor-eraser/review.md) | [Pass](../reviews/tiles/116-editor-eraser/review.md) | [Pass](../reviews/tiles/116-editor-eraser/review.md) | [Pass](../reviews/tiles/116-editor-eraser/review.md) |
| Pick color (`pick`) | Sample a known pixel and paint the sampled index elsewhere. | [Pass](../reviews/tiles/116-editor-pick/review.md) | [Pass](../reviews/tiles/116-editor-pick/review.md) | [Pass](../reviews/tiles/116-editor-pick/review.md) | [Pass](../reviews/tiles/116-editor-pick/review.md) | [Pass](../reviews/tiles/116-editor-pick/review.md) | [Pass](../reviews/tiles/116-editor-pick/review.md) | [Pass](../reviews/tiles/116-editor-pick/review.md) |
| Fill (`fill`) | Check that Fill requires a selection. Compare the bucket, G and Enter across separated areas. Recolor after Undo without reselecting. | [Pass](../reviews/tiles/116-editor-fill/review.md) | [Pass](../reviews/tiles/116-editor-fill/review.md) | [Pass](../reviews/tiles/116-editor-fill/review.md) | [Pass](../reviews/tiles/116-editor-fill/review.md) | [Pass](../reviews/tiles/116-editor-fill/review.md) | [Pass](../reviews/tiles/116-editor-fill/review.md) | [Pass](../reviews/tiles/116-editor-fill/review.md) |
| Line (`line`) | Draw across a tile boundary using both mouse inks and the shared brush size. Cancel and retry. | [Pass](../reviews/tiles/116-editor-line/review.md) | [Pass](../reviews/tiles/116-editor-line/review.md) | [Pass](../reviews/tiles/116-editor-line/review.md) | [Pass](../reviews/tiles/116-editor-line/review.md) | [Pass](../reviews/tiles/116-editor-line/review.md) | [Pass](../reviews/tiles/116-editor-line/review.md) | [Pass](../reviews/tiles/116-editor-line/review.md) |
| Wand (`wand`) | Select connected ink, excluding diagonals. Start in tile mode and verify Wand selects only pixels. Check Ctrl toggling. | [Pass](../reviews/tiles/116-editor-wand/review.md) | [Pass](../reviews/tiles/116-editor-wand/review.md) | [Pass](../reviews/tiles/116-editor-wand/review.md) | [Pass](../reviews/tiles/116-editor-wand/review.md) | [Pass](../reviews/tiles/116-editor-wand/review.md) | [Pass](../reviews/tiles/116-editor-wand/review.md) | [Pass](../reviews/tiles/116-editor-wand/review.md) |
| Shift+click Fill | Check the one-pixel inner outline around the outer edge and holes. | [Pass](../reviews/tiles/116-editor-outline/review.md) | [Pass](../reviews/tiles/116-editor-outline/review.md) | [Pass](../reviews/tiles/116-editor-outline/review.md) | [Pass](../reviews/tiles/116-editor-outline/review.md) | [Pass](../reviews/tiles/116-editor-outline/review.md) | [Pass](../reviews/tiles/116-editor-outline/review.md) | [Pass](../reviews/tiles/116-editor-outline/review.md) |
| Select tiles (`select_tiles`) | Compare the rectangle and Ctrl toggle with Import. | [Pass](../reviews/tiles/116-editor-select-tiles/review.md) | [Pass](../reviews/tiles/116-editor-select-tiles/review.md) | [Pass](../reviews/tiles/116-editor-select-tiles/review.md) | [Pass](../reviews/tiles/116-editor-select-tiles/review.md) | [Pass](../reviews/tiles/116-editor-select-tiles/review.md) | [Pass](../reviews/tiles/116-editor-select-tiles/review.md) | [Pass](../reviews/tiles/116-editor-select-tiles/review.md) |
| Select pixels (`select`) | Select a region and move its contents through copy and paste. | [Pass](../reviews/tiles/116-editor-select-pixels/review.md) | [Pass](../reviews/tiles/116-editor-select-pixels/review.md) | [Pass](../reviews/tiles/116-editor-select-pixels/review.md) | [Pass](../reviews/tiles/116-editor-select-pixels/review.md) | [Pass](../reviews/tiles/116-editor-select-pixels/review.md) | [Pass](../reviews/tiles/116-editor-select-pixels/review.md) | [Pass](../reviews/tiles/116-editor-select-pixels/review.md) |
| Flip horizontally (`flip_horizontal`) | Mirror left and right twice and compare the original. | [Pass](../reviews/tiles/116-editor-flip-horizontal/review.md) | [Pass](../reviews/tiles/116-editor-flip-horizontal/review.md) | [Pass](../reviews/tiles/116-editor-flip-horizontal/review.md) | [Pass](../reviews/tiles/116-editor-flip-horizontal/review.md) | [Pass](../reviews/tiles/116-editor-flip-horizontal/review.md) | [Pass](../reviews/tiles/116-editor-flip-horizontal/review.md) | [Pass](../reviews/tiles/116-editor-flip-horizontal/review.md) |
| Flip vertically (`flip_vertical`) | Mirror top and bottom twice and compare the original. | [Pass](../reviews/tiles/116-editor-flip-vertical/review.md) | [Pass](../reviews/tiles/116-editor-flip-vertical/review.md) | [Pass](../reviews/tiles/116-editor-flip-vertical/review.md) | [Pass](../reviews/tiles/116-editor-flip-vertical/review.md) | [Pass](../reviews/tiles/116-editor-flip-vertical/review.md) | [Pass](../reviews/tiles/116-editor-flip-vertical/review.md) | [Pass](../reviews/tiles/116-editor-flip-vertical/review.md) |
| Rotate left (`rotate_left`) | Rotate an asymmetric shape left and verify orientation. | [Pass](../reviews/tiles/116-editor-rotate-left/review.md) | [Pass](../reviews/tiles/116-editor-rotate-left/review.md) | [Pass](../reviews/tiles/116-editor-rotate-left/review.md) | [Pass](../reviews/tiles/116-editor-rotate-left/review.md) | [Pass](../reviews/tiles/116-editor-rotate-left/review.md) | [Pass](../reviews/tiles/116-editor-rotate-left/review.md) | [Pass](../reviews/tiles/116-editor-rotate-left/review.md) |
| Rotate right (`rotate_right`) | Rotate it right and verify orientation. | [Pass](../reviews/tiles/116-editor-rotate-right/review.md) | [Pass](../reviews/tiles/116-editor-rotate-right/review.md) | [Pass](../reviews/tiles/116-editor-rotate-right/review.md) | [Pass](../reviews/tiles/116-editor-rotate-right/review.md) | [Pass](../reviews/tiles/116-editor-rotate-right/review.md) | [Pass](../reviews/tiles/116-editor-rotate-right/review.md) | [Pass](../reviews/tiles/116-editor-rotate-right/review.md) |
| Shift pixels right with wrap (`shift`) | Shift the last column across the wrapped edge. | [Pass](../reviews/tiles/116-editor-shift/review.md) | [Pass](../reviews/tiles/116-editor-shift/review.md) | [Pass](../reviews/tiles/116-editor-shift/review.md) | [Pass](../reviews/tiles/116-editor-shift/review.md) | [Pass](../reviews/tiles/116-editor-shift/review.md) | [Pass](../reviews/tiles/116-editor-shift/review.md) | [Pass](../reviews/tiles/116-editor-shift/review.md) |
| Background / Sprite | Check both palettes, transparent ink 0, actual size and active colors. Switch tabs and check project history stays unchanged. | [Pass](../reviews/tiles/116-editor-background-sprite/review.md) | [Pass](../reviews/tiles/116-editor-background-sprite/review.md) | [Pass](../reviews/tiles/116-editor-background-sprite/review.md) | [Pass](../reviews/tiles/116-editor-background-sprite/review.md) | [Pass](../reviews/tiles/116-editor-background-sprite/review.md) | [Pass](../reviews/tiles/116-editor-background-sprite/review.md) | [Pass](../reviews/tiles/116-editor-background-sprite/review.md) |
| Select all (`select_all`) | Press Ctrl+A on the sheet and in Search. Confirm only the focused surface selects its contents. | [Pass](../reviews/tiles/116-editor-select-all/review.md) | [Pass](../reviews/tiles/116-editor-select-all/review.md) | [Pass](../reviews/tiles/116-editor-select-all/review.md) | [Pass](../reviews/tiles/116-editor-select-all/review.md) | [Pass](../reviews/tiles/116-editor-select-all/review.md) | [Pass](../reviews/tiles/116-editor-select-all/review.md) | [Pass](../reviews/tiles/116-editor-select-all/review.md) |
| Delete (`clear`) | Try without a selection, then with a rectangle, line, wand, tiles and Ctrl+A. Check index 0 and one-step Undo. | [Pass](../reviews/tiles/116-editor-delete/review.md) | [Pass](../reviews/tiles/116-editor-delete/review.md) | [Pass](../reviews/tiles/116-editor-delete/review.md) | [Pass](../reviews/tiles/116-editor-delete/review.md) | [Pass](../reviews/tiles/116-editor-delete/review.md) | [Pass](../reviews/tiles/116-editor-delete/review.md) | [Pass](../reviews/tiles/116-editor-delete/review.md) |
| Zoom out shortcut | Use Minus and paint at a known coordinate. | [Pass](../reviews/tiles/116-editor-zoom-out/review.md) | [Pass](../reviews/tiles/116-editor-zoom-out/review.md) | [Pass](../reviews/tiles/116-editor-zoom-out/review.md) | [Pass](../reviews/tiles/116-editor-zoom-out/review.md) | [Pass](../reviews/tiles/116-editor-zoom-out/review.md) | [Pass](../reviews/tiles/116-editor-zoom-out/review.md) | [Pass](../reviews/tiles/116-editor-zoom-out/review.md) |
| Fit canvas (`fit`) | Fit the canvas and reach the corner pixel. | [Pass](../reviews/tiles/116-editor-fit/review.md) | [Pass](../reviews/tiles/116-editor-fit/review.md) | [Pass](../reviews/tiles/116-editor-fit/review.md) | [Pass](../reviews/tiles/116-editor-fit/review.md) | [Pass](../reviews/tiles/116-editor-fit/review.md) | [Pass](../reviews/tiles/116-editor-fit/review.md) | [Pass](../reviews/tiles/116-editor-fit/review.md) |
| Zoom in shortcut | Use Equal and paint at the pointer. | [Pass](../reviews/tiles/116-editor-zoom-in/review.md) | [Pass](../reviews/tiles/116-editor-zoom-in/review.md) | [Pass](../reviews/tiles/116-editor-zoom-in/review.md) | [Pass](../reviews/tiles/116-editor-zoom-in/review.md) | [Pass](../reviews/tiles/116-editor-zoom-in/review.md) | [Pass](../reviews/tiles/116-editor-zoom-in/review.md) | [Pass](../reviews/tiles/116-editor-zoom-in/review.md) |
| Pixel grid (`grid`) | Toggle the pixel grid and paint along a grid edge. | [Pass](../reviews/tiles/116-editor-grid/review.md) | [Pass](../reviews/tiles/116-editor-grid/review.md) | [Pass](../reviews/tiles/116-editor-grid/review.md) | [Pass](../reviews/tiles/116-editor-grid/review.md) | [Pass](../reviews/tiles/116-editor-grid/review.md) | [Pass](../reviews/tiles/116-editor-grid/review.md) | [Pass](../reviews/tiles/116-editor-grid/review.md) |
| Tile boundaries (`edges`) | Toggle tile boundaries and paint across a seam. | [Pass](../reviews/tiles/116-editor-edges/review.md) | [Pass](../reviews/tiles/116-editor-edges/review.md) | [Pass](../reviews/tiles/116-editor-edges/review.md) | [Pass](../reviews/tiles/116-editor-edges/review.md) | [Pass](../reviews/tiles/116-editor-edges/review.md) | [Pass](../reviews/tiles/116-editor-edges/review.md) | [Pass](../reviews/tiles/116-editor-edges/review.md) |
| Pixel Copy | Copy a selection and paste into a different region. | [Pass](../reviews/tiles/116-editor-pixel-copy/review.md) | [Pass](../reviews/tiles/116-editor-pixel-copy/review.md) | [Pass](../reviews/tiles/116-editor-pixel-copy/review.md) | [Pass](../reviews/tiles/116-editor-pixel-copy/review.md) | [Pass](../reviews/tiles/116-editor-pixel-copy/review.md) | [Pass](../reviews/tiles/116-editor-pixel-copy/review.md) | [Pass](../reviews/tiles/116-editor-pixel-copy/review.md) |
| Pixel Paste | Paste at the selection origin and test a destination too small. | [Pass](../reviews/tiles/116-editor-pixel-paste/review.md) | [Pass](../reviews/tiles/116-editor-pixel-paste/review.md) | [Pass](../reviews/tiles/116-editor-pixel-paste/review.md) | [Pass](../reviews/tiles/116-editor-pixel-paste/review.md) | [Pass](../reviews/tiles/116-editor-pixel-paste/review.md) | [Pass](../reviews/tiles/116-editor-pixel-paste/review.md) | [Pass](../reviews/tiles/116-editor-pixel-paste/review.md) |
| Canvas pan | Pan to a far corner and paint exactly one pixel. | [Pass](../reviews/tiles/116-editor-canvas-pan/review.md) | [Pass](../reviews/tiles/116-editor-canvas-pan/review.md) | [Pass](../reviews/tiles/116-editor-canvas-pan/review.md) | [Pass](../reviews/tiles/116-editor-canvas-pan/review.md) | [Pass](../reviews/tiles/116-editor-canvas-pan/review.md) | [Pass](../reviews/tiles/116-editor-canvas-pan/review.md) | [Pass](../reviews/tiles/116-editor-canvas-pan/review.md) |
| Horizontal scrollbar | Reach the final column and paint it. | [Pass](../reviews/tiles/116-editor-horizontal-scrollbar/review.md) | [Pass](../reviews/tiles/116-editor-horizontal-scrollbar/review.md) | [Pass](../reviews/tiles/116-editor-horizontal-scrollbar/review.md) | [Pass](../reviews/tiles/116-editor-horizontal-scrollbar/review.md) | [Pass](../reviews/tiles/116-editor-horizontal-scrollbar/review.md) | [Pass](../reviews/tiles/116-editor-horizontal-scrollbar/review.md) | [Pass](../reviews/tiles/116-editor-horizontal-scrollbar/review.md) |
| Vertical scrollbar | Reach the final row and paint it. | [Pass](../reviews/tiles/116-editor-vertical-scrollbar/review.md) | [Pass](../reviews/tiles/116-editor-vertical-scrollbar/review.md) | [Pass](../reviews/tiles/116-editor-vertical-scrollbar/review.md) | [Pass](../reviews/tiles/116-editor-vertical-scrollbar/review.md) | [Pass](../reviews/tiles/116-editor-vertical-scrollbar/review.md) | [Pass](../reviews/tiles/116-editor-vertical-scrollbar/review.md) | [Pass](../reviews/tiles/116-editor-vertical-scrollbar/review.md) |
| Wheel zoom | Use Ctrl+wheel at a known point and verify the pixel under the cursor. | [Pass](../reviews/tiles/116-editor-wheel-zoom/review.md) | [Pass](../reviews/tiles/116-editor-wheel-zoom/review.md) | [Pass](../reviews/tiles/116-editor-wheel-zoom/review.md) | [Pass](../reviews/tiles/116-editor-wheel-zoom/review.md) | [Pass](../reviews/tiles/116-editor-wheel-zoom/review.md) | [Pass](../reviews/tiles/116-editor-wheel-zoom/review.md) | [Pass](../reviews/tiles/116-editor-wheel-zoom/review.md) |
| Cancel gesture | Escape during a drag and confirm no partial edit or history step. | [Pass](../reviews/tiles/116-editor-cancel-gesture/review.md) | [Pass](../reviews/tiles/116-editor-cancel-gesture/review.md) | [Pass](../reviews/tiles/116-editor-cancel-gesture/review.md) | [Pass](../reviews/tiles/116-editor-cancel-gesture/review.md) | [Pass](../reviews/tiles/116-editor-cancel-gesture/review.md) | [Pass](../reviews/tiles/116-editor-cancel-gesture/review.md) | [Pass](../reviews/tiles/116-editor-cancel-gesture/review.md) |

## M117

Change one known index. Distinguish shared color changes, artwork palette assignments and temporary view choices.

| Control | Task and observable result | Use | Undo | Redo | Save | Discard | Calls | Imports |
|---|---|---|---|---|---|---|---|---|
| Preview header | Collapse and reopen this section, then check that the sheet stays at actual size while the canvas zooms. | [Pass](../reviews/tiles/117-preview-header/review.md) | [Pass](../reviews/tiles/117-preview-header/review.md) | [Pass](../reviews/tiles/117-preview-header/review.md) | [Pass](../reviews/tiles/117-preview-header/review.md) | [Pass](../reviews/tiles/117-preview-header/review.md) | [Pass](../reviews/tiles/117-preview-header/review.md) | [Pass](../reviews/tiles/117-preview-header/review.md) |
| Painting header | Collapse and reopen Painting. Verify both inks and brush size survive. | [Pass](../reviews/tiles/117-painting-header/review.md) | [Pass](../reviews/tiles/117-painting-header/review.md) | [Pass](../reviews/tiles/117-painting-header/review.md) | [Pass](../reviews/tiles/117-painting-header/review.md) | [Pass](../reviews/tiles/117-painting-header/review.md) | [Pass](../reviews/tiles/117-painting-header/review.md) | [Pass](../reviews/tiles/117-painting-header/review.md) |
| Brush size − | Decrease to 1 px. Verify the lower limit and shared width for Pencil, Eraser and Line. | [Pass](../reviews/tiles/117-brush-smaller/review.md) | [Pass](../reviews/tiles/117-brush-smaller/review.md) | [Pass](../reviews/tiles/117-brush-smaller/review.md) | [Pass](../reviews/tiles/117-brush-smaller/review.md) | [Pass](../reviews/tiles/117-brush-smaller/review.md) | [Pass](../reviews/tiles/117-brush-smaller/review.md) | [Pass](../reviews/tiles/117-brush-smaller/review.md) |
| Brush size + | Increase to 8 px. Check the upper limit and a stroke across a tile boundary. | [Pass](../reviews/tiles/117-brush-larger/review.md) | [Pass](../reviews/tiles/117-brush-larger/review.md) | [Pass](../reviews/tiles/117-brush-larger/review.md) | [Pass](../reviews/tiles/117-brush-larger/review.md) | [Pass](../reviews/tiles/117-brush-larger/review.md) | [Pass](../reviews/tiles/117-brush-larger/review.md) | [Pass](../reviews/tiles/117-brush-larger/review.md) |
| Tile colors header | Open with a mixed selection. Close and reopen without changing palette assignments. | [Pass](../reviews/tiles/117-tile-colors-header/review.md) | [Pass](../reviews/tiles/117-tile-colors-header/review.md) | [Pass](../reviews/tiles/117-tile-colors-header/review.md) | [Pass](../reviews/tiles/117-tile-colors-header/review.md) | [Pass](../reviews/tiles/117-tile-colors-header/review.md) | [Pass](../reviews/tiles/117-tile-colors-header/review.md) | [Pass](../reviews/tiles/117-tile-colors-header/review.md) |
| Selection header | Inspect dimensions and tile details. Collapse and reopen without changing the selection. | [Pass](../reviews/tiles/117-selection-header/review.md) | [Pass](../reviews/tiles/117-selection-header/review.md) | [Pass](../reviews/tiles/117-selection-header/review.md) | [Pass](../reviews/tiles/117-selection-header/review.md) | [Pass](../reviews/tiles/117-selection-header/review.md) | [Pass](../reviews/tiles/117-selection-header/review.md) | [Pass](../reviews/tiles/117-selection-header/review.md) |
| Primary swatches | Left-click each index and verify the painted value. | [Pass](../reviews/tiles/117-primary-swatches/review.md) | [Pass](../reviews/tiles/117-primary-swatches/review.md) | [Pass](../reviews/tiles/117-primary-swatches/review.md) | [Pass](../reviews/tiles/117-primary-swatches/review.md) | [Pass](../reviews/tiles/117-primary-swatches/review.md) | [Pass](../reviews/tiles/117-primary-swatches/review.md) | [Pass](../reviews/tiles/117-primary-swatches/review.md) |
| Secondary swatches | Right-click each index and verify the secondary stroke. | [Pass](../reviews/tiles/117-secondary-swatches/review.md) | [Pass](../reviews/tiles/117-secondary-swatches/review.md) | [Pass](../reviews/tiles/117-secondary-swatches/review.md) | [Pass](../reviews/tiles/117-secondary-swatches/review.md) | [Pass](../reviews/tiles/117-secondary-swatches/review.md) | [Pass](../reviews/tiles/117-secondary-swatches/review.md) | [Pass](../reviews/tiles/117-secondary-swatches/review.md) |
| Swap in inspector | Exchange the two inks and verify both mouse buttons. | [Pass](../reviews/tiles/117-swap-in-inspector/review.md) | [Pass](../reviews/tiles/117-swap-in-inspector/review.md) | [Pass](../reviews/tiles/117-swap-in-inspector/review.md) | [Pass](../reviews/tiles/117-swap-in-inspector/review.md) | [Pass](../reviews/tiles/117-swap-in-inspector/review.md) | [Pass](../reviews/tiles/117-swap-in-inspector/review.md) | [Pass](../reviews/tiles/117-swap-in-inspector/review.md) |
| Open primary ink in Palettes | Check both game slots, shared palettes, imported artwork, pending edits and return to Tiles. | [Pass](../reviews/tiles/117-open-primary-ink/review.md) | [Pass](../reviews/tiles/117-open-primary-ink/review.md) | [Pass](../reviews/tiles/117-open-primary-ink/review.md) | [Pass](../reviews/tiles/117-open-primary-ink/review.md) | [Pass](../reviews/tiles/117-open-primary-ink/review.md) | [Pass](../reviews/tiles/117-open-primary-ink/review.md) | [Pass](../reviews/tiles/117-open-primary-ink/review.md) |
| Selected tiles · slot 0 | Choose a mixed region, apply slot 0 and compare new and old placements. | [Pass](../reviews/tiles/117-selected-slot-0/review.md) | [Pass](../reviews/tiles/117-selected-slot-0/review.md) | [Pass](../reviews/tiles/117-selected-slot-0/review.md) | [Pass](../reviews/tiles/117-selected-slot-0/review.md) | [Pass](../reviews/tiles/117-selected-slot-0/review.md) | [Pass](../reviews/tiles/117-selected-slot-0/review.md) | [Pass](../reviews/tiles/117-selected-slot-0/review.md) |
| Selected tiles · slot 1 | Select all, apply slot 1 and check Undo, Redo and shared colors. | [Pass](../reviews/tiles/117-selected-slot-1/review.md) | [Pass](../reviews/tiles/117-selected-slot-1/review.md) | [Pass](../reviews/tiles/117-selected-slot-1/review.md) | [Pass](../reviews/tiles/117-selected-slot-1/review.md) | [Pass](../reviews/tiles/117-selected-slot-1/review.md) | [Pass](../reviews/tiles/117-selected-slot-1/review.md) | [Pass](../reviews/tiles/117-selected-slot-1/review.md) |
| Tile colors · 0 | Preview a local palette, cancel, then apply and check game slots. | [Pass](../reviews/tiles/117-tile-colors-0/review.md) | [Pass](../reviews/tiles/117-tile-colors-0/review.md) | [Pass](../reviews/tiles/117-tile-colors-0/review.md) | [Pass](../reviews/tiles/117-tile-colors-0/review.md) | [Pass](../reviews/tiles/117-tile-colors-0/review.md) | [Pass](../reviews/tiles/117-tile-colors-0/review.md) | [Pass](../reviews/tiles/117-tile-colors-0/review.md) |
| Tile colors · 1 | Repeat independently and verify the first palette is unchanged. | [Pass](../reviews/tiles/117-tile-colors-1/review.md) | [Pass](../reviews/tiles/117-tile-colors-1/review.md) | [Pass](../reviews/tiles/117-tile-colors-1/review.md) | [Pass](../reviews/tiles/117-tile-colors-1/review.md) | [Pass](../reviews/tiles/117-tile-colors-1/review.md) | [Pass](../reviews/tiles/117-tile-colors-1/review.md) | [Pass](../reviews/tiles/117-tile-colors-1/review.md) |
| Show palette slots | Check zoomed labels, compact markers and sprite view. | [Pass](../reviews/tiles/117-show-palette-slots/review.md) | [Pass](../reviews/tiles/117-show-palette-slots/review.md) | [Pass](../reviews/tiles/117-show-palette-slots/review.md) | [Pass](../reviews/tiles/117-show-palette-slots/review.md) | [Pass](../reviews/tiles/117-show-palette-slots/review.md) | [Pass](../reviews/tiles/117-show-palette-slots/review.md) | [Pass](../reviews/tiles/117-show-palette-slots/review.md) |
| Inspector scroll | Check the down chevron while content remains below. Scroll to the end, verify it disappears and test clipped targets. | [Pass](../reviews/tiles/117-inspector-scroll/review.md) | [Pass](../reviews/tiles/117-inspector-scroll/review.md) | [Pass](../reviews/tiles/117-inspector-scroll/review.md) | [Pass](../reviews/tiles/117-inspector-scroll/review.md) | [Pass](../reviews/tiles/117-inspector-scroll/review.md) | [Pass](../reviews/tiles/117-inspector-scroll/review.md) | [Pass](../reviews/tiles/117-inspector-scroll/review.md) |
| Optional transform · `flip_horizontal` | Verify hidden by default. Enable in a disposable configuration and compare with the matching toolbar command. | [Pass](../reviews/tiles/117-optional-flip-horizontal/review.md) | [Pass](../reviews/tiles/117-optional-flip-horizontal/review.md) | [Pass](../reviews/tiles/117-optional-flip-horizontal/review.md) | [Pass](../reviews/tiles/117-optional-flip-horizontal/review.md) | [Pass](../reviews/tiles/117-optional-flip-horizontal/review.md) | [Pass](../reviews/tiles/117-optional-flip-horizontal/review.md) | [Pass](../reviews/tiles/117-optional-flip-horizontal/review.md) |
| Optional transform · `flip_vertical` | Verify hidden by default. Enable in a disposable configuration and compare with the matching toolbar command. | [Pass](../reviews/tiles/117-optional-flip-vertical/review.md) | [Pass](../reviews/tiles/117-optional-flip-vertical/review.md) | [Pass](../reviews/tiles/117-optional-flip-vertical/review.md) | [Pass](../reviews/tiles/117-optional-flip-vertical/review.md) | [Pass](../reviews/tiles/117-optional-flip-vertical/review.md) | [Pass](../reviews/tiles/117-optional-flip-vertical/review.md) | [Pass](../reviews/tiles/117-optional-flip-vertical/review.md) |
| Optional transform · `rotate_left` | Verify hidden by default. Enable in a disposable configuration and compare with the matching toolbar command. | [Pass](../reviews/tiles/117-optional-rotate-left/review.md) | [Pass](../reviews/tiles/117-optional-rotate-left/review.md) | [Pass](../reviews/tiles/117-optional-rotate-left/review.md) | [Pass](../reviews/tiles/117-optional-rotate-left/review.md) | [Pass](../reviews/tiles/117-optional-rotate-left/review.md) | [Pass](../reviews/tiles/117-optional-rotate-left/review.md) | [Pass](../reviews/tiles/117-optional-rotate-left/review.md) |
| Optional transform · `rotate_right` | Verify hidden by default. Enable in a disposable configuration and compare with the matching toolbar command. | [Pass](../reviews/tiles/117-optional-rotate-right/review.md) | [Pass](../reviews/tiles/117-optional-rotate-right/review.md) | [Pass](../reviews/tiles/117-optional-rotate-right/review.md) | [Pass](../reviews/tiles/117-optional-rotate-right/review.md) | [Pass](../reviews/tiles/117-optional-rotate-right/review.md) | [Pass](../reviews/tiles/117-optional-rotate-right/review.md) | [Pass](../reviews/tiles/117-optional-rotate-right/review.md) |

## M118

Use repeated transformed patterns, an allocated set and a stored sheet. Inspect links, slot counts and references.

| Control | Task and observable result | Use | Undo | Redo | Save | Discard | Calls | Imports |
|---|---|---|---|---|---|---|---|---|
| Groups header | Expand Groups with a selection. Collapse and reopen it while preserving the drawing and selection. | [Pass](../reviews/tiles/118-groups-header/review.md) | [Pass](../reviews/tiles/118-groups-header/review.md) | [Pass](../reviews/tiles/118-groups-header/review.md) | [Pass](../reviews/tiles/118-groups-header/review.md) | [Pass](../reviews/tiles/118-groups-header/review.md) | [Pass](../reviews/tiles/118-groups-header/review.md) | [Pass](../reviews/tiles/118-groups-header/review.md) |
| Room | After inserting generated artwork with a preview layout, switch from Sheet to Room. Verify the controls disappear when no layout is available. | [Pass](../reviews/tiles/118-room/review.md) | [Pass](../reviews/tiles/118-room/review.md) | [Pass](../reviews/tiles/118-room/review.md) | [Pass](../reviews/tiles/118-room/review.md) | [Pass](../reviews/tiles/118-room/review.md) | [Pass](../reviews/tiles/118-room/review.md) | [Pass](../reviews/tiles/118-room/review.md) |
| Room cell | Pick an occurrence in the preview and return to Sheet to check its set and pattern. | — | — | — | — | — | — | — |
| Room scrollbars | Reach both edges of an oversized preview without editing. | — | — | — | — | — | — | — |
| Room wheel | Scroll, Shift-scroll and Ctrl-zoom, then locate the same room cell. | — | — | — | — | — | — | — |
| Groups · Group name | Enter and rename a region. Check blank and duplicate names, Enter and Escape. | — | — | — | — | — | — | — |
| Groups · Frame prefix | Enter a numbering prefix and inspect the proposed names before committing. | — | — | — | — | — | — | — |
| Groups · Confirm slice | Confirm the proposed names and frame count. Undo the whole batch. | — | — | — | — | — | — | — |
| Groups · Cancel slice | Decline a valid batch. Check names, selection and history before retry. | — | — | — | — | — | — | — |
| Groups · Confirm bounds | Accept a crop and verify retained artwork and group coordinates. | — | — | — | — | — | — | — |
| Groups · Cancel bounds | Decline a destructive crop and compare every original cell. | — | — | — | — | — | — | — |
| Groups · Show in Map | Make a pose visible again and verify its identity after saving. | — | — | — | — | — | — | — |
| Groups · Confirm removal | Delete a group while preserving its pixels and unrelated groups. | — | — | — | — | — | — | — |
| Groups · Cancel removal | Decline removal and verify the same group remains selectable. | — | — | — | — | — | — | — |
| Groups · Scroll | Reach and select the last named group at compact width. | — | — | — | — | — | — | — |
| Groups · Slice sheet | Preview four row-major frames, cancel, retry and undo the entire batch. | — | — | — | — | — | — | — |
| Groups · Set bounds | Resize to include blank margins. Crop a selection and reject cuts through a group. | — | — | — | — | — | — | — |
| Groups · Pose only | Hide a pose in Map and restore it using Show in Map. | — | — | — | — | — | — | — |
| Save · Pattern summary | Check the automatic Log entry for changed sets, including total, unique, reused and flipped counts. | — | — | — | — | — | — | — |
| Groups · Name region | Name a tile rectangle. Reject a duplicate name and verify blank margins and local coordinates after reopening. | — | — | — | — | — | — | — |
| Groups · Whole set | Select the entire saved matrix, including blank cells. Check a single-tile set. | — | — | — | — | — | — | — |
| Groups · Named group | Return to the same regional drawing after growing the sheet above it. | — | — | — | — | — | — | — |
| Groups · Zoom to (planned) | Frame the current group and return to the full canvas without changing assets. | — | — | — | — | — | — | — |
| Groups · Rename | Rename a group and verify its identity and source cells survive. | — | — | — | — | — | — | — |
| Groups · Remove | Remove a named rectangle and verify all artwork remains. | — | — | — | — | — | — | — |
| Saved set layout | Round-trip unpainted cells and shared or transformed pattern references. | — | — | — | — | — | — | — |
| Set · Import artwork (`artwork`) | Invoke import from the browser toolbar and compare the rail route. | — | — | — | — | — | — | — |
| Set · New tile set (`new_sheet`) | Click twice. Verify two numbered 32 × 24 tile sets, no prompts, one undo per click and unique names after renaming. | — | — | — | — | — | — | — |
| Set · Resize tile set (`resize_sheet`) | Resize a sheet and inspect retained cells. | — | — | — | — | — | — | — |
| Set · Rename tile set (`rename`) | Rename a collection and verify references. | — | — | — | — | — | — | — |
| Set · Duplicate tile set (`duplicate`) | Duplicate a collection and edit the copy. | — | — | — | — | — | — | — |
| Set · Remove tile set (`remove`) | Try removal with dependencies and a removable copy. | — | — | — | — | — | — | — |
| Set name | Enter and confirm a name. Retry an invalid name and Escape. | — | — | — | — | — | — | — |
| Columns slider | Resize the sheet width and check retained cells. | — | — | — | — | — | — | — |
| Rows slider | Resize the height independently. | — | — | — | — | — | — | — |
| Resize confirmation | Check the result against the preview. | — | — | — | — | — | — | — |
| Sheet dialog Cancel | Return with dimensions and links unchanged. | — | — | — | — | — | — | — |
| Sheet | Open the assembled artwork and paint a known occurrence. | — | — | — | — | — | — | — |
| [Independent drawing](115-independent-drawing.md) | Edit one repeated tile and check untouched copies, current placements and old references. | — | — | — | — | — | — | — |
| Repeated stroke | Paint twice without allocating hardware slots. Check transformed copies and grow the sheet. | — | — | — | — | — | — | — |
| Cross-tile stroke | Apply distinct colors to formerly shared positions in one step without a prompt. | — | — | — | — | — | — | — |
| Cancel stroke | Cancel a drag across repeated artwork. Check that no identities or edits survive. | — | — | — | — | — | — | — |
| Remove confirmation | Accept deletion and check allocation and references. | — | — | — | — | — | — | — |
| Remove Cancel | Decline deletion and keep the selection usable. | — | — | — | — | — | — | — |

## M119

Use an image with transparency, repeated tiles and partial edges. Commit draft controls through Apply and inspect the reopened sheet.

| Control | Task and observable result | Use | Undo | Redo | Save | Discard | Calls | Imports |
|---|---|---|---|---|---|---|---|---|
| Import rail | Choose an image and enter the review. | — | — | — | — | — | — | — |
| Up | Navigate to the parent folder and import a file. | — | — | — | — | — | — | — |
| Folder row | Open a folder and select an image. | — | — | — | — | — | — | — |
| File row | Choose a valid image and try an invalid source. | — | — | — | — | — | — | — |
| Picker navigation | Scroll a long directory. Compare Tab, Shift+Tab and vertical arrows across visible and clipped entries. | — | — | — | — | — | — | — |
| Picker Cancel | Cancel choosing a file and inspect the prior draft. | — | — | — | — | — | — | — |
| Choose image | Confirm draft replacement and inspect the new preview. | — | — | — | — | — | — | — |
| Import rail · Replace | Click Import again with an active correction and verify the existing draft survives until confirmation. | — | — | — | — | — | — | — |
| Resume hidden draft | Leave via a persistent rail mode and return. Check the original draft, preview and history. | — | — | — | — | — | — | — |
| Replace Cancel | Keep the previous draft and corrections. | — | — | — | — | — | — | — |
| Import info header | Inspect dimensions and budget before applying. | — | — | — | — | — | — | — |
| Tile set header | Expand settings and change dimensions. | — | — | — | — | — | — | — |
| Palette header | Expand colors and inspect transparent ink 0 in Sprite artwork. | — | — | — | — | — | — | — |
| Destination header | Expand destination and choose placement. | — | — | — | — | — | — | — |
| Tile Set name | Rename the result and try a rejected name. | — | — | — | — | — | — | — |
| Columns field | Enter a width and check the calculated sheet. | — | — | — | — | — | — | — |
| Rows field | Enter a height and check the calculated sheet. | — | — | — | — | — | — | — |
| Columns slider | Match a typed width by dragging. | — | — | — | — | — | — | — |
| Rows slider | Match a typed height by dragging. | — | — | — | — | — | — | — |
| Original size | Preserve source dimensions and check partial tiles. | — | — | — | — | — | — | — |
| Keep aspect ratio | Change one dimension with the lock on and off. | — | — | — | — | — | — | — |
| Automatic pattern reuse | Compare unique pattern counts and output orientation. | — | — | — | — | — | — | — |
| Exact pixel grid | Compare sampling on a source with clear pixel blocks. | — | — | — | — | — | — | — |
| Palette 0 | Convert with the first bank and verify stored indices. | — | — | — | — | — | — | — |
| Palette 1 | Repeat with distinct colors in the second bank. | — | — | — | — | — | — | — |
| Ink swatches | Exercise indices 00–15 and check transparent source pixels and padding stay at 0. | — | — | — | — | — | — | — |
| Sprite artwork | Check palette 1 and reserve ink 0. Compare opaque black, transparency and padding. Apply and reopen the set. | — | — | — | — | — | — | — |
| Pixel selection | Drag a rectangle backwards across a tile boundary. Verify the interior and edges. Release to retain the selection. Cancel without editing. | — | — | — | — | — | — | — |
| Whole tile selection | Drag a 2 × 2 rectangle and shrink it to one row. Verify only the two remaining tiles are selected. | — | — | — | — | — | — | — |
| Import line and wand | Test both units for Import Line. Verify Wand always selects pixels in both workspaces. Check Ctrl toggling and selection reuse after draft Undo. | — | — | — | — | — | — | — |
| Import outline | Shift+click Fill. Verify the boundary, holes and untouched interior. | — | — | — | — | — | — | — |
| Fill selection | Use the current ink in each selection mode. Compare ink 0 and another chosen ink. | — | — | — | — | — | — | — |
| Delete selection | Verify no action without selection. Clear to ink 0 in each selection mode and after Ctrl+A. Undo and redo as one draft edit. Check unselected cells sharing a pattern. | — | — | — | — | — | — | — |
| Original | Inspect the cropped source and try to edit the read-only view. | — | — | — | — | — | — | — |
| Indexed | Return to the same canvas and verify corrections survive switching. | — | — | — | — | — | — | — |
| Pencil | Correct one indexed pixel, then apply. | — | — | — | — | — | — | — |
| Pick | Sample a converted index and reuse it. | — | — | — | — | — | — | — |
| Eraser | Drag across corrections and opaque pixels. Verify ink 0 and one-step Undo. | — | — | — | — | — | — | — |
| Grid keyboard focus | Tab to the Indexed grid, move with arrows and activate a pixel tool with Space. Check edge limits and Original. | — | — | — | — | — | — | — |
| Selection cancellation | Press Escape while dragging and after release. Verify preview cancellation, selection clearing and draft dismissal separately. | — | — | — | — | — | — | — |
| Undo draft edit | Reverse a fill without touching project history. Verify the empty state and Ctrl+Z. | — | — | — | — | — | — | — |
| Redo draft edit | Restore the fill with Ctrl+Y, then undo and branch to invalidate Redo. | — | — | — | — | — | — | — |
| Reset edits | Remove corrections and check availability when none remain. | — | — | — | — | — | — | — |
| Crop | Enter crop mode and inspect focus and visible controls. | — | — | — | — | — | — | — |
| Crop selection | Draw a new region and verify bounds. | — | — | — | — | — | — | — |
| Crop keyboard move | Move the rectangle with arrows at each boundary without changing its dimensions. | — | — | — | — | — | — | — |
| Crop keyboard resize | Resize with Shift+arrows and check the resulting source bounds. | — | — | — | — | — | — | — |
| Crop handles | Move and resize each edge and corner. Compare keyboard adjustments. | — | — | — | — | — | — | — |
| Full image | Restore full crop bounds before applying. | — | — | — | — | — | — | — |
| Crop Cancel | Leave crop mode without changing the accepted region. | — | — | — | — | — | — | — |
| Use crop | Commit a crop to the draft and check prior corrections. | — | — | — | — | — | — | — |
| Uncrop | Restore the source extent and check availability. | — | — | — | — | — | — | — |
| Show transparency and padding | Compare transparent, padded, partially covered and opaque pixels. Toggle around a correction. Check [both sizes](../reviews/tiles/114-set-backdrop/review.md#scenarios). | Partial | — | — | — | — | — | — |
| Grid | Toggle lines and edit an edge pixel. | — | — | — | — | — | — | — |
| Zoom out | Compare visible bounds and edit a known pixel. | — | — | — | — | — | — | — |
| Fit | Fit the preview and reach its far corner. | — | — | — | — | — | — | — |
| Zoom in | Magnify an edge and correct a pixel. | — | — | — | — | — | — | — |
| Import focus order | Traverse both directions through expanded and collapsed sections. Skip disabled controls and verify keyboard activation after scrolling. | — | — | — | — | — | — | — |
| Preview pan and wheel | Verify vertical wheel, Shift+wheel and Ctrl+wheel in Original, Indexed and Crop. Check coordinates after zoom. | — | — | — | — | — | — | — |
| Inspector scrollbar | Reach the bottom destination controls at compact width. | — | — | — | — | — | — | — |
| Set only | Import without changing any map cells. | — | — | — | — | — | — | — |
| Base | Place on the base layer without changing scenery. | — | — | — | — | — | — | — |
| Scenery | Place on scenery without changing base. | — | — | — | — | — | — | — |
| Column | Set a destination column and test the right boundary. | — | — | — | — | — | — | — |
| Row | Set a destination row and test the lower boundary. | — | — | — | — | — | — | — |
| Scene 1× | Choose the destination by clicking and compare numeric coordinates. | — | — | — | — | — | — | — |
| Preview | Refresh a stale draft and compare updated data. | — | — | — | — | — | — | — |
| Discard import · Cancel | Return from the warning with the correction and draft history intact. | — | — | — | — | — | — | — |
| Discard import · Confirm | Drop only the draft and retain unsaved project work. Reopen and compare the saved sheet. | — | — | — | — | — | — | — |
| Cancel | Leave a corrected draft and verify no project edit. | — | — | — | — | — | — | — |
| Apply | Commit a verified draft and reject changed inputs before mutation. | — | — | — | — | — | — | — |

## M120

Use a named group containing repeated patterns and blank cells. Compare both room layers and allocation counts.

| Control | Task and observable result | Use | Undo | Redo | Save | Discard | Calls | Imports |
|---|---|---|---|---|---|---|---|---|
| Map · Source tile set | Switch sources. List Whole set and named groups only. | — | — | — | — | — | — | — |
| Map · Search groups | Filter by name within a source and across sets. Clear the query and check the current brush. | — | — | — | — | — | — | — |
| Map · Thumbnail grid | Toggle the borders on group pictures without changing room pixels. | — | — | — | — | — | — | — |
| Map · Group scrollbar | Reach a clipped picture and verify the hovered name and selected group. | — | — | — | — | — | — | — |
| Map · Brush header | Collapse and restore the brush inspector with a named group selected. | — | — | — | — | — | — | — |
| Map · Brush preview | Match the selected picture, group name, dimensions and footprint before painting. | — | — | — | — | — | — | — |
| Map · Paint base | Choose the base layer in Brush and place a group under scenery. | — | — | — | — | — | — | — |
| Map · Paint scenery | Choose scenery in Brush and verify the base is preserved. | — | — | — | — | — | — | — |
| Map · Placement colors | Verify Use tile colors on entry, override both ways, reset and verify mixed groups. | — | — | — | — | — | — | — |
| Map · Priority | Place with both priorities and inspect all group cells. | — | — | — | — | — | — | — |
| Map · Flip horizontally | Mirror an asymmetric group and inspect placement and undo. | — | — | — | — | — | — | — |
| Map · Flip vertically | Mirror an asymmetric group vertically and check the preview against the room. | — | — | — | — | — | — | — |
| Map · Rotate left | Rotate a non-square group and check its footprint at the room edge. | — | — | — | — | — | — | — |
| Map · Rotate right | Rotate clockwise and compare the preview with every placed cell. | — | — | — | — | — | — | — |
| Map · Reset | Clear combined transforms and verify the next placement. | — | — | — | — | — | — | — |
| Map · Pick group | Pick a complete placed group and try a partial match. Verify which brush is active. | — | — | — | — | — | — | — |
| Map · Whole set | Place a single tile, then a complete room. Compare every destination cell. | — | — | — | — | — | — | — |
| Map · Named group | Hover a picture, select it, click or drag in the room and verify regrouping preserves the arrangement. | [Trees](../reviews/tiles/114-tiles-tab/S16.gif) · [Arch](../reviews/tiles/114-tiles-tab/S17.gif) | Pass | Pass | — | — | [Trace](../reviews/tiles/114-tiles-tab/review.md#group-and-export-paths) | — |
| Map · Skip blanks | Preserve room cells under fully blank tiles and replace partially painted tiles. | — | — | — | — | — | — | — |
| Map · Skip blanks off | Include blank tiles while preserving other layers and cells outside the rectangle. | — | — | — | — | — | — | — |
| Map · Brush stroke | Hold and drag. Verify changed cells, pattern usage and the final report. Check the room edge and retry after overflow. | — | — | — | — | — | — | — |
| Map · Cancel stroke | Escape restores the room without allocating patterns or changing history. | — | — | — | — | — | — | — |

## M121

Fix a seed and distinguish preview-only choices from insertion. Compare candidate pixels, counts and project revisions.

| Control | Task and observable result | Use | Undo | Redo | Save | Discard | Calls | Imports |
|---|---|---|---|---|---|---|---|---|
| Preview room (`room`) | Preview a candidate in the room and add it. | — | — | — | — | — | — | — |
| Individual tile (`single`) | Inspect a single tile and then insert it. | — | — | — | — | — | — | — |
| Seamless texture (`repeat`) | Check a repeated texture for seams before insertion. | — | — | — | — | — | — | — |
| Generated collection (`collection`) | Compare the collection with the added tiles. | — | — | — | — | — | — | — |
| Zoom out (`minus`) | Zoom out and select a known candidate. | — | — | — | — | — | — | — |
| Fit preview (`fit`) | Fit the generated preview before adding a candidate. | — | — | — | — | — | — | — |
| Zoom in (`plus`) | Zoom in and inspect a candidate before insertion. | — | — | — | — | — | — | — |
| Tile grid (`grid`) | Show tile boundaries and compare the added tiles. | — | — | — | — | — | — | — |
| Generator · Preview wheel | Test normal, Shift and Ctrl wheel across room, single, repeat and collection views. | — | — | — | — | — | — | — |
| Generator · Preview scrollbars | Drag both scrollbars after zooming and check the candidate identity. | — | — | — | — | — | — | — |
| Generator · Escape | Compare Escape during seed entry with Escape outside the field. Verify no candidate is inserted. | — | — | — | — | — | — | — |
| Generator rail | Enter with pending edits and insert a variation. | — | — | — | — | — | — | — |
| Tile role | Exercise each role and check the applicable options. | — | — | — | — | — | — | — |
| Terrain material | Choose each material and inspect the generated pattern. | — | — | — | — | — | — | — |
| Asset type | Choose each type available for the selected role. | — | — | — | — | — | — | — |
| Room material | Change the material while retaining the role. | — | — | — | — | — | — | — |
| Seed field | Repeat a seed and try invalid input. | — | — | — | — | — | — | — |
| Random | Generate a new seed and test the locked state. | — | — | — | — | — | — | — |
| Lock | Keep the seed while varying the other settings. | — | — | — | — | — | — | — |
| Candidate card | Select a candidate and verify its preview. | — | — | — | — | — | — | — |
| Candidate multiselect | Toggle individual candidates and add only those chosen. | — | — | — | — | — | — | — |
| Candidate dock grip | Resize the browser and select the final candidate. | — | — | — | — | — | — | — |
| 2 candidates | Check the batch size and insert the final candidate. | — | — | — | — | — | — | — |
| 4 candidates | Check the batch size and insert the final candidate. | — | — | — | — | — | — | — |
| 8 candidates | Check the batch size and insert the final candidate. | — | — | — | — | — | — | — |
| New batch (`batch`) | Compare locked and unlocked batches before insertion. | — | — | — | — | — | — | — |
| Open in Editor (`open`) | Continue editing the selected variation. | — | — | — | — | — | — | — |
| Add selected (`selected`) | Insert only the chosen candidates. | — | — | — | — | — | — | — |
| Add all (`all`) | Add the full batch and try exceeding capacity. | — | — | — | — | — | — | — |

## M122

Use an isolated library and two project copies. Inspect project and library files independently.

| Control | Task and observable result | Use | Undo | Redo | Save | Discard | Calls | Imports |
|---|---|---|---|---|---|---|---|---|
| Reverse name order (`sort`) | Reverse sorting and import the intended set by identity. | — | — | — | — | — | — | — |
| Toggle grid or list (`list`) | Switch grid and list while retaining the chosen set. | — | — | — | — | — | — | — |
| Smaller cards (`minus`) | Shrink cards and choose a known set. | — | — | — | — | — | — | — |
| Larger cards (`plus`) | Enlarge cards and reach the final set. | — | — | — | — | — | — | — |
| Library rail | Open the library and return with a copied set. | — | — | — | — | — | — | — |
| Browse | Find an existing shared set for import. | — | — | — | — | — | — | — |
| Publish | Choose a local set and inspect publication readiness. | — | — | — | — | — | — | — |
| Search tile sets | Try matching, empty and missing results. Check the shared Tiles timeline across Library and Editor. | — | — | — | — | — | — | — |
| Gallery card | Select by identity and compare the preview to the imported set. | — | — | — | — | — | — | — |
| Gallery scroll | Use Ctrl+wheel to resize cards, then scroll to the last set and import it. | — | — | — | — | — | — | — |
| Set contents thumbnail | Inspect individual tiles before copying. | — | — | — | — | — | — | — |
| Set contents zoom | Change thumbnail size and select a known pattern. | — | — | — | — | — | — | — |
| Set contents scroll | Wheel over the thumbnail dock, reach its final row and verify that the gallery does not scroll. | — | — | — | — | — | — | — |
| Library dock grip | Resize the dock and inspect the selected set. | — | — | — | — | — | — | — |
| Set name | Choose a destination name and try a conflict. | — | — | — | — | — | — | — |
| Import set and open in Editor | Copy a set and compare both artwork palettes and game colors. | — | — | — | — | — | — | — |
| Review publication | Inspect the proposed copy and back out. Try a stored-only set. | — | — | — | — | — | — | — |
| Confirm publication | Publish an independent copy, then discard a later project edit. | — | — | — | — | — | — | — |

## M123

Replay these controls across editor boundaries. Link the contributing rows and identify the exact transaction under review.

| Control | Task and observable result | Use | Undo | Redo | Save | Discard | Calls | Imports |
|---|---|---|---|---|---|---|---|---|
| Previous pose (planned) | Step back with a fixed foot position and check the first-to-last wrap. | — | — | — | — | — | — | — |
| Next pose (planned) | Step through four player groups. Check alignment and identify their corresponding sprite references. | — | — | — | — | — | — | — |
| Build pattern usage | Verify unused and duplicate removal, rendered transforms and unchanged saved layout. | — | — | — | — | — | — | — |
| Apply imported sheet | Import, correct one occurrence and verify the reopened sheet. | — | — | — | — | — | — | — |
| Apply placement | Place the selection, inspect Map and restore through the owning history. | — | — | — | — | — | — | — |
| Confirm publication | Publish edited generated artwork and compare the isolated library. | — | — | — | — | — | — | — |
| Import into project B | Copy the published set and verify project A stays unchanged. | — | — | — | — | — | — | — |
| Save and project switch | Repeat both journeys across a saved position and a discarded follow-up change. | — | — | — | — | — | — | — |
