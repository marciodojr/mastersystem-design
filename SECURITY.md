# SMS Engine downloads and security

SMS Engine is an open-source desktop editor, compiler and emulator for making Sega Master System games. The portable Windows ZIP includes the editor, development tools, asset library and both game courses.

**[Download SMS Engine v1.30.0 for Windows x64 (unsigned ZIP)](https://github.com/marciodojr/mastersystem-design/releases/download/v1.30.0/smsengine-v1.30.0-windows-amd64.zip)** · [SHA-256 checksums](https://github.com/marciodojr/mastersystem-design/releases/download/v1.30.0/SHA256SUMS) · [Other platforms](https://omg.xyz.br/install.html)

Choose **Extract All** before opening **SMS Engine.exe**. Keep Windows security checks enabled.

## Code signing policy

The [Windows signing workflow](.github/workflows/sign.yml) uses SignPath. **SignPath Foundation approval is pending.** Windows signing and macOS Developer ID signing and notarization are coming soon. The v1.30.0 Windows executable is unsigned. The Mac builds are ad hoc signed without notarization.

**Requested service for Windows**

Free code signing provided by [SignPath.io](https://about.signpath.io/), certificate by [SignPath Foundation](https://signpath.org/).

The v1.30.0 workflow uses Sigstore for the [Linux archive and its checksum file](docs/user-manual.md#verify-a-signed-download). See the [release notes](docs/releases/v1.30.0.md) for platform coverage.

- [Marcio Dias (@marciodojr)](https://github.com/marciodojr) owns this repository and is the designated committer, reviewer of external contributions and signing approver. Contributors may propose changes by pull request. Team members must use multifactor authentication on GitHub and SignPath.
- Review the source, dependencies, build recipe, automation and tested revision before authorizing signing. Only release builds from this repository's main branch qualify. Each signing request needs manual approval. Pull requests receive no signing credentials.
- Only SMS Engine's own executable may go to SignPath. User projects, imported artwork, arbitrary files, third-party tools and Mac packages are outside that request. Keep production credentials in the protected signing environment.
- Verify release files before distribution. If a signing identity is compromised, stop releases, revoke affected access, notify the provider, identify affected files by digest and warn users through release notes. Issue corrected artifacts under a new version after investigation.

## Privacy and removal

SMS Engine works locally. It stores preferences and recent project paths in the user configuration directory. It does not send project data or telemetry to a remote service. Opening documentation, release links or an external editor at your request invokes your browser or editor. Their own privacy settings apply. Never include private projects, tokens or keys in a report.

Close the app and delete the extracted program folder to uninstall. Your project folders remain yours. To remove preferences, back up the `smsengine` directory under your user configuration folder before deleting it. On Windows this is under `%AppData%` and on Linux it is under `$XDG_CONFIG_HOME` or `~/.config`.

## Report a problem

If a signature or checksum fails, stop before running the program. Contact the [maintainer](https://github.com/marciodojr) privately with the download URL, version, operating system, file digest and verification error. If no private contact is listed, request a private channel in the issue tracker without publishing vulnerability details.
