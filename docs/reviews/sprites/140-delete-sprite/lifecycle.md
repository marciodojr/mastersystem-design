# M140 · Sprite library workflow

[Roadmap](../../../roadmaps/v1.22.0.md#140-sprite-library) · [Ten controls](../../../milestones/sprites-control-checklist.md#m140) · [M139 recovery](../139-inventory/recovery.md)

**Result** All ten controls passed scripted checks at 848 × 620 and 1160 × 820. A new pose and a renamed copy survived saving and reopening with independent coordinates. Removing the unused copy preserved the source and all animation and entity references.

## Reproduce the library

Use the [desktop setup](../139-sprites-tab/review.md#fixtures-and-checks) with an isolated HOME and library. Start the GUI with `smsengine project open --library-dir <library> <A>` under Linux Xvfb. Copy [Pickup Room](../../../../romkit/examples/gopickuproom/smsengine.json) to A and a nested project B named Second Room. Open a separate empty directory for Blank. Add the [14 similar names](../140-find-sprite/review.md#fixtures-and-checks) to A only. The result has 20 cards. The odd additions use Blue gem and the even ones use Gold coin. Leave the two 8-tick frames in coin-spin untouched.

The [capture helper](../../../../.agents/skills/validate-tiles-control/scripts/capture.py) records paced application states with the pointer marked. The recordings show the starting and ending states of gestures. File comparisons, window size changes, process exits and history assertions were checked separately.

## What changed

| Route | Verification |
|---|---|
| [Find sprite](../140-find-sprite/review.md) | Distinguish a failed search from an empty project. Move the pointer over the overview while typing. Clear a blank query and recover the active card. The interrupted wide Redo attempt is retained alongside its isolated rerun. |
| [Resize](../140-sprite-browser-resize/review.md) and [scrollbar](../140-sprite-browser-scrollbar/review.md) | With pickup 14 selected, reveal another row and try both height limits. Change the window size and return. Travel between the first and last rows, switch tabs and check the selected card. |
| [Cards](../140-sprite-card/review.md) and [wheel](../140-sprite-browser-wheel/review.md) | At four and six columns, use hover and geometry to tell 13 from 14. Change pose with a part selected and wheel past both ends. Verify position and zoom independently of the card range. |
| [Create](../140-create-sprite/review.md) | Blank saves one transparent tile 0. In A an unselected group cannot create. Choose tile 1, create, undo, redo and add a second part eight pixels to the right. |
| [Copy](../140-copy-sprite/review.md) and [Rename](../140-rename-sprite/review.md) | Find new, copy the result and find copy. Confirm moon, then undo and redo. Move the second part to X = 16 and translate the whole duplicate left by eight. Undo and redo the translation. |
| [Name field](../140-sprite-name-field/review.md) | On Gold coin, copy the selected name, replace it, paste and cancel after changing window focus. Retry a blank submission with a long name. Undo and redo. The 96-character boundary, embedded line break, unchanged confirmation and ID checks also run in Go. |
| [Delete](review.md) | Try both dependencies. Remove moon, restore and remove it again. Undo, copy instead, attempt Redo, undo the new copy and delete moon. Verify that rapid activation removes only one entry and a sparse filter retains a visible survivor. |

## Saved values and recovery

The [browser test](../../../../internal/smsengine/gui/editor/sprite_library_test.go) interleaves two copies with grip, wheel, thumb and card input. Two undos remove both copies in order. Redo reveals the first and a deletion starts a new branch. [Find sprite S12](../140-find-sprite/review.md#s12--move-save-and-quit-at-848--620) and [S16](../140-find-sprite/review.md#s16--move-save-and-replace-at-1160--820) cover a part move through focused search and recovery. The navigation captures left both manifests byte-identical.

In the creation run, deny writes to A before Ctrl+S. The permission failure keeps the edits dirty and both files unchanged. Restore writes and save again. Compare the decoded library with the starting fixture, treating omitted coordinates as zero. The serializer writes explicit zero offsets on hitboxes. At both sizes the 22 saved poses included these values.

| ID | Caption | Tile and offsets | Reference check |
|---|---|---|---|
| sprite-1 | New sprite | 1 at (0, 0) and (8, 0) | Independent source |
| sprite-2 | moon | 1 at (−8, 0) and (8, 0) | Unused copy |
| gold-coin | ancient cavern treasure coin | 1 at (0, 0) | coin-spin still uses gold-coin and coin-edge for eight ticks each |
| player-marker | Player marker | Original parts | default-player still uses player-marker |

All 20 pre-existing IDs, origins and part lists matched. Only the coin caption changed among them. Animation and entity data matched the fixture. The [compact](S13.gif) and [wide](S14.gif) footer retests show the complete dependency IDs after the warning was shortened.

Use fresh copies of that saved state for [replacement](S07.gif) and [close](S09.gif). Cancel each prompt, then repeat and discard. Cancel preserves the unsaved removal. Discard leaves A and B byte-identical and reopening A finds moon. The first compact capture stopped during restart, so the complete replacement and close routes were repeated from the saved file. Finally [save the removal](S11.gif) and restart. Both resulting libraries contain exactly the preceding saved data minus sprite-2.

## Verification

The full suite passed across 42 packages with tests. The headless CLI built Pickup Room with no frontend packages in its dependency list. The dependency audit, generated UI check, vet and builds passed. The ten reports include 54 recordings and 20 rendered Mermaid diagrams. The paths describe the inspected code and observed outcomes.

```sh
go run ./internal/uigen -all -check
python3 -B .agents/skills/verify-frontend/scripts/deps.py
go vet ./...
go build ./...
env EGL_PLATFORM=x11 xvfb-run -a go test -count=5 ./internal/smsengine/gui/editor -run 'Test(Sprite(Filtered|Name|Browser|Library)|FindSprite|ActorSearch)'
env EGL_PLATFORM=x11 xvfb-run -a -s '-screen 0 1280x960x24' go test -count=1 ./...
env -u DISPLAY -u WAYLAND_DISPLAY CGO_ENABLED=0 go test -count=1 ./internal/frontend/interaction ./internal/smsengine/gui/editor/project ./internal/uigen ./internal/smsengine/cli ./cmd/smsengine-cli
for f in docs/reviews/sprites/140-*/review.md; do
  python3 -B .agents/skills/validate-tiles-control/scripts/review.py check "$f" --ready
done
```

The checks used scripted desktop input and isolated projects. No unaided artist session, native Wayland, macOS, Windows or physical SMS trial was conducted. M141 covers the source pickers and preview colors. M144 owns the animation library.
