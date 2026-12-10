# M16 process record — Ebitengine tile editor

## Work completed

1. Applied the ROM Development, Go Implementation, Ubuntu Desktop, and Roadmap Tracker guidance in the primary session. Followed the M14 Ubuntu baseline and asset contracts, then wrote the [milestone plan](../../milestones/16-ebitengine-tile-editor.md) and [implementation plan](../../implementation-plans/16-ebitengine-tile-editor.md).
2. Implemented the [project codec and exporter](../../../internal/romkit/tile/project.go) and the [standalone editor](https://github.com/marciodojr/mastersystem-design/blob/v1.2.0/cmd/smstile/main.go). The editor uses Ebitengine v2.9.8 and its text dependencies with the Go Regular font. It has no import dependency on the emulator.
3. Added the source-only [Mode 4 tile ROM example](https://github.com/marciodojr/mastersystem-design/blob/v1.4.0/romkit/README.md#draw-and-use-mode-4-tiles) and a headless test that accepts an actual editor project and export directory. The [test now lives with the ROM kit tests](../../../internal/romkit/rombuild/tile_integration_test.go).

## Desktop evidence

The Ubuntu 26.04.1 amd64 Wayland desktop reproduced the known GLFW startup segmentation fault with the inherited default. The app opened on XWayland with `EGL_PLATFORM=x11`, and a capture showed the controls and previews. XTest inputs on that Wayland session did not reach the editor reliably. The acceptance run used the same native Ubuntu executable, Xvfb with a 1280×960×24 display, and Mesa software rendering with `LIBGL_ALWAYS_SOFTWARE=1`.

Using X11 mouse events on the app window, the run changed palette entry 2 to $23, dragged that index across the top row, painted a green pixel at (3,4), added a second tile, and painted its lower-right pixel. The saved JSON matched those edits. A temporary change to the first tile was discarded with the two-step **Reopen** action. **Export** wrote the saved tile and palette values, and the window and process exited cleanly. The window capture showed the intended pattern in the grid, individual tile preview, and repeated preview. Desktop interactions were automated on Xvfb. Physical mouse input and other platforms were outside this run.

## Verification

- `go test -count=1 ./...` passed with Xvfb. The headless codec check covers ordered tile and palette round trips, exact bitplane bytes, and rejection of malformed project arrays.
- `go test -count=1 -v ./romkit/validation -args -verify-starter` passed with SDCC 4.5.0 #15242. The M15 starter hash was unchanged. The export validation also passed with the actual editor inputs supplied via `-tile-project` and `-tile-export`.
- The CLI build and headless test produced the same editor-export ROM, SHA-256 `59d321b23ac2c776c8d8afcb8fa0f7cc6e1437e2e773054e199f0fe2f1808aa9`. All 49,152 pixels of the 256×192 emulator frame matched the edited tile and palette.
- `go vet ./...`, `go build ./cmd/mastersystem ./cmd/smsbuild ./cmd/smstile`, repository link checks, and `git diff --check` passed.

| Acceptance input | SHA-256 |
|---|---|
| Project JSON | `04e59b5764d197163d19d44f01528a372e37321222baa163a887123b2e8ffa67` |
| `palette.bin` | `3a7cf900415ed6aabd016843e47b320decfae8ed7ca33a5a24512e18454942d6` |
| `tiles.bin` | `4cc4b870424d1231cd205a81bd4126f6781ac078a590141ce32e07421d6e749e` |

M16 meets its roadmap exit criteria. The authored project, exported assets, captures, and ROM were generated locally. The next milestone is the PSG sound editor.

The [current kit guide](https://github.com/marciodojr/mastersystem-design/blob/v1.4.0/romkit/README.md#build-the-mode-4-starter) uses `./internal/romkit/rombuild` for the ROM integration tests after their relocation.
