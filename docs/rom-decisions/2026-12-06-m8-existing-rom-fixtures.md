# M8 ROM Fixture Permission and Suitability Review

**Date:** 2026-12-06<br>
**Scope:** Review only the two existing local fixtures named by the M8 hardware decision and milestone plan.<br>
**Decision:** Both fixtures remain authorized for optional local M8 smoke checks, subject to the exact filenames and hashes below. No new ROM search, download, extraction, replacement, or binary acquisition was performed or authorized by this review. This record makes no claim that any suite routine passed.

## Verification performed

The existing ROM decision records and [provenance ledger](../../testdata/roms/README.md) were checked for binary-specific local-testing permission and handling limits. The two exact local paths were checked with `git check-ignore`; both are ignored by `/testdata/roms/**`. Their current SHA-256 values were computed locally and match the recorded expected values. No ROM was executed or otherwise inspected as part of this permission review.

| Fixture | Exact local filename | Expected SHA-256 | Current SHA-256 | Local testing status |
| --- | --- | --- | --- | --- |
| SMS Test Suite v0.38 | `testdata/roms/SMSTestSuite-v0.38.sms` | `edbe62071e94cbd10faa51f9035159f36b1b2fae8e3e4bec2a0f20848d877ebb` | `edbe62071e94cbd10faa51f9035159f36b1b2fae8e3e4bec2a0f20848d877ebb` | Authorized; ignored; hash matches |
| Bock's Birthday 2007 v1.00 | `testdata/roms/BocksBirthday2007-SMS-1.00.sms` | `aabf0681d0291a7ce772ecec99ac05b2497b40dd403815b766a75b75902e7a56` | `aabf0681d0291a7ce772ecec99ac05b2497b40dd403815b766a75b75902e7a56` | Authorized; ignored; hash matches |

## Permission and M8 suitability

### SMS Test Suite v0.38

The existing [v0.38 decision](2026-12-06-sms-test-suite-v0.38.md) and ledger identify sverx as rights holder/release publisher and cite the official project and release asset. The rights-holder-published `.sms` release supports public download and local testing. No separate binary license or redistribution permission is stated, so redistribution is not authorized by the recorded evidence.

Suitable for the optional, bounded M8 menu/input smoke procedure after confirming the hash immediately before any run. The prior visible-menu and focused menu-navigation observations are historical. The suite's individual routines and pass oracles remain unverified; this review does not report a routine result or a fresh runtime result.

### Bock's Birthday 2007 v1.00

The existing [M7 decision](2026-12-06-m7-visible-boot-rom.md) and ledger identify Maxim as author and document the author-linked release, matching MIT-licensed source, and release linkage. Local testing of the covered software is permitted. Preserve the MIT copyright and permission notice in any redistribution of a covered copy; the record makes no broader rights claim for material not covered by that license.

Suitable for optional M8 visible title/pattern and controlled host-input smoke observations after confirming the hash immediately before any run. The existing record describes a static slideshow: prior input delivery did not produce visible input response. Do not treat it as interactive-game compatibility evidence. Prior video/input observations are historical, not fresh M8 results.

## M8 handling decision

M8 may proceed with optional smoke checks for either fixture because both exact local files are present, Git-ignored, hash-matched, and covered by the local-testing permissions recorded above. Recheck the filename, ignored status, and hash before execution, then document each actual run separately with its procedure and bounded observations. Missing or mismatched files must be reported unavailable/blocked; do not replace them or acquire another image.

Keep both binaries local and ignored. Neither fixture is approved as a release asset. Do not claim completion of SMS Test Suite routines, general ROM compatibility, interactive response from Bock's Birthday, or any fresh runtime outcome based on this permission/hash review.

## References

- [M8 hardware decision](../hardware-decisions/08-compatibility-regression-release-readiness.md)
- [M8 milestone plan](../milestones/08-compatibility-regression-release-readiness.md)
- [SMS Test Suite v0.38 permission/provenance decision](2026-12-06-sms-test-suite-v0.38.md)
- [Bock's Birthday M7 permission/provenance decision](2026-12-06-m7-visible-boot-rom.md)
- [Local ROM provenance ledger](../../testdata/roms/README.md)
