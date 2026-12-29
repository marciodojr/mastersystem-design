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
| Current distribution | [Install](https://omg.xyz.br/install.html) and [v1.25.0 release](https://github.com/marciodojr/mastersystem-design/releases/tag/v1.25.0). Extract the Windows x64 ZIP to run the app. |
| Signing request | Windows Authenticode with timestamp for `SMS Engine.exe`. One executable per approved desktop release. |
| Team and privacy | [Code signing policy](../../SECURITY.md). Repository owner reviews external changes and manually approves each signing request. |

**Project description for the application**

SMS Engine is a free, open-source desktop editor, compiler and emulator for creating Sega Master System games. People can draw palettes and tiles, animate sprites, build maps, design sound effects and play a game they made. The editor includes an original game development course and a bundled asset library. Users can work locally without an account.

We request signing for our Windows x64 desktop executable. We build from reviewed source using GitHub Actions, exercise the extracted application against the bundled library and compile our reference game. Only the executable built by this project is submitted. The distribution ZIP also contains the license, third-party notices and version information. Users can remove it by deleting the extracted folder.

## Enrollment checklist

- Review the [Foundation conditions](https://signpath.org/terms) and privacy statement. Confirm the public website and download page link to the policy before claiming compliance. Provide the version branch link during review if the changes have not shipped yet.
- After acceptance, authorize the [SignPath GitHub connector](https://docs.signpath.io/trusted-build-systems/github) for this repository only. Bind the project to the release workflow on main, permit a single executable in the GitHub artifact and require a human approver. Allow the CI account to submit requests only.
- Record the first successful signing request, timestamped publisher, Windows verification and final archive check here. Enrollment and a trusted production test are still outstanding.
