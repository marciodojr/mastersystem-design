# 166 · Download verification

[Roadmap](../roadmaps/v1.26.0.md) · [Linux](164-linux-signing.md) · [Windows](165-windows-signing.md)

Release checks must reject unsigned, altered or mismatched Windows and Linux artifacts before they are offered for download. The two Mac archives and the optional Red Suns project retain their existing checksum checks. Keep the public site and v1.25.0 release unchanged while testing.

**Pending.** Record the approved source revision, signed workflow runs, clean operating system checks, website verification and authorized publication here. Production evidence depends on milestones 164 and 165.

## Candidate evidence

The [preflight check](../../internal/release/verify.py) requires exactly the five downloads, combined checksums and eight Windows and Linux signature, checksum and inventory files. It verifies both platforms against the approved commit. [Pages verification](../../internal/release/website.py) repeats the check against the annotated tag before rendering.

- Ten release tests and five website tests cover the workflow restrictions, archive replacement, identity arguments, checksum handling, missing evidence and failures. Both workflow files passed actionlint 1.7.12.
- Rendered the 12 pages in local and release layouts using [native CI artifacts](https://github.com/marciodojr/mastersystem-design/actions/runs/52637393531). The release rendering used placeholder bundles for link checks only. It offered two bundle links, one per signed platform. Release verification rejected those fixtures. No test download was published.
- The [manual](../user-manual.md#verify-a-signed-download) covers Windows publisher details and Linux verification. Keep Apple notarization outside this release.

Production checks remain open until both signing runs and a separate authorization to publish.
