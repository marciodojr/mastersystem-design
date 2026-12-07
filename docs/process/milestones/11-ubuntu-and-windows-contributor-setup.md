# Milestone 11: Ubuntu and Windows Contributor Setup Process Record

**Date:** 2026-12-07
**Scope:** Contributor setup documentation; no new platform-support or ROM compatibility claim.

## Sources and Host

The Ubuntu Desktop Specialist reviewed the existing [Ubuntu platform decision](../../platform-decisions/ubuntu-desktop.md) and inspected the current host without changing settings or installing packages. The observed environment was Ubuntu 26.04.1 LTS, Linux/amd64, Go 1.27.4, Git 2.53.0, GCC 15.2.0, pkg-config 2.5.1, and `CGO_ENABLED=1`. The documented Ubuntu native packages were installed. The active graphics renderer was not verified.

Windows guidance refers to the [Go installer](https://go.dev/doc/install), [Git for Windows](https://git-scm.com/install/windows), and the pinned [Ebitengine v2.9.8 README](https://github.com/hajimehoshi/ebiten/blob/v2.9.8/README.md#platforms), which says its Windows build does not require Cgo. Ebitengine's [2.9 release notes](https://ebitengine.org/en/documents/2.9.html) state Go 1.24 or newer is required. These sources are not a project-specific Windows acceptance test.

## Verification

- On the observed Ubuntu host, `go test -count=1 ./...`, `go vet ./...`, and `go build -o /tmp/mastersystem-m11-ubuntu ./cmd/mastersystem` passed with Cgo enabled. The temporary build output avoided overwriting a repository file. `internal/audio` has no direct test files.
- The guide's focused `go test -count=1 ./internal/cartridge -run '^TestLoadAcceptsSupportedSizesAndDoesNotRequireHeader$' -v` command passed on Ubuntu.
- On the same Linux host, `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o /tmp/mastersystem-m11-windows-amd64.exe ./cmd/mastersystem` succeeded. This is cross-compilation only; the binary was not executed.
- No Windows environment, PowerShell session, native Windows tests, desktop launch, graphics, or audio were tested. Git fork/clone/push and package installation were not performed during M11 verification.
- The [setup guide](../../contributor-setup.md) labels Windows instructions and runtime support unverified. It retains the `EGL_PLATFORM=x11` workaround only for the existing documented Ubuntu host and does not generalize it.

## Artifacts and Remaining Work

The [M11 milestone plan](../../milestones/11-ubuntu-and-windows-contributor-setup.md) was written before the guide. The [contributor setup guide](../../contributor-setup.md) separates Ubuntu and Windows instructions, and [CONTRIBUTING.md](../../../CONTRIBUTING.md) links to it. Local links and Markdown diagnostics were checked. No ROM or other binary was added to the repository. Any future Windows validation must record the actual OS, architecture, tool versions, commands, and outcomes rather than treating this cross-build as runtime evidence.