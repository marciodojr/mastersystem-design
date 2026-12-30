# 166 · Download verification

[Roadmap](../roadmaps/v1.26.0.md) · [Linux](164-linux-signing.md) · [Windows](165-windows-signing.md)

The approved v1.26.0 scope requires a verified Linux archive and signed checksum file. All downloads require checksums. Windows ships unsigned and macOS keeps ad hoc signatures. Both limitations appear on Install, in Welcome and in the release notes. The v1.25.0 release remains unchanged.

**Pending.** Record the approved source revision, signed workflow runs, clean operating system checks, website verification and authorized publication here. Production evidence depends on milestones 164 and 165.

## Candidate evidence

The [preflight check](../../internal/release/verify.py) requires exactly the five downloads, combined checksums and four Linux signature, checksum and inventory files. It verifies Linux against the approved commit. [Pages verification](../../internal/release/website.py) repeats the check against the annotated tag before rendering.

- Ten release tests and five website tests cover the workflow restrictions, archive replacement, identity arguments, checksum handling, missing evidence and failures. Both workflow files passed actionlint 1.7.12.
- Rendered the 12 pages in local and release layouts using [native CI artifacts](https://github.com/marciodojr/mastersystem-design/actions/runs/52637393531). The release rendering used placeholder bundles for link checks only. The initial design offered two bundle links. The approved v1.26.0 scope offers only the Linux bundle. Release verification rejected those fixtures. No test download was published.
- The [manual](../user-manual.md#verify-a-signed-download) covers Windows and Mac signing status and Linux verification.

Verify real Linux signatures and the signed inventory against the reviewed release commit before publishing. Windows signing and Apple notarization remain future work.
