# M142 · Canvas navigation and recovery

[Roadmap](../../../roadmaps/v1.22.0.md#142-canvas-navigation) · [Eleven control reviews](../../../milestones/sprites-control-checklist.md#m142) · [Workspace tests](../../../../internal/smsengine/gui/editor/actor_navigation_test.go)

An artist can inspect a distant part, resize the window and return to the cross without changing the pose. Two defects surfaced during scripted review. Both have regression tests.

| Problem on `796091f3` | Change and evidence |
|---|---|
| At 8×, a pointer one screen pixel left and nine above the cross targets source pixel (−1, −2). Zooming to 7× produced screen offset (0, −7), which targets (0, −1). | [Pointer zoom](../142-pointer-zoom/review.md) now rounds signed positions down. `TestActorPointerZoom` checks the interval occupied by the original pixel at every scale in Sprites and Animations, including repeated input at 1× and 8×. A fitting axis stays centered. |
| The overview ignored presses on its border but let a tile drag finish there. The player gained an eighth part. | [Original drop and retest](../142-overview/review.md#s03--original-release-at-848--620) show the extra tile and the corrected result. Navigation, previews, the offset readout and releases use the same protected rectangle. `TestSpriteOverviewExcludesEdits` checks a clean history, all four corner footprints and the next valid placement. |

## Desktop comparison

Start with a private copy of the Go Pickup Room example, its own library and no pending edits. Add six references to tile 188 to player-marker before launching. Use all four combinations of −128 and 120 for X and Y, plus (0, −72) and (−80, 0). Keep tile 3 at the origin. The seven parts make the limits visible. The timeline begins with Gold coin and Coin edge at eight ticks each.

Paced recordings use the real `smsengine project open --library-dir` window under Linux Xvfb with X11 EGL. The ring marks the measured pointer. Each standard pair covers 1160 × 820 and 848 × 620. Some fast presses and wheel bursts did not show every intermediate state. The files preserve these attempts and the slower repeats. Tests through workspace dispatch check exact positions independently of frame timing. No unaided artist trial, physical pointing device or macOS Command key was tested.

- [Fit](review.md) and [Edit](../142-edit/review.md) use [52-pixel header buttons](../../../../internal/smsengine/gui/editor/actorview/layout.go) with the standard gap and panel button height. Both labels and hints fit at both widths. Edit resets the cross at 8× or 6× respectively. Fit keeps signed axis labels visible even below 1×. The overview is specific to an overflowing sprite board. Animations has no placement board.
- [Grid](../142-grid/review.md) follows Redo in both toolbars. Its last pixel works. Grid and Snap can be toggled independently. Entities retains separate guides and zoom. The two Sprites modes share Grid and retain separate pan and zoom.
- [Vertical](../142-vertical-wheel/review.md) and [horizontal](../142-horizontal-wheel/review.md) wheel events use [Map’s gestures](../../../../internal/frontend/interaction/canvas.go). Map steps by cells. The [actor viewport](../../../../internal/smsengine/gui/editor/actor_viewport.go) moves 24 screen pixels per wheel unit. The wheel stays local to the hovered panel and an open set menu takes priority over canvas input.
- [Horizontal](../142-horizontal-scrollbar/review.md) and [vertical](../142-vertical-scrollbar/review.md) tracks use the shared gutters and thumb geometry. At 1× the compact board needs vertical travel only. Enlarging to 1160 × 820 removes the last thumb. `TestActorNavigationResize` also uses 1160 × 1000 to fit the taller animation content. Neither inactive gutter takes a press.

## Capture and focus

[Middle drag](../142-middle-button-pan/review.md) and [Space with left drag](../142-space-left-drag/review.md) use the initiating button to retain capture past the viewport. Releasing Space first still pans. The second Space gesture starts in empty space, transfers focus to another X window and returns. Edit works on the next click. Escape ends the gesture at the current view. No part move begins. The [workspace](../../../../internal/smsengine/gui/editor/workspace.go) clears capture on focus loss, a dialog or a tab switch. An inline name or duration field owns the keyboard. The [search regression](../../../../internal/smsengine/gui/editor/actor_browser_test.go) keeps typing and Escape in the focused field over the inset.

## Project recovery

[Fit S04](review.md#s04--navigation-between-two-edits-at-1160--820) records a complete trip through the board and timeline. The first edit adds tile 1 at (8, 0). Fit, Edit and a visit to the top right leave the eight parts in place. The second edit appends player-marker to coin-spin for eight ticks. Undo removes the frame, then the part. Two Redos recover both. With the project folder read-only, Save fails and the manifest remains byte-identical. Restoring write access and retrying saves both edits. Undo once, cancel close and discard on the next close. Reopening A recovers the eight parts and three frames.

`TestActorNavigationHistory` runs every control between the same edits in the unmodified example at both sizes. Player marker goes from one part to two. Each navigation route leaves [the revision](../../../../internal/smsengine/gui/editor/history.go) unchanged, so [Finish](../../../../internal/smsengine/history/history.go) adds no step. Redirecting the save root to the manifest forces a write failure. Retry succeeds. After Undo, changing Loop clears Redo. Cancel preserves that branch. Discard through replacement at minimum size and close at default size both leave the saved tile, sprite reference and duration intact. The first run aimed at Loop after frame reveal had scrolled it offscreen. Scrolling Playback into view made the intended branch edit possible.

## Verification

The individual diagrams are static traces. The recordings and tests check outcomes. Direct package edges were checked with `go list` for editor, sprites, animations, actorview and frontend/ui. The shared canvas and input code remain independent of the project and ROMKit. The changes stay in the editor.

- Run the editor tests under Xvfb with `go test -count=1 ./internal/smsengine/gui/editor -run 'TestActor|TestSprite|TestFindSprite'`.
- Check generated definitions with `go run ./internal/uigen -all -check` and imports with `python3 -B .agents/skills/verify-frontend/scripts/deps.py`.
- Check each recording pair and suggestion table with the [review checker](../../../../.agents/skills/validate-tiles-control/scripts/review.py) and render the sequence and import diagrams.

On Linux with Xvfb and X11 EGL, the focused editor checks, generated files, dependency audit, `go vet ./...`, `go build ./...` and `go test -count=1 ./...` passed. All 42 packages with tests passed. The 11 reports passed the readiness checks with 33 recordings. All 22 diagrams rendered. These results cover scripted use.
