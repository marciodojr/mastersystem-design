# Floating label inventory

[Review and scenarios](review.md) · 120 pointer positions at standard size and 117 at compact size.

A temporary Go test overlay opened gotiles at each size, dispatched cursor input, drew the workspace and recorded the text selected by DrawHint before fitting it to the window. Each sample checked that Tiles history state matched the initial snapshot, Undo stayed unavailable and the workspace stayed clean. Dialog modes were set directly. The default Import fixture scrolled each inspector target into view separately, so coordinates repeat. The recordings cover actual transitions.

Coordinates are window pixels. Toolbar numbers run left to right. A dash means the button was absent from that row. Compact overflow is sampled in S04. Blank space, modal backgrounds and the inactive scene area in Set only mode should have no label. The artwork grid, alternate layouts and other workspace interiors are outside this inventory.

| Target | 1160 × 820 | 848 × 620 |
|---|---|---|
| Action/0 | 1030,35 · `Save project changes  [Ctrl+S] · Unavailable` | 718,35 · `Save project changes  [Ctrl+S] · Unavailable` |
| Action/1 | 1110,35 · `Choose a project folder to open` | 798,35 · `Choose a project folder to open` |
| Blank | 105,141 · No label | 105,141 · No label |
| Dialog/Close artwork/Cancel | 444,470 · `Keep editing without discarding changes (Esc)` | 288,370 · `Keep editing without discarding changes (Esc)` |
| Dialog/Close artwork/Confirm | 715,470 · `Close the editor and discard unsaved changes (Enter)` | 559,370 · `Close the editor and discard unsaved changes (Enter)` |
| Dialog/Close artwork/background | 50,30 · No label | 50,30 · No label |
| Dialog/Close both/Cancel | 444,470 · `Keep editing without discarding changes (Esc)` | 288,370 · `Keep editing without discarding changes (Esc)` |
| Dialog/Close both/Confirm | 715,470 · `Close the editor and discard unsaved changes (Enter)` | 559,370 · `Close the editor and discard unsaved changes (Enter)` |
| Dialog/Close both/background | 50,30 · No label | 50,30 · No label |
| Dialog/Close project/Cancel | 444,470 · `Return to the current project and keep unsaved edits (Esc)` | 288,370 · `Return to the current project and keep unsaved edits (Esc)` |
| Dialog/Close project/Confirm | 715,470 · `Close the editor and discard unsaved changes (Enter)` | 559,370 · `Close the editor and discard unsaved changes (Enter)` |
| Dialog/Close project/background | 50,30 · No label | 50,30 · No label |
| Dialog/Discard import/Cancel | 444,470 · `Keep editing without discarding changes (Esc)` | 288,370 · `Keep editing without discarding changes (Esc)` |
| Dialog/Discard import/Confirm | 715,470 · `Discard the artwork draft and keep project edits (Enter)` | 559,370 · `Discard the artwork draft and keep project edits (Enter)` |
| Dialog/Discard import/background | 50,30 · No label | 50,30 · No label |
| Dialog/Field | 580,393 · `Edit field · Project folder` | 424,293 · `Edit field · Project folder` |
| Dialog/Folder/Cancel | 444,470 · `Return to the current project and keep unsaved edits (Esc)` | 288,370 · `Return to the current project and keep unsaved edits (Esc)` |
| Dialog/Folder/Confirm | 715,470 · `Open the project in this folder (Enter)` | 559,370 · `Open the project in this folder (Enter)` |
| Dialog/Folder/background | 50,30 · No label | 50,30 · No label |
| Dialog/Replace picked project/Cancel | 444,470 · `Return to the current project and keep unsaved edits (Esc)` | 288,370 · `Return to the current project and keep unsaved edits (Esc)` |
| Dialog/Replace picked project/Confirm | 715,470 · `Open the selected project without saving current edits (Enter)` | 559,370 · `Open the selected project without saving current edits (Enter)` |
| Dialog/Replace picked project/background | 50,30 · No label | 50,30 · No label |
| Import/apply | 1078,750 · `Add the reviewed tile set to the project` | 781,550 · `Add the reviewed tile set to the project` |
| Import/background | 954,337 · `Use ink 01 for transparent pixels and tile padding` | 685,181 · `Use ink 01 for transparent pixels and tile padding` |
| Import/base | 954,419 · `Place the imported tiles on the base layer` | 684,219 · `Place the imported tiles on the base layer` |
| Import/cancel | 957,750 · `Close the import without applying changes` | 689,550 · `Close the import without applying changes` |
| Import/colors | 954,188 · `Collapse Palette` | 685,180 · `Collapse Palette` |
| Import/columns | 865,181 · `Set the output width in tiles` | 618,181 · `Set the output width in tiles` |
| Import/columnsSlider | 865,181 · `Set the output width in tiles` | 618,181 · `Set the output width in tiles` |
| Import/crop | 640,105 · `Crop` | 484,105 · `Crop` |
| Import/destination | 954,378 · `Collapse Destination` | 685,180 · `Collapse Destination` |
| Import/erase | 440,105 · `Erase` | 284,105 · `Erase` |
| Import/exact | 954,179 · `Sample whole source pixels instead of averaging colors` | 685,179 · `Sample whole source pixels instead of averaging colors` |
| Import/fillSelection | 600,105 · `Fill selection with backdrop · Unavailable` | 444,105 · `Fill selection with backdrop · Unavailable` |
| Import/fit | 840,105 · `Fit` | 684,105 · `Fit` |
| Import/indexed | 242,173 · `Show the converted pixels in the selected palette` | 242,173 · `Show the converted pixels in the selected palette` |
| Import/info | 954,172 · `Expand Import info` | 685,172 · `Expand Import info` |
| Import/ink0 | 799,265 · `Select ink 00 for painting` | 567,181 · `Select ink 00 for painting` |
| Import/ink1 | 843,265 · `Select ink 01 for painting` | 601,181 · `Select ink 01 for painting` |
| Import/ink10 | 887,301 · `Select ink 10 for painting` | 634,181 · `Select ink 10 for painting` |
| Import/ink11 | 931,301 · `Select ink 11 for painting` | 668,181 · `Select ink 11 for painting` |
| Import/ink12 | 976,301 · `Select ink 12 for painting` | 701,181 · `Select ink 12 for painting` |
| Import/ink13 | 1020,301 · `Select ink 13 for painting` | 735,181 · `Select ink 13 for painting` |
| Import/ink14 | 1064,301 · `Select ink 14 for painting` | 768,181 · `Select ink 14 for painting` |
| Import/ink15 | 1108,301 · `Select ink 15 for painting` | 802,181 · `Select ink 15 for painting` |
| Import/ink2 | 887,265 · `Select ink 02 for painting` | 634,181 · `Select ink 02 for painting` |
| Import/ink3 | 931,265 · `Select ink 03 for painting` | 668,181 · `Select ink 03 for painting` |
| Import/ink4 | 976,265 · `Select ink 04 for painting` | 701,181 · `Select ink 04 for painting` |
| Import/ink5 | 1020,265 · `Select ink 05 for painting` | 735,181 · `Select ink 05 for painting` |
| Import/ink6 | 1064,265 · `Select ink 06 for painting` | 768,181 · `Select ink 06 for painting` |
| Import/ink7 | 1108,265 · `Select ink 07 for painting` | 802,181 · `Select ink 07 for painting` |
| Import/ink8 | 799,301 · `Select ink 08 for painting` | 567,181 · `Select ink 08 for painting` |
| Import/ink9 | 843,301 · `Select ink 09 for painting` | 601,181 · `Select ink 09 for painting` |
| Import/larger | 880,105 · `Zoom in` | 724,105 · `Zoom in` |
| Import/lines | 720,105 · `Grid` | 564,105 · `Grid` |
| Import/name | 954,181 · `Name the imported tile set` | 685,181 · `Name the imported tile set` |
| Import/native | 865,179 · `Keep the source resolution and pad partial tiles` | 685,179 · `Keep the source resolution and pad partial tiles` |
| Import/none | 836,419 · `Save the tile set without placing it on the map` | 595,219 · `Save the tile set without placing it on the map` |
| Import/optimize | 954,179 · `Share tile patterns across flipped and rotated copies` | 685,179 · `Share tile patterns across flipped and rotated copies` |
| Import/original | 162,173 · `Show the cropped source without palette conversion` | 162,173 · `Show the cropped source without palette conversion` |
| Import/origins | 760,105 · `Show transparency and padding` | 604,105 · `Show transparency and padding` |
| Import/palette0 | 865,229 · `Convert the artwork using Palette 0` | 618,181 · `Convert the artwork using Palette 0` |
| Import/palette1 | 1042,229 · `Convert the artwork using Palette 1` | 752,181 · `Convert the artwork using Palette 1` |
| Import/pencil | 360,105 · `Pencil` | 204,105 · `Pencil` |
| Import/pick | 400,105 · `Pick` | 244,105 · `Pick` |
| Import/preview | 837,750 · `Regenerate the preview with the current settings` | 597,550 · `Regenerate the preview with the current settings` |
| Import/ratio | 1042,179 · `Link the width and height when resizing` | 685,179 · `Link the width and height when resizing` |
| Import/redo | 320,105 · `Redo draft edit  [Ctrl+Shift+Z or Ctrl+Y] · Unavailable` | 164,105 · `Redo draft edit  [Ctrl+Shift+Z or Ctrl+Y] · Unavailable` |
| Import/reset | 480,105 · `Reset edits · Unavailable` | 324,105 · `Reset edits · Unavailable` |
| Import/rows | 1042,181 · `Set the output height in tiles` | 752,181 · `Set the output height in tiles` |
| Import/rowsSlider | 1042,181 · `Set the output height in tiles` | 752,181 · `Set the output height in tiles` |
| Import/scene | 954,616 · No label | 685,416 · No label |
| Import/scenery | 1072,419 · `Place the imported tiles on the scenery layer` | 774,219 · `Place the imported tiles on the scenery layer` |
| Import/selectPixels | 520,105 · `Drag to select pixels  [M]` | 364,105 · `Drag to select pixels  [M]` |
| Import/selectTiles | 560,105 · `Drag to select whole tiles  [Shift+M]` | 404,105 · `Drag to select whole tiles  [Shift+M]` |
| Import/settings | 954,180 · `Collapse Tile set` | 685,180 · `Collapse Tile set` |
| Import/smaller | 800,105 · `Zoom out` | 644,105 · `Zoom out` |
| Import/uncrop | 680,105 · `Uncrop · Unavailable` | 524,105 · `Uncrop · Unavailable` |
| Import/undo | 280,105 · `Undo draft edit  [Ctrl+Z] · Unavailable` | 124,105 · `Undo draft edit  [Ctrl+Z] · Unavailable` |
| Import/x | 865,475 · `Set the starting map column · Unavailable` | 618,275 · `Set the starting map column · Unavailable` |
| Import/y | 1042,475 · `Set the starting map row · Unavailable` | 752,275 · `Set the starting map row · Unavailable` |
| Rail/Editor | 50,178 · `Edit tile pixels and sheets` | 50,178 · `Edit tile pixels and sheets` |
| Rail/Generator | 50,234 · `Generate and compare tile variations` | 50,234 · `Generate and compare tile variations` |
| Rail/Import | 50,346 · `Choose an image to convert to tiles` | 50,346 · `Choose an image to convert to tiles` |
| Rail/Library | 50,290 · `Browse and publish tile sets` | 50,290 · `Browse and publish tile sets` |
| Sheet/grip | 580,673 · `Drag to resize` | 424,473 · `Drag to resize` |
| Sheet/menu | 1090,693 · `Create, rename or manage the active tile set` | 778,493 · `Create, rename or manage the active tile set` |
| Sheet/preview | 120,744 · `Open Default Tile Set · 1 × 1 tiles` | 120,544 · `Open Default Tile Set · 1 × 1 tiles` |
| Sheet/search | 200,693 · `Filter project tile sets by name` | 200,493 · `Filter project tile sets by name` |
| Tab/Emulator | 530,32 · `Build and run the project ROM` | 530,32 · `Build and run the project ROM` |
| Tab/Entities | 290,32 · `Edit entity definitions and properties` | 290,32 · `Edit entity definitions and properties` |
| Tab/Log | 610,32 · `Review project events and errors` | 610,32 · `Review project events and errors` |
| Tab/Map | 450,32 · `Edit rooms, layers and entity placement` | 450,32 · `Edit rooms, layers and entity placement` |
| Tab/Palettes | 130,32 · `Edit project colors and browse palettes` | 130,32 · `Edit project colors and browse palettes` |
| Tab/Sound | 370,32 · `Edit and audition sound effects` | 370,32 · `Edit and audition sound effects` |
| Tab/Sprites | 210,32 · `Assemble sprites and edit animations` | 210,32 · `Assemble sprites and edit animations` |
| Tab/Tiles | 50,32 · `Edit tile sets and import artwork` | 50,32 · `Edit tile sets and import artwork` |
| Toolbar/01 | 130,105 · `Nothing to undo  [Ctrl+Z] · Unavailable` | 34,105 · `Nothing to undo  [Ctrl+Z] · Unavailable` |
| Toolbar/02 | 170,105 · `Nothing to redo  [Ctrl+Shift+Z or Ctrl+Y] · Unavailable` | 74,105 · `Nothing to redo  [Ctrl+Shift+Z or Ctrl+Y] · Unavailable` |
| Toolbar/03 | 210,105 · `Pencil  [B]` | 114,105 · `Pencil  [B]` |
| Toolbar/04 | 250,105 · `Eraser  [E]` | 154,105 · `Eraser  [E]` |
| Toolbar/05 | 290,105 · `Pick color  [I]` | 194,105 · `Pick color  [I]` |
| Toolbar/06 | 330,105 · `Flood fill  [G]` | 234,105 · `Flood fill  [G]` |
| Toolbar/07 | 370,105 · `Line  [L]` | 274,105 · `Line  [L]` |
| Toolbar/08 | 410,105 · `Rectangle  [R]` | 314,105 · `Rectangle  [R]` |
| Toolbar/09 | 450,105 · `Filled rectangle  [U]` | 354,105 · `Filled rectangle  [U]` |
| Toolbar/10 | 490,105 · `Drag to select pixels  [M]` | 394,105 · `Drag to select pixels  [M]` |
| Toolbar/11 | 530,105 · `Drag to select whole tiles  [Shift+M]` | 434,105 · `Drag to select whole tiles  [Shift+M]` |
| Toolbar/12 | 580,105 · `Flip horizontally` | 484,105 · `Flip horizontally` |
| Toolbar/13 | 620,105 · `Flip vertically` | 524,105 · `Flip vertically` |
| Toolbar/14 | 660,105 · `Rotate left` | 564,105 · `Rotate left` |
| Toolbar/15 | 700,105 · `Rotate right` | 604,105 · `Rotate right` |
| Toolbar/16 | 740,105 · `Shift pixels right with wrap` | 644,105 · `Shift pixels right with wrap` |
| Toolbar/17 | 780,105 · `Clear pixels  [Delete]` | 684,105 · `Clear pixels  [Delete]` |
| Toolbar/18 | 830,105 · `Zoom out  [Minus or NumpadSubtract]` | 734,105 · `Zoom out  [Minus or NumpadSubtract]` |
| Toolbar/19 | 870,105 · `Fit canvas  [F]` | 774,105 · `Fit canvas  [F]` |
| Toolbar/20 | 910,105 · `Zoom in  [Equal or Shift+Equal or NumpadAdd]` | — |
| Toolbar/21 | 950,105 · `Pixel grid` | — |
| Toolbar/22 | 990,105 · `Tile boundaries` | — |
| Toolbar/23 | 1030,105 · `Swap colors  [X]` | — |
| Toolbar/More | — | 814,105 · `More actions` |
