# Milestone 20 — Go subset and SMS target contract

**Dependency.** M19 and the released v1.2.0 kit.

## Purpose and scope

Set the language and target rules for developing SMS ROMs from Go source. This milestone delivers decisions and test definitions. Compiler source, new command behavior, and emulator validation belong to later milestones.

## Ordered work

1. Confirm the existing SMS II target. Record the vectors, cartridge and RAM layout, startup, ABI, and stack limits in the [hardware decision](../hardware-decisions/20-go-rom-target.md). Review against the documented emulator profile and existing sample startup.
2. Specify permitted Go constructs, input and manifest shape, diagnostics, immutable assets, and SMS operations in the [Go ROM contract](../rom-development/20-go-rom-contract.md). Trace the existing maintained samples to that contract.
3. Identify independent encoding and negative fixtures, plus integration checks for the first bootable ROM and editor exports. Review them for consistency with the roadmap and record open implementation risks.

## Decisions and risks

Use fixed-width scalar values and static allocation. Validate actual encoded lengths and frame timing during implementation. The first compiler milestone can deliver the minimal screen-fill program while later milestones complete the subset needed by the pickup demo.

## Completion criteria

The [M20 roadmap exit criteria](../roadmaps/v1.3.0.md#20-go-subset-and-sms-target-contract) require coherent language and target decisions, a migration map, and verification fixtures that the implementation milestones can use.
