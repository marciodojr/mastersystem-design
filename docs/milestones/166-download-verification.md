# 166 · Download verification

[Roadmap](../roadmaps/v1.26.0.md) · [Linux](164-linux-signing.md) · [Windows](165-windows-signing.md)

The approved v1.26.0 scope requires a verified Linux archive and signed checksum file. All downloads require checksums. Windows ships unsigned and macOS keeps ad hoc signatures. Both limitations appear on Install, in Welcome and in the release notes. The v1.25.0 release remains unchanged.

## Published release

- [PR #27](https://github.com/marciodojr/mastersystem-design/pull/27) merged at [`cac05c125548`](https://github.com/marciodojr/mastersystem-design/commit/cac05c125548886b29045be6d8ff28c73c2237ccfa65dfb320e0077912590724). The annotated [v1.26.0 tag](https://github.com/marciodojr/mastersystem-design/releases/tag/v1.26.0) points to that commit. Its tree matched the reviewed candidate. All 45 Go packages with tests passed under Xvfb. Both commands built and Go vet passed.
- [Native checks](https://github.com/marciodojr/mastersystem-design/actions/runs/52646744218) packaged Windows x64, Intel Mac and Linux x64. The Apple silicon Mac build passed on the same release commit after runner capacity timeouts. Each package installed the same 215 library files and compiled Red Suns. [Linux signing and verification](164-linux-signing.md) passed independently of Windows.
- Checked all ten release assets. The five archives matched SHA256SUMS. The [website verification tool](../../internal/release/website.py) downloaded the published files from a clean checkout, verified Linux against the tag and compared the game with its source.
- After separate approval, [Pages revision `515c1a372d29`](https://github.com/marciodojr/mastersystem-design/commit/515c1a372d29d58ebe05f9cbb2dde5176474b804508dd6cc71d1c6665eaa6da6) deployed to [omg.xyz.br](https://omg.xyz.br/). Checked all 12 pages over HTTPS and confirmed the five checksums, Linux bundle and both pending signing notices on [Install](https://omg.xyz.br/install.html).

**Remaining checks.** The packaged Linux app opened under Xvfb. Interactive launch on clean Windows and Mac desktops and physical audio playback still require access to those systems. Windows publisher signing and Apple Developer ID signing and notarization are planned for a future release.

## Candidate evidence

The [preflight check](../../internal/release/verify.py) requires exactly the five downloads, combined checksums and four Linux signature, checksum and inventory files. It verifies Linux against the approved commit. [Pages verification](../../internal/release/website.py) repeats the check against the annotated tag before rendering.

- Ten release tests and five website tests cover the workflow restrictions, archive replacement, identity arguments, checksum handling, missing evidence and failures. Both workflow files passed actionlint 1.7.12.
- Rendered the 12 pages in local and release layouts using [native CI artifacts](https://github.com/marciodojr/mastersystem-design/actions/runs/52637393531). The release rendering used placeholder bundles for link checks only. The initial design offered two bundle links. The approved v1.26.0 scope offers only the Linux bundle. Release verification rejected those fixtures. No test download was published.
- The [manual](../user-manual.md#verify-a-signed-download) covers Windows and Mac signing status and Linux verification.
