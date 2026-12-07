# User Manual Homebrew Source Review

**Date:** 2026-12-06<br>
**Scope:** Research candidate homebrew sources for a user-facing manual section. No ROM assets were downloaded, executed, extracted, or acquired. The manual was not modified.<br>
**Decision:** SMS Power's Homebrew catalog is useful as a discovery index, not as a blanket grant of permission. Cross Horde 1.0 and Cross Snake 2.0 are individually supported examples: their author's official Cross-Lib repository states noncommercial-use permission and explicitly authorizes personal loading of the games; the corresponding public release pages provide Master System binaries. This is a bounded local/personal-use finding, not public-domain status or general permission to redistribute standalone ROMs.

## Findings

### Discovery index

[SMS Power Homebrew](https://www.smspower.org/Homebrew/Index) describes a browsable catalog of Sega 8-bit homebrew and links individual product pages. Catalog inclusion, public availability, and a downloadable listing do not themselves establish a rights grant for any binary. Check the rights holder's own terms for each candidate and asset.

### Individually vetted examples

Rights holder and author: Fabrizio Caruso. His [official CROSS-LIB repository](https://github.com/Fabrizio-Caruso/CROSS-LIB) identifies Cross-Lib and games including Horde and Snake as his work. The repository's [license statement in the README](https://github.com/Fabrizio-Caruso/CROSS-LIB#license) permits use for non-commercial applications, subject to attribution/origin and source-notice conditions. It expressly authorizes loading the games for personal use and says he does not authorize selling hardware, software, firmware, or other products containing any part of Cross-Lib and/or its games, including pre-loaded media. The grant is not public-domain dedication and does not provide general standalone-ROM redistribution permission.

The author-published GitHub releases expose individual binaries as public assets at no charge. They were inspected as web pages only; no assets were fetched.

| Candidate and asset | Official source / release page | Exact public asset URL | Decision |
| --- | --- | --- | --- |
| Cross Horde 1.0, Master System (`Xhorde_sms.sms`) | [CROSS-LIB release XHorde1.0](https://github.com/Fabrizio-Caruso/CROSS-LIB/releases/tag/XHorde1.0) | [Xhorde_sms.sms](https://github.com/Fabrizio-Caruso/CROSS-LIB/releases/download/XHorde1.0/Xhorde_sms.sms) | Suitable as a candidate manual example with the stated personal, noncommercial-use limits. Not approved for republication or commercial use. |
| Cross Snake 2.0, Master System (`Xsnake_sms.sms`) | [CROSS-LIB release XSnake2.0](https://github.com/Fabrizio-Caruso/CROSS-LIB/releases/tag/XSnake2.0) | [Xsnake_sms.sms](https://github.com/Fabrizio-Caruso/CROSS-LIB/releases/download/XSnake2.0/Xsnake_sms.sms) | Suitable as a candidate manual example with the stated personal, noncommercial-use limits. Not approved for republication or commercial use. |

For both examples, preserve the creator attribution and respect the repository's restrictions. Public downloadable release assets do not imply public-domain status, blanket redistribution permission, or permission to sell copies, preloaded media, or products containing the games. This review does not grant permission beyond the rights holder's stated terms.

### Not selected

SMS Test Suite was not selected as a user-facing downloadable example: the reviewed source did not make local-use permission for the ROM binary explicit. A source-code license alone is not sufficient evidence of permission for a separately distributed or compiled binary unless its scope clearly covers that binary and the intended use.

## Acquisition and compatibility status

No ROMs or other assets were acquired. No files were downloaded, executed, extracted, or inspected locally. No emulator runs or compatibility testing were performed, and this record makes no compatibility claims. These candidates are researched sources only; they are not local test fixtures or approved redistribution assets.

## References

- [SMS Power Homebrew catalog](https://www.smspower.org/Homebrew/Index) — discovery index; not a blanket rights grant.
- [SMS Power Cross Horde page](https://www.smspower.org/Homebrew/XHorde-SMS) — catalog metadata and its listed archive; the author's GitHub release above is the referenced official binary asset.
- [SMS Power Cross Snake page](https://www.smspower.org/Homebrew/Xsnake-SMS) — catalog metadata and its listed archive; the author's GitHub release above is the referenced official binary asset.
- [CROSS-LIB repository and license statement](https://github.com/Fabrizio-Caruso/CROSS-LIB#license) — rights-holder terms for Cross-Lib and its games.
- [CROSS-LIB games documentation](https://github.com/Fabrizio-Caruso/CROSS-LIB/blob/master/docs/GAMES.md) — game descriptions, release links, and identification of the Master System snapshots.
