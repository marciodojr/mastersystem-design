# Milestone 23 — Go pickup demo and emulator verification

## Purpose and scope

Port the M18 interactive pickup demo to a version 2 Go ROM project for the [v1.3.0 roadmap](../roadmaps/v1.3.0.md#23-go-pickup-demo-and-emulator-verification). Reuse the existing tile and sound projects and compare the Go demo with the behavior documented in M18. M24 owns the migration of the remaining examples and removal of the legacy SDCC build path.

## Dependencies and decisions

M22 supplies the Go SMS APIs and asset linking. Use the fixed 32 KiB cartridge, North American NTSC Master System II profile, and observable behavior defined by the [M23 hardware decision](../hardware-decisions/23-go-pickup-demo.md). Follow the [M23 desktop validation decision](../platform-decisions/23-go-pickup-validation.md) for the Ubuntu acceptance run.

## Implementation and verification

1. Port the sample with the existing Mode 4, logical input, VBlank, and PSG APIs. Reuse the gem and chime without changing the projects or export formats.
2. Build the Go sample with SDCC absent from the build environment. Repeat the build from clean output locations and compare the ROM files. Record the source, tool versions, export hashes, and ROM hash.
3. Use the existing emulator integration interfaces to compare completed frames pixel for pixel and check PSG timing. Verify initial silence, movement and chime on Player 1 Button 1, no repeat while held, and a return to the original position with a replay after release and a new press.
4. Use both desktop editors to make the exports and verify the ROM built from them through the desktop emulator. Record the input, presented frames, audio delivery, and validation limits. Update the user manual, kit guide, and contribution instructions with the Go build and test workflow.

## Risks and completion criteria

Keep generated artifacts local and use only the original demo assets. Host focus, graphics, or audio failures can limit desktop evidence. Record those separately from the machine-level results. The milestone is complete when the SDCC-free build using actual editor exports reproduces the documented video, input, and sound behavior and the supported desktop walkthrough is verified.
