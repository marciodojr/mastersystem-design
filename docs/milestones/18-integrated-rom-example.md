# Milestone 18 — Integrated ROM example and emulator validation

**Dependencies.** M15, M16, and M17.

## Purpose and scope

Build an original fixed 32 KiB ROM from a tile and palette exported by the tile editor and an effect exported by the sound editor. The sample changes the gem's position and plays the chime on each Button 1 press. Follow the [hardware decision](../hardware-decisions/18-pickup-demo.md) and [implementation plan](../implementation-plans/18-integrated-rom-example.md). Use the existing emulator interfaces and keep the generated ROM local.

## Ordered work

1. Create a source-only pickup sample that reuses the existing startup and PSG player.
2. Add a headless integration check for saved and exported assets, ROM build, full-frame rendering, Button 1 press and release behavior, and PSG timing.
3. Export the documented gem and chime through the desktop applications, then follow the documented build workflow from fresh source directories. Record hashes, video, input, and audio results and their limits.
4. Run the repository gates and record the results against the [M18 roadmap](../roadmaps/v1.2.0.md#18-integrated-rom-example-and-emulator-validation).

## Completion criteria

A contributor can build the sample from both editor exports and verify the expected frame, input response, and sound. Routine tests can run without downloaded ROMs or SDCC.
