# M32 process record

The milestone planner and Ebitengine specialist prepared the [milestone plan](../../milestones/32-shared-emulator-playback.md) and [frontend decision](../../frontend-decisions/32-shared-emulator-playback.md). The startup specialist wrote the [startup implementation plan](../../implementation-plans/32-smsengine-startup.md) and implemented the isolated checkout build wrapper and pinned dependency patch. The orchestrator connected the two commands to [shared playback](../../implementation-plans/32-shared-playback.md) and checked the built executables.

## Verification

- Focused emulator, frontend, and command tests passed with `./scripts/go-desktop test -count=1 ./internal/emulator ./internal/frontend ./cmd/mastersystem ./cmd/smsengine`. Both commands built with the same wrapper.
- The full Go suite passed with `env -u DISPLAY -u WAYLAND_DISPLAY ./scripts/go-desktop test -count=1 ./...`. Vet passed with `./scripts/go-desktop vet ./...`.
- With `DISPLAY` and `WAYLAND_DISPLAY` unset, both installed binaries printed help and exited 0. Engine playback with a valid ROM under the same conditions exited 1 with a startup diagnostic and no panic.
- Built the repository's original `gopickup` example to a temporary path. Its SHA-256 was `d44221514f6ca6ac72cdec03bf4fac89ca1bd1824927e9fb7e20fc837c8b4b2e`. On Ubuntu 26.04.1 with an isolated Xvfb session and `EGL_PLATFORM=x11`, launched each command from its own directory. The engine directory contained only `smsengine`, and the standalone executable was outside its `PATH`.
- For each command, enabled `MASTERSYSTEM_DIAGNOSTICS=1`, focused the play window, captured the initial frame, held Z through the next diagnostic sample, captured the changed frame, and released Z. The two initial screenshots matched pixel for pixel, as did the two changed screenshots. Both reported frames 59, 119, and 179 at the sampled updates, the same controller transitions, and the same generated audio sample counts. Both processed a window-close request and exited 0. The host audio consumer read queued samples. Audible output was not assessed by a listener.

The Roadmap Tracker reviewed the shared call paths, screenshots, and diagnostics. The startup patch activates deferred GLFW initialization on Linux. The desktop evidence applies to the tested Ubuntu session. M33 owns the authoring command migration. Generated ROMs and desktop captures stayed local.
