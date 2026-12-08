# M20 Go ROM compiler contract

## Project input

Use `smsbuild` and the versioned JSON manifest. Propose version 2 for Go-only projects, with the same ordered source list and named asset records. Each source is a project-relative `.go` file in one explicitly listed `package main`. Require one parameterless, resultless `main`. The only initial import is the kit-provided `sms` package at `github.com/marciodojr/mastersystem-design/romkit/sms`, with compiler-supported hardware operations. M21 establishes the package and screen-fill operation. M22 adds the remaining operations and asset bindings. M24 retires the v1.2 C and assembly entry points.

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
- M22 adds `WaitVBlank`, `UploadTile`, `UploadPalette`, `SetBackgroundTile`, `Button1Pressed`, `StartEffect`, and `StepEffect`. Tile upload selects a pattern from an exported tile set and a destination tile number. Palette upload consumes one background palette. Tile placement uses visible row and column coordinates. Button 1 reports the current state; the program detects a press edge. The program calls `StepEffect` once per VBlank and the player mutes at the effect terminator.
- Type-check generated Go constants named by manifest assets. Give each constant the corresponding opaque kit type for a tiles, palette, or PSG handle. Resolve those handles to immutable ROM data and lengths at build time. Keep exported binary formats unchanged. Reject unknown handles, incompatible asset types, and incompatible size or layout. Check tile indices and screen coordinates when they come from dynamic values. The public ROM source uses the kit operations to consume assets without C declarations or pointer arithmetic.

## Sample migration and fixtures

| Current example | Go implementation | Proof |
|---|---|---|
| Mode 4 starter | First bootable Go screen fill, followed by a Go port of the starter pattern in M24 | Native frame matches a known RGB color in M21; migrated starter reproduces its red and green pattern. |
| Tile export example | Upload the first tile and background palette and repeat it across the screen | A full frame agrees with the saved tile and palette, including color indices and row order. |
| PSG export example | Play the exported effect from a VBlank loop | Known duration, pitch changes, and final silence match the effect. |
| Integrated pickup demo | Track the previous Button 1 state in a scalar and update the gem and sound on a press edge | Check both saved gem positions, timing of the pickup chime, no retrigger while held, and replay after release. Use the real editor exports for desktop verification. |

Verify encoder bytes for representative instruction forms and vector entries against the Zilog reference. Test nested calls, uint8 and uint16 overflow, short-circuit conditions, array bounds, initialized and zero storage, and branch resolution with independent expected values. Reject unsupported syntax, imports and types, unresolved symbols, recursive calls, and ROM, RAM, and stack overflow. A failed compile must not publish output. Match existing demo behavior through frames, input, and PCM observations, independent of the byte layout of the v1.2 binary.

Use these initial fixtures when building the backend:

- Reset emits `F3 31 F0 DF C3 00 01` for DI, LD SP,$DFF0, and JP $0100. A call to address $1234 encodes as `CD 34 12`. An out-of-range relative branch must resolve with an absolute branch rather than truncate its displacement.
- Add one to a runtime `uint8` of 255 and a runtime `uint16` of 65535. Both wrap to zero. Reject the typed constant `uint8(256)`. A short-circuited operand that would mutate a global must leave the global at its initial value.
- Test an array of two bytes at indices 0, 1, and 2. The first two return their initialized values. A constant index 2 produces a compile-time diagnostic and a runtime index 2 enters the halt trap.
- Run the minimal ROM with CRAM color `$0C` and compare a completed 256×192 frame with solid RGB (0, 255, 0). Repeat the build with SDCC absent.

Use a fresh build environment with the external toolchain absent for the Go backend acceptance checks. M24 runs the full maintained sample set through Go-only manifests and removes SDCC from the active workflow.
