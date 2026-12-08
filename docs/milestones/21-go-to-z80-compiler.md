# Milestone 21 — Go-to-Z80 compiler and first bootable ROM

**Dependency.** M20 and the [Go ROM contract](../rom-development/20-go-rom-contract.md).

## Purpose and scope

Build the first Go-authored fixed 32 KiB SMS II cartridge without SDCC. Add a version 2 Go manifest path and the Mode 4 screen-fill operation. M22 owns asset bindings and the remaining SMS operations.

## Ordered work

1. Follow the [target decision](../hardware-decisions/20-go-rom-target.md) and [implementation plan](../implementation-plans/21-go-to-z80-compiler.md).
2. Implement source validation, generated startup, Z80 instruction emission, memory layout, and symbol resolution.
3. Build and boot an original Go sample. Verify instruction fixtures, compiler diagnostics, deterministic packaging, and the complete expected frame.
4. Document the command and record evidence. Retain the version 1 toolchain until the planned migration.

## Completion criteria

Apply the [M21 roadmap exit criteria](../roadmaps/v1.3.0.md#21-go-to-z80-compiler-and-first-bootable-rom) after a clean no-SDCC build and emulator check.
