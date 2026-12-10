# M20 Go ROM compiler contract

## Project input

Use `smsengine build` and the versioned JSON manifest. Version 2 is the supported format, with an ordered Go source list and named asset records. Each source is a project-relative `.go` file in one explicitly listed `package main`. Require one parameterless, resultless `main`. The ROM compiler supports one import, the kit-provided `sms` package at `github.com/marciodojr/mastersystem-design/romkit/sms`, with compiler-supported hardware operations. M21 establishes the package and screen-fill operation. M22 adds the remaining operations and asset bindings. M24 retired the v1.2 C and assembly entry points.

Use Go's parser and type checker, with the language version pinned to the repository's Go 1.24 baseline. Validate the subset separately before emitting Z80 code. Use the [Go language specification](https://go.dev/ref/spec) for accepted language semantics.

## Accepted language

| Area | Supported in the initial contract |
|---|---|
| Scalars | `bool`, `uint8`, and `uint16`. Untyped literal and constant expressions use normal Go rules. Require an explicit supported type where a declaration would otherwise default to `int`. |
| Variables | Local scalars, zero-initialized local arrays, and package scalars and arrays with zero or constant initialization. Multi-file declarations share a namespace. Use direct array indexing and assignment on named arrays of supported scalars. Check nonconstant indices at runtime. An out-of-bounds access enters the deterministic halt trap. Reject out-of-bounds constants during compilation. |
| Expressions | Scalar assignment, conversions among the supported unsigned integer widths, comparisons, short-circuit boolean expressions, bitwise operators, and addition and subtraction. Use ordinary Go constant evaluation for representable constant expressions. Variable unsigned arithmetic wraps at its width. Reject a constant that cannot be represented by its target type. |
| Functions and statements | Direct calls to named functions, scalar parameters, at most one scalar result, scalar local declarations and assignment, `return`, `if/else`, and three-clause, condition-only, or unconditional `for`. Support unlabeled `break` and `continue` inside loops. Restrict package initialization to data; reject `init` and call-based global initialization. |

For this release, the subset excludes slices, `string` values, pointers, user-defined types, structs, maps, interfaces, methods, function values, generics, closures, goroutines, channels, recursion, `defer`, `panic`, and general standard-library imports. Dynamic multiplication, division, remainder, and shifts are outside the initial backend. Report unsupported source with file, line, and column. Diagnose layout overflow with the affected region and size. Never write a partial ROM on failure.

M21 supports single scalar `=` and `:=` assignments, scalar increment and decrement, and single-variable local declarations. Use `var` for zero-initialized local arrays. Use unkeyed constant initializers for global arrays and an unnamed scalar result for returning a value.

## SMS operations and assets

- M21 supplies `sms.FillScreen(color uint8)` using the [target hardware decision](../hardware-decisions/20-go-rom-target.md). Its color is an SMS six-bit CRAM value.
- M22 adds `WaitVBlank`, `UploadTile`, `UploadPalette`, `SetBackgroundTile`, `StartEffect`, and `StepEffect`. The [M22 hardware decision](../hardware-decisions/22-go-sms-apis.md) defines the video, input, and timing limits. `Button1Pressed` and `Button2Pressed` read Player 1. `Player2Button1Pressed` and `Player2Button2Pressed` read Player 2. These functions report the current state. The program detects a press edge. The program calls `StepEffect` once per VBlank and the player mutes at the effect terminator.
- The interactive Go pickup demo also uses `UpPressed`, `DownPressed`, `LeftPressed`, and `RightPressed` to read Player 1 directions. `SetBackgroundColor(index, color)` writes a six-bit SMS color to one background palette entry. Call it during VBlank, with an index from 0 to 15. An invalid index traps, and only the low six bits of the color are written.
- The builder defines an immutable typed constant for each manifest asset name. Use that name directly in the corresponding SMS operation. The linker resolves it to ROM data and adds a tile count for the bounds check without altering the export on disk. The builder rejects unknown handles, incompatible asset types, and incompatible size or layout. The ROM traps on invalid tile indices or screen coordinates.

## Sample migration and fixtures

| Example | Go implementation | Proof |
|---|---|---|
| Screen fill | Fill Mode 4 with a known color | Every pixel in the completed frame matches the expected RGB color. |
| Mode 4 starter | Upload the bundled palette and a red and green pattern to slot 0 | Every pixel matches the original starter pattern. |
| Tile export example | Upload the first tile and background palette and repeat it across the screen | A full frame agrees with the saved tile and palette, including color indices and row order. |
| PSG export example | Play the exported effect from a VBlank loop | Known duration, pitch changes, and final silence match the effect. |
| Integrated pickup demo | Read the D-pad once per VBlank and track each action button’s previous state. Switch the gem’s palette and play a chime when its form changes. | Check all four directions and screen bounds, both colors, both chimes, and no retrigger while held or from an action that leaves the current form unchanged. |

Verify encoder bytes for representative instruction forms and vector entries against the Zilog reference. Test nested calls, uint8 and uint16 overflow, short-circuit conditions, array bounds, initialized and zero storage, and branch resolution with independent expected values. Reject unsupported syntax, imports and types, unresolved symbols, recursive calls, and ROM, RAM, and stack overflow. A failed compile must not publish output. Match existing demo behavior through frames, input, and PCM observations, independent of the byte layout of the v1.2 binary.

Use these initial fixtures when building the backend:

- Reset emits `F3 31 F0 DF C3 00 01` for DI, LD SP,$DFF0, and JP $0100. A call to address $1234 encodes as `CD 34 12`. An out-of-range relative branch must resolve with an absolute branch rather than truncate its displacement.
- Add one to a runtime `uint8` of 255 and a runtime `uint16` of 65535. Both wrap to zero. Reject the typed constant `uint8(256)`. A short-circuited operand that would mutate a global must leave the global at its initial value.
- Test an array of two bytes at indices 0, 1, and 2. The first two return their initialized values. A constant index 2 produces a compile-time diagnostic and a runtime index 2 enters the halt trap.
- Run the minimal ROM with CRAM color `$0C` and compare a completed 256×192 frame with solid RGB (0, 255, 0). Repeat the build with SDCC absent.

Verify the maintained samples from a fresh source directory with an isolated tool search path. See the [M24 verification plan](../implementation-plans/24-go-only-migration.md).
