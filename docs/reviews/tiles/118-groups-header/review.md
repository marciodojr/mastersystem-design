# M118 · Groups header

[Checklist](../../../milestones/tiles-control-checklist.md#m118) · [Lifecycle](../../../milestones/114-tiles-review.md#lifecycle-procedure)

**Review status** Follow-up verified

## Process

Select a mirrored tile, inspect the grouping controls and return to drawing without losing the selection. Save an edit confined to that selection.

## Starting point

Linux Xvfb with X11 EGL at b6900443 with local M117 changes. Reuse the [three-gem fixture](../116-editor-select-tiles/review.md) with a horizontally mirrored middle occurrence, one shared pattern, no groups, no selection and clean Pencil state. Use disposable gotiles A and nested gopickuproom B with private settings and library.

## Control

Tiles → Editor → Groups header. Click the marker or the label. No default shortcut.

## Expected behavior

Opening and closing Groups should preserve the selected middle tile, drawing and history. Only a horizontal flip should commit a change, reversing that tile’s displayed rows left to right. Keep both neighbors, the shared pattern, groups, palettes and map unchanged. Save should isolate the middle occurrence.

## Validation method

S01 at 1160 × 820 and S02 at 848 × 620 use the marker and label. Toggle with a selection, flip, undo, toggle again and redo. Save, undo and branch with a vertical flip. Try Redo, cancel discard, confirm and reopen. S01 denies writes before retry and closes A. S02 opens B. Compare displayed pixels, saved manifests and B. GIFs use discrete X11 frames at 800 ms with pointer rings.

| Check | Result | Evidence or gap |
|---|---|---|
| Use and usability | Pass | Both sizes kept the selected middle tile when expanding, collapsing and reopening. The inspector scrolled to expose the preview and actions. S03–S06 verify the corrected caption. |
| Undo | Pass | One Undo restored the original middle tile and its preview. |
| Redo | Pass | Collapsing and reopening preserved Redo. A new vertical flip after Undo replaced the old branch. |
| Save | Pass | Both files matched the expected isolated horizontal flip. S01 includes permission failure and retry. |
| Discard changes | Pass | Escape retained the vertical flip. Confirming discard restored the saved horizontal flip on reopen. |
| Runtime calls | Pass | The temporary input test and recordings agree with the header and preview paths below. |
| Package imports | Pass | Direct imports verified with go list. |

### Interaction checks

| Check | Observation |
|---|---|
| Immediate feedback | Opening brought the header to the top and showed the selection preview. Closing returned it below Selection. |
| Repeated work | Six consecutive toggle cycles kept the revision unchanged. The browser uses the current revision to refresh pictures after edits. |
| Undo unit | Toggling between Undo and Redo did not add a project edit. |
| Repeated activation | A press, held input and release toggled exactly once. The marker and label both responded. |
| Cancellation and focus | The header opened no dialog. Undo and Redo reached the drawing. Escape cancelled discard without losing the edited selection. |

## Scenarios

### S01 — Toggle around a local edit at 1160 × 820

**Steps** Fold Painting, zoom five steps and select the middle tile. Hover and open Groups using the marker. Collapse and reopen using the label. Flip horizontally, undo, collapse and reopen, then redo. Deny writes to A, try Save, restore access and retry with Ctrl+S. Undo the saved flip, flip vertically and try Redo. Cancel Close, then close with discard and reopen A.

![Wide header, selected preview, history, failed Save, retry and discard on Close](S01.gif)

**Result** Pass. The preview in frames 8 and 14 matched. Frames 15, 16 and 23 show it following the edit, Undo and Redo. Save retry isolated the middle tile. The alternative branch disappeared after discard.

### S02 — Toggle around a local edit at 848 × 620

**Steps** Repeat S01 starting with the label. Use the marker for the next two toggles. Save normally. After the new vertical flip, open B, cancel discard, repeat and confirm. Reopen A.

![Compact header, selected preview, history, Save and project replacement](S02.gif)

**Result** Pass. The preview and Create group button remained visible above the clipped grid. The saved middle cell retained its horizontal transform and received a private pattern. No group was created. B stayed byte-identical to the example.

### S03 — Check Tiles captions at 1160 × 820

**Steps** Select the mirrored middle tile, open Groups, collapse and reopen it, then press Ctrl+A.

![Wide Tiles preview after reopening and selecting the full sheet](S03.gif)

**Result** Pass. The selection retained “1 × 1 tile” after reopening. The whole sheet showed “3 × 1 tiles”. The file was unchanged.

### S04 — Check Tiles captions at 848 × 620

**Steps** Repeat S03 in the compact inspector and check the preview after automatic scrolling.

![Compact Tiles preview with one and three tiles](S04.gif)

**Result** Pass. Both captions fit and the same tile remained selected through the toggle. The file was unchanged.

### S05 — Check Map captions at 1160 × 820

**Steps** In a disposable gopickuproom copy, define Single and Pair at (3,1) with sizes 1 × 1 and 2 × 1. Open Map and choose their thumbnails in sequence.

![Wide Map brush preview for Single and Pair](S05.gif)

**Result** Pass. The brush showed “1 × 1 tile” and “2 × 1 tiles” respectively. No placement was made and the file stayed unchanged.

### S06 — Check Map captions at 848 × 620

**Steps** Repeat S05 at compact width. Check the dimension line beneath the tile set name.

![Compact Map brush preview for Single and Pair](S06.gif)

**Result** Pass. Both captions were fully visible and the file stayed unchanged.

## Code and packages

The [inspector configuration](../../../../internal/smsengine/gui/editor/tiles/ui/inspector.yaml) starts Groups collapsed. The [inspector](../../../../internal/smsengine/gui/editor/tiles/inspector.go) adds the section when a sheet is available. It uses shared [expansion geometry](../../../../internal/frontend/ui/expansion.go) for drawing and hit testing. A header click returns before [group actions](../../../../internal/smsengine/gui/editor/tiles/groups.go). The [browser](../../../../internal/smsengine/gui/editor/tiles/group_browser.go) sends the selected region to the [shared preview](../../../../internal/smsengine/gui/editor/groupgrid/controls.go).

The following source trace distinguishes the header interaction from the later drawing edit.

```mermaid
sequenceDiagram
    participant A as Artist
    participant I as Tiles inspector
    participant B as Group browser
    participant G as Shared group grid
    participant S as Sheet
    A->>I: Press visible Groups header
    I->>I: Toggle collapsed state and clamp scroll
    alt Opening
        I->>I: Bring panel into view
        I->>B: Draw panel using current selection
        B->>G: Render selection preview and thumbnails
    else Closing
        B->>B: Blur search and stop grid drag on next input
    end
    Note over I,S: Header changes no project data
    A->>S: Flip selected tile horizontally
    S->>S: Commit changed pixels
    B->>G: Refresh preview for new revision
```

Relevant direct imports verified with go list follow.

```mermaid
flowchart LR
    E[gui/editor] --> T[editor/tiles]
    E --> H[smsengine/history]
    T --> H
    T --> U[frontend/ui]
    T --> G[editor/groupgrid]
    G --> U
    G --> P[frontend/tilepreview]
    T --> A[romkit/tile]
    G --> A
```

### Supporting checks

A temporary TestGroupsHeaderReview sent six press, hold and release cycles at each width. The selected rectangle, history snapshot, dirty state and edit revision stayed unchanged. The header moved from window y=276 to y=174 on expansion and returned on collapse. TestGroupBrowserControls and TestInspectorHeaderTogglesOncePerPress passed. The permanent header test now includes Groups alongside the four other headers. TestPreviewDimensions checks a single tile, a larger region and rotated mixed-palette dimensions. The full Tiles, Map, groupgrid and integrated editor tests passed.

## Suggestions

| ID | Area | Suggestion | Owner | Status | Evidence or decision |
|---|---|---|---|---|---|
| R01 | Code | Add Groups to the permanent header tests. Keep a selected tile, recalculate the header after auto-scroll and check that each press toggles only once. | gui/editor/tiles | Implemented | [TestInspectorHeaderTogglesOncePerPress](../../../../internal/smsengine/gui/editor/tiles/inspector_test.go) passed six presses at both widths, checking the selected tile, visible controls and unchanged history. |
| R02 | Workflow | Show “1 × 1 tile” for a single tile in the shared preview. Keep “tiles” for larger regions. | gui/editor/groupgrid | Implemented | The [shared caption](../../../../internal/smsengine/gui/editor/groupgrid/controls.go) and [regression](../../../../internal/smsengine/gui/editor/groupgrid/grid_test.go) passed. See [S03](S03.gif), [S04](S04.gif), [S05](S05.gif) and [S06](S06.gif). |

## File review

S03 and S04 show the retained selection. S05 and S06 show the matching Map captions.

**Reviewer notes**

**Feedback log**

F01 · Chat · R01 and R02 · “apply the suggestions” · Added Groups to the permanent header regression and corrected the shared single-tile caption.
