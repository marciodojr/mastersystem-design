# Milestone 31 — Plan changes by artifact

## Goal and scope

Turn the [M30 design](../rom-development/30-smsengine-design.md) into the implementation handoff for [v1.5.0](../roadmaps/v1.5.0.md#31-plan-changes-by-artifact). M31 assigns each affected code, test, example, and document path to an implementation or release milestone. Production Go changes and release publication follow in M32–M35.

## Prerequisites and dependencies

M30 defines the two binaries, shared playback, authoring workflows, and the compatibility constraints. Use the [emulator architecture](../architecture.md), [current toolkit guide](../../romkit/README.md), and [ROM provenance policy](../../testdata/roms/README.md) as baselines.

## Work and verification

1. Inventory the tracked command entry points, shared implementation, tests, examples, build and release configuration, and documentation. Trace today's command names and installation instructions through the README, contribution guide, user manual, and linked guides.
2. Have the Ebitengine specialist record how the desktop and scriptable commands can coexist in one installed binary. Verify the proposed approach without a display or audio server. Record the scope of the prototype and which desktop checks still belong to implementation.
3. Write the [implementation plan](../implementation-plans/31-smsengine-artifact-plan.md) with each path's change, owning milestone, and verification. Map current command invocations to their replacements. Check that each M30 workflow has assigned implementation, migration guidance, and acceptance evidence.
4. Review the plan against the three M31 roadmap items, verify local links, and hand off the approved work sequence to M32 and M33.

## Decisions and risks

Headless initialization, editor and playback lifecycle, and coherent tile-and-palette publication are the main integration risks. Preserve version 2 manifests and existing project and asset formats. Keep historical instructions anchored to the release they describe.

## Completion criteria

A reviewed implementation plan links the design to concrete code and document changes and provides migration and verification steps for the affected workflows. The startup decision identifies a viable two-binary approach and its remaining implementation checks.
