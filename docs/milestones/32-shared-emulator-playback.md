# Milestone 32 — Share emulator and playback code

## Goal and scope

Make the same ROM loading and playback implementation available to `mastersystem` and `smsengine` under the [v1.5.0 roadmap](../roadmaps/v1.5.0.md#32-share-emulator-and-playback-code). Preserve the standalone command's documented launch, controls, and diagnostics. Provide `smsengine play <rom-file>` as a minimal entry to in-process playback and establish the production startup path for scriptable commands. M33 owns authoring command migration and M34 owns workspace controls and build-and-play integration.

## Prerequisites

The [M30 design](../rom-development/30-smsengine-design.md) defines package boundaries and workflow. The [M31 artifact plan](../implementation-plans/31-smsengine-artifact-plan.md) assigns files and verification. Follow the [startup decision](../frontend-decisions/31-smsengine-startup.md), [playback decision](../frontend-decisions/32-shared-emulator-playback.md), and existing [hardware architecture](../architecture.md).

## Work and verification

1. Plan the shared loader and session extraction. Identify existing behavior to preserve, specify the shell and session lifecycle, and trace the timing, input, video, and audio boundaries.
2. Implement shared loading and playback and connect both commands. Exercise malformed arguments, unusable ROMs, the standalone command, and engine playback with the standalone binary absent. Compare machine-level frame, input, and audio observations under an equivalent controller trace using an original ROM.
3. Implement the pinned dependency startup change and the reproducible checkout build path. Test headless help and explicit playback startup errors using the same desktop-capable build used for the desktop smoke check.
4. Update the contributor and user instructions for the build path and playback command. Record the actual build procedure, tests, and host evidence in the process and frontend records.

## Decisions and risks

Keep timing and device behavior in the emulator packages. Avoid creating multiple Ebitengine loops or audio contexts. Maintain the pinned dependency patch through documented checkout builds and test failure behavior on a missing display. Qualify desktop claims by host and distinguish deterministic machine evidence from visible video or audible playback.

## Completion criteria

Both commands use shared playback. An installation containing only `smsengine` can open an original ROM. The standalone command retains its existing launch and controls, the same original ROM produces equivalent machine-level observations across both paths, and the desktop-capable `smsengine` handles headless help without initializing graphics.
