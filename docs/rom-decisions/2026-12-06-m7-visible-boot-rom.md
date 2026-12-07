# ROM Acquisition Decision: M7 Visible-Boot Demo

**Date:** 2026-12-06<br>
**Target:** SMS II / NTSC / Mode 4; boot must not require `$7E/$7F` reads before enabling display.<br>
**Decision:** Bock's Birthday 2007 v1.00 qualifies for local testing and has been acquired from its author-linked binary release. The ROM remains ignored and is not approved for redistribution beyond the rights granted by its license.

## Approved candidate

- **Title/release:** Bock's Birthday 2007 v1.00, a Master System slideshow demo by Maxim.
- **Rights-holder source:** https://github.com/maxim-zhao/bocks-birthday-2007
- **Official source/license:** https://github.com/maxim-zhao/bocks-birthday-2007/blob/master/LICENSE
- **Author-linked release page:** https://www.smspower.org/Homebrew/BocksBirthday2007-SMS
- **Direct archive:** https://www.smspower.org/uploads/Homebrew/BocksBirthday2007-SMS-1.00.zip
- **Permission basis:** Maxim's repository contains the matching demo source and an MIT license, and its README explicitly directs users to the SMS Power page to download the demo. That page publishes the v1.00 ROM archive under the same title and credits Maxim. The MIT grant covers use and copying of the software, including its compiled program; local testing is permitted. Preserve the MIT copyright and permission notice in any redistribution. This record makes no broader rights claim for material not covered by that license.
- **Attribution:** Maxim; retain the MIT notice if redistributing a covered copy.
- **Technical screening:** The rights-holder's `src/bb2k7.asm` sets VDP register 0 to `$04` (Mode 4) and register 1 to `$84` (display enabled, 192-line mode) during initialization. A search of that source found no input instructions or `$7E/$7F` references. The source describes a static slideshow/palette effect; no raster-counter polling is required by the inspected boot code. Region is not stated. Runtime results are recorded below.
- **Local destination:** `testdata/roms/BocksBirthday2007-SMS-1.00.sms` (ignored by Git).
- **Archive inspection:** The direct ZIP contained exactly one member, `Bock's Birthday 2007.sms`; only that file was extracted. No downloaded file was executed.
- **Artifact check:** `file` identifies the extracted bytes as a Sega Master System ROM image. The file is 49,152 bytes, while `file` reports a 32 KB size in its ROM header. This metadata discrepancy is recorded without inferring incompatibility or altering the image.
- **SHA-256:** `aabf0681d0291a7ce772ecec99ac05b2497b40dd403815b766a75b75902e7a56`
- **Runtime result:** Launched under `EGL_PLATFORM=x11` with `MASTERSYSTEM_DIAGNOSTICS=1`. Captures showed the demo's title/pattern output; snapshots reported up to 34,703 nonblack pixels and continuous frame presentation. A controlled Z press/release produced two Port 1 state transitions in the diagnostics. The source is a static slideshow, so no visible response to the button press was expected or demonstrated. Audio samples were generated/read, but audibility was not checked.
- **Test status:** Visible video and host-key-to-controller-state delivery observed. This is a startup/frontend smoke result, not a game-compatibility result; visible gameplay response and audible audio remain unverified.

## Candidates not acquired

- **SMS Test Suite v0.38:** Already present locally, but diagnostic evidence shows it waits on `$7E` V-counter values before enabling display; incompatible with the present I/O scope for this smoke test.
- **The Synchrobots / VIP'17:** The author's project README explicitly requires PAL 50 Hz; the target is NTSC.
- **Candy Kid Demo:** Its repository contains a ROM and a GPLv2 notice, but its author credits sound effects as borrowed from another game. The repository does not clearly establish permission for those third-party assets in the complete ROM, so it is not selected.
- **devkitSMS `first_test` / `hello_sms`:** Source examples only; no published prebuilt ROM with binary-specific permission was identified. Building from source is outside this task.

## Handling and validation boundary

The exact destination was confirmed ignored before acquisition and remains ignored. The archive listing was inspected, only its single ROM was extracted, and file type and SHA-256 were verified. Emulator execution, visible-output validation, and compatibility claims are deferred to the orchestrator. The ROM binary must remain local and ignored by Git. See the [ROM provenance ledger](../../testdata/roms/README.md).