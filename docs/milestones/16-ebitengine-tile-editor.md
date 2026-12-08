# Milestone 16 — Ebitengine tile editor

**Dependencies.** M15 and the M14 [hardware decision](../hardware-decisions/14-sms-rom-kit.md), [asset contracts](../rom-development/14-kit-tooling-and-asset-contracts.md), and [desktop validation baseline](../platform-decisions/14-kit-editor-validation.md).

## Purpose and scope

Build a standalone Go and Ebitengine app to draw ordered 8×8 SMS tiles, edit a shared 16-color palette, preview the result, save and reopen projects, and export tiles and palettes for the ROM kit. Tilemaps, sprite composition, and changes to the emulator are outside this milestone.

## Ordered work

1. Confirm the platform baseline and document the [implementation and verification plan](../implementation-plans/16-ebitengine-tile-editor.md).
2. Implement the versioned JSON and Mode 4 codecs as headless Go code. Verify row order, bitplanes, palette bytes, and round trips.
3. Build the standalone editor and connect its paint, palette, preview, project, and export controls. Run a native desktop acceptance session and capture the authored export.
4. Build a ROM from that export with the M15 toolchain. Verify the edited colors and pattern in the emulator and record the evidence in the process record.

## Decisions and risks

Use an explicit project path and separate output snapshots. Protect unsaved work when reopening or closing. Use the verified Ubuntu desktop baseline for native evidence, and record any required host-specific workaround.

## Completion criteria

The [M16 roadmap](../roadmaps/v1.2.0.md#16-ebitengine-tile-editor) requires native editing, preview, save/reopen, export, and an emulator frame showing the expected tile and colors.
