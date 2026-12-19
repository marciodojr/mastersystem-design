# M115 · Sheet preview

[Checklist](../../../milestones/tiles-control-checklist.md#m115) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Approved · All four suggestions resolved. All seven checks passed.

## Process

Use the picture of a three-tile gem strip to identify the correct sheet, edit its first gem and check the picture against the canvas before and after saving.

## Starting point

Linux Xvfb, revision `b33e83b` with the local Swap and Search revisions. Use the [Enter fixture](../115-search-enter/review.md#starting-point) with eight sheets and a private empty library. Add one-tile sets named Stone 4 through Stone 8, each using its number for the first ink and a fresh pattern ID. In Gem 2, flip the middle occurrence horizontally and use slot 1 for that occurrence. Slot 1 uses a copy of Primary with entries 4 and 7 set to 12 and 3. Start on Default Tile Set with clean history and disk.

## Control

Tiles → Editor → Project tile sets → Sheet preview. Hover the picture, click it to open, click it again after zooming, and use the adjacent card label to return. Check hidden cards with search.

## Expected behavior

The thumbnail should preserve sheet order, transforms and per-cell colors. Selecting a card should not change project data. Repeated picks of the active sheet should preserve zoom. The preview should track painting, Undo and Redo, even after filtering it out and back in.

## Validation method

Use private X11 sessions and disposable A and B projects. Record paced window states with xdotool and the capture helper. Compare the visible preview pixels with the expected indexed artwork. Only pattern ID 2, pixel 26 should change from 7 to 1 on disk.

- S01 at 1160 × 820. Open by picture, edit, undo and redo. Fail Save on a read-only directory, retry, branch, cancel close and discard. Reopen.
- S02 at 848 × 620. Repeat with Save, cancel replacement, open B and return to A.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Both widths show the name and dimensions on hover. The mixed-color strip matches the canvas. |
| Undo | Pass | Frame 9 restores the original artwork in both views. |
| Redo | Pass | Frame 10 restores the new pixel. A subsequent edit after Undo takes the place of the abandoned stroke. |
| Save | Pass | S01 covers failure and retry. S02 saves directly. Both reopen on the saved version. |
| Discard changes | Pass | S01 cancels close and then discards. S02 cancels replacement and then accepts it. |
| Runtime calls | Pass | Static trace below checked against the pixel comparisons and focused tests. |
| Package imports | Pass | Direct edges checked with go list for editor, tiles and tilepreview. |

### Interaction checks

| Check | Observation and evidence |
|---|---|
| Immediate feedback | Frame 3 shows the selected border and Gem 2 title. The artwork replaces the original single tile. |
| Repeated work | The cache checks the edit revision and both game palettes. Frame 12 hides Gem 2. Frame 14 shows the reconstructed card. No runtime call counter was used. |
| Undo unit | Card clicks leave Save disabled. The next Undo removes the stroke. Query edits participate in the shared history. |
| Repeated activation | Frames 5 and 6 repeat the click after zooming. The same pixel coordinates still hit the expected ink. TestSheetBrowserNavigation checks zoom and revision at both sizes. |
| Cancellation and focus | Escape clears the filter and brings the card back. Cancelling discard keeps the active edit. |

## Scenarios

### S01 — Edit the mixed sheet at 1160 × 820

**Steps** Hover and click the Gem 2 picture. Zoom and click the picture twice more. Paint the first gem, undo, redo, filter by stone and clear with Escape. Remove directory write permission, attempt Save, restore permission and retry. Paint, undo, paint another pixel and attempt Redo. Cancel close, then discard and reopen. Click the name area.

![Selecting, painting, filtering and saving the mixed sheet in the standard window](S01.gif)

**Result** Pass. The first save left the file intact. Retry wrote one pixel. The reopened card retained that pixel and excluded the discarded stroke.

### S02 — Check four visible cards at 848 × 620

**Steps** Repeat selection, zoom, painting, history and filtering at minimum width. Save and branch. Cancel opening B, then confirm replacement and return to A. Use the card label to reopen Gem 2.

![Compact sheet preview through Undo, Redo and project replacement](S02.gif)

**Result** Pass. Four of eight cards fit. The middle gem kept its mirrored orientation and distinct colors. Replacing the project cleared the old browser and reopening A restored the saved artwork.

**Measurement**

At each size, all 192 source pixel centers matched the expected RGB values in the card and zoomed canvas in frames 4, 8, 9, 10 and 14. This includes the mirrored middle tile and the card recreated after filtering. Reopening reset the zoom, so the final numeric comparison covers the card only. All 192 samples matched again.

Across 26 wide and 31 compact manifest snapshots, A stayed byte-identical to the original until successful Save and to the saved file thereafter. The only data change was the expected pixel. B stayed byte-identical to the example and both libraries remained empty.

### S03 — Resize cards and close an edited tab at 1160 × 820

**Steps** Point at the cards and use Ctrl+wheel, then minus. Open Gem 2, zoom the canvas and paint. Switch tabs and back, undo, redo, close the edited tab and reopen from its card. Deny directory writes, try Save, restore access and retry. Undo, redo, repeat the card click and close the other tab.

![Wide card zoom, tab changes, save failure and retry](S03.gif)

**Result** Pass. The second set revealed tabs. Switching restored the 6× view. Closing the dirty tab hid the strip and kept the project edit. Reopening restored the dot. The failed Save left the dot and file intact. Retry saved just the intended pixel. Undo brought the dot back and Redo cleared it.

### S04 — Return to one sheet at 848 × 620

**Steps** Repeat S03 at minimum size with direct Save. Check that keyboard zoom restores the original grid, repeated picks reuse the tab, and closing either tab restores the full canvas.

![Compact browser zoom, tabs, history and closing to a single sheet](S04.gif)

**Result** Pass. Four cards became three and returned to four. Closing Gem 2 revealed the first sheet without tabs. Reopening recovered the edit. Closing the first tab after Save left Gem 2 visible alone. Both runs checked the manifest before Save and after history navigation.

### S05 — Larger close icon at 1160 × 820

**Steps** Open Gem 2. Hover the active and inactive tabs in turn. Click the close icon on Default Tile Set.

![Larger close icon on both tabs at 1160 × 820](S05.gif)

**Result** Pass. The enlarged × stayed centered and clear of both labels. Gem 2 remained open without a tab strip and the project file stayed unchanged.

### S06 — Larger close icon at 848 × 620

**Steps** Open Gem 2. Hover the active and inactive tabs in turn. Click the close icon on Default Tile Set.

![Larger close icon on both tabs at 848 × 620](S06.gif)

**Result** Pass. The enlarged × stayed centered and clear of both labels. Gem 2 remained open without a tab strip and the project file stayed unchanged.

### S07 — Match the close icon and unsaved dot at 1160 × 820

**Steps** Open Gem 2, zoom and paint. Hover the clean tab to compare its × with the unsaved dot on Gem 2. Hover Gem 2 and move back. Undo and redo the edit.

![Matching tab indicators at 1160 × 820](S07.gif)

**Result** Pass. The × and dot share a 12 px footprint and center. Undo cleared the dot and Redo restored it. The project file stayed unchanged.

### S08 — Match the close icon and unsaved dot at 848 × 620

**Steps** Open Gem 2, zoom and paint. Hover the clean tab to compare its × with the unsaved dot on Gem 2. Hover Gem 2 and move back. Undo and redo the edit.

![Matching tab indicators at 848 × 620](S08.gif)

**Result** Pass. The × and dot share a 12 px footprint and center. Undo cleared the dot and Redo restored it. The project file stayed unchanged.

## Code and packages

Static call trace checked against the recordings and focused Go tests. No runtime instrumentation was used.

```mermaid
sequenceDiagram
    actor User
    participant Browser as sheetList
    participant Editor as Tiles editor
    participant Tile as tile
    participant Project as Project editor
    User->>Browser: Zoom over cards
    Browser-->>User: Reflow grid without editing project
    User->>Browser: Click picture or label
    alt Different set or room view
        Browser->>Editor: chooseSet and openSheet
        Editor->>Tile: SheetPixels
        Editor->>Editor: Remember camera and focus tab by set ID
        Tile-->>Editor: Transformed sheet
    else Active sheet
        Browser-->>User: Keep zoom and selection
    end
    User->>Editor: Paint and commitSheet
    Editor->>Editor: setModified advances revision
    User->>Editor: Undo or Redo
    Browser->>Browser: Check revision and palettes on redraw
    Browser-->>User: Fit current thumbnail to card
    User->>Editor: Close tab and reopen from card
    Editor-->>User: Recover edits from project
    User->>Project: Save
    alt Write fails
        Project-->>User: Keep changes for retry
    else Write succeeds
        Project-->>User: Saved sheet and cleared dots
    end
    User->>Project: Close with further edits
    Project-->>User: Cancel keeps edits or discard closes
```

[Card input](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go#L136) shares geometry with drawing. The active-card guard avoids reopening the [sheet](../../../../internal/smsengine/gui/editor/tiles/sheet.go#L52). [SheetPixels](../../../../internal/romkit/tile/sheet_edit.go#L18) applies occurrence transforms. The [thumbnail](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go#L44) uses each occurrence’s palette slot and caps its longest edge at 512 pixels before [fitting](../../../../internal/smsengine/gui/editor/tiles/arrange.go#L139) the 62-pixel box. Hidden cards release their textures.

[Sheet edits](../../../../internal/smsengine/gui/editor/tiles/sheet.go#L196) advance the [revision](../../../../internal/smsengine/gui/editor/tiles/editor.go#L186). The enclosing editor handles [Save](../../../../internal/smsengine/gui/editor/assets.go#L155) and [close confirmation](../../../../internal/smsengine/gui/editor/workspace.go#L120).

Direct imports relevant to the preview and project history follow.

```mermaid
flowchart LR
    editor --> tiles
    editor --> history
    tiles --> history
    tiles --> tilepreview
    tiles --> tile
    tilepreview --> tile
```

Focused tests passed in both packages, including [sheet navigation](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go#L184).

```sh
EGL_PLATFORM=x11 xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor -run 'SheetBrowser|SelectedTileSlots|SheetFilter|SheetStroke|SheetSearchAndPaint|QuickPencil'
```

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Automate the thumbnail pixel check for a flipped tile with a second palette. Cover paint, Undo and a palette-only change with the same edit revision. | editor/tiles | Implemented | F01. [Regression test](../../../../internal/smsengine/gui/editor/tiles/sheet_test.go#L522) checks [raster pixels](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go#L66) and texture reuse and replacement. Tiles and editor packages passed. |
| R02 | Workflow | Show a larger picture alongside the name on hover for sheets too large to distinguish at card size. | editor/tiles | Rejected | F01 prefers adjustable card sizes so multiple previews can be compared. |
| R03 | Workflow | Zoom the Project tile sets cards independently of the canvas. | editor/tiles | Implemented | F01 and F04. [Card zoom](../../../../internal/smsengine/gui/editor/tiles/sheet_browser.go#L175) in [S03](S03.gif) and [S04](S04.gif). |
| R04 | Workflow | Open tile sets in document tabs with unsaved and close indicators. | editor/tiles | Implemented | F02 and F03. [Tab state](../../../../internal/smsengine/gui/editor/tiles/sheet_tabs.go) and [interaction tests](../../../../internal/smsengine/gui/editor/tiles/sheet_tabs_test.go) cover [S03](S03.gif) and [S04](S04.gif). |

## File review

The reviewer approved the implementation and card zoom. S03 and S04 show tab and zoom behavior. S07 and S08 show the final indicators.

**Reviewer notes**

1. Implement the suggestion R01, for R02 implement instead zoom in the project tile sets to change card size.
2. Each tileset clicked should be opened on the canvas like a document in vscode with a new tab, if the tileset is not saved it will have a do, if there is nothing to save it will just have a close symbol when hovering the sheet tab.
3. The new implementation is very nice and the set zoom in and out is perfect.

**Feedback log**

- F01 · File review, S01 and S02 · “Implement the suggestion R01, for R02 implement instead zoom in the project tile sets to change card size.” R01 verified. R02 replaced by R03 implemented in S03 and S04.
- F02 · File review, S01 and S02 · “Each tileset clicked should be opened on the canvas like a document in vscode with a new tab, if the tileset is not saved it will have a do, if there is nothing to save it will just have a close symbol when hovering the sheet tab.” R04 implemented in S03 and S04.
- F03 · Chat, proposed layout · “if there is just one opened tileset there is no need for tab, tabs appear only for more than 1 tileset opened.” Revised R04 to collapse the strip when one remains.
- F04 · Chat, proposed layout · “we don't need to show the zoom and +, - controls, it's intuitive to just zoom in and zoom out with the same shortcuts used for canvas.” Revised R03 to use the existing canvas bindings.

- F05 · Chat, revised layout · “approved”. Implemented F03 and F04 in [S03](S03.gif) and [S04](S04.gif).

- F06 · Chat, S03 and S04 · “the close icon for the tabs should be increased”. Enlarged the [close icon](../../../../internal/smsengine/gui/editor/tiles/sheet_tabs.go) within the original target. Verified in [S05](S05.gif) and [S06](S06.gif).

- F07 · Chat, S05 and S06 · “reduce a little, the  close and keep the circle for existing changes not saved also the same size.” Matched the [tab indicators](../../../../internal/smsengine/gui/editor/tiles/sheet_tabs.go) at 12 px. Verified in [S07](S07.gif) and [S08](S08.gif).

- F08 · File review, S03–S08 · “The new implementation is very nice and the set zoom in and out is perfect.” Approved. No further changes requested.

## Approved layout

These are simulated layouts. The yellow ring marks the close target on a clean tab.

| Window | One open tile set | Multiple open tile sets |
|---|---|---|
| 1160 × 820 | [Full canvas](single-1160.png) | [Tabs](design-1160.png) |
| 848 × 620 | [Full canvas](single-848.png) | [Tabs](design-848.png) |

- R03. With the pointer over the cards, use Ctrl+wheel (Command+wheel on macOS) or the [canvas zoom keys](../../../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml) to resize cards. Keep the pointed card visible as the grid reflows. Ordinary wheel scrolls rows. Search retains text input while focused. Canvas scale stays independent. No zoom buttons or percentage appear in the browser.
- R04. One open tile set gets the full canvas. Opening a second distinct set reveals tabs for both. Closing back to one restores that space. Filtering the browser has no effect on open tabs. A repeat pick focuses the existing tab. Preserve each view’s zoom and scroll. Scroll overflowing tabs horizontally and reveal the active tab.
- Compare each sheet with the saved project for its dot. Undo back to saved clears it. Hover replaces the dot with ×. Clean tabs only show × on hover. Closing hides the view and keeps edits in the shared project.
- Keep tabs and zoom in session state. Project Save clears dots only on success. Cancelled discard keeps all tabs. Test transitions from one to two and back, duplicate picks, hidden cards, overflow, close and reopen, Undo and Redo across sheets, failed Save and discard at both sizes. Verify view changes leave the manifest and history unchanged.
