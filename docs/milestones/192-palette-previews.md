# 192. Preview tiles and sprites in Palettes

[Roadmap](../roadmaps/v1.30.0.md#192-preview-tiles-and-sprites-in-palettes) · [Palette editor](64-palette-editor.md) · [Assembled sheets](106-sheet-editing.md) · [User guide](../guides/use-asset-library.md#edit-and-share-palettes)

## What changed

The [Preview panel](../../internal/smsengine/gui/editor/palettes/preview.go) opens with an indexed gem in **Tile** and a hatchling in **Sprite**. The [drawings](../../internal/smsengine/gui/editor/palettes/preview_art.go) live in the inspector. A new project still has its blank tile and no saved sprites. When there is no room to show in a game slot comparison, the gem appears on both sides.

Each mode remembers its project selection by ID. Changing palette cards or editing an ink recolors the same picture. Switching workspaces releases the cached image so the next visit shows current artwork. Removing the selected asset restores the sample. The workspace continues to own palette edits, history and saving.

The [sheet renderer](../../internal/frontend/tilepreview/preview.go) is shared with the Tiles browser. Palettes uses the selected colors in both banks of the preview. Clicking a sheet cell shows that occurrence with its saved orientation. The arrows step between cells until a click returns to the whole sheet. The sprite preview draws every part relative to the same origin and lets a checkerboard show through ink 0.

## Desktop checks

Used disposable projects under Linux Xvfb with X11 EGL at 1160 × 820 and 848 × 620.

1. In a new project, switch between Fern and Ember with the gem and hatchling. Both drawings changed colors. Returning to Fern restored the original gem pixel for pixel.
2. In [Escape the Red Suns](../../romkit/examples/redsuns/complete-game/), choose **World**, then **Crew**. Compare **Sample ground** and **Sample suit**. Click a cell, advance from tile 13 to 14 and click again. The complete Crew sheet returned.
3. Choose **Stride A** and **Stride B** in Sprite and compare both palettes. Returning to Tile restored Crew. Reselect both built-in samples. The project manifests stayed byte-for-byte identical.
4. Change ink 0 to red on Crew. It recolored the sheet and remained transparent on Stride B. After browsing, the edited sheet matched the first edited frame pixel for pixel. One Undo restored the original sheet at both sizes.

The [workspace test](../../internal/smsengine/gui/editor/palettes_test.go) also browses with a pending color edit, checks that one Undo restores the saved state, then browses again and checks Redo. The [preview tests](../../internal/smsengine/gui/editor/palettes/preview_test.go) cover transformed and stored patterns, padding, sprite offsets, deletion, list scrolling and cancellation.

The [large reference](../images/frontend/palettes-1160.png) now shows the gem and a named selector between the arrows. In the [small reference](../images/frontend/palettes-848.png), Preview comes first so the picture and selector fit without scrolling. The [assignment comparison](../images/frontend/assign-palette-1160.png) shows inks 0–7 above 8–F. When [both slots change](../images/frontend/assign-pair-848.png), each column stacks slot 0 above slot 1 and shows the room below. [Publish](../images/frontend/tiles-publish-848.png) keeps both grids below the selected tile. The full 16-ink grids in Palettes, Tiles, Sprites and Animations use the swatch size and spacing of Import at the same window width. The large [Indexed](../images/frontend/import-1160.png) and [Original](../images/frontend/original-1160.png) views now use the same hexadecimal ink labels. The [workspace probe](../../.agents/skills/verify-frontend/SKILL.md#tiles-and-import-references) matched the reviewed frames, Tiles and Import at both sizes. Mesa reported unavailable DRI3 acceleration. These checks used a virtual display.

## Repeat the checks

Run from the repository root. The [desktop verification instructions](../../.agents/skills/verify-frontend/SKILL.md#desktop) explain when to set `EGL_PLATFORM=x11`.

```sh
go run ./internal/uigen -all -check
python3 .agents/skills/verify-frontend/scripts/deps.py
CGO_ENABLED=0 go test -count=1 ./internal/uigen ./internal/smsengine/history ./internal/smsengine/gui/editor/project ./docs/guides
xvfb-run -a go test -count=1 ./internal/smsengine/gui/editor/... -run 'Palette|Preview|SheetBrowser'
xvfb-run -a -s '-screen 0 1280x960x24' go test -count=1 ./internal/frontend/ui ./internal/frontend/tilepreview ./internal/romkit ./internal/smsengine/...
xvfb-run -a -s '-screen 0 1280x960x24' python3 .agents/skills/verify-frontend/scripts/workspace.py
```

Generation, dependency checks, focused and broader tests, and the visual probe passed locally. The [course website checks](../../CONTRIBUTING.md#preview-the-course-website) verified the revised Red Suns instructions and the 60-page preview.
