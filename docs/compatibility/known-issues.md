# M8 Known Accuracy and Test Evidence

**Date:** 2026-12-06
**Target profile:** North American SMS II / NTSC, 315-5246 VDP, Mode 4, 192-line output, standard two-button controllers, mono SMS PSG.

This is an evidence record, not a general compatibility statement. The [M8 milestone plan](../milestones/08-compatibility-regression-release-readiness.md) and [controlling hardware decision](../hardware-decisions/08-compatibility-regression-release-readiness.md) define scope and evidence labels. The [M8 ROM permission review](../rom-decisions/2026-12-06-m8-existing-rom-fixtures.md) authorizes only the two exact local fixtures for optional testing; it is not runtime evidence. See also the [Ubuntu platform decision](../platform-decisions/ubuntu-desktop.md) and [README](../../README.md).

## Fresh M8 Automated Gates

The following fresh run used **Go 1.27.4**, from the repository root. All listed commands passed. The focused package test command reported `internal/audio` as `[no test files]`; it has no direct package tests. These results establish only the behaviors exercised by the named tests below.

| Command | Result |
| --- | --- |
| `go test -count=1 ./...` | Passed. |
| `go vet ./...` | Passed. |
| `go build ./cmd/mastersystem` | Passed. |
| `go test -count=1 ./internal/cpu/z80 ./internal/cartridge ./internal/bus ./internal/memory ./internal/emulator ./internal/vdp ./internal/input ./internal/psg ./internal/audio ./internal/frontend ./cmd/mastersystem` | Passed; `internal/audio` reported `[no test files]`. |
| `go test -race -count=1 ./internal/vdp ./internal/input ./internal/emulator ./internal/frontend` | Passed. |

The automated gate run did not test a ROM or desktop runtime. These commands do not establish GUI startup, visible rendering, human-audible audio, ROM behavior, or desktop/platform acceptance. Separate M8 launch attempts are recorded below; they do not upgrade the automated gates or establish completed ROM tests.

## Claim-to-Test Matrix

| Area | Named source/test anchors and behavior exercised | Boundary not established |
| --- | --- | --- |
| CPU | [`internal/cpu/z80/cpu_test.go`](../../internal/cpu/z80/cpu_test.go): `TestBaseLDAndHALTOpcodesAgainstOracle`, `TestAllEDOpcodeSemanticsAndTimingAgainstOracle`, `TestAllCBOpcodeSemanticsAgainstOracle`, `TestAllIndexedCBOpcodeSemanticsAgainstOracle`, `TestAllOrdinaryDDFDSuffixesAgainstIndependentOracle`, `TestArithmeticFlagsAndConditionalTiming`, and interrupt/timing tests. Synthetic instruction state, opcode semantics, selected flags, transaction ordering, and T-state totals are checked against test oracles. | Instruction-stepped execution is not bus-cycle timing. Tests do not establish mid-instruction interrupt sampling, wait states, exact CPU/VDP races, or physical-chip equivalence. Documented flag approximations and the deterministic IM 0 acknowledge default remain policy/accuracy limits. |
| Cartridge, memory, and bus | [`internal/cartridge/cartridge_test.go`](../../internal/cartridge/cartridge_test.go): supported raw sizes, header-independent loading, size rejection, mirroring, Sega mapper banking. [`internal/memory/ram_test.go`](../../internal/memory/ram_test.go): RAM mirroring and reset. [`internal/bus/system_test.go`](../../internal/bus/system_test.go): memory/I/O routing, mapper/RAM overlap, reset mapping, and absent port-handler behavior. | Does not establish every mapper, dump/banking convention, save feature, checksum/header validation, electrical bus behavior, or commercial-ROM compatibility. Only implemented image-size and Sega-mapper behavior is in scope. |
| Machine lifecycle and timing | [`internal/emulator/contracts_test.go`](../../internal/emulator/contracts_test.go): `TestSMSIINTSCProfileUsesExactIntegerTiming`, `TestMachineStepUsesExactTicksAndStableDeviceOrder`, IRQ boundary tests, reset/replay, and overflow preflight. Exercises the selected integer clock ratios, instruction-step device advancement order, reset, deterministic replay, and selected interrupt handoff. | Correct aggregate tick totals do not establish intra-instruction bus timing, physical scheduling, wait states, or exact device races. Only the selected SMS II / NTSC profile is covered. |
| VDP and counters | [`internal/vdp/vdp_test.go`](../../internal/vdp/vdp_test.go): `TestVCounterSequenceAndFrameWrap`, `TestHCounterLatchResetCaptureAndStability`, rendering, raster timing, and interrupt cases. [`internal/emulator/machine_vdp_test.go`](../../internal/emulator/machine_vdp_test.go) checks machine frame tracking, mirrored VDP ports, and IRQ handoff; [`internal/emulator/machine_input_test.go`](../../internal/emulator/machine_input_test.go) checks counter mirrors and instruction-boundary sampling. | Tests establish the selected deterministic NTSC sequence and `pixel >> 1` H-latch approximation, not physical H-counter accuracy, cycle-exact counter/register races, VRAM contention, optics/lightgun coordinates, other VDPs, regions, or display modes. |
| Input | [`internal/input/ports_test.go`](../../internal/input/ports_test.go): active-low buttons, independent controllers, read mirrors, control direction/latches, effective TH transitions, and reset. [`internal/emulator/machine_input_test.go`](../../internal/emulator/machine_input_test.go): controller/system-port routing, counter mirrors, TH forwarding, CPU IN/OUT routing, and reset. | Covers standard SMS II controller behavior only. Pause/NMI, lightguns, optional peripherals, cartridge CONT, electrical contention/open-bus behavior, and original-model reset behavior are deferred or outside the target. |
| PSG and audio | [`internal/psg/psg_test.go`](../../internal/psg/psg_test.go): latch protocol, tone/noise behavior, exact sample timing, chunking invariance, one-second sample count, drain, and reset/replay. [`internal/emulator/machine_psg_test.go`](../../internal/emulator/machine_psg_test.go): mirrored writes, step ordering, audio draining without time advancement, reset/replay. [`internal/frontend/frontend_test.go`](../../internal/frontend/frontend_test.go): bounded PCM queue, silence on underrun/unfocused reads, queue lifecycle, and concurrent producer/reader behavior. `internal/audio` has no test files. | Synthetic PCM/queue behavior is not evidence of audibility, analog fidelity, clipping behavior, acoustic quality, or host audio routing. Cycle-timed writes, alternate PSGs, YM2413/FM, and stereo are not claimed. |
| Frontend and CLI | [`internal/frontend/frontend_test.go`](../../internal/frontend/frontend_test.go): whole-instruction pacing, fresh frames, focus loss/resume ordering, frame conversion/geometry, input composition, audio queue, and diagnostics. [`cmd/smsemulator/main_test.go`](../../cmd/smsemulator/main_test.go): the historical GUI command argument/help tests, now opt-in with the `desktop` build tag. | The GUI command tests are not part of headless verification. Headless tests and a successful CLI build do not test a window, actual display/input devices, audible output, a ROM launch, clean interactive shutdown, or platforms other than the separately documented M7 host. CLI tests do not establish successful game execution. |

The full and focused test commands and the race slice above passed during this fresh run. Presence of a test function is not itself a result; the statements in the matrix are limited to the cases those tests exercise.

## Known Accuracy Limits and Disposition

These are documented limitations or deferred features, **not newly confirmed regressions**. No new confirmed M8 source defect or fix is recorded in this evidence.

| Item | Status and disposition |
| --- | --- |
| CPU scheduling and flags | **Known limitation / deferred accuracy.** The CPU is instruction-stepped; per-bus-cycle effects, mid-instruction interrupt sampling, wait states, and exact races are not modeled. Non-indexed `BIT n,(HL)` uses an operand-derived F3/F5 approximation rather than hidden MEMPTR/WZ state. The `$FF` IM 0 acknowledge value is deterministic emulator policy, not a measured electrical value. Keep claims to tested instruction semantics and aggregate timing; no M8 expansion to cycle-accurate behavior is authorized. |
| VDP profile and counters | **Bounded profile / approximation.** Target only the selected 315-5246 NTSC Mode 4, 192-line active output. H capture samples `pixel >> 1` at an instruction-step boundary. Other VDP/model/region/mode behavior, exact intra-scanline effects, VRAM contention, physical reset values, analog/composite output, borders/sync, CRT calibration, and lightgun optics are not modeled or claimed. |
| Cartridge and software | **Supported subset / deferred.** Raw image acceptance and the Sega mapper do not imply support for all sizes, mappers, banking conventions, dump formats, save behavior, checksums/headers, or commercial/homebrew software. Unsupported behavior remains outside the compatibility claim; it is not classified as a regression merely because it is not implemented. |
| Input and peripherals | **Supported subset / deferred.** Standard two-pad SMS II controller paths are covered. Pause/NMI, lightguns, 3D glasses, sports controllers, cartridge CONT, electrical contention/open bus, and original-model reset behavior are outside the current profile. |
| PSG and audio | **Digital output / deferred fidelity.** The implementation produces deterministic mono PCM. This does not claim analog SMS II output-stage fidelity, modeled high-volume clipping, alternate PSG variants, YM2413/FM, Game Gear stereo, cycle-timed writes, host-independent acoustic quality, or audible output from automated tests. |
| Frontend platform | **Host-specific observation only.** M7 and M8 ROM smoke observations apply only to the inspected Ubuntu 26.04.1 GNOME Wayland/XWayland host and hardware, using the documented `EGL_PLATFORM=x11` workaround. Other Ubuntu configurations, operating systems, drivers, and audio setups remain unverified. |

## Command-Line Use Without a Desktop Session

**Original goal.** `smsengine` should offer scripted ROM build and asset commands without opening a window or requiring `DISPLAY` or `WAYLAND_DISPLAY`, while still providing the workspace and editors. The standalone `smsemulator` is always a GUI application. Earlier builds placed CLI and GUI commands in a process that imported Ebitengine before command dispatch.

**Observed error before the split.** On `MARCIO-DIAS` (Linux/amd64, Go 1.27.4), a directly built binary failed before command dispatch with both display variables unset, including for `--help`. The full test suite also failed for packages that import Ebitengine. The observed output was:

```text
glfw: X11: The DISPLAY environment variable is missing: a platform-specific error occurred
panic: glfw: The GLFW library is not initialized: the GLFW library is not initialized
```

Ebitengine v2.9.8 initializes its UI and GLFW backend during package initialization. That occurs before `main` can choose a scripted command, so a handler that never opens a window still required a display. This frontend startup issue did not involve emulated hardware or ROM compatibility.

**Current design.** The display-free CLI is a separate `smsengine-cli` application. It imports `internal/smsenginecli` and has no Ebitengine or frontend dependency. `smsengine-gui` imports only the GUI application package and exposes workspace, gallery, editor, and playback commands. The combined `smsengine` command imports both packages and dispatches in-process, preserving the original integrated command surface. Because the combined app includes Ebitengine, it requires a graphical session even for `--help` and CLI subcommands. Use `smsengine-cli` for display-free commands and tests; use `smsengine` for final integrated validation in a desktop session. `smsemulator` remains GUI-only; do not run its tests headlessly.

The former `scripts/go-desktop` dependency patch and wrapper have been removed. `smsengine-cli` checks run directly with `DISPLAY` and `WAYLAND_DISPLAY` unset. All four executables can be compiled without running them; combined or GUI command behavior must be validated in a desktop session. On the recorded Ubuntu host, `EGL_PLATFORM=x11` remains a host-specific window-startup workaround. See the [startup decision](../frontend-decisions/31-smsengine-startup.md) and [M46 verification record](../milestones/46-frontend-guide-and-verification.md).

## Bounded M7 ROM and Host Observations

The following observations are separated by run date and evidence type. They do not establish broad compatibility. Permission and exact fixture handling are documented separately in the [M8 ROM permission review](../rom-decisions/2026-12-06-m8-existing-rom-fixtures.md); host details and acceptance scope are in the [Ubuntu platform decision](../platform-decisions/ubuntu-desktop.md).

### Earlier M8 launch attempts (2026-12-06)

- The optional fixtures were rechecked against their expected SHA-256 values and Git-ignore status before launch. The target was the same Ubuntu 26.04.1 GNOME Wayland/XWayland host; launches used `EGL_PLATFORM=x11 MASTERSYSTEM_DIAGNOSTICS=1` as the documented host-specific workaround.
- SMS Test Suite v0.38 was launched with `go run ./cmd/mastersystem testdata/roms/SMSTestSuite-v0.38.sms`. One full-interaction attempt exceeded the 120-second wrapper and ended with status 137. Subsequent launches, including a user-reported run with output redirected to a private log, exited with `app_exit_code=0` after clean close. The shared terminal result confirms process exit only; it does not expose the redirected visual/audio observations. The later user report below supplies direct confirmation that the planned menu/input smoke behaved as expected; no suite routine is claimed complete.
- Bock's Birthday 2007 v1.00 was launched with `go run ./cmd/mastersystem testdata/roms/BocksBirthday2007-SMS-1.00.sms` and exited with status 0. The later user report below confirms the planned smoke behaved as expected; no visible gameplay response is claimed for its static slideshow.
- These initial attempts alone did not establish the interactive outcomes later reported by the user. No fresh M8 audio audibility or objective loopback measurement is claimed; the human-confirmed audio and failed loopback evidence below are from M7.

### M8 interactive smoke attempt (2026-12-06)

- **Host/session:** same Ubuntu 26.04.1 GNOME Wayland/XWayland host described in the platform decision; current environment reported `XDG_SESSION_TYPE=wayland`, `DISPLAY=:0`, `WAYLAND_DISPLAY=wayland-0`, and inherited `EGL_PLATFORM=wayland`. The documented `EGL_PLATFORM=x11` override was not applied because neither ROM was launched.
- **Bounded evidence-tool check:** `command -v` found no `xdotool`, `xte`, `ydotool`, `xautomation`, `xvkbd`, `ffmpeg`, `scrot`, `xwd`, `gnome-screenshot`, `spectacle`, `flameshot`, `grim`, or `wf-recorder`. X11 root-window inspection was available with `xwininfo`; `libXtst.so.6` and the XTest extension were available on the display (`display=True xtest=True version=0`), but no input events were sent. The one ImageMagick capture attempt, `import -window root "$evidence_dir/desktop.png"`, failed with `missing an image filename`. The GNOME screenshot call, `gdbus call --session --dest org.gnome.Shell.Screenshot --object-path /org/gnome/Shell/Screenshot --method org.gnome.Shell.Screenshot.Screenshot false false "$evidence_dir/desktop.png"`, failed with `org.freedesktop.DBus.Error.AccessDenied: Screenshot is not allowed`. No screenshot was produced or reviewed. The empty private temporary directory used for this check was removed.
- **SMS Test Suite v0.38:** blocked before launch because a screenshot/visual inspection path was unavailable. The exact M8 run command, `EGL_PLATFORM=x11 MASTERSYSTEM_DIAGNOSTICS=1 go run ./cmd/mastersystem testdata/roms/SMSTestSuite-v0.38.sms`, was **not run**. Per-launch `git check-ignore` and `sha256sum` preflight was therefore **not run**; the digest in the historical fixture record is not a fresh preflight. No window/menu visibility, Down-to-Audio-Tests response, Z submenu response, updated runtime diagnostics, input effect, or process exit was observed. Clean close is not applicable because no process was started. No individual suite routine was run.
- **Bock's Birthday 2007 v1.00:** blocked for the same reason before launch. The exact M8 run command, `EGL_PLATFORM=x11 MASTERSYSTEM_DIAGNOSTICS=1 go run ./cmd/mastersystem testdata/roms/BocksBirthday2007-SMS-1.00.sms`, was **not run**. Per-launch `git check-ignore` and `sha256sum` preflight was **not run**; the digest in the historical fixture record is not a fresh preflight. No title/pattern visibility, controlled Z press/release, updated Port 1 diagnostics, visible input response/no-response, or process exit was observed. Clean close is not applicable because no process was started.
- **Result and evidence boundary at that point:** the assistant's attempt was blocked before launch, so it produced no M8 ROM smoke result. The later user-reported outcomes are recorded separately below. The historical M7 observations remain distinct from those M8 results.

### User-reported M8 smoke results (2026-12-06)

- The user reports that both planned ROM smoke procedures were successful and that the emulator responded as expected. These are user-observed M8 results on the inspected Ubuntu 26.04.1 host, using the documented X11 override. No screenshot was retained; the earlier screenshot-tooling failure above describes the assistant's attempt and is superseded as a blocker by the user's direct visual confirmation.
- **SMS Test Suite v0.38:** the user reports the visible menu/input smoke behaved as expected. This covers menu navigation only; no individual suite routine or pass oracle is reported as completed. The separate terminal notification reported `app_exit_code=0` for an SMS Test Suite launch. No fresh M8 human-audible or objective loopback result is claimed.
- **Bock's Birthday 2007 v1.00:** the user reports the fixture behaved as expected under its smoke procedure. The expected scope is visible title/pattern and controller-state response to the controlled key; the static slideshow is not expected to show a gameplay change. The active terminal reports the Bock's Birthday command exited with code 0. This is not interactive-game compatibility evidence.
- These results are limited to the two exact authorized fixtures and the named host. They do not establish full suite completion, arbitrary-ROM compatibility, or support for other platforms. Fixture permissions and expected hashes are in the [M8 ROM permission review](../rom-decisions/2026-12-06-m8-existing-rom-fixtures.md); that curator verification is separate from fresh per-run hash preflight.

### SMS Test Suite v0.38 (M7 observations)

- Local fixture: `testdata/roms/SMSTestSuite-v0.38.sms`, SHA-256 `edbe62071e94cbd10faa51f9035159f36b1b2fae8e3e4bec2a0f20848d877ebb`.
- M7 observed a visible main menu. With focus, Down moved selection to Audio Tests and Z opened that submenu. This is menu/input smoke only; no individual routine or pass oracle was completed. The earlier pre-counter black-screen observation is superseded only for the later visible menu boot.
- On the exact M7 Ubuntu host, the user confirmed sound while focused, silence while unfocused, and sound returning after refocus. Separately, sink-monitor RMS was -40.42 dBFS idle and -39.43 dBFS active, a 0.99 dB increase that failed the 20 dB objective threshold. Human listening and objective loopback remain distinct evidence; the loopback result is not a pass.
- These results are historical; no ROM was launched in the M8 Go 1.27.4 run.

### Bock's Birthday 2007 v1.00 (M7 observations)

- Local fixture: `testdata/roms/BocksBirthday2007-SMS-1.00.sms`, SHA-256 `aabf0681d0291a7ce772ecec99ac05b2497b40dd403815b766a75b75902e7a56`.
- M7 observed title/pattern video from this static slideshow and diagnostic Port 1 transitions during a controlled Z press/release, with no visible response to input. This is not interactive-game compatibility evidence; generated or consumed audio was not an audibility check.
- This result is historical; no ROM was launched in the M8 Go 1.27.4 run.

The M7 desktop acceptance is limited to the exact Ubuntu 26.04.1 GNOME Wayland/XWayland host recorded in the platform decision, including its reproduced inherited `EGL_PLATFORM=wayland` failure and host-specific `EGL_PLATFORM=x11` workaround. The limited M8 launch attempts above also used this same host and workaround; they do not establish support for other hosts or turn the M7 observations into fresh M8 acceptance evidence.

## Claim Boundary

Fresh M8 evidence supports that the listed automated tests, static analysis, and CLI build passed with Go 1.27.4. It does not support a claim that the emulator is generally SMS-compatible, that any ROM passed, that the SMS Test Suite completed, or that desktop graphics/audio work on an untested system. Keep implementation limits, synthetic test results, exact ROM observations, and host acceptance as separate evidence classes.
