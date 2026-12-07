# M12 Homebrew Screenshot Candidates

**Date:** 2026-12-07
**Scope:** Identify author-published Master System homebrew ROMs and review their visual-asset provenance before local testing and screenshot publication. No binary has been acquired or run at the time of this decision.

## Candidates

### Zig Saber SMS 1.0

- Author-published project and ROM: [Zig Saber SMS](https://github.com/haroldo-ok/zig-saber-sms/tree/f93290728e27237fd9aac187422457a2e2dda9fe), [pinned ROM](https://raw.githubusercontent.com/haroldo-ok/zig-saber-sms/f93290728e27237fd9aac187422457a2e2dda9fe/zig-saber.sms).
- The [release manifest](https://github.com/haroldo-ok/zig-saber-sms/blob/f93290728e27237fd9aac187422457a2e2dda9fe/RELEASE.json) identifies the 65,536-byte NTSC ROM and SHA-256 `2a3e6d233d785481fc8b5f8afcb8bb5a70e72e80b4f3f8a839beb5a29eaf034a`. The [project README](https://github.com/haroldo-ok/zig-saber-sms/blob/f93290728e27237fd9aac187422457a2e2dda9fe/README.md) directs users to load the native ROM in an emulator.
- The [project MIT license](https://github.com/haroldo-ok/zig-saber-sms/blob/f93290728e27237fd9aac187422457a2e2dda9fe/LICENSE) credits ABA Games' original and the SMS port contributors. The [third-party notices](https://github.com/haroldo-ok/zig-saber-sms/blob/f93290728e27237fd9aac187422457a2e2dda9fe/THIRD_PARTY_NOTICES.md) identify original Zig Saber and derived tile artwork as MIT-covered; the [original game's README](https://github.com/abagames/agentic-gamedev-games/blob/7aad21b8dde2a1b40188eebf29474ce4727c8eb6/docs/zig-saber/README.md) states that its graphics and sound are generated in code. The notice also records separate licenses for development components and the linked CRT; those are not relabeled MIT.
- **Decision:** The author-published ROM is suitable for local testing, and screenshots of the identified MIT-covered game visuals are suitable for inclusion with the relevant copyright and permission notices preserved. This does not claim that the complete vendor tree or the ROM as a whole is solely MIT licensed. Keep the ROM ignored; do not redistribute it.

### Scorched SMS v1.1.0

- Author-published project and ROM: [Scorched SMS v1.1.0](https://github.com/haroldo-ok/scorched-sms/tree/be26855daf6b1b51fd29046252427a0d2d295ef0), [pinned ROM](https://raw.githubusercontent.com/haroldo-ok/scorched-sms/be26855daf6b1b51fd29046252427a0d2d295ef0/scorched-sms.sms).
- The [project README](https://github.com/haroldo-ok/scorched-sms/blob/be26855daf6b1b51fd29046252427a0d2d295ef0/README.md) describes the included 48 KiB Master System ROM, identifies the game as inspired by Scorched Earth, and states its code and graphics are original and its 5x7 font is public domain. The [project MIT license](https://github.com/haroldo-ok/scorched-sms/blob/be26855daf6b1b51fd29046252427a0d2d295ef0/LICENSE) credits Haroldo de Oliveira Pinheiro.
- **Decision:** The author-published ROM is suitable for local testing, and screenshots of its stated original graphics may be included with the applicable copyright and MIT permission notice preserved. Keep the ROM ignored; do not redistribute it. Its actual file hash and emulator behavior must be recorded after acquisition, not inferred from the source page.

## Conditions and Limits

Before each download, confirm the destination is ignored by Git. Record the actual file's SHA-256, source, permission, and testing status in the [local ROM ledger](../../testdata/roms/README.md). Verify Zig Saber's digest against the manifest; stop on mismatch. Record screenshot attribution and retain the relevant license notices alongside any published images. Inspect each image for third-party or private content before inclusion. A ROM boot or screenshot does not establish full gameplay compatibility. These selections replace the two originally proposed commercial/modified titles for M12; their prior evidence gap remains documented in the [milestone plan](../milestones/12-user-manual-screenshots.md).