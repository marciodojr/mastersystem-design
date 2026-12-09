# M31 — Start smsengine with or without a desktop

[Artifact plan](../implementation-plans/31-smsengine-artifact-plan.md) · [M30 design](../rom-development/30-smsengine-design.md)

An installed `smsengine` must build ROMs and perform other scripted operations without opening a window. The same executable must open the desktop workspace and run shared playback in-process. Ebitengine v2.9.8 initializes GLFW during package initialization on the tested Linux host, before command dispatch can choose either path. The [upstream headless discussion](https://github.com/hajimehoshi/ebiten/issues/353) provides context.

## Decision

Use deferred native graphics initialization as the M32 baseline. Keep state-only initialization and Ebitengine's main-thread lock in place. Initialize the native platform, GLFW, and monitor callback when entering desktop mode, on the main thread and before calling APIs that query the desktop. Handle startup errors through the desktop command's diagnostics. Scripted handlers use the existing compiler and asset APIs without invoking desktop startup. Both desktop shells retain one host loop per process.

Build from a tagged checkout using a checked-in, reviewable patch against the pinned dependency and an isolated build-time overlay. Apply the patch to a verified copy of the dependency without changing the developer's module cache. Keep ordinary ROM API imports available to projects in separate Go modules. Those projects can invoke the installed tool from their own directories. Versioned `go install …@version` cannot apply a checkout-local replacement, so document checkout installation unless an upstream fix or an independently verified versioned dependency makes direct installation possible.

This approach preserves two installed executables and in-process playback. A helper executable would add a third binary. A virtual X server would add a display dependency to automation. Runtime initializer interception would couple startup to private Go implementation details.

## Prototype evidence

On Ubuntu 26.04.1 LTS with Go 1.27.4, the Ebitengine specialist prepared a disposable copy of v2.9.8. In `internal/ui/ui_glfw.go`, the probe moved the platform, GLFW, and monitor initialization out of `UserInterface.init` into a separate method. In `run.go`, it called that method at the start of `RunGameWithOptions`, before initial window positioning. A local module replacement selected this copy. The probe linked the existing ROM builder and a small Ebitengine game.

- With `DISPLAY` and `WAYLAND_DISPLAY` unset and PulseAudio and PipeWire directed to unavailable endpoints, the probe built the maintained green-screen example into a 32,768-byte cartridge. Repeated outputs were byte-identical with SHA-256 `73b044f1d9f4096a5b4435957cea0ace1ba821afb2f6908487040d601042c07a`.
- The same probe executable ran the desktop game under the host's X11 setting, completed three draw callbacks, and exited normally. This establishes desktop startup and drawing on this host. Audio, actual emulator playback, and other platforms belong to the implementation checks.

## M32 and M33 handoff

- M32 owns the checked-in patch and reproducible checkout build path. Review initialization and window-query callers before applying the prototype. Cover pre-loop configuration, unavailable display errors, and the supported host targets. Keep the unpatched dependency path available for unaffected builds where appropriate.
- Verify the same installed desktop-capable binary in desktop playback and in a no-display environment. M33 extends the headless checks to build diagnostics, asset declarations, batch generation, and library installation before retiring the current tools. M35 repeats those checks from a clean candidate.
- Keep build-time native development requirements distinct from runtime display and audio requirements. Record the actual install method in the contributor and external-project guides.
