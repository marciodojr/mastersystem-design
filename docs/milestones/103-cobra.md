# 103. Standardize commands with Cobra

[Roadmap](../roadmaps/v1.17.0.md#103-standardize-commands-with-cobra) · [Flag migration](../user-manual.md#command-flags-in-v1170) · [Tile Set walkthrough](../guides/import-tile-sets.md)

The [shared command tree](../../internal/smsengine/cli/cli.go) registers build and asset operations for both binaries. The [desktop entry point](../../internal/smsengine/app.go) adds `project open` and `rom play`. Each invocation gets fresh flags. Cobra generates help and completion scripts from these definitions.

Use the [resource and action names](../user-manual.md#command-scopes) for all operations. There are no compatibility aliases. Each action has a long description and an example qualified with the executable name. The [palette commands](../../internal/smsengine/cli/palettes.go) share terrain colors with the engine and publish through its library API.

Update scripts to use double dashes for long names. The CLI defines no aliases for old single-dash names. Standard shorthands include `-h` for help and `-o` for build output. Help and successful command output go to stdout. Invalid invocations return 2 with diagnostics and usage on stderr. Execution failures return 1.

## Verification

- The frontend dependency check passed. The CLI tests passed with CGO disabled and both display variables unset. The [command tests](../../internal/smsengine/cli/cli_test.go) cover invalid flags, missing commands, help and Bash completion. Generated Bash and Zsh scripts passed their respective shell syntax checks.
- The tree tests check descriptions, examples and rejected legacy paths. Palette tests cover JSON publication, reuse and publication from a named project palette. Regenerating all nine declaration files changed only the command name in their headers.
- The headless walkthrough converted the pillar, applied the recipe, placed it, built the disposable project and imported the published set into a second project. The saved and imported previews matched the original PNG byte for byte.
- Building a gotiles copy with `--output` after the manifest and `-o` before it produced identical ROMs matching the [baseline](99-pillar-fragment.md#clean-builds). Asset declaration generation, a seeded grass batch and installation of the bundled catalog succeeded.
- Both executables built. Under Xvfb, `project open` with a custom library and `rom play` with the gotiles ROM created the Workspace and Play windows. These checks cover startup only.
