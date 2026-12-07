# ROM Acquisition Decision: SMS Test Suite v0.38

**Date:** 2026-12-06<br>
**Decision:** Keep the author-published ROM as an ignored local test fixture; do not redistribute it or claim compatibility.

## Candidate and source

- **Title:** SMS Test Suite v0.38
- **Rights holder/publisher:** sverx, the sole listed repository contributor and release publisher.
- **Repository:** https://github.com/sverx/SMSTestSuite
- **Release:** https://github.com/sverx/SMSTestSuite/releases/tag/v0.38
- **ROM asset:** https://github.com/sverx/SMSTestSuite/releases/download/v0.38/SMSTestSuite.sms
- **Permission evidence:** The rights holder publishes this exact `.sms` asset on the official release page, and the project describes the software as a Master System hardware test suite. This supports local download and testing of the release artifact. No separate binary license or permission to redistribute is stated; no redistribution permission is claimed.
- **Local file:** `testdata/roms/SMSTestSuite-v0.38.sms`, ignored by Git.
- **SHA-256:** `edbe62071e94cbd10faa51f9035159f36b1b2fae8e3e4bec2a0f20848d877ebb`
- **Artifact check:** 32 KB Sega Master System ROM image; downloaded hash matches the official release asset checksum.

## Test suitability and outcome

The initial run before V/H-counter support stayed black: diagnostics showed the CPU looping at `0x746A` on `$7E` reads while waiting for V-counter values `$B0` and `$C8`. That historical blocker was the reason the user approved the counter follow-on.

After the V/H-counter implementation, the ROM launched through the frontend with `EGL_PLATFORM=x11` and displayed its main menu (41,186 nonblack pixels in sampled completed frames; VDP R1 `$60`). With the emulator window focused, Down moved the menu selection from Video Tests to Audio Tests, Z entered the Audio Tests submenu, and Up appeared as Port 1 ButtonUp in diagnostics. This verifies visible video and the menu/input path for this ROM.

The suite's audio-test path generated PCM samples and the player queue consumed data; audible output was not independently verified. Not all suite tests were run, and this result does not establish general Master System or arbitrary dumped-ROM compatibility.

Other candidates checked during curation were not downloaded: devkitSMS `first_test` and `hello_sms` have inspectable source but no published ROM binary or clear permission for that binary; Retrobrews' collection restricts distribution to its own project and does not establish each game's rights; the inspected test-ROM candidates lacked a qualifying released binary or clear permission.

## Handling

The local file stays ignored under `testdata/roms/`; this record and the local provenance ledger do not grant rights to redistribute the ROM. See [the ROM test-data ledger](../../testdata/roms/README.md) for its local inventory entry. This is a repository sourcing decision, not legal advice or a compatibility claim.