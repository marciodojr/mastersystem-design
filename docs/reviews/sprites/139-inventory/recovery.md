# M139 · Entry and recovery results

[Checklist](../../../milestones/sprites-control-checklist.md#m139) · [Inventory](review.md) · [Roadmap](../../../roadmaps/v1.22.0.md#139-entry-standards-and-recovery)

## Exit checks

| Artist task | Scripted result |
|---|---|
| Return to the right mode and asset | [Sprites tab](../139-sprites-tab/review.md), [Animations](../139-animations-switch/review.md) and [Sprites](../139-sprites-switch/review.md) keep the selected pose, next frame source and displayed frame distinct. |
| Identify the edit target | [Inspector wheel](../139-inspector-wheel/review.md), [scrollbar](../139-inspector-scrollbar/review.md) and [labels](../139-floating-labels/review.md) expose the selected row, clipped names and unavailable actions at both sizes. |
| Reverse a mistake | [Undo](../139-undo/review.md) and [Redo](../139-redo/review.md) follow part and frame edits across modes. Branching replaces the abandoned redo. |
| Recover from a failed write | [Save](../139-save/review.md) and [replacement S01–S02](../139-replacement-discard-changes/review.md) retain dirty work after denial. Retry saves the committed edit. |
| Cancel a switch or quit | [Browser Cancel](../139-browser-cancel/review.md), [path Cancel](../139-path-dialog-cancel/review.md), [replacement Cancel](../139-replacement-cancel/review.md) and [close Cancel](../139-close-cancel/review.md) preserve the current edit, including a pending duration. |
| Recover the intended version | [Replacement](../139-replacement-discard-changes/review.md) and [close](../139-close-discard-changes/review.md) both restore the last saved version of A on restart. B stays unchanged. |

## Reproduce the final nine reviews

Use the [desktop setup](../139-sprites-tab/review.md#fixtures-and-checks) with the branch based on `17dd65db` and the M139 picker and dialog changes. Use isolated copies of [Pickup Room](../../../../romkit/examples/gopickuproom/) in A and A/B, rename B to Second Room and create B/D00/Inner and B/D01 through B/D31. Use a private library and empty executable search path for the app to force the built-in picker. The earlier [Open folder review](../139-open-folder/review.md) covers Zenity.

Run each sequence on a fresh copy at 848 × 620 in Sprites and at 1160 × 820 in Animations. In Sprites, select Gold coin (`gold-coin`) and move its only part, tile 1, from (0, 0) to (8, 0). In Animations, select Coin spin (`coin-spin`) and append Gold coin after Gold coin and Coin edge, bringing 16 ticks to 24. Each frame lasts eight ticks.

1. [Enter path](../139-enter-path/review.md) starts in D00. The [field](../139-project-folder-field/review.md) then exercises selection, paste and text focus in B. Check the original move or append after cancelling. The two reviews retain the focus and clipboard failures. One additional wide recording stopped after the initial frame, before any browser input. The complete rerun is S04 in each file.
2. [Open](../139-open-confirmation/review.md) starts clean. Temporarily corrupt only the disposable B manifest and restore its bytes before retrying. Restart A, make the move or append, then follow path Cancel, replacement Cancel and replacement discard in order. A failed Save uses mode 0555 on the disposable A directory as an unprivileged user. Restore write access for retry. Parse the saved actor library and compare the part coordinates or ordered frame references and durations. Compare both manifest files byte for byte before and after discard.
3. [Window close](../139-window-close/review.md) starts clean. Send the window manager close request and wait for process exit. Relaunch, move the part or start a duration draft on frame one. Continue through close Cancel, then Save and close discard. For the animation, undo the duration before appending the third frame. After the final restart, try Undo and verify clean exit and both files again.

The [capture helper](../../../../.agents/skills/validate-tiles-control/scripts/capture.py) records paced states, including the first window after restart. Process exit and manifest comparisons are separate assertions. The GIF delay cannot establish click timing. The [repeat filter tests](../../../../internal/frontend/interaction/click_test.go) check the time and distance boundaries. The [dispatch tests](../../../../internal/smsengine/gui/editor/file_browser_test.go) check the transition and the following independent click. In particular, the compact desktop baseline did not reproduce painting through Open, while consecutive dispatches did so in all six size and route combinations.

## Verification

On MARCIO-DIAS, Linux Xvfb with X11 EGL, run from the repository root with a disposable output directory.

```sh
out=$(mktemp -d)
go build -o "$out/" ./cmd/smsengine ./cmd/smsengine-cli
env -u DISPLAY -u WAYLAND_DISPLAY "$out/smsengine-cli" rom build -o "$out/pickup.sms" romkit/examples/gopickuproom/smsengine.json
python3 -B .agents/skills/verify-frontend/scripts/deps.py
go run ./internal/uigen -all -check
go vet ./...
env -u DISPLAY -u WAYLAND_DISPLAY CGO_ENABLED=0 go test -count=1 ./internal/frontend/interaction ./internal/smsengine/gui/editor/project ./internal/uigen ./internal/smsengine/cli ./cmd/smsengine-cli
env EGL_PLATFORM=x11 xvfb-run -a -s '-screen 0 1280x960x24' go test -count=1 ./...
git diff --check
```

Both commands built. Headless help and the sample build succeeded. The CLI dependency list contained no frontend or Ebitengine package. The dependency audit, generation check, vet, headless tests, 42 packages with tests under Xvfb and whitespace checks passed. Direct imports were compared with `go list` and the new Mermaid diagrams rendered in headless Chrome. Transitive dependencies of project, history, edit and ROMKit actor exclude the frontend and Ebitengine.

These are scripted results. No unaided artist session, physical desktop, macOS or Windows trial was run. Clipboard checks used X11 and isolated Wayland command substitutes. The [Browser Cancel report](../139-browser-cancel/review.md) retains the separate Tiles Import timing observation and its two timed reruns. The [inventory](review.md#first-findings-to-reproduce) keeps later workspace tasks separate.
