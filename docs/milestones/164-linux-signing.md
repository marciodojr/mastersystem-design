# 164 · Linux and archive verification

[Roadmap](../roadmaps/v1.26.0.md) · [Identity and release policy](163-desktop-identity.md)

The Linux archive must be verifiable without a Windows account or long-lived signing key. Keep signing credentials out of pull requests. Use Sigstore to bind the final archive to the approved repository, workflow and source commit. Include a machine-readable inventory of executable dependencies.

**Baseline.** The Linux candidate installed the expected library and rebuilt Red Suns under Xvfb. An approved production signing run and independent verification are pending.

## Candidate evidence

The [manual signing workflow](../../.github/workflows/sign.yml) has separate Windows and Linux dispatches. The protected environment permits only the main branch, requires the owner's approval and disables administrator bypass. The native job gets read access. Only the final job gets OIDC and provenance permissions. No workflow publishes a release.

The [signing tool](../../internal/release/signing.py) checks the package version and revision, inventories the packaged executable, then signs the archive and a checksum file covering both the archive and inventory. Verification requires the GitHub issuer, exact workflow on main, manual dispatch and full source SHA. The [contributor guide](../../CONTRIBUTING.md#sign-the-windows-and-linux-downloads) describes staging.

- Downloaded both native candidates from [the first build](https://github.com/marciodojr/mastersystem-design/actions/runs/52637393531) and checked their SHA-256 files. Syft 1.58.0 reported 16 Linux and 18 Windows components. This inventory describes the executable, not the entire host system.
- With disposable local credentials and offline signing configuration, Cosign 3.1.7 verified both test archives and both checksum files. Appending a byte broke each signature. A changed dependency inventory broke the digest comparison. The production verifier rejected these test bundles because they had no transparency log entries.
- Verified the upstream Cosign release bundle under its own identity. The same valid bundle failed verification against the SMS Engine workflow identity.
- A binary scan found outdated Go build inputs in the first candidates. The module now requests Go 1.27.5 and updates x/image, x/text, x/sys and x/sync. Windows and Linux packages must pass a govulncheck scan during candidate and signing builds.

The rebuilt Linux package passed the pinned binary scan, installed all 215 library files and reproduced Red Suns under Xvfb. This checks known Go advisories at scan time and does not establish absence of vulnerabilities.

**Outstanding.** Trigger the real workflow after the reviewed merge. Check the published signer, exact commit, provenance and rejection of a mismatched commit independently. Local test credentials do not establish public trust.
