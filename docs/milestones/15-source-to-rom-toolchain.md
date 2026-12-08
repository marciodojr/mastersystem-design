# Milestone 15 — Source-to-ROM toolchain

**Dependency.** M14 and its [hardware decision](../hardware-decisions/14-sms-rom-kit.md) and [asset contracts](../rom-development/14-kit-tooling-and-asset-contracts.md).

## Purpose and scope

Build the Go command and original source-only Mode 4 starter for the fixed 32 KiB SMS II profile. The editors, bank switching, and physical hardware acceptance belong to later work.

## Ordered work

1. Record the available SDCC build, linked runtime terms, and the [implementation and validation plan](../implementation-plans/15-source-to-rom-toolchain.md).
2. Implement manifest-driven compilation, assembly, asset embedding, linking, and cartridge generation. Check malformed inputs and fixed cartridge limits.
3. Supply an original startup and starter project. Build twice in clean output directories, compare hashes, independently verify header/checksum/layout, and run headless frame checks through the emulator.
4. Document commands, artifacts, and evidence in the process record, then assess the [roadmap exit criteria](../roadmaps/v1.2.0.md#15-source-to-rom-toolchain).

## Risks and completion

An emulator launch cannot validate the cartridge header on its own. Run byte-level checks alongside frame assertions. Keep outputs ignored and use no third-party ROMs. Completion requires both a reproducible build and the expected rendered pattern.
