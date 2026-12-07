# Milestone 8: Compatibility, Regression, and Release Readiness

**Status:** Complete, as recorded by the [roadmap](../roadmap.md).
**Hardware decision record:** [Compatibility, regression, and release-readiness decisions](../hardware-decisions/08-compatibility-regression-release-readiness.md)
**Roadmap:** [M8 checklist and exit criteria](../roadmaps/v1.0.0.md#8-compatibility-regression-and-release-readiness)
**Outcome records:** [Known-accuracy and test evidence](../compatibility/known-issues.md) and [M8 process record](../process/milestones/08-compatibility-regression-release-readiness.md).
**Prior evidence:** [M7 Ubuntu host acceptance](../platform-decisions/ubuntu-desktop.md), [SMS Test Suite v0.38 record](../rom-decisions/2026-12-06-sms-test-suite-v0.38.md), [Bock's Birthday record](../rom-decisions/2026-12-06-m7-visible-boot-rom.md), [M8 fixture permission review](../rom-decisions/2026-12-06-m8-existing-rom-fixtures.md), and [M7 runtime diagnosis](../runtime-diagnostics/2026-12-06-m7-sms-test-suite-black-screen.md).

## Purpose and Roadmap Relationship

M8 is recorded Complete after fresh Go 1.27.4 test, vet, race, and build gates passed, the known-accuracy evidence was documented, both planned authorized-ROM smoke procedures were confirmed by the user as behaving as expected, and the README workflow was checked. The SMS Test Suite result is menu/input smoke only, with no routine completion or pass oracle; the Bock result is static title/pattern and controller smoke, not gameplay compatibility. Claims remain limited to the two authorized fixtures and the inspected Ubuntu host: no arbitrary-ROM or additional-platform claim is made. There is no fresh M8 audio evidence; the historical M7 loopback measurement failed its objective threshold. See the [known-accuracy and test evidence](../compatibility/known-issues.md) and [M8 process record](../process/milestones/08-compatibility-regression-release-readiness.md). The [controlling hardware decision](../hardware-decisions/08-compatibility-regression-release-readiness.md) continues to govern scope, evidence labels, and ROM handling.

## Scope and Explicit Non-Goals

In scope:

- Fresh, uncached synthetic test, vet, and build results using Go 1.24 or newer, with focused subsystem and race checks when relevant.
- Inspection of test-to-claim coverage across CPU, cartridge/memory/bus, machine timing, VDP, input, PSG/audio, frontend, and CLI.
- Optional manual smoke runs of the exact two already authorized, ignored local fixtures. Their absence must never break synthetic tests, CI, or builds.
- A maintained known-issues and known-accuracy record, with reproducible cases and explicit dispositions for confirmed defects.
- README build, test, and one-ROM run-instruction validation, and an evidence-bounded compatibility summary.

Not in scope:

- New hardware profiles, regions, VDP modes, peripherals, cycle-accurate scheduling, or general commercial-ROM compatibility claims.
- Full SMS Test Suite routine completion. The suite has only reached menu/input smoke; individual routines and pass oracles are unverified. Any proposed routine-level expansion requires a separate explicit scope decision before work.
- New ROM searches, downloads, binary creation/acquisition, fixture redistribution, or adding ROM dependencies to tests/CI. No binary acquisition is authorized by M8.
- A release artifact, versioning policy, distribution-platform matrix, or additional platform acceptance. Decide these only if an actual release is separately brought into scope.
- Treating generated PCM, queue consumption, or sink routing as audibility; treating M7 historical commands as fresh results; or treating a failed diagnostic as a pass.

## Prerequisites and Dependencies

- M0-M7 are recorded complete in the roadmap; M8 must preserve their bounded profile and existing public contracts.
- The controlling [M8 hardware decision](../hardware-decisions/08-compatibility-regression-release-readiness.md), [architecture](../architecture.md), README, existing package tests, and ROM provenance ledger are the source of truth.
- Use Go 1.24 or newer. Required synthetic gates are host-independent and must run without a ROM, window, GPU, physical audio device, or host-specific EGL override.
- The two optional local fixtures are ignored and may be absent: `testdata/roms/SMSTestSuite-v0.38.sms` and `testdata/roms/BocksBirthday2007-SMS-1.00.sms`. Keep ROM permission/provenance separate from emulator results.

## Ordered Implementation and Verification

### 1. Establish a fresh M8 baseline

Inspect the current test files and relevant implementation surfaces named by the [hardware decision](../hardware-decisions/08-compatibility-regression-release-readiness.md). Record the Go version, date, exact commands, and actual outcomes in the M8 evidence package; do not copy old pass statements as current results. Run from the repository root:

```sh
go test -count=1 ./...
go vet ./...
go build ./cmd/mastersystem
```

**Deliverable:** dated baseline results, including any failures and their scope. A missing optional ROM or audio device is not a synthetic-gate failure. Do not repair unrelated failures or infer compatibility from a passing build.

**Verification:** all three commands pass freshly, or each failure is preserved with exact output and handed to the owning specialist before any readiness claim.

### 2. Verify synthetic subsystem claims and targeted regressions

Map each intended compatibility statement to its exact test cases and owning package. Run focused uncached tests across existing CPU, cartridge, bus, memory, machine, VDP, input, PSG/audio, frontend, and CLI tests:

```sh
go test -count=1 ./internal/cpu/z80 ./internal/cartridge ./internal/bus ./internal/memory ./internal/emulator ./internal/vdp ./internal/input ./internal/psg ./internal/audio ./internal/frontend ./cmd/mastersystem
```

Check that tests remain synthetic and host-independent, particularly instruction state/timing and ordered effects; supported cartridge size/mapper and bus boundaries; deterministic machine/reset/timing; Mode 4 rendering, counters and IRQs; controller routing; PSG sample timing/drain/reset; frontend pacing/focus/audio queue contracts; and CLI errors. Treat test source presence as coverage intent, not a result. Identify gaps only within the approved profile and add the smallest deterministic test needed to support a concrete claim.

When a concurrency-sensitive defect or change is in scope, run the established race slices:

```sh
go test -race -count=1 ./internal/vdp ./internal/input ./internal/emulator ./internal/frontend
```

**Deliverable:** a claim-to-test matrix in the M8 evidence/known-accuracy record, including untested boundaries.

**Verification:** focused tests pass uncached; applicable race checks pass. No ROM file or desktop backend is needed for either gate.

### 3. Record known inaccuracies and confirmed issues

Create or maintain `docs/compatibility/known-issues.md` as the M8 issue and known-accuracy record. Seed it with the controlling decision's bounded caveats: instruction-step CPU/device scheduling and CPU flag approximations; selected 315-5246 NTSC Mode 4 profile and H-counter approximation; supported cartridge mapper/image limits; standard SMS II controller-only behavior; digital mono PSG versus analog fidelity; and the Ubuntu-specific M7 frontend observation. For each newly observed issue, record status (confirmed, unverified, fixed, or deferred), affected profile, exact reproduction, expected versus actual behavior, evidence class, impact/claim boundary, disposition, and a link to the regression test or reason a fix/test is deferred. Do not relabel an intentional limitation as a newly fixed bug.

For each confirmed, in-scope defect, the Go Implementation Specialist should first reproduce it with a minimal synthetic test where practical, then make the narrowest fix in the owning package and add a co-located regression test. If only a ROM exposes the issue, preserve its exact hash, setup, repeatable steps, host, expected/observed result, and disposition; a ROM observation alone is not an automated regression test. Run the focused owning-package test immediately after the change, then rerun the full M8 gates from Step 1 and relevant race checks. Do not bundle unrelated repairs or expand hardware scope to erase documented deferred behavior.

**Deliverable:** reviewed known-issues/accuracy record and regression tests for every confirmed fix.

**Verification:** every fixed issue has a passing reproducer/regression test and required fresh gates; unresolved issues remain visible and bounded in the record.

### 4. Perform optional exact-hash ROM smoke checks

These are manual, optional local observations, separate from the mandatory synthetic gates. First confirm the fixture exists, is ignored, and matches its expected digest. Do not download or replace it if missing or mismatched; record the check as unavailable/blocked and refer any proposed additional ROM-based work to the Legal ROM Curator.

```sh
git check-ignore testdata/roms/SMSTestSuite-v0.38.sms testdata/roms/BocksBirthday2007-SMS-1.00.sms
sha256sum testdata/roms/SMSTestSuite-v0.38.sms testdata/roms/BocksBirthday2007-SMS-1.00.sms
```

Expected SHA-256 values:

- SMS Test Suite v0.38: `edbe62071e94cbd10faa51f9035159f36b1b2fae8e3e4bec2a0f20848d877ebb`
- Bock's Birthday 2007 v1.00: `aabf0681d0291a7ce772ecec99ac05b2497b40dd403815b766a75b75902e7a56`

For each present, matching fixture, keep logs/screenshots in a private temporary directory and record title/release, local filename, digest, command, date, host/session and relevant configuration, exact action sequence, observations, and limitations in a ROM result section separate from its rights/provenance record. On the M7 host, preserve and record the inherited `EGL_PLATFORM` first; use `EGL_PLATFORM=x11` only for the already documented Ubuntu 26.04.1 inherited-Wayland failure. Do not generalize this override to other systems. On other hosts, use their normal environment and report that configuration.

SMS Test Suite procedure:

1. Launch the exact verified file with `MASTERSYSTEM_DIAGNOSTICS=1 go run ./cmd/mastersystem testdata/roms/SMSTestSuite-v0.38.sms` (prefix `EGL_PLATFORM=x11` only under the documented M7 host condition).
2. Verify a human-visible main menu, focus the window, press Down once and verify selection moves to Audio Tests, then press Z and verify the submenu opens. Record visible response as menu/input smoke only.
3. If checking audio, run the same documented PSG test and record human listening separately from instrumentation. M7's user-confirmed audible sound while focused, stopping while unfocused and returning on refocus is historical M7 evidence. The separate sink-monitor result, -40.42 dBFS idle versus -39.43 dBFS active (0.99 dB delta), failed the 20 dB objective threshold. Preserve that as a failed objective diagnostic, not an audio pass or an M8 gate; a fresh M8 run must not inherit either result as if newly observed.
4. Close the window cleanly, record process exit, and state explicitly that complete SMS Test Suite routines and their pass oracles remain unverified. Do not infer suite completion from menu access.

Bock's Birthday procedure:

1. Launch the exact verified file with `MASTERSYSTEM_DIAGNOSTICS=1 go run ./cmd/mastersystem testdata/roms/BocksBirthday2007-SMS-1.00.sms` (same host-specific EGL condition as above).
2. Verify and record visible title/pattern output. Send one controlled Z press/release while focused and, if diagnostics are available, record the Port 1 state transitions.
3. Record that this is a static slideshow and that the observed input had no visible response. It is not interactive compatibility evidence. Audio generation or queue consumption is not an audibility observation.
4. Close cleanly and record the exit result.

**Deliverable:** separate per-image M8 smoke entries, or an explicit unavailable result if fixtures are absent. Do not commit fixtures or transient evidence, and never make tests, CI, or builds depend on them.

**Verification:** hashes match before execution; each run follows the stated actions; evidence does not overstate menu/input, audio, or compatibility; fixtures remain ignored.

### 5. Validate README build, test, and run instructions

Review [README.md](../../README.md) against `go.mod`, the CLI, Ebitengine v2.9.8 requirements, the Linux native prerequisites, and the bounded host-specific workaround. From the repository root, execute its documented commands afresh:

```sh
go test -count=1 ./...
go vet ./...
go build ./cmd/mastersystem
```

For the run instruction, use only a present exact-hash authorized local fixture from Step 4, with the appropriate host-specific environment if applicable; verify startup and clean close and record the command. No ROM is bundled. If no authorized fixture is present, record ROM launch validation as unavailable rather than downloading a binary or making the ordinary build/test workflow depend on one. Keep release artifact, version, and platform matrix decisions out of this step unless a separately approved actual release is added to scope.

**Deliverable:** README accuracy check and fresh command/run results in the M8 evidence record; update README only for a demonstrated mismatch within M8 scope.

**Verification:** documented build/test commands pass and documented run syntax is exercised with an authorized fixture when available; any unavailable run is explicit. No binary packaging or new platform claim is implied.

### 6. Assemble bounded evidence and hand off for assessment

The Go Implementation Specialist provides the fresh command results, claim-to-test mapping, issue/accuracy record, any regression tests/fixes, and optional per-ROM observations. The M7 human-audio confirmation and failed objective loopback remain distinct historical evidence; the old pre-counter black-screen result remains historical and is superseded only for the later Test Suite menu boot, not erased. Bock's lack of visible input response remains explicit. Clearly separate synthetic test results, exact ROM observations, and host acceptance; do not use an unqualified “SMS compatible” claim.

The Orchestrator writes `docs/process/milestones/08-compatibility-regression-release-readiness.md` after specialist work, recording actual sequence, artifacts, outcomes, blockers, and validation without claiming unrun checks. The Roadmap Tracker then performs a fresh assessment against every M8 checklist item and exit criterion and changes roadmap status only if evidence satisfies them. Do not pre-mark M8 complete in this plan.

**Deliverable:** complete M8 evidence package, process record, and fresh Roadmap Tracker assessment.

**Verification:** process record links actual artifacts/results; tracker assessment is based on current evidence and preserves M8 status if any criterion remains unmet.

## Decisions and Assumptions to Resolve

- No hardware or scope decision blocks the bounded M8 work. Keep the approved North American SMS II / NTSC profile fixed.
- Full SMS Test Suite routines are unverified and are not silently included. Any proposal to claim routine-level coverage must first name the routine, run conditions, pass oracle, and evidence artifact for approval.
- Before any additional ROM-based compatibility work or candidate selection, hand off to the **Legal ROM Curator** for rights/provenance review. Do not acquire any binary unless that separate permission workflow explicitly approves it; M8 itself grants no acquisition permission.
- No user decision is needed for the planned bounded work. A user/product decision is required before adding actual release artifacts, a release version policy, or distribution-platform claims; those are not currently in scope.

## Risks and Boundaries

- Existing test source, roadmap history, and M7 pass records are not fresh M8 results. Record only commands actually run and their outcomes.
- Synthetic tests establish only their named invariants and selected policies, not physical-chip equivalence or arbitrary ROM behavior.
- ROM launch, visible output, input delivery, PCM generation, audible sound, and completed test routines are distinct evidence. Report each independently.
- M7's human-confirmed audio behavior is accepted for that exact host under the approved evidence mode; the 0.99 dB loopback delta is a failed objective diagnostic. Neither should be rewritten as a different evidence type, and objective loopback is not a new M8 gate.
- Ubuntu evidence remains specific to Ubuntu 26.04.1 GNOME Wayland/XWayland on the inspected host. The `EGL_PLATFORM=x11` workaround is host-specific; no other platform is implied.
- Deferred CPU timing/flags, VDP timing, cartridge, peripheral, and audio-accuracy limits are known boundaries, not automatic M8 blockers. A newly confirmed defect must still be recorded and dispositioned.
- No ROM binaries or transient evidence enter version control; missing local fixtures do not invalidate host-independent gates.

## Specialist Handoffs

1. **Go Implementation Specialist:** inspect and run the synthetic gates; maintain the issue/accuracy record; implement only confirmed in-scope fixes with co-located regression tests; validate README commands and optional existing-fixture smoke runs.
2. **Legal ROM Curator:** review any proposed additional ROM-based compatibility test before candidate use or acquisition. Binary acquisition remains prohibited unless that separate permission workflow approves it.
3. **Architecture Specialist:** consult only if evidence exposes a genuinely unresolved hardware contract; do not use M8 to broaden profile or timing semantics implicitly.
4. **Orchestrator:** after implementation and verification, write the M8 process record with actual outcomes and limitations.
5. **Roadmap Tracker:** make a fresh checklist/exit-criteria assessment after the process evidence exists; preserve current status unless all gates are supported.

## Completion Criteria

M8 may be assessed complete only when:

- Fresh uncached `go test -count=1 ./...`, `go vet ./...`, and `go build ./cmd/mastersystem` pass, with applicable focused and race tests recorded.
- Automated CPU/device behavior and coverage boundaries are tied to named synthetic tests that require no ROM or host device.
- Known inaccuracies and any confirmed issues have reproducible cases and dispositions; every confirmed fix has regression coverage and its focused/full validation passes.
- Compatibility statements are bounded by exact synthetic, per-ROM, and host evidence. Optional ROM outcomes or unavailability are recorded independently, with exact hashes checked before any run; no suite-routine completion is claimed without routine-level evidence.
- README build/test/run instructions are checked against the actual project and fresh commands; a run is validated with an authorized local fixture when available, with unavailable evidence stated rather than obtained through unauthorized acquisition.
- The Orchestrator's process record and a fresh Roadmap Tracker assessment are complete. No new ROM binaries, unapproved hardware scope, or unsupported release/platform commitments are introduced.