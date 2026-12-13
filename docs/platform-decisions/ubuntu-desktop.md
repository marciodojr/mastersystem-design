# Ubuntu Desktop Platform Decision
M7 is **Complete** for this exact Ubuntu 26.04.1 host under the approved human-audible acceptance mode. The inherited-default failure and X11 workaround have been observed, and visible startup/menu input, focus/update/input resumption, audible PSG sound while focused (stopping when unfocused and returning after refocus), and clean close have passed. The alternate objective sink-monitor criterion requires active RMS at least 20 dB above idle; its measured result was -39.43 dBFS active versus -40.42 dBFS idle, a 0.99 dB increase, so that criterion failed. Retain the measurement as a non-blocking diagnostic, not a pass or remaining M7 gate: a separate loopback pass is not required when the approved human-listening mode is confirmed. Headless Go 1.24 gates passed as recorded below. The host-specific override is not to be required on other Ubuntu systems without their own reproduced default failure.


**Decision date:** 2026-12-06
**Status:** M7 Complete for this exact host under the approved human-audible acceptance mode; approved as the Ubuntu host-acceptance baseline, with evidence limited to the inspected machine

## Decision

Use **Ubuntu 26.04 LTS Desktop (amd64), GNOME on Wayland with XWayland, and the pinned Ebitengine v2.9.8 X11/GLX backend** as this project's current Ubuntu acceptance baseline. The inspected host runs Ubuntu 26.04.1 and has a hybrid Intel/NVIDIA graphics configuration. This is evidence for that release on this machine and driver/session combination only; it is not a claim that every Ubuntu 26.04 GPU, driver, desktop configuration, or point release has been tested.

The host exports `EGL_PLATFORM=wayland` by default, and the emulator reproducibly SIGSEGVs during Ebitengine window creation with that value. Setting `EGL_PLATFORM=x11` lets the pinned X11/GLX frontend start through XWayland and advance frames. Therefore, **the interactive acceptance command for this exact host includes `EGL_PLATFORM=x11`**. Preserve and test the inherited default first so the failure remains visible in the evidence. Treat the override as a local workaround, not a universal Ubuntu requirement; other Ubuntu machines must first be tested with their own default environment.

The actual render device/API string could not be queried because `glxinfo` and `eglinfo` are absent. The observed hardware is Intel HD Graphics 620 (`i915`) plus NVIDIA GeForce 940MX with NVIDIA driver 580.196.07. Ebitengine v2.9.8's Linux/BSD GLFW source is X11/GLX-based; a GNOME Wayland session therefore relies on its XWayland X11 display (`DISPLAY=:0`). This is not native Wayland support. For audio, use the running PipeWire PulseAudio-compatible service and verify sound through the physical analog output or a real sink-monitor loopback when one is available. ALSA is a fallback, not proof of configured output.

**Remote desktop is not recommended or needed.** The logged-in local desktop is available for display, physical keyboard, focus changes, physical audio, and local capture. No remote service, port, credentials, firewall change, or third-party connection is authorized or required.

## Observed Host

These are inspected facts about the current machine/session, not guarantees about other Ubuntu installations:

- `/etc/os-release` reports Ubuntu 26.04.1 LTS (Resolute); the active desktop is GNOME Shell/Mutter on Wayland, with `DISPLAY=:0`, `WAYLAND_DISPLAY=wayland-0`, and an XWayland process. The local user session is on `seat0`.
- Intel HD Graphics 620 uses `i915`; NVIDIA GeForce 940MX uses the NVIDIA driver, version 580.196.07. `nvidia-smi` lists GNOME Shell as a graphics process. `xrandr --listproviders` reports zero providers. `glxinfo` and `eglinfo` are not installed, so the active GLX renderer/version was not independently measured.
- The shell exports `EGL_PLATFORM=wayland`. With this inherited value preserved, `MASTERSYSTEM_DIAGNOSTICS=1 timeout --signal=INT --kill-after=2s 10s go run ...` produced a cgo `SIGSEGV` in `glfwCreateWindow`; the `go run` wrapper returned exit code 1. This was the default-environment reproduction, not an unset-variable run. Setting `EGL_PLATFORM=x11` reached the visible SMS Test Suite v0.38 menu. Screenshots were captured in a private temporary directory and visually reviewed. Diagnostics showed nonblack frame pixels, enabled display, CPU execution, and frame progression.
- As a control, explicitly unsetting `EGL_PLATFORM` allowed a 20-second bounded run to advance frames. That is not the host's default: this session exports `EGL_PLATFORM=wayland`. Do not describe the unset-variable result as the default-launch test.
- `lspci`, `nvidia-smi`, `xrandr`, `xwininfo`, `xprop`, `wpctl`, `pw-record`, `pw-play`, `pactl`, `parec`, SoX, and ImageMagick `import` are installed. `glxinfo`, `eglinfo`, `xwd`, and `xdotool` are absent. A prior X11 capture probe with `import` failed, so use the GNOME screenshot UI unless that capture path is re-verified. A physical keyboard is available.
- PipeWire 1.6.2, WirePlumber, and the PulseAudio-compatible service are active. `pactl list short sources` exposed `alsa_output.pci-0000_00_1f.3.analog-stereo.monitor` at 48 kHz stereo. During the ROM test, `pactl list sink-inputs` showed the emulator stream unmuted at 100%, routed to the built-in analog L/R sink. A real sink-monitor loopback was captured, but its active RMS was only 0.99 dB above idle and did not meet the required 20 dB margin. Separately, the user confirms the PSG sound is audible while focused, stops when unfocused, and returns when focus is restored; this is human listening evidence, not a loopback pass.
- The locally approved SMS Test Suite v0.38 ROM is 32,768 bytes and has SHA-256 `edbe62071e94cbd10faa51f9035159f36b1b2fae8e3e4bec2a0f20848d877ebb`.
- During this acceptance run, an XTest click focused the emulator; Down visibly moved selection from Video Tests to Audio Tests, and Z opened Audio Tests. Up appeared in diagnostics as Port1 ButtonUp. Alt+Tab moved `_NET_ACTIVE_WINDOW` away from the emulator, after which diagnostics had no new sampled updates while unfocused. Clicking the emulator restored it as the active window; update/frame snapshots resumed and a fresh Down press visibly moved the menu selection. This establishes observed focus/update/input resumption, not audio resumption.
- The PSG channel 0 test was started with Up. `pactl list sink-inputs` showed the emulator stream unmuted at 100%, routed to built-in analog L/R. The user confirms the PSG sound is audible while focused, stops when unfocused, and returns when focus is restored. This is human audible/focus-resume evidence, not an instrumented audio capture. The separate sink-monitor result remains below its objective threshold.
- Alt+F4 closed the window; the wrapped `go run` session printed `app_exit_code=0`. Follow-up checks found no emulator window or process, within the 10-second bound.

## Requirements And Alternatives

### Runtime and build prerequisites

- Ubuntu 26.04 LTS Desktop, amd64, with a logged-in GNOME Wayland session, XWayland and a working X11/GLX implementation. The acceptance evidence in this record is specifically from 26.04.1 on the observed hybrid Intel/NVIDIA host.
- Go 1.24 or newer, CGO enabled, a C compiler and `pkg-config`, matching this repository's pinned Ebitengine v2.9.8 build.
- Development packages used by the repository's Linux/CGO build: `build-essential pkg-config libx11-dev libxcursor-dev libxrandr-dev libxinerama-dev libxi-dev libxrender-dev libxext-dev libxxf86vm-dev libgl-dev libasound2-dev`.
- At runtime, a configured PulseAudio-compatible server (`pipewire-pulse` or PulseAudio) is preferred. ALSA runtime libraries and a configured device are a fallback; installing an ALSA library alone does not configure audio output.
- Optional local evidence tools: `x11-apps` (for `xwd`), `xdotool`, `pulseaudio-utils` (for `pactl`/`parec`), and `sox`. These are not emulator runtime requirements. GNOME's screenshot UI and physical keyboard are acceptable when X11 automation/capture is unavailable. Do not run XTest automation as root.
- Optional local evidence tools: `x11-apps` (for `xwd`), `xdotool`, `pulseaudio-utils` (for `pactl`/`parec`), and `sox`. These are not emulator runtime requirements. GNOME's screenshot UI and physical keyboard are acceptable when X11 automation/capture is unavailable. Do not run XTest automation as root.

The pinned [Ebitengine v2.9 release notes](https://ebitengine.org/en/documents/2.9.html) require Go 1.24 or newer, and the [v2.9.8 GLFW source](https://github.com/hajimehoshi/ebiten/tree/v2.9.8/internal/glfw) contains the Linux/BSD X11/GLX path. The current [Ebitengine install guide](https://ebitengine.org/en/documents/install.html) describes v2.10; do not apply its newer Go/Cgo requirements to this repository without an engine upgrade. Canonical lists Ubuntu 26.04 LTS standard security maintenance through May 2031 in its [release lifecycle](https://ubuntu.com/about/release-cycle).

### Alternatives considered

- **A broad Ubuntu 26.04 hardware claim:** rejected. Only the exact 26.04.1 GNOME Wayland/XWayland host described above has been inspected, and its GLX renderer could not be directly queried. Other GPU vendors, driver branches, hybrid/offload configurations, Xorg, and other desktop environments remain unverified.
- **Ubuntu 24.04 as baseline:** not selected for this M7 acceptance decision. It is a separately maintained LTS, but has not been tested for the requested current workflow; this record makes no 24.04 acceptance claim.
- **Native Wayland:** not selected. The pinned Ebitengine v2.9.8 Linux GLFW path is X11/GLX-based; GNOME Wayland relies on XWayland. Native Wayland would be a separate backend/platform decision.
- **Remote desktop or headless virtual display:** not selected. They change display, graphics, focus, input, and audio paths. Headless unit/build checks remain useful, but cannot satisfy interactive acceptance.

## M7 Interactive Validation

Use only the locally approved SMS Test Suite v0.38 ROM at `testdata/roms/SMSTestSuite-v0.38.sms`. Verify its SHA-256 is `edbe62071e94cbd10faa51f9035159f36b1b2fae8e3e4bec2a0f20848d877ebb`. Keep the ROM and evidence out of version control. Record the current host/session, `EGL_PLATFORM`, display variables, GPU/driver, audio sink, ROM hash, command, logs, screenshots, and each result in a private temporary directory.

Run the headless gates first:

```sh
go test -count=1 ./...
go test -race -count=1 ./...
go vet ./...
go build ./cmd/mastersystem
```

These establish code/build properties only. They do not prove visible output, real input, audible sound, focus resume, or clean window shutdown.

1. **Record environment and artifact.** In the logged-in local session, record `cat /etc/os-release`, `printf '%s %s %s\n' "$XDG_SESSION_TYPE" "$DISPLAY" "$WAYLAND_DISPLAY"`, `printf '%s\n' "${EGL_PLATFORM-<unset>}"`, `lspci -nnk`, `nvidia-smi`, `wpctl status`, and `sha256sum testdata/roms/SMSTestSuite-v0.38.sms`. This host's current `EGL_PLATFORM=wayland` is part of the test fact; do not unset it for the default reproduction.

2. **Default failure reproduction, 10 seconds.** Preserve the inherited environment and capture the process result and complete log:

   ```sh
   timeout --signal=INT --kill-after=2s 10s env MASTERSYSTEM_DIAGNOSTICS=1 go run ./cmd/mastersystem testdata/roms/SMSTestSuite-v0.38.sms >"$evidence_dir/default.log" 2>&1
   printf 'default_exit=%s\n' "$?" | tee "$evidence_dir/default-exit.txt"
   ```

   On the inspected host, the observed result was a cgo `SIGSEGV` in `glfwCreateWindow`; the `go run` wrapper returned exit code 1 before a usable window. This is a known host-specific default failure, not a portable Ubuntu 26.04 result. If the inherited value or outcome changes, record it; do not fabricate `EGL_PLATFORM=wayland` on another machine just to force this failure.

3. **Host workaround, visible video and startup, 30 seconds.** Use the exact host workaround and keep the app foregrounded for manual interaction:

   ```sh
   EGL_PLATFORM=x11 MASTERSYSTEM_DIAGNOSTICS=1 timeout --signal=INT --kill-after=2s 120s go run ./cmd/mastersystem testdata/roms/SMSTestSuite-v0.38.sms >"$evidence_dir/x11.log" 2>&1
   ```

   The window must appear and settle on the legible main menu within 30 seconds. Save a screenshot with GNOME's screenshot UI (Print) or a verified X11 capture. If `xdotool` and `x11-apps` are installed, obtain the window ID with `xdotool search --onlyvisible --name '^Master System Emulator$'` and capture with `xwd -silent -id "$window_id" -out "$evidence_dir/menu.xwd"`. A running process, diagnostic frame counter, or nonblack-pixel counter alone is not proof of a human-visible screen. The current host's observed `import` capture route failed a prior probe; verify it before relying on it. In this acceptance run the menu screenshots were visually reviewed; the temporary files were removed after review.

4. **Menu and keyboard input, 15 seconds.** Focus the emulator. Press Down once and visually confirm the selection changes from Video Tests to Audio Tests; press Z and visually confirm the Audio Tests submenu. Select and run an actual ROM audio test. Capture the main and changed menu states. `xdotool` may automate focused key input when available (`windowactivate --sync`, then `key --clearmodifiers Down`, then `key --clearmodifiers z`); otherwise use the physical keyboard. A logged key transition without the corresponding visible menu change is not a pass.

5. **Real audio output, 30 seconds.** Confirm the active sink with `wpctl status`, choose the built-in analog speakers or connected headphones, and listen while the ROM's audio test is running. Record the sink, test, and whether sound is audible in `audio-check.txt`. A documented human listening check satisfies the audible-output criterion when an objective loopback capture is unavailable or inconclusive; the focused/unfocused/refocused listening check also satisfies the focus mute/resume criterion. The user confirms that the SMS Test Suite PSG sound is audible while the emulator is focused, stops when it is unfocused, and returns when focus is restored. Record this as user-reported human listening evidence, not an instrumented capture. Keep this evidence separate from the sink-monitor loopback measurement below, which failed its objective margin. Do not count generated samples, queue consumption, routed/unmuted PCM, or capture-command startup as proof of audible output.

   **Loopback result on this host:** `pactl list short sources` exposed `alsa_output.pci-0000_00_1f.3.analog-stereo.monitor` at 48 kHz stereo. `pactl list sink-inputs` showed the emulator stream unmuted at 100%, routed to built-in analog L/R. SoX measured the five-second idle `parec` capture as 6.144 s (294,912 frames), RMS -40.42 dBFS. The ten-second active capture while Up/ButtonUp was held for the ROM's documented PSG channel 0 test measured 8.192 s (393,216 frames), RMS -39.43 dBFS, peak -30.15 dBFS. The active RMS is approximately 0.99 dB above idle, below the unchanged 20 dB threshold for the objective evidence mode; therefore that mode **failed**. The captures establish signal at the sink-monitor path, not physical audibility. Keep this quantitative result separate from the accepted human listening evidence; that evidence does not change the measured margin or qualify as an objective loopback pass.

   For repeat captures, `pulseaudio-utils` supplies `pactl` and `parec`; capture only the monitor source, never the microphone:

   ```sh
   monitor=$(pactl list short sources | awk '$2 ~ /\\.monitor$/ {print $2; exit}')
   test -n "$monitor" || { printf 'No PulseAudio monitor source exposed\\n' >&2; exit 1; }
   timeout --signal=INT 10s parec --device="$monitor" --file-format=wav "$evidence_dir/audio-active.wav"
   sox "$evidence_dir/audio-active.wav" -n stats
   ```

   Run this while the ROM audio test is active. Captured nonzero PCM establishes signal at the sink-monitor path, not physical audibility. If no `.monitor` source is exposed by `pactl`, do not fall back to `@DEFAULT_SOURCE@`; use the physical listening check and report loopback as unverified. Keep the system volume unchanged. PCM generation or queue consumption alone is not proof of output.

6. **Focus loss and resume, 15 seconds.** From a responsive menu, focus another ordinary local application for at least two seconds, then return to the emulator. Record diagnostics for focus transitions. Require the screen to redraw and a fresh Down press to visibly move the selection after refocus; if the ROM sound test is still active, confirm sound resumes. Save a post-resume screenshot/log. A static image alone does not prove resumed updates. In this run, Alt+Tab moved the active window away and sampled updates stopped; clicking the emulator restored focus, updates/frame snapshots resumed, and a fresh Down press visibly changed the menu. The user confirms the PSG sound is audible while focused, stops while unfocused, and returns when focus is restored; this is a human listening observation, not an instrumented capture.

7. **Clean close, 10 seconds.** Close the emulator using the window-manager close control. The foreground command must return and the started emulator process must be gone within 10 seconds, without crash or forced kill. Record the exit result and final log lines. If it hangs, retain evidence before stopping only the process started for this test. In this run, Alt+F4 closed the window, the wrapped `go run` session printed `app_exit_code=0`, and follow-up checks found no window/process within the bound.

The interactive sequence after setup is bounded to two minutes. Keep logs, screenshots, optional audio captures, and the ROM hash in the private temporary evidence directory while reviewing; remove it afterward and confirm the emulator is stopped. Do not commit the ROM or transient evidence.

## Pass Criteria And Limits

For this exact Ubuntu 26.04.1 host, M7 is **Complete** under the approved human-audible acceptance mode. The inherited-default failure and X11 workaround are documented; the visible menu and Down/Z input response, focus/update/input resumption, PSG sound while focused (stopping when unfocused and returning when refocused), and clean close are confirmed; and the Go 1.24 gates (full tests, frontend/emulator race tests, vet, and CLI build) passed. The alternate objective sink-monitor mode requires active RMS at least 20 dB above idle. Its result remains failed: -39.43 dBFS active versus -40.42 dBFS idle, a 0.99 dB increase. Preserve this as a non-blocking diagnostic failure, not a loopback pass or remaining M7 gate. This does not claim full SMS Test Suite routines, other-machine support, or arbitrary-ROM compatibility. The host-specific override is not to be required on other Ubuntu systems without their own reproduced default failure.

**Completed in this local acceptance run:** The approved ROM SHA-256 was verified. The inherited `EGL_PLATFORM=wayland` default reproduction produced the cgo crash in `glfwCreateWindow` and wrapper exit code 1. With `EGL_PLATFORM=x11`, the visible SMS Test Suite v0.38 menu was captured and visually reviewed; diagnostics showed nonblack frame pixels, enabled display, CPU execution, and frame progression. XTest focus plus Down/Z visibly changed menus and opened Audio Tests; Up was observed as Port1 ButtonUp. The PSG channel 0 test was started; `pactl` showed the emulator stream unmuted at 100% and routed to built-in analog L/R. The user confirmed the PSG sound is audible while the emulator is focused, stops when unfocused, and returns when focus is restored; this is human audible/focus-resume evidence, not an instrumented capture. Separately, the sink-monitor loopback was captured: idle 6.144 s, RMS -40.42 dBFS; active 8.192 s, RMS -39.43 dBFS, peak -30.15 dBFS. Its 0.99 dB active-over-idle margin fails the unchanged 20 dB objective requirement. Focus loss stopped sampled updates; clicking to refocus resumed updates/frame snapshots, and a fresh Down visibly changed selection. Alt+F4 closed the app with `app_exit_code=0`, and no window/process remained within 10 seconds. The headless Go 1.24 gates (full tests, frontend/emulator race tests, vet, and CLI build) passed as recorded elsewhere.

**Still pending (outside this M7 acceptance):** No M7 gate remains for this exact host and approved acceptance mode. The objective sink-monitor result is a non-blocking diagnostic failure; it is not an M7 pass and does not block completion because human listening mode passed. Full SMS Test Suite routines, other platforms, other Ubuntu 26.04 hardware/drivers/desktops, and Ubuntu 24.04 remain unvalidated; this evidence does not establish broad ROM compatibility or cycle accuracy. Bock's Birthday is static and is not interactive proof. The private evidence directory `/tmp/mastersystem-ubuntu26-audio-zl6y7b` was removed after recording these stats; no ROM or evidence is committed.

## Go Specialist Handoff

1. Treat this decision as authoritative. M7 is complete for the approved Ubuntu 26.04.1 host and human-audible acceptance mode; do not reopen it based on the failed objective loopback diagnostic. Before any further Go source or platform-instruction changes, write/update the implementation plan for that work. Plan 09 does not need Ubuntu 24.04 reconciliation as a prerequisite to this M7 decision.
2. State the target precisely: Ubuntu 26.04 LTS, as observed on Ubuntu 26.04.1 GNOME Wayland/XWayland with Intel HD Graphics 620 (`i915`) and NVIDIA GeForce 940MX / driver 580.196.07; pinned Ebitengine v2.9.8 X11/GLX; `EGL_PLATFORM=x11` only for this host's reproduced inherited-wayland crash. Do not claim all Ubuntu 26.04 configurations or infer an active GLX renderer that was not measured.
3. Keep hardware semantics host-independent. The Go specialist/orchestrator owns any README, test, workflow, roadmap/milestone, implementation-plan, and process-record follow-up. Do not add ROMs, broaden compatibility claims, or introduce remote desktop infrastructure. There is no need for a hosted GUI workflow without controlled display/audio devices.
4. Reuse existing focus/audio lifecycle tests. Any evidence automation must be opt-in, local, bounded, and tied to actual screenshot/input and audible/loopback evidence rather than runtime counters alone. Do not make the ignored local ROM a normal CI dependency.
5. Keep headless gates distinct from interactive evidence. The documented menu/input, focus-resume, human-audible audio, and shutdown checks complete M7 for this host; do not treat them as proof of full ROM-suite routine coverage or broad platform compatibility.

## References

- [Ubuntu release lifecycle](https://ubuntu.com/about/release-cycle)
- [Ebitengine v2.9 release notes](https://ebitengine.org/en/documents/2.9.html)
- [Ebitengine v2.9.8 GLFW backend](https://github.com/hajimehoshi/ebiten/tree/v2.9.8/internal/glfw)
- [Current Ebitengine install guide](https://ebitengine.org/en/documents/install.html) (currently v2.10; pinned v2.9.8 requirements apply here)
- [SMS Test Suite v0.38 ROM decision and prior observations](../rom-decisions/2026-12-06-sms-test-suite-v0.38.md)
## Playback focus indicator

On MARCIO-DIAS under Xvfb with process-local `EGL_PLATFORM=x11`, run Grimoires in standalone Play and in a disposable workspace through Emulator → Build & Play. Transfer focus to another X11 window, return, then repeat. Both windows showed a dimmed frame with a centered pause badge. Captures 700 ms apart while unfocused matched pixel for pixel. Workspace controls kept their normal appearance. After resizing to 960×720, refocusing restored the game colors and Right moved the traveler. Both sessions closed through WM_DELETE_WINDOW. This check covered rendering and input without speaker verification.

In a second run, choose Pause while playing. Click the disabled Restart control, visit Log, return to Emulator, then move focus away and back. Captures after tab and focus changes matched the original manually paused workspace pixel for pixel. Play resumed the session and Restart started a fresh one. The [manual pause capture](../images/paused-workspace.png) uses the bundled Grimoires example.
