# 54. Isolate Tile session state

[Roadmap and exit criteria](../roadmaps/v1.10.0.md#54-isolate-tile-session-state) · [Prerequisite milestone 53](../roadmaps/v1.9.0.md)

Standalone and embedded views each own a [session](../../internal/smsengine/gui/editor/tiles/editor.go). Both constructors use the same initial color, preview selection and tool defaults. Mode switches retain the inactive canvas state. The project, history and host remain with the editor. No YAML or saved data changes are required.

## Fit behavior

[Editor and Generator](../../internal/smsengine/gui/editor/tiles/ui/shortcuts.yaml) both bind F to the local action `fit`. The [toolbar](../../internal/smsengine/gui/editor/tiles/toolbar.go) uses the same action geometry for drawing and hit testing. Pointer hits and shortcuts dispatch through the active mode. The next [layout](../../internal/smsengine/gui/editor/tiles/layout.go) computes the fitted size from the viewport.

| Active view | Fit resets | Fit preserves |
|---|---|---|
| Pixels | Zoom step, pixel offset and zoom shift | Color selection and inactive previews |
| Room | Room zoom and preview offset | Room visibility and pixel canvas state |
| Generator | Candidate preview zoom and offset | Candidate selection and preview type |

## Verification

Working tree based on `9d75d15` on MARCIO-DIAS. The [two-view test](../../internal/smsengine/gui/editor/tiles/session_test.go) passed before and after extraction. It clicks Fit in all three views and checks selection, independent navigation, edit revisions, dirty state and shared definitions. Scrollbar tests now pass local mode copies to layout.

- Passed focused Tile and workspace tests, `go vet ./...`, builds of all four commands and `go test -count=1 ./...` under Xvfb with `EGL_PLATFORM=x11`.
- Passed display-free UI generation check, generator and CLI tests, CLI help and a temporary build of the gofill example. The CLI dependency list contained no frontend, Ebitengine or GLFW packages.
- Launched the combined binary with `tiles -project blank.json` and `workspace` on a temporary Pickup Room copy in isolated Xvfb sessions with `EGL_PLATFORM=x11`. In each window, zoomed Pixels with the wheel and Generator with the plus button. In all four cases the 360×300 canvas sample at (100,150) changed after zoom and matched the initial pixels after F. Room Fit was exercised through the Go test. Mesa reported DRI3 warnings. These checks cover virtual X11 rendering and input only.
