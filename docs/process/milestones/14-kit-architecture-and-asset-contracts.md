# M14 process record — Kit architecture and asset contracts

## Work completed

1. Reviewed the roadmap and existing hardware, platform, and ROM provenance decisions. Followed the specialist definitions for architecture, ROM development, milestone planning, and tracking in the primary session.
2. Selected the initial cartridge and asset constraints in the [hardware decision](../../hardware-decisions/14-sms-rom-kit.md), using the existing SMS II profile and devkitSMS documentation as references.
3. Defined the build boundaries, external dependencies, and tile and PSG interfaces in the [tooling decision](../../rom-development/14-kit-tooling-and-asset-contracts.md). Reviewed the devkitSMS license inventory and startup source notice, and the upstream SDCC release and component license summaries.
4. Recorded the [desktop validation baseline](../../platform-decisions/14-kit-editor-validation.md) and linked the [milestone plan](../../milestones/14-kit-architecture-and-asset-contracts.md) from the roadmap.

## Verification and handoff

The host reported Ubuntu 26.04.1 LTS on x86_64 and a Wayland session with X11 display available. Reviewed each asset export against the proposed build and runtime consumers. Repository-relative Markdown links and whitespace checks passed. The SMS Power pages could not be retrieved in this session. The cartridge and asset decisions use the existing device profile, repository code, and the accessible devkitSMS references. Confirm the header and checksum in M15 against an independent fixture.

M14's deliverables are decisions and interfaces. SDCC was absent from the planning shell's PATH. M15 must verify the exact toolchain build, linked runtime notices, and ROM packaging. M16 and M17 must validate the editors on the selected desktop. No ROMs were generated or acquired.
