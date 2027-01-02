# Contributing

You do not need prior knowledge of the Master System or Go to start. This guide takes you from a checkout to a small, ROM-free test change. Agent tools such as GitHub Copilot are optional.

The ROM kit uses Go for ROM source and the build tools. Kit contributions cover the Go-to-Z80 compiler, the tile and sound editors, and the samples that verify their exports. See the [v1.3.0 scope and milestones](docs/roadmaps/v1.3.0.md).

## Before You Begin

Install [Git](https://git-scm.com/install/), [GitHub CLI](https://cli.github.com/) and [Go](https://go.dev/doc/install) 1.25 or newer. The project selects Go 1.27.5 for builds with automatic toolchain selection enabled. Use Git for local version control and Go to build and test the project. Check your installation in a terminal.

```sh
git --version
gh --version
go version
```

On Linux, building and testing the frontend also requires Cgo, a C compiler, and X11/GLX and ALSA development packages. See the [Ubuntu and Windows contributor setup guide](docs/contributor-setup.md) for platform-specific steps and verification limits; Windows is not yet a verified project target.

### GitHub access

Use GitHub CLI (`gh`) for every GitHub read and write, including forks, branch updates, issues, pull requests, checks and releases. Use `gh api` for operations without a dedicated command. If access fails, resolve the CLI or permission issue before continuing on GitHub. Do not switch to a browser, connector, MCP tool or separate API client.

Run `gh auth status` to check the active account. If needed, sign in with `gh auth login`. Never put credentials in the repository.

Create a fork (your own copy) and clone it to your machine. If you already have a fork, replace the first command with `gh repo clone YOUR-USERNAME/mastersystem-design`. If you have direct write access and want to work upstream, use `gh repo clone marciodojr/mastersystem-design` instead.

```sh
gh repo fork marciodojr/mastersystem-design --clone
cd mastersystem-design
git switch -c learn/cartridge-copy-test
```

The last command creates a branch, an independent line of changes. Run the remaining commands from the repository root, the top-level `mastersystem-design` directory.

If Git has no commit identity configured, set the name and email address you want recorded in your commits:

```sh
git config --global user.name "Your Name"
git config --global user.email "your-email@example.com"
```

Your commit email can be visible in public history; use a privacy-preserving address if appropriate.

## Find Your Way Around

- [README](README.md) and [user manual](docs/user-manual.md): setup and emulator usage.
- [Roadmap](docs/roadmap.md): current milestone scope and progress.
- [Architecture](docs/architecture.md) and the [contributor learning path](docs/concepts/README.md): the emulator's components, Go and Ebitengine basics, and the console they model.
- [From source code to an SMS ROM](docs/concepts/13-from-source-to-sms-rom.md) explains Z80, SDCC, devkitSMS, and the Go-to-Z80 compiler.
- [`cmd/smsengine`](cmd/smsengine/) combines the CLI and GUI packages; [`cmd/smsengine-cli`](cmd/smsengine-cli/) provides the display-free CLI. [`internal/emulator`](internal/emulator/) connects the emulated hardware.
- [`internal/cartridge`](internal/cartridge/), [`internal/cpu/z80`](internal/cpu/z80/), [`internal/vdp`](internal/vdp/), [`internal/input`](internal/input/), and [`internal/psg`](internal/psg/): cartridge, CPU, video, input, and sound behavior. [`internal/playback`](internal/playback/) coordinates frames, controls and audio. [`internal/frontend/ebiten`](internal/frontend/ebiten/) handles the host window and devices.
- Tests are usually beside the code they exercise, in files ending in `_test.go`. Core and CLI tests use synthetic data; tests for packages that import Ebitengine may require a graphical session. Do not run `smsengine` tests headlessly.

The CPU, VDP, and PSG are respectively the console's processor, video hardware, and sound generator. The [compatibility record](docs/compatibility/known-issues.md) distinguishes supported behavior from known limits. Keep emulated timing and hardware independent of host frontend APIs; consult the architecture and relevant hardware decision before changing that boundary.

## Enable the smsrom Build Tag in VS Code

The desktop **Open in VS Code** action opens a project folder with its Go entry point. For [Lesson 7](docs/guides/red-suns/from-editor-to-go.md), save in VS Code and build in SMS Engine. Test the handoff with a disposable folder containing spaces and check the manual fallback with VS Code unavailable. The extension setup below is for contributors working in a checkout.

The Go ROM examples use the `smsrom` build tag. Enable it in this workspace so VS Code can resolve both the ROM source and the generated asset names.

1. Open the repository root (the folder containing `go.mod`) in VS Code. Install or enable the [Go extension](https://marketplace.visualstudio.com/items?itemName=golang.Go) and accept its prompt to install the `gopls` language server if needed.
2. Open the Command Palette with **Ctrl+Shift+P** on Windows or Linux, or **Cmd+Shift+P** on macOS. Run **Preferences: Open Workspace Settings (JSON)**. In a single-folder workspace this opens `.vscode/settings.json`.
3. Add the following setting. If the file already has a `gopls` object, add `buildFlags` inside it. If you already pass build tags, add `smsrom` to the existing `-tags` value. [gopls build flags](https://go.dev/gopls/settings#buildFlags)

   ```json
   {
     "gopls": {
       "buildFlags": ["-tags=smsrom"]
     }
   }
   ```

4. Save the settings and open [the Go pickup demo](romkit/examples/gopickup/cmd/main.go). Run **Go to Definition** on `GemTiles`. It should open [manifest_assets.go](romkit/examples/gopickup/cmd/manifest_assets.go). If VS Code still reports the name as undefined, run **Go: Restart Language Server** from the Command Palette.

If you changed the manifest, regenerate `manifest_assets.go` using the [kit guide](docs/guides/smsengine-workspace.md#resolve-manifest-assets-in-your-editor). Build the ROM with `smsengine rom build` as described in the [pickup demo walkthrough](docs/guides/interactive-pickup-demo.md).

## Try a Small Change

The cartridge loader copies a ROM image into the emulated cartridge. A test can check that changing the caller's byte slice afterward does not change cartridge data. No ROM file is needed: the test creates its own bytes in memory.

In Go, a package is a group of related source files. A function named `Test...` that accepts `*testing.T` is a test; `make` creates a byte slice, and `t.Fatal` or `t.Fatalf` reports a failure. The existing test file already imports the `testing` package used below.

1. Open [`internal/cartridge/cartridge_test.go`](internal/cartridge/cartridge_test.go), read a nearby test, and add this test at the end of the file:

   ```go
   func TestLoadCopiesInputImage(t *testing.T) {
       image := make([]byte, 8*1024)
       image[0] = 0x42
       cartridge, err := Load(image)
       if err != nil {
           t.Fatal(err)
       }
       image[0] = 0x99
       if got := cartridge.Read(0); got != 0x42 {
           t.Fatalf("Read(0) = %#02x, want 0x42", got)
       }
   }
   ```

2. Format the changed Go file and run the focused test from the repository root:

   ```sh
   gofmt -w internal/cartridge/cartridge_test.go
   go test -count=1 ./internal/cartridge -run '^TestLoadCopiesInputImage$' -v
   ```

   The test should be listed as `PASS`. `-run` selects this test; `-count=1` avoids using a cached result. If it fails, read the reported expected and actual values and compare `Load` with the test.

3. Run the broader checks and inspect your changes:

   ```sh
   go test -count=1 ./internal/smsengine/cli ./cmd/smsengine-cli
   go vet ./...
   mkdir -p romkit/build/bin
   go build -o romkit/build/bin/ ./cmd/smsengine-cli ./cmd/smsengine
   git status --short
   git diff
   ```

   The build writes two executables under the ignored `romkit/build/bin/` directory. `smsengine` imports both command packages into one process. Use `smsengine-cli` when a display-free CLI is needed. Run `smsengine` tests in a graphical session. CLI tests exercise synthetic inputs, not game compatibility or physical desktop audio/video. If a command fails because a platform dependency is missing, record the error rather than claiming it passed.

This example is a learning exercise, not a promise that it is an unclaimed project issue. Before opening a pull request, check for existing coverage or an issue, and coordinate substantial changes with maintainers.

## Share Your Work

A pull request (PR) proposes your branch for review and merging. Review `git status` and `git diff` first. Stage only the intended files, commit them locally and open the PR with GitHub CLI.

```sh
git add internal/cartridge/cartridge_test.go
git commit -m "test: cover cartridge image ownership"
gh pr create --base main
```

When `gh` asks where to push the branch, choose your fork or the upstream repository if you work there directly. Confirm the PR targets `marciodojr/mastersystem-design` on `main`. Describe the behavior, commands and results, limitations, and any relevant issue. Submit from the terminal. Use `gh pr view` for review details and `gh pr checks` for test results. Address feedback on the same branch. Do not commit generated executables, secrets, screenshots without permission, or personal files.

### Version roadmap branches

Maintainers start each versioned roadmap on a branch named for that version, such as `v1.3.0`, and open a PR from that branch to `main`. Each verified milestone gets a commit pushed to the upstream version branch, so the same PR shows the release's progress.

Track dependencies and verification in the owning roadmap. A prior milestone commit can establish the integration baseline when needed. Local work can proceed against the appropriate baseline.

Before an authorized publication, review the full candidate, confirm the intended remote and version, and run the full test, vet, and build checks above. Stage only intended files and exclude local fixtures, private data, and generated outputs. Verify the reviewed PR's merge onto upstream `main` and recheck any source differences from the validated candidate. Confirm the version tag and release are unused, create an annotated tag on the verified merge result, and verify the published tag and release remotely. Release notes and any version references must reflect the actual release and its tested scope. Follow the [project license](LICENSE) and verify rights for any attachments.

## Preview the course website

The [application icon](internal/brand/icon-32.png) uses the three stripes from Welcome. Keep the [small icon](internal/brand/icon-16.png) legible at native size. After changing either master, the Welcome wordmark or the skyline, run `go generate ./internal/brand` and commit the regenerated [site icons and sharing cards](docs/site/icons/), [favicon](docs/site/favicon.ico) and [Windows icon](internal/brand/smsengine.ico). The site check verifies the public image URLs and dimensions for each page. Review the [wide](docs/site/icons/sms-engine.png) and [square](docs/site/icons/sms-engine-square.png) versions at thumbnail size.

Edit the [Red Suns](docs/guides/red-suns/README.md) and [Tidewatch](docs/guides/tidewatch/README.md) Markdown and their subject folders for both the repository guides and website. Keep the existing Red Suns URLs. The [site builder](docs/site/build.py) gives Tidewatch its own page and media names. The first column of the **Course** table supplies the lesson order and labels. Keep other guide pages linked from a lesson. The [layout](docs/site/layout.html) owns the overview, installation information and navigation.

The [published website](https://omg.xyz.br/) links to the [v1.30.0 downloads](https://github.com/marciodojr/mastersystem-design/releases/tag/v1.30.0). A PR preview includes local Red Suns and Tidewatch projects. The [Videos page](https://omg.xyz.br/videos.html) uses the playlist, episode links and **Series at a glance** table from [The Last Hatchling](docs/guides/workspace-help/the-last-hatchling.md). Keep rows and links in lesson order. The external project pack link appears only after verification against the release. To review without installing tools, download the **sms-engine-website** artifact from the **Course website** pull request check, extract it and open **index.html**. To rebuild locally, use Python 3.10 or later from the repository root.

```sh
python3 -m venv romkit/build/site-env
romkit/build/site-env/bin/python -m pip install -r docs/site/requirements.txt
romkit/build/site-env/bin/python docs/site/build.py
romkit/build/site-env/bin/python docs/site/check.py
```

Open **romkit/build/website/index.html**. Rerun the last two commands after edits. Check links to sections in other lessons, wide tables, GIF controls, audio and the Go exercise. The [preview workflow](.github/workflows/website.yml) checks local links and compares rendered text, code, tables and media with the guide. The build also packages **red-suns-complete-game.zip** from the [complete project](romkit/examples/redsuns/complete-game/). It builds **tidewatch-complete-game.zip** from the [Tidewatch starter](romkit/examples/tidewatch/starter/) with the [Lesson 6 manifest and Lesson 7 opening](romkit/examples/tidewatch/checkpoints/). Compare each extracted project with its finished lesson and the installed package build. Include only each project’s manifest, declared Go sources, generated declarations and license. Keep shell commands and checkpoint files out of the reader steps. Generated files stay in the ignored build directory. Publishing to GitHub Pages is a separate release step.

### Check the Tile Set catalog

The [catalog generator](docs/site/tilesets.py) discovers each `docs/tilesets/<id>/tileset.json`. To add a card, detail page and sitemap entry, supply the record, native PNG and a sample map. The [catalog tests](docs/site/test_tilesets.py) exercise this with [Station Airlock](docs/tilesets/station-airlock/tileset.json).

1. Choose a unique lowercase ID with letters, digits and hyphens. Create the matching folder under [docs/tilesets](docs/tilesets/). Use [Snow Lane](docs/tilesets/snow-lane/tileset.json) or [Snow Cabins](docs/tilesets/snow-cabins/tileset.json) as a template.
2. Set `id`, `name`, `theme`, `type` (`Terrain` or `Objects`), a unique `description` and searchable `tags`. Include the creator and MIT license. Keep the license notice with the artwork. Supply `sheetAlt` for the sheet and `sceneAlt` for the assembled map.
3. Save the native sheet as `<id>.png` and set `download` to that filename. Give its tile counts in `columns` and `rows`, with `tileSize` set to 8. Set `scene` to `scene.png` and include a 256 × 192 map. Use the same 16 SMS colors for both PNGs. Record the palette name, game slot and values in ink order. The build checks every pixel against the swatches, including opacity.
4. Give each named group an ID and a rectangle in 8 × 8 tiles. Count columns and rows from zero. Set `places` to the top-left map positions of each stamp. An empty list leaves a spare off the map. When a pair is ready, link the two records with reciprocal `companion` IDs and match their theme and palette. A single sheet can omit `companion`.
5. Run the [preview commands](#preview-the-course-website), including the dependency install for Pillow, and `romkit/build/site-env/bin/python -m unittest discover -s docs/site`. Find the new card by tag, check the group table and compare the downloaded bytes with the source. Confirm `tileset-<id>.html` appears once in the generated sitemap. The page list and search data come from the records.

For two views, follow [Mansion Drive](docs/tilesets/mansion-drive/tileset.json). Keep the exterior in `scene`. Add `interior` with a separate 256 × 192 PNG and describe it in `interiorAlt`. Tag both sheets with “interior” and “exterior”. Check both views with scripting off, then enable it and try both searches under the same theme.

In the extracted preview, open **Tile Sets** and search for “path”. Switch between **Woodland** and **Snow village**. Open a result and return to the catalog. Check that the filters persist. Choose **Clear filters**, search for “airlock” and try a theme with no matches. With JavaScript off, follow each card and save the PNG. See [milestone 183](docs/milestones/183-contrasting-themes.md) for the browser and import checks.

Edit the [illustrated import tutorial](docs/tilesets/README.md) once for the repository and website. Under **How to import**, test both **From a PNG** and **From the library** in the extracted preview. The website renders the Markdown as `import-tilesets.html`, rewrites the sheet links and copies the referenced editor images. Include any additional source images in the [website workflow](.github/workflows/website.yml). See the [library round trip](docs/milestones/181-import-tile-sets.md#verification).

### Rebuild the Tile Set examples

The [Woodland Crossing download](docs/tilesets/woodland-crossing/README.md) uses the bundled **Village daylight** palette. Each digit in [sheet.txt](docs/tilesets/woodland-crossing/sheet.txt) is a hexadecimal ink index. Spaces divide 16-pixel blocks. Each pair of digits in [scene.txt](docs/tilesets/woodland-crossing/scene.txt) selects a block by row and column. Keep the [catalog record](docs/tilesets/woodland-crossing/tileset.json) and its ordered SMS color values in sync with the art.

The [Woodland Pines record](docs/tilesets/woodland-pines/tileset.json) defines rectangular groups on its [objects sheet](docs/tilesets/woodland-pines/sheet.txt). Each entry in `places` gives a top-left column and row in 8 × 8 tiles on the crossing. An empty list keeps an alternate pose off the sample map.

[Seaside](docs/tilesets/seaside-shore/README.md) uses **Design review**. [Desert](docs/tilesets/desert-canyon/README.md) uses **Village daylight**. Keep each terrain group on whole 2 × 2 blocks. Its example placements must agree with the layout. Place objects in whole 8 × 8 tiles. Check the opaque backgrounds against the terrain at each position.

For [building pairs](docs/tilesets/buildings_test.go), add `interior.txt` alongside `scene.txt` on the terrain sheet. Use `interiorPlaces` for groups stamped inside. Keep the same doorway bounds and placement in both rooms. The generated two-room projects use **Up** to enter and **Down** to return.

For the worked examples, keep the editable grids, enlarged preview and placement guide alongside the catalog images. [The Go tests](docs/tilesets/woodland_test.go) import both sheets independently, stamp the advertised groups and check the saved maps. Follow `TestSnowVillage` to add a replay for another pair.

Run `CGO_ENABLED=0 go test -count=1 -v ./docs/tilesets` to check the native downloads, previews, saved sheets, bridge lengths and combined scenes. After editing the source grids, append `-redraw-tilesets` to regenerate all example PNGs or `-redraw-woodland` for Woodland alone. Review them at native size and rerun without the flag. See the [bridge](docs/milestones/179-woodland-crossing.md#repeat-the-checks), [outdoor](docs/milestones/182-outdoor-themes.md#repeat-the-checks) and [contrasting theme](docs/milestones/183-contrasting-themes.md#repeat-the-checks) replays before changing the recorded cartridge results.

### Check the sitemap

Add new public HTML pages to `pages` in the [site builder](docs/site/build.py). Each build writes `sitemap.xml` and `robots.txt` beside `index.html` in the preview. The sitemap uses each page’s canonical URL once, including `https://omg.xyz.br/` for the homepage. Downloads, media and search filters stay out of the page list. Keep source files outside the preview directory. Rebuilding removes retired SMS Engine pages from that directory.

Run the build and [site check](docs/site/check.py) above. Check the reported page count and run `romkit/build/site-env/bin/python -m unittest discover -s docs/site` to test additions, renames and removals. After an [authorized deployment](#separate-release-and-pages-publication), verify that `/robots.txt` advertises `https://omg.xyz.br/sitemap.xml` and the public sitemap matches the reviewed build.

## Package and verify the desktop release

The Windows package uses `go run github.com/akavel/rsrc@v0.10.2` at build time to embed the icon in the executable. macOS uses `iconutil` to build the standard and Retina sizes before signing the app. The Linux archive includes `smsengine.png` for launchers. Check the application icon in the shell and the running window on each supported desktop.

Keep the version in [package.py](internal/release/package.py), [downloads.py](docs/site/downloads.py), the [website layout](docs/site/layout.html) and [Welcome](internal/smsengine/gui/editor/shell/ui/dialogs.yaml) aligned. Update the name and three highlights alongside the release notes. Leave `released` empty for previews so the app links to the notes on the version branch. Before building the approved release, set the publication date and remove preview labels from the notes. [Regenerate the UI](#generate-and-check-the-ui). Check **What’s new** offline at 848 × 620, then verify the versioned notes and download destinations. The editor uses the bundled summary without polling GitHub.

Open the **Desktop candidates** check on the version PR. The [native packaging workflow](.github/workflows/desktop.yml) builds Windows x64, Linux x64 and both Mac architectures at the PR head. Each artifact contains the desktop archive, a SHA-256 file and the inventory of the installed library. Run [package.py](internal/release/package.py) on the target to reproduce this locally. Use Python 3.12 or newer, Go and the [desktop dependencies](docs/user-manual.md#prerequisites). On Linux use a graphical session or Xvfb.

```sh
EGL_PLATFORM=x11 xvfb-run -a python3 internal/release/package.py
romkit/build/site-env/bin/python -m unittest discover -s docs/site
```

The package check extracts the app, installs the embedded catalog into a new directory, compares every file with the checkout and builds the complete reference game with an empty tool search path. The archive contains the project license, library license and dependency notices. The macOS app is ad hoc signed. Neither this signature nor a CI build proves platform trust or an interactive installation. Record clean desktop launch, sound and [course checks](docs/milestones/161-desktop-course.md) before approving a target.

### Sign the Windows and Linux downloads

The [code signing policy](SECURITY.md) covers v1.26.0 onward. Use the [version workflow](#version-roadmap-branches) and obtain approval for the exact merged commit before requesting production signatures. The [desktop checks](.github/workflows/desktop.yml) build unsigned Windows and Linux candidates on PRs and run `govulncheck` against each extracted executable. A binary scan can flag symbols without demonstrating that they are reachable. Review any findings before proceeding. Reproduce locally with `python3 internal/release/package.py --scan`. Run `python3 -m unittest discover -s internal/release` to test the release checks without secrets.

The [signing workflow](.github/workflows/sign.yml) runs by manual dispatch on `main` only. It builds from source in that run. Keep the `smsengine-signing` environment restricted to the main branch with owner review and administrator bypass disabled. Review the source SHA before approving each job. The owner can approve a dispatch they started. The workflow never tags, creates a release or deploys Pages.

Windows publisher signing and Apple Developer ID signing and notarization are planned for a later release. For v1.30.0, dispatch only the Linux signing job. Keep the Windows integration available for testing after enrollment. Before using it, complete the [SignPath enrollment checklist](docs/milestones/165-windows-signing.md). Configure a ZIP artifact with exactly one `SMS Engine.exe` at its root. The signing policy must require approval and a trusted timestamp. Set environment variables `SIGNPATH_ORGANIZATION_ID`, `SIGNPATH_PROJECT_SLUG` and `SIGNPATH_SIGNING_POLICY_SLUG` to the provider's actual values. Store the submitter token only as an environment secret with `gh secret set SIGNPATH_API_TOKEN --env smsengine-signing`. Use the interactive prompt. Never include a token in a command line, issue or PR.

```sh
gh workflow run sign.yml --ref main -f target=linux-amd64
gh run list --workflow sign.yml --json databaseId,headSha,status,conclusion
```

The Linux job works independently of SignPath. Windows submits the executable from the same run to SignPath, repacks the ZIP and tests the signed app on Windows. Confirm both the GitHub deployment and the SignPath request before approval. The final job uses the GitHub OIDC identity for public Sigstore signing. It inventories the executable with Syft, signs the archive and its per-platform checksum file, verifies both signatures and emits a provenance attestation. No persistent Cosign key is required.

### Record what’s new

For every SMS Engine release, make a short **What’s new in SMS Engine vX.Y.Z** video from the candidate before publishing. Use the Welcome highlights and release notes to pick a task. Show the result, demonstrate it in the running editor with a disposable project and show how to keep or undo the change. Check the on-screen labels against the candidate. Keep the master, thumbnail, English captions, description and upload records outside Git and the download archives.

Use the **SMS Engine Releases** YouTube playlist, newest version first. Keep it separate from The Last Hatchling course. Check the channel, playlist and existing uploads before adding a video. Include the versioned release link, installation page and chapter times in the description. Check a complete local playback, then verify the processed upload, cover and captions before making it public. Check the watch link in playlist context while signed out and add it to the GitHub release notes.

If YouTube limits uploads, record the pending publication with the version and retry after the limit clears. The software can ship once its own checks pass. Verify that the retry added just one video and that earlier releases still open.

### Separate release and Pages publication

1. Run **Desktop candidates** for the approved main commit and check all four jobs. Use its Windows ZIP and both ad hoc Mac ZIPs. For Linux, require a successful **Sign desktop download** run at the same commit. Download `gh run download RUN_ID -n signed-linux-amd64 -D OUTPUT`. Check each archive's original checksum. Compare all `.library.txt` inventories outside the upload directory. Never substitute a candidate for the signed Linux archive.
2. Stage the four desktop archives and the website's `red-suns-complete-game.zip` and `tidewatch-complete-game.zip`. Include the reviewed `the-last-hatchling-course.zip` from the course production folder or the preceding release when unchanged. It contains the illustrated offline guide and 17 editable projects, without ROMs or videos. Verify the projects before changing the pinned SHA-256 in [downloads.py](docs/site/downloads.py). The Logs starter has a deliberate missing source until the lesson fixes it. For the Linux archive alone, include the four files ending in `.sigstore.json`, `.cdx.json`, `.sha256` and `.sha256.sigstore.json`. The signed checksum file covers the archive and its CycloneDX inventory. The combined `SHA256SUMS` covers all seven downloads. Run the following from the clean reviewed checkout with Cosign 3 on PATH, setting `STAGE` to the staging directory.

```sh
(cd "$STAGE" && sha256sum *.zip *.tar.gz > SHA256SUMS && sha256sum -c SHA256SUMS)
python3 internal/release/verify.py "$STAGE" "$(git rev-parse HEAD)"
```

3. Complete the platform checks above. Keep the Windows and Mac signing limitations visible. After approval, create and verify the annotated tag for that commit, then use `gh release create` with `--verify-tag`, the reviewed release notes and all twelve verified files. Keep earlier releases unchanged.
4. For a separate Pages review, use a clean checkout of the published tag with the site dependencies, Cosign 3 and no previous website output. Run `romkit/build/site-env/bin/python internal/release/website.py`. This [verification tool](internal/release/website.py) downloads the release with GitHub CLI and repeats the [verification](internal/release/verify.py) against the tag commit before comparing the two locally built project ZIPs and rendering. Check the Linux bundle link, Windows and Mac notices, downloads and lesson links.

After explicit Pages authorization, use another clean checkout and run the same tool with `--publish`. This repository already serves the root of **gh-pages**. Updates require the existing site marker, keep the custom domain from the Pages settings in the root `CNAME` file and use a fast-forward. Reserve `--initialize` for a repository without a Pages branch. GitHub may enable Pages automatically when the branch is created. If it reports that Pages is already enabled, verify the source and deployed commit before retrying. Check deployment with `gh api repos/marciodojr/mastersystem-design/pages`, compare `gh api repos/marciodojr/mastersystem-design/pages/builds/latest` with the submitted commit, then verify the [public website](https://omg.xyz.br/), all lesson links and release downloads. No PR check creates a release or deploys Pages.

## Draw Grimoires artwork

For a new drawing or visual edit, start with the [art collections](docs/games/grimoires/art-direction.md). Follow the [proposal and review process](docs/games/grimoires/art/README.md) or invoke [`$draw-grimoires-art`](.agents/skills/draw-grimoires-art/SKILL.md). Keep each drawing, view or pose in a separate file under its subject. Assemble galleries with Markdown links. Show the concept first and wait for approval of the specific revision before editing the game. The skill includes a read-only lookup for shared tiles and poses.

Use [`$convert-tile-set`](.agents/skills/convert-tile-set/SKILL.md) to preview and import approved artwork with `smsengine-cli`. Keep the recipe, preview, layout and savings report. Use [`$place-tile-set`](.agents/skills/place-tile-set/SKILL.md) to inspect a saved sheet, review map changes, apply the matching token and verify the ROM. To practice both skills without changing a game, run the orientation exercise in the first skill and continue in the same shell with the second. The [CLI walkthrough](docs/guides/import-tile-sets.md) covers a disposable Grimoires copy.

After implementation, compare the result at game scale, check other uses of shared patterns and follow the ROM checks below. Use the [return journey](docs/milestones/98-return-journey.md#reproduce-the-captures) for current dungeon and chamber routes.

## ROMs and Licenses

For ROM changes, follow the [ROM validation skill](.agents/skills/validate-rom/SKILL.md). Record the exact image hash and test the affected behavior in SMS Engine. The [independent validation walkthrough](docs/concepts/20-independent-rom-validation.md) shows how to replay the same image in Genesis Plus GX with a local core. See [Ubuntu installation and a quick replay](docs/contributor-setup.md#install-genesis-plus-gx-for-rom-validation). This optional check adds no dependency to the engine or the Go test suite. Report physical console tests separately.

For [banked projects](docs/rom-development/20-go-rom-contract.md#cartridge-selection), set `cartridge` to `sega-64k`, `sega-128k`, `sega-256k`, `sega-512k` or `sega-1024k`. Each switched record must fit a 16 KiB bank. Check the reported gaps for placement failures. Fixed overflow still requires reducing the 32,752-byte resident payload.

Run `python3 .agents/skills/validate-rom/scripts/check.py --banked --expect-kib 1024 "$rom"` for 1 MiB, substituting the selected KiB count for smaller builds. Compare the entire SHA-256 digest. The boot checksum skips switched data and loaders may truncate the file to the declared 32 KiB. Repeat the [bank marker checks](docs/milestones/96-cartridge-sizes.md#reproduce-the-marker-test) after layout changes. Keep using `--kit` for fixed images.

When changing [switched readers](docs/milestones/95-switched-room-reads.md), run `go test -count=1 ./internal/romkit/rombuild/gocompile -run 'SwitchedReaders|NestedSwitch'` first. Run `go test -count=1 -v ./romkit/examples/grimoires -run '^TestGrimoires'` to check the five-room banked game, audio and timing. The [chamber replay](docs/milestones/97-hidden-chamber.md#replay-the-detour) includes the Map edit check.

Keep each game's gameplay, timing and recovery tests next to its project under `romkit/examples/<game>`. Use `go test -count=1 ./romkit/examples/<game>` to run one game. Put checks across the catalog in `romkit/examples` and reusable build, input, sound and pixel probes in [romkit/romtest](romkit/romtest/). Keep synthetic compiler and linker tests in `internal/romkit/rombuild`. Test files belong outside the game's `cmd` folder so the cartridge compiler and project downloads only receive game sources.

For changes to the Go-to-Z80 compiler, run `go test -count=1 ./internal/romkit/rombuild/... ./romkit/examples/...`. This includes video, controller input and asset playback with an isolated `PATH`. See the [Go-only kit examples](docs/guides/first-go-rom.md).

For [Escape the Red Suns](romkit/examples/redsuns/README.md#check-the-three-builds), keep the playable `complete-game` project in sync with the [Lesson 6 copy](romkit/examples/redsuns/README.md#play-your-own-lesson-project). Update the lesson checkpoint or the source in `maps/cmd/`, generate a fresh copy and review the corresponding changes to `complete-game/smsengine.json` and `complete-game/cmd/`. Run `go test -count=1 ./romkit/examples/redsuns/maps ./romkit/examples/redsuns ./romkit/examples -run '^(TestCompleteGameMatchesCourse|TestRedSuns|TestExampleAssetDeclarationsAreCurrent)'`. For gameplay changes, also run the [full journey checks](docs/milestones/161-course-replay.md#replay-the-routes).

For [Tidewatch](romkit/examples/tidewatch/README.md), run `go test -count=1 -v ./romkit/examples/tidewatch -run '^TestTidewatch'` and the [independent routes](docs/milestones/168-lantern-pier.md#replays). For the [Go lesson](docs/guides/tidewatch/07-opening.md), keep the editable [opening](romkit/examples/tidewatch/starter/cmd/opening.go) and [worked example](romkit/examples/tidewatch/checkpoints/07-opening.go.txt) aligned. `TestTidewatchOpening` compares the reader edits with recovery, including both sale refunds. Run `go test -count=1 ./internal/smsengine/gui/editor -run '^Test(Course|Welcome)'` in a graphical session after changing bundled course resources or shortcuts.

For [Bernadete's Adventures](romkit/examples/bernadete/README.md), run `go test -count=1 -v ./internal/romkit/rombuild ./romkit/examples/bernadete -run '^(TestBernadete|TestGoHorizontalScroll|TestGoVerticalScroll)$'`. The shorter `-short` run covers scroll registers, vertical camera movement with a fixed status bar, Grandpa’s garden greeting and departure, held buttons, the opening tune, the three hearts, a single pickup chime across retries, the player hit sound, the life-loss tune, the frozen playfield, Button 2 retries and silence at Game Over. The full run checks each floating pickup, the five-second discovery fanfare, automatic phase changes, hills, boulders, platforms, grouped spikes, beetle patrols and seated hits, three ways to fall in water, restarting with either button, held input across the pause, the keeper’s leap and fall, the spring boot pickup, the double jump instructions in the yard, arena edges, keeper movement, knockback and missed counters. The `wind` route checks a premature seated drop and a leaf hit. The `roof` route checks solid chimneys from both sides, falls through both gaps and both restart buttons. The scoring routes check the stairs and all ten chimney landings as well as Uncle’s greeting on the farm, Gramma’s request on the loading dock, both departures, all six throws per opening, the cloud’s fall, the rope pickup on the map and both hen poses before feeding. The full run checks three hits and their sounds per boss, all three pills, Dot’s trip to the clinic, the tick’s stride and five-way volleys, the collar, five reunion animations and playback of the five editable themes. It prints controller routes for [independent replay](docs/milestones/147-153-bernadete.md). Use `--banked --expect-kib 256` for its cartridge.

Keep playback, editor interaction, both ROM kit trees and project history free of direct and transitive Ebitengine dependencies. Run `go test -count=1 ./internal/playback ./internal/frontend/interaction ./internal/romkit ./internal/smsengine/history` to check the dependency graph, including test imports. Place desktop views under `internal/smsengine/gui/editor`. Keep YAML and generated Go in the package that owns the controls. Run `go test -count=1 ./internal/smsengine/gui/editor/project` for project storage checks without a display. See the [frontend guide](docs/frontend-guide.md) for the editor lifecycle and ownership rules.

When changing the ROM kit build or asset pipeline, run `go test -count=1 -v ./internal/romkit/rombuild ./romkit/examples/...`. The tests build original sample ROMs and check Mode 4 graphics and PSG playback headlessly with isolated tool search paths. The sound project's record encoding and preview can also be checked with `go test ./internal/romkit/sound`. See the [kit setup and build guide](docs/guides/mode4-starter.md).

To check the combined editor-to-ROM workflow, run `go test -count=1 -v ./romkit/examples/gopickup -run '^TestGoPickupDemoROM$'`. It compares builds from the bundled assets and fresh exports with an empty tool search path and verifies all four directions, screen bounds, both gem colors, and both one-shot effects. To substitute actual editor exports, use the [pickup export test flags](docs/guides/interactive-pickup-demo.md#verify-rom-behavior-and-editor-exports). See the [pickup demo walkthrough](docs/guides/interactive-pickup-demo.md).

For changes to the library room, run `go test -count=1 -v ./romkit/examples/golibraryroom -run '^TestLibraryRoom'`. It checks catalog provenance, reproducible exports, movement, music looping, cue interruption, and completion silence. [Library Room verification](romkit/examples/golibraryroom/README.md#verify-the-saved-project)

For [Tile Set imports](docs/guides/import-tile-sets.md), run `go test -count=1 ./internal/romkit/artwork ./internal/smsengine/cli ./internal/romkit`. Exercise preview and apply on a disposable project. Compare the saved sheet and exported pattern budget after reopening.

When changing the batch generator, run `go test -count=1 ./internal/smsengine/cli ./internal/romkit/assetgen ./internal/romkit/rombuild ./romkit/library`. The batch tests check same-seed output and editable project round trips. [Pilot batch commands](docs/guides/generate-assets.md#generate-batches-from-the-command-line)

When changing asset names, types, or order in a maintained Go example, regenerate its `manifest_assets.go`. The ROM kit tests check that the generated files match their manifests. [Editor setup and generation command](docs/guides/smsengine-workspace.md#resolve-manifest-assets-in-your-editor)

Ordinary tests and the example above do not need ROM files. Use only ROMs you have permission to use; never commit ROM binaries, including files in the ignored `testdata/roms/` directory. The [ROM provenance policy](testdata/roms/README.md) explains project test-fixture requirements. The project's [MIT license](LICENSE) covers this project; verify separate permissions for third-party code, ROMs, and screenshots before including or distributing them.

## Check Ebitengine dependencies

Run `python3 .agents/skills/verify-frontend/scripts/deps.py` from the repository root. Add `--list` for the package inventory. The [UI workflow](.github/workflows/ui.yml) runs the same check. It uses `go list -deps -test` for the active platform and build settings and prints import paths on failure. Keep the package-specific checks above for stricter boundaries such as ROMKit’s ban on all frontend imports.

Shared controls in `internal/frontend/ui` can depend on interaction primitives. Keep application packages under `internal/smsengine` and both ROMKit trees out of their dependency graph, including test helpers. Test the audit with `python3 -B -m unittest discover -s .agents/skills/verify-frontend/scripts`.

Only the Ebitengine adapter, shared UI, tile preview and editor views may use Ebitengine directly. Project storage stays display-free. The bundled command, application router and GUI launcher may depend on it indirectly. Use `view.Input.Events` in editors and keep `inpututil` polling in `ui.ReadInput`.

## Generate and check the UI

Start with the [editor contribution skill](.agents/skills/contribute-editor/SKILL.md). Identify the [closest screen](docs/frontend-catalog.md#workspace-references), the [operation and its owner](docs/milestones/110-editor-operations.md), what state can change and how to verify it. Use the existing reference directly for routine fixes. For a new panel, layout or interaction convention, follow the [design step](.agents/skills/design-frontend/SKILL.md). Show both window sizes in context and agree on the visual direction before full implementation. Flag changes in package ownership or dependency direction in the plan. [Worked examples](docs/milestones/111-frontend-planning.md)

For Tiles, apply the [independent drawing rule](docs/frontend-guide.md#independent-drawing-in-tiles) and test repeated artwork before reviewing a control.

Apply the [interaction standard](docs/frontend-guide.md#interaction-standard) when changing a control. Identify immediate feedback, repeated work, the undo unit, duplicate activation and cancellation before implementation. Test timing boundaries without sleeps.

Find the owner by searching the action or label in YAML. For example, run `rg -n -F 'project.save' internal/smsengine/gui/editor -g '*.yaml'`. Follow the relevant manifest reference and [catalog row](docs/frontend-catalog.md). See [common YAML changes](docs/frontend-guide.md#common-changes) and [registering a capability](docs/frontend-guide.md#register-a-go-capability). Edit the YAML, then run these commands from the repository root. Both commands work without a display.

```sh
go run ./internal/uigen -all
go run ./internal/uigen -all -check
```

Each [workspace manifest](docs/frontend-guide.md#workspace-manifests) selects an editor’s source files. The [generator inventory](internal/uigen/catalog.go) maps module roles to Go outputs. The generator validates the whole set before writing and skips unchanged files. Check mode only reports problems. If a check fails, correct the reported YAML or regenerate stale files. Run `go test ./internal/uigen` for regression coverage.

For [workspace help](docs/frontend-guide.md#workspace-help), edit each tab’s Basics introduction and three practical tutorials in [navigation.yaml](internal/smsengine/gui/editor/shell/ui/navigation.yaml) and keep the [standalone tutorials](docs/guides/workspace-help/README.md) in sync. Use the workspace icon for Basics. Choose a [toolbar icon](internal/frontend/ui/action_icons.go) for each task. Use an existing captioned recording or capture the editor in a disposable project and add the GIF to [the embedded files](docs/guides/workspace.go). Paths are relative to `docs/guides`. After changing the [starter palettes](internal/smsengine/gui/editor/project/project.go), the [indexed dinosaur drawing](docs/guides/workspace-help/palette.go) or the [other introductory diagrams](docs/guides/workspace-help/basics.go), run `go generate ./docs/guides` to rebuild all eight Basics GIFs.

Set the tutorial's `topic` to its folder name under [articles](docs/guides/workspace-help/articles/). Write one standalone page for each numbered step in `1.md`, `2.md` and `3.md`. Follow [Fern and Ember](docs/guides/workspace-help/articles/palette-basics/2.md) for the format. Separate the title, introductory paragraph, captioned GIF, section headings and paragraphs with blank lines. The [reader](docs/guides/article.go) accepts plain text with a single `#` title and `##` headings. Use at least two sections. Link to the same GIF as the manifest using a path relative to the article. Put related articles, the index and any source links after `---`. The editor supplies its own navigation for these pages.

Pair each step's `text` with the first GIF `frame` that demonstrates it. Start at frame 0 and use increasing frame numbers. Recheck the three links whenever you replace a recording. Regenerate the UI and run `CGO_ENABLED=0 go test -count=1 ./docs/guides` to check the index and links. Run `go test -count=1 ./internal/smsengine/gui/editor -run '^TestWorkspaceHelp'` in a graphical session. Use a fresh configuration directory to check the first visit, Skip, F1, article scrolling and playback at both supported sizes.

For [The Last Hatchling](docs/guides/workspace-help/the-last-hatchling.md), edit the episode titles and summaries under `dialogs.projects` in [dialogs.yaml](internal/smsengine/gui/editor/shell/ui/dialogs.yaml). Use `episode` followed by the workspace label and keep `episodeGo` for the finale. The [episode list](internal/smsengine/gui/editor/help_series.go) owns the YouTube playlist ID and the video IDs in navigation order. Keep them aligned with the written lessons and the [link tests](internal/smsengine/gui/editor/workspace_help_test.go). Keep video files, production audio, credentials and upload receipts out of Git and release packages.

Regenerate the UI after YAML changes. With a clean user profile, check **Help → Episodes** at both sizes. Each workspace should highlight its own episode. Click **Watch on YouTube** or press **Y** or **Space** to open that video in the playlist. Verify **Playlist** and **P** open the whole series. Check **Esc** returns to the same tutorial and the articles and GIFs still work offline.

Test the affected package first. For broader Tile, Map and Sound changes, follow the [editor contribution example](docs/frontend-guide.md#contribute-an-editor-operation). Run `go test -count=1 ./internal/playback ./internal/frontend/interaction ./internal/romkit ./internal/uigen ./internal/romkit/tileui ./internal/romkit/mapui ./internal/romkit/projectassets ./internal/romkit/sound ./internal/edit ./internal/command ./internal/smsengine/history` without a display and `go test -count=1 ./internal/smsengine/...` in a graphical session. The [UI assembly workflow](.github/workflows/ui.yml) checks generated files, runs the display-free tests with CGO disabled, checks dependencies and verifies desktop registrations under Xvfb.

Define editor commands and mouse gesture keys in the owning editor’s `ui/shortcuts.yaml`. Keep shared commands in [shell shortcuts](internal/smsengine/gui/editor/shell/ui/shortcuts.yaml). See [keyboard shortcuts and mouse gestures](docs/frontend-guide.md#keyboard-shortcuts-and-mouse-gestures) for scopes and migration. Commit UI YAML and its checked-in generated Go together. Rebuild the affected command to see changes. Plain `go build` uses the checked-in definitions.

## Verify shared controls

For Palettes, Tiles and Import, run the [workspace probe](.agents/skills/verify-frontend/SKILL.md#tiles-and-import-references) under Linux Xvfb with xauth, xdotool and ImageMagick. It compares both window sizes, switches between Original and Indexed, clicks Crop and Cancel, checks focus and verifies the disabled preview. Inspect the saved differences and [explain intentional reference changes](docs/milestones/112-frontend-checks.md#review-a-difference). Review the operation and its tests separately for duplicated rules.

For a one-control walkthrough, use [`$validate-tiles-control`](.agents/skills/validate-tiles-control/SKILL.md). Start from the [Tiles checklist](docs/milestones/tiles-control-checklist.md). Keep the review, one GIF per scenario, both diagrams and reviewer feedback together under `docs/reviews/tiles/`. The [Set backdrop pilot](docs/reviews/tiles/114-set-backdrop/review.md) shows the expected evidence. The recording helper uses Python 3, ImageMagick 7 and xdotool.

Track each code and workflow suggestion in its own row. Before moving on, [resolve every suggestion](.agents/skills/validate-tiles-control/SKILL.md#resolve-suggestions-before-advancing) and run `python3 -B .agents/skills/validate-tiles-control/scripts/review.py check docs/reviews/tiles/114-set-backdrop/review.md --ready` with the current review path. Record the evidence for implemented suggestions or the reviewer's decision to defer or reject them.

For automated Emulator toolbar checks, use the [toolbar visual verification skill](.agents/skills/verify-toolbar-visual/SKILL.md). It uses Xvfb and xdotool to check rendering and click routing in an isolated X11 display and saves toolbar crops for investigating failures. Use `--hover-only` for the baseline, repeat `--case` to select variants such as `--case order --case vertical`, or omit both for the full suite. The probe checks generated files before building.

For package boundaries, shared component APIs, composition patterns, and verification, see the [frontend guide](docs/frontend-guide.md) and the [frontend component catalog](docs/frontend-catalog.md).

Verify a shared control in the workspace or editor that uses it. Use a temporary project and follow the [desktop verification procedure](.agents/skills/verify-frontend/SKILL.md). Check interaction as well as appearance. For controls shared across tabs, check each affected tab in the same workspace. Run `go test -count=1 ./internal/frontend/ui` in a graphical session for the shared component tests.

## Optional Agent Assistance

[Root guidance](AGENTS.md) sets project-wide rules. Nested `AGENTS.md` files add requirements for the affected packages. [Specialists](.github/agents/) cover hardware decisions, runtime diagnosis across boundaries, and complex coordination. The [milestone skill](.agents/skills/validate-milestone/SKILL.md) is a repeatable procedure. Technical facts and project decisions live in the linked documentation.

| Level | Typical work | Approach |
|---|---|---|
| 1. Simple | Local fix or documentation correction | Work directly with nearby files, run targeted checks, and report briefly. |
| 2. Subsystem | Device behavior, an editor feature, or audio generation | Read the applicable package guidance and relevant decision sections. Consult a specialist if useful, run subsystem checks, and update affected docs. |
| 3. Complex | Cross-subsystem integration or milestone delivery | Plan dependencies and integration, coordinate independent work when useful, and run broader checks. Update applicable architecture and roadmap evidence. |

In VS Code, start at the repository root. Codex discovers `AGENTS.md` along the path to its session working directory. When working from the root, open relevant nested files explicitly. Copilot's nested instruction discovery depends on the harness and settings. The same manual fallback applies. For entry-point changes, consult the guidance for the packages they integrate. [Codex instruction discovery](https://learn.chatgpt.com/docs/agent-configuration/agents-md) · [VS Code custom instructions](https://code.visualstudio.com/docs/agent-customization/custom-instructions)

Copilot discovers the Markdown roles in `.github/agents/`. VS Code's Codex integration also documents that directory for selectable roles. Native Codex custom subagent registration uses `.codex/agents/*.toml`, which this repository does not ship. Use the Markdown role as guidance or pass its relevant instructions to an available delegate. [VS Code customization guide](https://code.visualstudio.com/docs/agents/guides/customize-copilot-guide) · [Codex subagents](https://learn.chatgpt.com/docs/agent-configuration/subagents)

Use the [editor contribution skill](.agents/skills/contribute-editor/SKILL.md) for workspace YAML, editor commands, panels and gestures. Repository skills live in `.agents/skills/`, supported by Codex and the VS Code Copilot harness. Use the [frontend verification skill](.agents/skills/verify-frontend/SKILL.md) for dependency, headless and desktop checks. If a client does not list a skill, open its linked `SKILL.md` directly. [Codex skills](https://learn.chatgpt.com/docs/build-skills) · [VS Code skill discovery](https://code.visualstudio.com/docs/agent-customization/migrate-customizations)

## Build and test shared playback

Build both executables. Run playback and CLI tests without a display. Use a graphical session for `smsengine` tests.

```sh
mkdir -p romkit/build/bin
go build -o romkit/build/bin/ ./cmd/smsengine-cli ./cmd/smsengine
go test ./internal/playback ./internal/smsengine/cli ./cmd/smsengine-cli
```

Register shared Cobra commands in [the CLI package](internal/smsengine/cli/) and desktop commands in [the GUI package](internal/smsengine/gui/). Group actions by [resource](docs/user-manual.md#command-scopes), with shared catalog operations under `library`. Give each action a long description covering its inputs, outputs and side effects. Supply example arguments so the command tree can prefix the correct executable and path. Use [standard pflag spelling](docs/user-manual.md#command-flags-in-v1170) in examples. Check `romkit/build/bin/smsengine-cli tilesets convert --help` and run the [Tile Set walkthrough](docs/guides/import-tile-sets.md) when changing import flags. Keep reports on stdout and diagnostics on stderr.

For [hardware pattern review](docs/guides/smstile.md#review-hardware-patterns), test preview, stale tokens and application on a temporary project. Check stable ID references and compare generated ROM assets when changing the planner.

For broader headless checks, select packages whose test binaries do not import Ebitengine. Use `smsengine-cli` for display-free CLI operations. Run `smsengine` workspace, editor and playback checks in a graphical session. [Startup decision](docs/frontend-decisions/31-smsengine-startup.md)
