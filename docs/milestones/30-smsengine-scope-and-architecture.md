# Milestone 30 — Define smsengine scope and architecture

## Purpose and scope

Define the two-binary developer experience and package boundaries for the [v1.5.0 roadmap](../roadmaps/v1.5.0.md#30-define-smsengine-scope-and-architecture). The design covers the standalone `mastersystem` emulator and `smsengine`, which consolidates ROM development tooling and embeds playback. M31 turns the design into a path-by-path implementation plan. Source changes, runtime verification, and release publication belong to the subsequent milestones.

## Dependencies

M29 established the library-backed ROM workflow and documented its use in an external project. Use the [M29 evidence](../process/milestones/29-library-rom-integration.md), the [ROM kit guide](../../romkit/README.md), and the [emulator architecture](../architecture.md) as baselines. The [smsengine design](../rom-development/30-smsengine-design.md) records the decisions for this milestone.

## Work and verification

1. Inventory the four authoring commands and their workflows. Map project setup, Go source editing, builds and asset declarations, tile and sound editing and export, and asset generation and library operations to the proposed desktop and command-line interfaces. Check the inventory against command entry points, the kit guide, and the external-project guide.
2. Define the integrated developer loop. Walk through opening a project, editing Go in an external editor, exporting graphics and sound, and building, playing, and restarting the ROM. Specify build triggers, failed-build diagnostics, and what happens to the current playback session. Trace the design against an existing interactive example.
3. Record where ROM loading, machine construction, frame and input handling, and audio playback are shared. Define the playback lifecycle and the desktop boundary for both entry points. Trace both startup paths and check that the embedded path links the shared code directly and keeps host APIs outside emulated hardware and timing.
4. Document compatibility for manifests, editable projects, asset exports, library data, and scripted use. Identify host prerequisites and the headless verification boundary. Review the design against each roadmap checklist item and record the review outcome and any open decisions before handing off to M31.

## Decisions and risks

Resolve the desktop and command-line division, how edits reach the build, whether saves trigger rebuilds, when playback restarts, and how existing scripts migrate. Check that the proposed lifecycle can recover from failed builds while retaining the last successful ROM. Evaluate shared playback ownership against the standalone emulator's existing input, video, and audio behavior. Record any unresolved decision that prevents artifact planning.

## Completion criteria

A reviewed design document defines the feature set, user workflow, package ownership, and compatibility requirements for the two binaries.
