# 165 · Windows Authenticode

[Roadmap](../roadmaps/v1.26.0.md) · [Code signing policy](../../SECURITY.md) · [SignPath terms](https://signpath.org/terms)

## SignPath Foundation application draft

**Status.** Prepared for the [application form](https://signpath.org/apply). The owner needs to supply a private contact address, confirm team membership, multifactor authentication and the terms, then submit. No enrollment, certificate or approval is claimed.

| Field | Proposed answer |
|---|---|
| Project | SMS Engine |
| Maintainer | Marcio Dias, [@marciodojr](https://github.com/marciodojr) |
| Website | [omg.xyz.br](https://omg.xyz.br/) |
| Source | [marciodojr/mastersystem-design](https://github.com/marciodojr/mastersystem-design) |
| License | [MIT](../../LICENSE). Review the bundled library license and generated dependency notices with the application. |
| Download page during review | [Windows ZIP and code signing policy](https://github.com/marciodojr/mastersystem-design/blob/v1.26.0/SECURITY.md) on the public PR branch |
| After website publication | [Install page and code signing policy](https://omg.xyz.br/install.html#code-signing-policy) |
| Current distribution | [v1.25.0 release](https://github.com/marciodojr/mastersystem-design/releases/tag/v1.25.0). Extract the Windows x64 ZIP to run the app. |
| Signing request | Windows Authenticode with timestamp for `SMS Engine.exe`. One executable per approved desktop release. |
| Team and privacy | [Code signing policy](../../SECURITY.md). Repository owner reviews external changes and manually approves each signing request. |

**Project description for the application**

SMS Engine is a free, open-source desktop editor, compiler and emulator for creating Sega Master System games. People can draw palettes and tiles, animate sprites, build maps, design sound effects and play a game they made. The editor includes an original game development course and a bundled asset library. Users can work locally without an account.

We request signing for our Windows x64 desktop executable. We build from reviewed source using GitHub Actions, exercise the extracted application against the bundled library and compile our reference game. Only the executable built by this project is submitted. The distribution ZIP also contains the license, third-party notices and version information. Users can remove it by deleting the extracted folder.

## Enrollment checklist

- Review the [Foundation conditions](https://signpath.org/terms) and privacy statement. Confirm the public website and download page link to the policy before claiming compliance. Provide the version branch link during review if the changes have not shipped yet.
- After acceptance, authorize the [SignPath GitHub connector](https://docs.signpath.io/trusted-build-systems/github) for this repository only. Bind the project to the release workflow on main, permit a single executable in the GitHub artifact and require a human approver. Allow the CI account to submit requests only.
- Record the first successful signing request, timestamped publisher, Windows verification and final archive check here. Enrollment and a trusted production test are still outstanding.

## Candidate evidence

The [workflow](../../.github/workflows/sign.yml) submits a ZIP containing only the executable, identified by the same run's artifact ID. It requires the protected environment and the approved provider settings. The [Windows step](../../internal/release/windows.py) puts the result in the original archive layout. It extracts the final file, runs the [native trust check](../../internal/release/authenticode.ps1) and exercises the library and Red Suns build before the archive can receive its Sigstore signature.

Using the [native Windows candidate](https://github.com/marciodojr/mastersystem-design/actions/runs/52637393531), osslsigncode 2.13 accepted a disposable Authenticode signature only with its test trust anchor. The unchanged unsigned build, modified file and untrusted signer failed. Repacking preserved every companion file. These local checks ran on Linux. The Windows candidate workflow separately requires rejection of the unsigned EXE under Windows.

**Outstanding.** No SignPath application was submitted. A successful trusted timestamp, publisher name, provider approval, signature validation and launch on a clean Windows machine need production evidence.

After the dependency update a local Windows x64 cross-build also passed govulncheck in binary mode. The native runner checks the packaged executable again.
