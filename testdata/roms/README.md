# ROM test data

ROM binaries and archives in this directory are ignored by Git. Never force-add them. Keep this README tracked as the provenance ledger for locally acquired test images.

Only use a ROM when its rights holder or applicable license clearly permits public download and local testing. Public availability alone is not permission. Do not place commercial game dumps, BIOS/firmware, or files from unauthorized ROM sites here. Prefer synthetic fixtures for routine tests.

For each approved image, record its title/release, local filename, rights holder, official source and download URLs, permission or ROM-binary license evidence, attribution requirements, retrieval date, SHA-256, known system/region details, and whether it has been tested. The Master System Legal ROM Curator maintains these entries; emulator compatibility results must be recorded separately and must not be inferred from acquisition.

## Acquired images

### SMS Test Suite v0.38

- Local filename: `SMSTestSuite-v0.38.sms`
- Rights holder: sverx (the sole repository contributor and release publisher)
- Official source: https://github.com/sverx/SMSTestSuite
- Release page: https://github.com/sverx/SMSTestSuite/releases/tag/v0.38
- Direct download: https://github.com/sverx/SMSTestSuite/releases/download/v0.38/SMSTestSuite.sms
- Permission basis: The rights holder publishes this actual `.sms` ROM as a public asset on the official v0.38 release. The project's README describes SMS Test Suite as a tool for testing Master System hardware. This supports public download and local test use of the binary; no separate ROM license or permission to redistribute is stated.
- Attribution: No separate ROM attribution terms are stated. Rights-holder credit and source links are recorded here.
- Retrieved: 2026-12-06
- SHA-256: `edbe62071e94cbd10faa51f9035159f36b1b2fae8e3e4bec2a0f20848d877ebb`
- System/region: Sega Master System ROM; region not specified by the release.
- Decision record: [SMS Test Suite v0.38 acquisition decision](../../docs/rom-decisions/2026-12-06-sms-test-suite-v0.38.md)
- Initial runtime check (before V/H-counter support): Launched with `EGL_PLATFORM=x11`; the window appeared but repeated captures remained black. Diagnostics located the CPU at `0x746A` polling `$7E` before display setup. The post-counter retest below supersedes this startup result.
- Initial diagnostic finding (before V/H-counter implementation): The CPU looped at `0x746A` reading `$7E` for `$B0/$C8`; the `$FF` fallback prevented VDP display setup. See the M7 runtime diagnostics decision for that historical run.
- Post-counter retest: After the approved counter implementation, `EGL_PLATFORM=x11 MASTERSYSTEM_DIAGNOSTICS=1` reached the visible SMS Test Suite v0.38 main menu. Snapshots showed 41,186 nonblack pixels and VDP R1 `$60`.
- Input retest: With the emulator window focused, Down moved the menu selection from Video Tests to Audio Tests; Z entered the Audio Tests submenu; Up was observed as Port 1 ButtonUp. Diagnostics registered the transitions. This verifies menu/input delivery, not every test function.
- Audio retest: The user confirms the PSG test sound is audible while the emulator is focused, stops when unfocused, and returns after refocus. This is human audible/focus evidence. Sink-monitor captures measured idle RMS -40.42 dBFS and active RMS -39.43 dBFS (0.99 dB increase), below the 20 dB loopback criterion; no objective loopback pass is claimed.
- Status: boots to visible interactive test menu; focused audio/input behavior human-confirmed; loopback threshold not met; broader suite/ROM compatibility not claimed

### Bock's Birthday 2007 v1.00

- Local filename: `BocksBirthday2007-SMS-1.00.sms`
- Rights holder: Maxim (credited as the author on the release page and copyright holder in the repository's MIT license)
- Rights-holder repository: https://github.com/maxim-zhao/bocks-birthday-2007
- Author-linked release page: https://www.smspower.org/Homebrew/BocksBirthday2007-SMS
- Direct download: https://www.smspower.org/uploads/Homebrew/BocksBirthday2007-SMS-1.00.zip
- Permission basis: The author's repository publishes the matching demo source under the MIT license and its README explicitly directs users to the release page to download the demo. This permits public download and local testing of the covered software. No broader rights are claimed for unrelated third-party material.
- Attribution: Preserve the MIT copyright and permission notice in any redistribution of a covered copy; attribution to Maxim and source links are recorded here.
- Retrieved: 2026-12-06
- SHA-256: `aabf0681d0291a7ce772ecec99ac05b2497b40dd403815b766a75b75902e7a56`
- Artifact: The archive contained one ROM member, extracted without executing it. `file` identifies the result as a Sega Master System ROM image. The extracted file is 49,152 bytes; `file` reports a 32 KB size in the ROM header, so this metadata discrepancy is noted and not treated as a compatibility conclusion.
- System/region: Sega Master System; region unspecified. The inspected source configures Mode 4 and enables the 192-line display without `$7E/$7F` reads before display enable.
- Decision record: [M7 visible-boot demo acquisition decision](../../docs/rom-decisions/2026-12-06-m7-visible-boot-rom.md)
- Runtime check: Launched with `EGL_PLATFORM=x11 MASTERSYSTEM_DIAGNOSTICS=1`; captured the demo's title/pattern output. Snapshots show frame presentation and up to 34,703 nonblack pixels.
- Input check: Sent a controlled Z press/release to the focused window; diagnostics recorded two Port 1 controller-state transitions. The ROM is a static slideshow and did not demonstrate a visible input response.
- Audio check: Samples were generated and consumed by the player queue; audibility was not verified.
- Test status: visible video and keyboard delivery smoke-tested; interactive game behavior and audible output unverified