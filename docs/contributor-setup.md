# Contributor Setup: Ubuntu and Windows

This guide helps you prepare a development environment for the [contribution workflow](../CONTRIBUTING.md). It covers build and test setup, not a promise that every platform or game is supported. Core and CLI tests use synthetic data and do not require a ROM or desktop session. Tests for packages that import Ebitengine may require a graphical session; do not run `smsengine` tests headlessly. Go may need network access to download module dependencies on the first run.

**Evidence:** The Ubuntu test, vet, and build checks below have been run on the inspected Ubuntu 26.04.1 amd64 host. A Windows/amd64 binary was cross-compiled from Linux; the Windows instructions, tests, and runtime have **not** been verified on Windows. The existing Ubuntu interactive evidence is limited to the exact host in the [platform decision](platform-decisions/ubuntu-desktop.md), not all Ubuntu installations.

## Ubuntu

Open a terminal. Install [Go 1.24 or newer](https://go.dev/doc/install), Git and [GitHub CLI](https://cli.github.com/). Go's installer documents how to add Go to `PATH`; open a new terminal afterward if necessary. The project pins Ebitengine v2.9.8, whose [2.9 release notes](https://ebitengine.org/en/documents/2.9.html) require Go 1.24 or newer.

Linux GUI builds require Cgo, a C compiler, `pkg-config`, and X11/GLX and ALSA development headers. On Ubuntu, if these packages are missing, install them with administrator approval:

```sh
sudo apt update
sudo apt install git build-essential pkg-config libx11-dev libxcursor-dev \
  libxrandr-dev libxinerama-dev libxi-dev libxrender-dev libxext-dev \
  libxxf86vm-dev libgl-dev libasound2-dev
```

Check that your tools are available. `go env CGO_ENABLED` should print `1` for the Linux build; `cc` and `pkg-config` should print their versions.

```sh
git --version
gh --version
go version
go env CGO_ENABLED
cc --version
pkg-config --version
```

If you need a fork, follow the [GitHub CLI setup](../CONTRIBUTING.md#github-access) and skip this block. To clone an existing fork, replace `YOUR-USERNAME` with your account name.

```sh
gh repo clone YOUR-USERNAME/mastersystem-design
cd mastersystem-design
```

From that directory, run the focused example and full checks:

```sh
go test -count=1 ./internal/cartridge -run '^TestLoadAcceptsSupportedSizesAndDoesNotRequireHeader$' -v
go test -count=1 ./internal/smsengine/cli ./cmd/smsengine-cli
go vet ./...
mkdir -p romkit/build/bin
go build -o romkit/build/bin/ ./cmd/smsengine-cli ./cmd/smsengine
```

The focused tests should print `PASS`. Only the CLI packages are tested headlessly. The build writes both executables under the ignored `romkit/build/bin/` directory. `smsengine` combines CLI and GUI command handling in one application; use `smsengine-cli` for display-free command-line work. The M11 verification used an explicit temporary output path instead, as recorded in the [M11 process record](process/milestones/11-ubuntu-and-windows-contributor-setup.md).

If `go` or `git` is not found, check installation and `PATH` in the current terminal. If a build reports missing headers or `pkg-config` packages, check the package list above and `go env CGO_ENABLED`; changing `CGO_ENABLED` for one command can be done with `CGO_ENABLED=1 go build ./cmd/smsengine`. Package installation may require administrator approval.

For interactive use, Linux also needs a working desktop graphics session and configured audio output. On the inspected Ubuntu 26.04.1 hybrid Intel/NVIDIA host only, an inherited `EGL_PLATFORM=wayland` crashed during window creation; `EGL_PLATFORM=x11` was the documented workaround. Do not apply it as a universal Ubuntu setting. See the [Ubuntu platform decision](platform-decisions/ubuntu-desktop.md) and [user manual](user-manual.md#linux-runtime-guidance) for its exact scope.

The [Tiles artwork importer](guides/smstile.md#import-artwork) uses the desktop file chooser when `zenity` is on your Linux `PATH`. The Ubuntu package is optional. Without it, **Import artwork** uses the built-in file browser.

### Install Genesis Plus GX for ROM validation

On Ubuntu 26.04, install the libretro core and Python 3 once. This enables [independent ROM checks](concepts/20-independent-rom-validation.md). The normal Go build and test suite work without them. APT may also install RetroArch to satisfy the package's frontend dependency.

```sh
sudo apt update
sudo apt install python3 libretro-genesisplusgx
```

If APT cannot find the package, check that **Multiverse** is enabled. On systems with `add-apt-repository`, run `sudo add-apt-repository multiverse` if needed, then retry the commands above.

From the repository root, run the Go Fill example without a desktop. The helper automatically finds the Ubuntu core for the current Python architecture.

```sh
work=$(mktemp -d)
go run ./cmd/smsengine-cli rom build -o "$work/fill.sms" romkit/examples/gofill/smsengine.json &&
python3 .agents/skills/validate-rom/scripts/check.py --kit "$work/fill.sms" --out "$work/replay"
```

The report should identify Genesis Plus GX and NTSC. Check `$work/replay/100.ppm` and `$work/replay/200.ppm` for solid green 256 × 192 frames before and after reset. For your own game, use the [ROM validation skill](../.agents/skills/validate-rom/SKILL.md#independent-replay) to choose inputs and capture frames.

## Windows (Unverified)

These are proposed instructions, not a tested Windows setup or support claim. On a Windows desktop, install [Git for Windows](https://git-scm.com/install/windows), [GitHub CLI](https://cli.github.com/) and [Go 1.24 or newer](https://go.dev/doc/install), choosing installers appropriate for your machine. Reopen PowerShell after installation so updated `PATH` settings are visible.

In PowerShell, check the tools and the Go target:

```powershell
git --version
gh --version
go version
go env GOOS GOARCH CGO_ENABLED
```

For native Windows use, `GOOS` should normally be `windows`; the architecture depends on the machine. The pinned [Ebitengine v2.9.8 README](https://github.com/hajimehoshi/ebiten/blob/v2.9.8/README.md#platforms) states that its Windows build does not require Cgo. M11 cross-compiled this project's Windows/amd64 CLI with `CGO_ENABLED=0` on Linux, but did not run it on Windows. Do not infer native build, test, graphics, or audio support from that cross-build alone.

If you need a fork, follow the [GitHub CLI setup](../CONTRIBUTING.md#github-access) and skip this block. To clone an existing fork, replace `YOUR-USERNAME` with your account name.

```powershell
gh repo clone YOUR-USERNAME/mastersystem-design
Set-Location mastersystem-design
```

From the repository directory, try the same ROM-free checks. Single quotes keep the test filter literal in PowerShell:

```powershell
go test -count=1 ./internal/cartridge -run '^TestLoadAcceptsSupportedSizesAndDoesNotRequireHeader$' -v
go test -count=1 ./internal/smsengine/cli ./cmd/smsengine-cli
go vet ./...
New-Item -ItemType Directory -Force romkit/build/bin
go build -o romkit/build/bin/ ./cmd/smsengine-cli ./cmd/smsengine
```

If successful, the focused tests should print `PASS` and the build should write both executables under `romkit/build/bin/`; do not commit them. Do not run `smsengine` tests headlessly. These expected outcomes are unverified on Windows. If commands are not found, reopen PowerShell and check `PATH`; if a build reports a C compiler or Cgo error, inspect `go env CGO_ENABLED` and the error before changing your toolchain. Do not apply the Ubuntu-specific EGL workaround on Windows.

Record your Windows version, architecture, tool versions, command output, and any failures when reporting results. A successful build or test run would not by itself establish interactive graphics, audio, or ROM compatibility.

## Next Step

Return to the [first-contribution exercise and pull-request workflow](../CONTRIBUTING.md#try-a-small-change). Use only ROMs you are permitted to use, and never commit ROM binaries or private data. For emulator operation rather than development setup, see the [user manual](user-manual.md).
