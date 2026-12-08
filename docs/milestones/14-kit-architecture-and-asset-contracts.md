# Milestone 14 — Kit architecture and asset contracts

**Dependency.** M13 and the v1.1.0 contributor baseline.

## Purpose and scope

Define the interfaces and dependency choices needed for the source-to-ROM toolchain and the standalone tile and sound editors. Implementation, editor acceptance, ROM builds, and release publication are assigned to later milestones.

## Ordered work

1. Select the initial hardware profile, cartridge layout, graphics format, and PSG behavior. Review them against the existing profile and cartridge/VDP/PSG references. Deliver the [hardware decision](../hardware-decisions/14-sms-rom-kit.md).
2. Define package boundaries, build stages, dependency choices and applicable licenses, project formats, and export interfaces. Trace each export to the ROM build and playback or rendering path. Deliver the [tooling decision](../rom-development/14-kit-tooling-and-asset-contracts.md).
3. Choose the first native test target and record how subsequent milestones will verify both editors. Deliver the [desktop validation baseline](../platform-decisions/14-kit-editor-validation.md).
4. Verify the records agree and link from the roadmap. Record executed checks and open build/runtime validation in the process record.

## Decisions and risks

Start with a fixed 32 KiB ROM to keep startup, linking, and assets testable before adding banking. Treat the selected SDCC release as a build candidate until M15 checks the exact distribution, linked runtime notices, and output. Keep the separate Go entry points and Ebitengine dependency outside the emulator implementation path.

## Completion criteria

The [roadmap exit criteria](../roadmaps/v1.2.0.md#14-kit-architecture-and-asset-contracts) require coherent hardware, tooling, asset format, licensing, and desktop decisions that the subsequent milestones can implement.
