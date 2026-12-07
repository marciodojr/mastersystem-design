# ROM Acquisition Decision: M7 Interactive Visible-Boot Fixture

**Date:** 2026-12-06<br>
**Target:** SMS II / NTSC / Mode 4; visible output during startup without `$7E/$7F` reads first; controller input must cause a visible state change or gameplay.<br>
**Decision:** No qualifying ROM found in this search. No ROM acquired.

## Candidates screened

- **SMS Test Suite v0.38:** Rejected for this use at the time of the pre-counter search because startup looped on `$7E` before display setup. After the user approved V/H reads, the implementation allowed it to boot; a later run reached its menu and responded to focused Down/Z input. See the [superseding result](#superseding-result-after-approved-vh-support).
- **Bock's Birthday 2007 v1.00:** Rejected for this use. Its existing source-level review found Mode 4 display enable without counter reads, but it is a static slideshow and has no controller interaction.
- **SEGA Master System Brawl:** Rejected. Its author-published itch.io page describes a playable fighting game, but the game uses Sega and other third-party characters, and the page does not provide a binary license or explicit local-testing permission. No download made.
- **Zig Saber SMS 1.0:** Rejected for this use. The author repository, https://github.com/haroldo-ok/zig-saber-sms, publishes a 64 KiB NTSC ROM and SHA-256. Its MIT license and third-party notices cover the original game/port and identify component licenses; the README documents one-button gameplay. However, `src/main.c` calls `SMS_getVCount()` at the beginning of each loop while `render_boot()` has left the display off, before the first visible frame is committed. This requires a `$7E` read before visible output. No download made.
- **Conway's Game of Life v0.7:** Rejected for this use. The rights-holder-linked release is https://github.com/jflores82/sms_gameoflife/releases/tag/v0.7; its archive asset is `gameoflife_v07.zip` (SHA-256 published on the release page), and the linked repository has an MIT license. The SMS Power author entry says the code is MIT-licensed, identifies tibonev as author, and credits the Outrunner font; the font author permits use in games when credited, and both project pages provide that credit. The project documents interactive custom mode: D-pad moves the cursor, button 2 adds/removes a cell, and button 1 advances a generation. Its source does not call `SMS_getVCount()` or `SMS_getHCount()` directly, but relies on the standard devkitSMS CRT/SMSlib. The official SMSlib `SMS_init()` implementation waits for V-counter values `$B0` and `$C8` through the V-counter port before writing register 0 (`0x04`, Mode 4) and register 1 (`0x20`, display off). The CRT invokes this initialization before `main()`, so the ROM requires `$7E` reads before it configures Mode 4 or enables display. No download made.
- **Uchotos SMS:** Not selected. The author's website publishes ROM/source downloads and the SMS Power entry describes a playable game, but the inspected author page did not state a binary license or clear local-testing permission, and it did not document SMS controller inputs. No download made.
- **Astro Force 1.03:** Not selected. The SMS Power page publishes a ROM/source archive, and a public source mirror exists, but no applicable binary license or explicit local-testing permission was identified. No download made.
- **Candy Kid Demo:** Not selected. The previous screening found borrowed sound effects from another game without evidence of permission for those assets in the complete ROM. No download made.
- **devkitSMS `first_test` / `hello_sms`:** Not selected. Source examples only; no prebuilt ROM with binary-specific permission was identified.

## Acquisition decision

At the time of this search, no candidate met every required criterion under the then-deferred V/H-counter scope. The Game of Life ROM was the closest match but its standard startup read `$7E` before Mode 4 setup/display enable; Zig Saber similarly read `$7E` before its first visible frame. Other candidates lacked clear binary/local-testing permission, controller behavior evidence, or suitable original-asset provenance. The later user-approved V/H-counter implementation supersedes the boot blocker for SMS Test Suite v0.38; no other candidates from this search were acquired.

## Handling and validation boundary

No image was downloaded, extracted, or executed during this interactive-ROM search. The prospective destination `testdata/roms/ConwaysGameOfLife-SMS-v0.7.sms` remains unused. The later V/H-counter implementation is recorded separately; this decision does not itself establish emulator compatibility.

## Superseding result after approved V/H support

The user later approved V/H-counter reads, and the implementation now allows the already acquired SMS Test Suite v0.38 to boot to its visible menu. Focused Down/Z input navigated the menu into Audio Tests, and Up was reported as Port 1 ButtonUp. This is a limited interactive smoke test; the suite's full tests were not run. In subsequent focused testing, the user confirmed PSG sound was audible while focused, stopped when unfocused, and returned after refocus. The objective sink-monitor capture remained a failed diagnostic at 0.99 dB over idle, below the 20 dB margin; it is not a loopback pass and does not block the approved human-listening acceptance mode for the target host. The older “no candidate” decision is superseded for boot/menu interaction by this ROM, not a claim that arbitrary ROMs work. No additional image was downloaded.