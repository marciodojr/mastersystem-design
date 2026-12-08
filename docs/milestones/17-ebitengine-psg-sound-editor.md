# Milestone 17 — Ebitengine PSG sound editor

**Dependency.** M15 and the M14 [hardware decision](../hardware-decisions/14-sms-rom-kit.md), [asset contracts](../rom-development/14-kit-tooling-and-asset-contracts.md), and [desktop baseline](../platform-decisions/14-kit-editor-validation.md).

## Purpose and scope

Author short NTSC SMS PSG effects with the three tone channels, noise, attenuation, and frame-based timing. Provide a standalone editor, the existing kit's PSG export format, and a source-only playback example. M18 will combine both editors' exports and controller input.

## Ordered work

1. Write the [Go implementation and verification plan](../implementation-plans/17-ebitengine-psg-sound-editor.md).
2. Implement and test the project format, PSG records, and timed preview independently of the desktop.
3. Connect the Go and Ebitengine editor to the project, preview, and export paths. Exercise the editor on Ubuntu.
4. Build a ROM from an actual editor export. Check playback timing and terminal silence through the emulator. Document the command, host workaround, and evidence.

## Completion criteria

Use the [M17 roadmap exit criteria](../roadmaps/v1.2.0.md#17-ebitengine-psg-sound-editor). Desktop checks and ROM checks cover their tested host and exported effect.
