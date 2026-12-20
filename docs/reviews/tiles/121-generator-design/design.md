# Tiles → Generator · Build one tile set from many variations

[Open the interactive study](generator.html) · [M121 roadmap](../../../roadmaps/v1.19.0.md#121-generator) · [Current controls](../../../milestones/tiles-control-checklist.md#m121)

**Implemented in Tiles → Generator.** Start on an empty canvas. Pick a variation below, stamp it on the draft and generate other choices without losing anything you placed. **Create tile set** opens one rectangular sheet in Editor for pixel edits, groups and Save. [Step-by-step guide](../../../guides/generate-assets.md#generate-a-hazard-tile)

![Desktop Generator at 1160 × 820 with six rows of mixed artwork](desktop-1160.png)

![Desktop Generator at 848 × 620 with the same 8 × 6 draft and Preview collapsed](desktop-848.png)

## Try the original design study

Open [the HTML file](generator.html) locally. This prototype starts with a partly assembled example. Reload restores it.

1. Gem 3 is selected. Ctrl-click Gem 5 (Command-click on macOS). Hover over the **last** blank cell at the bottom right. The two-cell stamp should fill the gap. Click once, then undo and redo.
2. Choose **Terrain → Brick → All five tiles**. Select four variations with **Count**. Place a strip by clicking or dragging. Use **F** to reframe the draft. Try the dice and check that the bricks you placed stay the same.
3. Choose **Props → Crate**. Open **Preview → Scene** and switch **Ground** between Grass and Stone. Only the sample changes. Use the eyedropper to pick a previously placed tile even after its variations have been replaced.
4. Drag a stamp and press Escape before release. Check that the previous layout returns. Try **Create tile set** to inspect the rectangle, including any blank cells inside it.

| Comparison | 1160 × 820 | 848 × 620 |
|---|---|---|
| Before redesign | [Room](current-1160.png) | [Room](current-848.png) |
| Design study | [Canvas](study-1160.png) | [Canvas](study-848.png) |
| Brick strips | [Four variations](pieces-1160.png) | [Four variations](pieces-848.png) |
| Inspect gems over stone | [Two-tile hover](stamp-1160.png) | [Scene expanded](compare-848.png) |

## What changed

The previous Generator treated each choice as a project. [Object recipes](../../../../internal/romkit/assetgen/objects.go) append one object to five terrain tiles and fill its surround with floor ink. **Add all** used to insert each candidate as a separate set. The desktop can now combine walls, objects and pickups on a single sheet.

| Previous wording or action | Desktop control | What it does |
|---|---|---|
| Tile role | **Tile** panel | Choose **Terrain**, **Props**, **Pickups** or **Hazards** directly. These are artwork categories. They add no collision, damage or pickup logic. |
| Terrain material | **Material** and **Piece** | Choose Grass, Soil, Concrete, Brick or Stone. Pick Ground A, Ground B, Left edge, Wall, Right edge or All five tiles. |
| Asset type | **Prop**, **Pickup** or **Hazard** | Show the relevant noun and choices such as Crate, Heart or Spikes. |
| Room material | **Preview → Scene → Ground** | Try the object against different terrain. The ground stays in the sample. |
| Candidates, New batch, Random | **Variations**, **Count**, dice | Category, piece, count or a confirmed seed refreshes the strip. Dice picks a different seed. Lock protects the seed. A fixed wall or edge appears once. |
| Individual tile, Seamless texture, Preview room | **Preview → Tile**, **Repeat**, **Scene** | Inspect a tile, test its seams or view it against a sample floor. A five-piece selection shows **Strip** in place of **Tile**. |
| Generated collection | **All five tiles** for terrain and the central draft | Inspect and place all five related pieces together. Object choices contain just the object. |
| Add selected, Add all | Select thumbnails, **Select all**, then stamp | Choose the exact position. Ctrl-click toggles variations. Single tiles form a row in thumbnail order. Full terrain strips stack vertically. |
| Open in Editor | **Create tile set** | Add the outlined rectangle once and open it in Editor. The existing Save command writes the project. |

## Canvas and draft

- Start empty in the application. Use a 32 × 24 working grid. The first occupied tile makes a 1 × 1 result. The gold outline follows the smallest rectangle enclosing the placed tiles. Unoccupied cells inside it become blank tiles. A full 32 × 24 drawing works the same way. Use Editor to change bounds or define groups afterward.
- Reuse the centered Map stamp preview and snapping. Show every tile that would be replaced. Drag at the stamp's spacing and interpolate missing samples. Block a partial stamp at the edge. **Eraser** removes placements. **Pick tile** loads an existing cell without regenerating the strip.
- Preserve a copy of the actual pixels and colors at each position. Changing the seed, switching category, changing a preview or editing another occurrence never repaints existing cells. Keep pattern reuse in ROMKit.
- Treat the surround of generated objects as ink 0. In the study, background ink 0 is teal. **Scene** shows the object over sample ground. This is a deliberate change from the old baked floor. Do not import five terrain tiles with each prop or use a preview change to recolor the draft.
- Keep a single artwork palette pair for the result. Plan exact colors per tile and keep ink 0 distinct from visible black. If a combination cannot fit, identify the affected cells and keep the draft editable. Never silently approximate, alter game palettes or insert a partial set.
- The draft survives switching modes. Seed entry, selection, zoom, panel state and preview ground are session state. Changes to the draft use the existing chronological history with one step per completed gesture. Escape cancels the active input or gesture. Switching modes or losing focus cancels an unfinished drag. Warn before discarding a nonempty draft on project replacement or close.
- Disable **Create tile set** on an empty draft. On success, choose the next available **Tile set 01**, **Tile set 02**, etc. Open the new unsaved sheet and keep other unsaved artwork intact. One Undo restores the draft and removes only the new set. Redo restores that set once. The sample scene and recipe settings stay out of project files.

## Implementation and checks

The [mode manifest](../../../../internal/smsengine/gui/editor/tiles/ui/modes.yaml) uses the shared editor canvas. The [toolbar](../../../../internal/smsengine/gui/editor/tiles/ui/toolbar.yaml) and [controls](../../../../internal/smsengine/gui/editor/tiles/ui/controls.yaml) define the actions and labels. The [inspector](../../../../internal/smsengine/gui/editor/tiles/generation_inspector.go) uses the shared expansion panels. The draft and room brushes use the same [centering calculation](../../../../internal/edit/grid.go).

```mermaid
flowchart LR
  A[Tile and Variations] --> B[ROMKit assetgen]
  B --> C[Variation cards]
  B --> D[Preview and Ground]
  C --> E[Tiles stamp gesture]
  E --> F[Draft]
  E --> H[Workspace Tiles history]
  F --> G[Create tile set]
  G --> J[ROMKit exact palette plan]
  J --> K[Project artwork palettes and stored sheet]
  K --> L[Editor]
  L --> H
  L --> M[Workspace Save]
```

[ROMKit tests](../../../../internal/romkit/assetgen/sheet_test.go) cover every recipe, separate ground, independent cells, full size, gaps, black and ink 0, and atomic failure. [Gesture and inspector tests](../../../../internal/smsengine/gui/editor/tiles/generation_test.go) cover seed entry, selection, locking, placement and cancellation. [Workspace checks](../../../../internal/smsengine/gui/editor/generator_test.go) exercise shared history, hidden drafts, discard prompts, Save and reopen. [Reuse checks](../../../../internal/smsengine/gui/editor/tiles/redesign_test.go) exercise the Map stamp and a temporary library round trip.

The desktop captures above come from the editor running on Xvfb with scripted input on a disposable copy of `gotiles`. Both sizes assembled the same 48 cells, then created, undid, redid and saved **Tile set 01**. The HTML study and its screenshots are browser simulations. The [M121 control reviews](../../../milestones/tiles-control-checklist.md#m121) remain separate.
