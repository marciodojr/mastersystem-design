# 164 · Linux and archive verification

[Roadmap](../roadmaps/v1.26.0.md) · [Identity and release policy](163-desktop-identity.md)

The Linux archive must be verifiable without a Windows account or long-lived signing key. Keep signing credentials out of pull requests. Use Sigstore to bind the final archive to the approved repository, workflow and source commit. Include a machine-readable inventory of executable dependencies.

## Production verification

The [approved Linux signing run](https://github.com/marciodojr/mastersystem-design/actions/runs/52646744018) built [`cac05c125548`](https://github.com/marciodojr/mastersystem-design/commit/cac05c125548886b29045be6d8ff28c73c2237ccfa65dfb320e0077912590724) on main and signed the final archive and its checksum file. The [build attestation](https://github.com/marciodojr/mastersystem-design/attestations/88657692) covers the archive and the CycloneDX inventory.

On a separate Linux host, Cosign verified both signatures and both attested subjects in isolated environments with fresh trust caches. Each check used a new temporary home directory without access to the development checkout or user credentials. The workflow identity, GitHub issuer, manual trigger and source revision matched. Verification rejected a modified archive, a different identity and the pre-merge revision. The archive SHA-256 was `0659966b94dfc8eb02cc3a93dd1595719d83ab31b1957532e8fbc1b65d359f0c`.

The executable matched the separate [desktop build](https://github.com/marciodojr/mastersystem-design/actions/runs/52646744218) byte for byte. It opened Welcome under Xvfb, installed all 215 library files and compiled the reference Red Suns ROM with the expected digest and an empty executable search path.

## Candidate evidence

The [manual signing workflow](../../.github/workflows/sign.yml) has separate Windows and Linux dispatches. The protected environment permits only the main branch, requires the owner's approval and disables administrator bypass. The native job gets read access. Only the final job gets OIDC and provenance permissions. No workflow publishes a release.

The [signing tool](../../internal/release/signing.py) checks the package version and revision, inventories the packaged executable, then signs the archive and a checksum file covering both the archive and inventory. Verification requires the GitHub issuer, exact workflow on main, manual dispatch and full source SHA. The [contributor guide](../../CONTRIBUTING.md#sign-the-windows-and-linux-downloads) describes staging.

- Downloaded both native candidates from [the first build](https://github.com/marciodojr/mastersystem-design/actions/runs/52637393531) and checked their SHA-256 files. Syft 1.58.0 reported 16 Linux and 18 Windows components. This inventory describes the executable, not the entire host system.
- With disposable local credentials and offline signing configuration, Cosign 3.1.7 verified both test archives and both checksum files. Appending a byte broke each signature. A changed dependency inventory broke the digest comparison. The production verifier rejected these test bundles because they had no transparency log entries.
- Verified the upstream Cosign release bundle under its own identity. The same valid bundle failed verification against the SMS Engine workflow identity.
- A binary scan found outdated Go build inputs in the first candidates. The module now requests Go 1.27.5 and updates x/image, x/text, x/sys and x/sync. Windows and Linux packages must pass a govulncheck scan during candidate and signing builds.

The rebuilt Linux package passed the pinned binary scan, installed all 215 library files and reproduced Red Suns under Xvfb. This checks known Go advisories at scan time and does not establish absence of vulnerabilities.
