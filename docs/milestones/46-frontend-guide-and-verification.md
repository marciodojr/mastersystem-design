# Milestone 46 — Document and verify the standardized frontend

[Roadmap and exit criteria](../roadmaps/v1.8.0.md#46-document-and-verify-the-standardized-frontend)

## Contributor documentation

The [frontend guide](../frontend-guide.md) documents package boundaries, shared tokens, component APIs, layout, input routing, workspace-panel composition, Gallery usage, and desktop verification. The [component catalog](../frontend-catalog.md) maps component responsibilities and APIs to their packages and canonical examples. Both are linked from the scoped [frontend guidance](../../internal/frontend/AGENTS.md) and the [contribution guide](../../CONTRIBUTING.md#verify-shared-controls).

## Cross-workspace verification

Use the prior migration records as the evidence baseline:

- [Map foundation](42-frontend-foundation.md) covers default and minimum window sizes, painting, overlays, zoom, dropdowns, scrolling, and pixel comparisons for recorded changes.
- [Tiles, Sound, and Gallery](43-tiles-sound-gallery.md) covers project round trips, standalone and embedded views, minimum layouts, exports, sliders, dialog flows, Gallery interaction, and sound preview.
- [Sprites and Entities](44-sprites-entities.md) covers asset selection, animation preview, Map placement and movement, reopen, and Build & Play.
- [Play, Log, and dialogs](45-emulator-log-dialogs.md) covers playback handoff, log filtering and selection, modal routing, status, and confirmation dialogs.

The interaction walkthrough is assembled from the recorded default and minimum size checks in milestones 42–45. Those records cover the Gallery, Tiles, Sound, Map, Sprites, Animations, Entities, Emulator, and Log across their migrations, including focus, modals, scrolling, drag capture, shortcuts, and clipping. The user accepted the frame timing and allocation results; numeric samples are not recorded.

On `MARCIO-DIAS` (Linux/amd64, Go 1.27.4), the user previously accepted the desktop behavior across these migrations. This session opened the workspace using `EGL_PLATFORM=x11`, but the CUA inventory returned no native windows, so it could not replay the visual walkthrough or capture screenshots. The earlier host and launch details, observations, and limits remain in the linked migration records. The standalone Sound close-dialog replay limit is recorded in the [M45 record](45-emulator-log-dialogs.md).

## Build and headless checks at initial M46 completion

The following checks were run before the command-line and GUI entry points were separated. At that time, M46 restored a temporary patch to Ebitengine v2.9.8 and a `scripts/go-desktop` wrapper to defer GLFW startup. That workaround has since been removed in favor of the process split below. The results remain a record of the earlier checkout and are not current build instructions.

With `DISPLAY` and `WAYLAND_DISPLAY` unset, the following passed on `MARCIO-DIAS`:

- Focused frontend and command tests: `./scripts/go-desktop test -count=1 ./internal/frontend/... ./internal/smsengine/gui/editor/tiles ./internal/smsengine/gui/editor/sound ./internal/smsengine ./cmd/smsengine ./cmd/mastersystem`.
- Full ROM-free suite: `./scripts/go-desktop test -count=1 ./...`.
- Static analysis: `./scripts/go-desktop vet ./...`.
- Both executable builds: `./scripts/go-desktop build -o /tmp/m46-build/ ./cmd/mastersystem ./cmd/smsengine`.
- Both binaries' `--help` command paths, without opening a window.
- `smsengine build` on a clean copy of `romkit/examples/gopickuproom`. The 32,768-byte output matched SHA-256 `4db02cd2181550a59e48ae5a8f84d38d85ab408d0c26049d19c903247e4b1845`.
- The headless `TestPickupRoomUsesAuthoredGameplay` scenario, including moving a pickup, collecting the room, shared gems, entity updates, animated coins, and collision/priority cases.

The temporary ROM and project copy were outside the repository. The user's desktop verification and the historical cross-workspace records provide the interactive portion of the Pickup Room walkthrough; the current CUA inventory limitation prevented a fresh agent-driven GUI replay.


## In-process CLI and GUI composition follow-up

The temporary sibling-process launcher was replaced with importable application packages. `internal/smsenginecli` implements CLI handlers, and `internal/smsenginegui` implements GUI handlers. `cmd/smsengine` imports both and dispatches in-process. `cmd/smsengine-cli` imports only the CLI package; `cmd/smsengine-gui` contains only GUI commands. The standalone `smsemulator` remains GUI-only. The updated package boundaries are described in [M31](../frontend-decisions/31-smsengine-startup.md).

After this change, focused tests for `internal/smsenginecli`, `internal/smsenginecmd`, and `cmd/smsengine-cli` passed. `go list -deps ./cmd/smsengine-cli` contained no Ebitengine or frontend package. The full suite then passed on `MARCIO-DIAS` with `EGL_PLATFORM=x11`; `cmd/smsemulator` reported `[no test files]`. `go vet ./...` passed. Direct `go build` succeeded for `smsemulator`, `smsengine-cli`, `smsengine-gui`, and the combined `smsengine`. ROM-kit authoring tests for `assetgen`, `rombuild`, and `romkit/library` also passed. With the built binaries, `smsengine --help`, GUI dispatch through `smsengine gallery --help`, and a combined `smsengine build` succeeded in the desktop session. The resulting ROM was 32,768 bytes. `smsengine-cli build` produced the same size with both display variables unset. No `smsemulator` tests were run, and no window-opening interaction was repeated during this follow-up. The earlier sibling-launcher install check predates this in-process refactor and is superseded.

Current package-boundary commands included:

```sh
env EGL_PLATFORM=x11 go test -count=1 ./...
go vet ./...
go build -o /tmp/m46-final/ ./cmd/smsemulator ./cmd/smsengine-cli ./cmd/smsengine-gui ./cmd/smsengine
go list -deps ./cmd/smsengine-cli
env EGL_PLATFORM=x11 /tmp/m46-final/smsengine build -o /tmp/m46-combined.sms romkit/examples/gofill/smsengine.json
env -u DISPLAY -u WAYLAND_DISPLAY /tmp/m46-final/smsengine-cli build -o /tmp/m46-cli.sms romkit/examples/gofill/smsengine.json
```

The two ROM files were 32,768 bytes each and stayed under `/tmp`.
