# Milestone 12: User Manual Screenshots

**Status:** Complete; see the [v1.1.0 roadmap](../roadmaps/v1.1.0.md#12-user-manual-screenshots).
**Dependency:** M9 contributor onboarding is complete. The [user manual](../user-manual.md) and [ROM provenance policy](../../testdata/roms/README.md) govern the documentation and local test fixtures.

## Purpose and Scope

Illustrate the emulator's user manual with two gameplay screenshots. The user agreed to use authorized homebrew alternatives in place of Mickey's Ultimate Challenge and Mario in Sonic. The selected candidates are Zig Saber SMS 1.0 and Scorched SMS v1.1.0; see the [candidate and rights review](../rom-decisions/2026-12-07-m12-homebrew-screenshots.md). Aim to capture the first gameplay screen after starting and pressing Z when that input actually reaches gameplay; record the actual sequence rather than assuming it.

## Ordered Work

1. For each exact ROM release, obtain and record its source, rights holder, and permission applicable to the binary for public download and local testing, in accordance with the ROM provenance policy. Do not run a ROM for project validation or add it to the provenance ledger without sufficient evidence.
2. Obtain and record permission to reproduce and distribute each proposed gameplay screenshot with this repository, including any relevant game, character, or modification rights and attribution conditions. A permission to use a ROM does not automatically grant screenshot redistribution rights.
3. If both rights checks are satisfied, arrange a local capture or accept a user-provided screenshot for each title. Record the title/release, source, permission, actual capture procedure, and observed result; do not assume pressing Z starts gameplay if it does not. Keep ROMs and private logs or captures out of Git.
4. Review the selected images for rights, sensitive information, and readability. Add only approved images to the manual with descriptive alt text, captions, and reasonable dimensions; keep all instructions usable without images.
5. Check image rendering, links, alt text, and Markdown diagnostics; document the results and any limitations. Assess the milestone against its roadmap exit criteria.

## Earlier Rights Blocker

The originally requested local files are `Mickey's Ultimate Challenge (Brazil) (En).sms` and `Mario in Sonic The Hedgehog.sms`. Neither is listed in the [ROM provenance ledger](../../testdata/roms/README.md). No rights-holder permission for the exact binaries or for publishing screenshots has been provided or verified. This remains an evidence gap, not a legal determination about either file. The user selected homebrew alternatives instead; do not run the original files for this project or publish their screenshots without the applicable permissions.

## Sega Streaming Guideline Review

The user identified Sega's streaming guidelines as a possible permission basis. [Sega's official streaming guideline](https://www.sega.co.jp/en/streaming_guideline/) describes conditions for personal gameplay videos and similar content, but requires permission from appropriate third-party rights holders where their intellectual property is included. It also restricts posting individual game elements separately, subject to the exceptions described in the guideline. Whether a standalone manual screenshot is covered requires title- and use-specific review; the guideline does not by itself establish the project policy's permission for the exact ROM binaries.

The requested Mickey title includes Disney characters; its [Master System catalog entry](https://www.smspower.org/Games/MickeysUltimateChallenge-SMS) identifies Disney and Tec Toy among the relevant parties. The requested Mario modification may involve third-party characters and modification rights. The exact rights and permissions have not been independently established, so neither title is cleared by Sega's guideline alone. No screenshot has been captured or published as part of this milestone.

## Completion Criteria

The [M12 roadmap criteria](../roadmaps/v1.1.0.md#12-user-manual-screenshots) require supplied screenshots, recorded permission and privacy review, and accessible images rendered in the manual. No general ROM compatibility claim or ROM redistribution is implied.

## Outcome

Both selected homebrew ROMs were acquired to ignored local paths with provenance and hashes in the [ROM ledger](../../testdata/roms/README.md). Native emulated gameplay frames were captured using simulated logical input, visually reviewed, and added to the [user manual](../user-manual.md#example-gameplay) with alt text, captions, and [license notices](../images/README.md). Scorched SMS required setup navigation and Button 2 after the initial Button 1 press. The [M12 process record](../process/milestones/12-user-manual-screenshots.md) records the exact sequence and limits; no physical keyboard, host audio, full-game, or arbitrary-ROM compatibility claim is made.