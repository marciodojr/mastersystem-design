# From Source Code to an SMS ROM

The Sega Master System runs Z80 instructions stored in a cartridge. A ROM build turns a program and its assets into bytes the console can read. The developer's computer runs the build tools, while the console or emulator runs the resulting ROM. For the cartridge and CPU background, see [ROM images](07-rom-images.md) and the [Z80A CPU overview](01-zilog-z80a-cpu-overview.md).

## What are Z80, SDCC, and devkitSMS?

| Name | Role |
|---|---|
| **Z80** | The processor architecture the ROM targets. Machine code is the byte encoding of its instructions. Z80 assembly writes those instructions using readable names such as `LD` and `JP`. |
| **SDCC** | The Small Device C Compiler. It runs on the developer's computer and can generate code for the Z80. Its tool suite includes an assembler and linker. Building for a different processor from the one running the tools is called cross-compilation. |
| **devkitSMS** | An SMS homebrew development kit built around SDCC. It provides console-specific startup code, libraries such as SMSlib, and utilities for preparing assets and packaging ROMs. It was the reference for this repository's original build workflow. |

See the upstream [SDCC tool suite](https://sdcc.sourceforge.net/) and [devkitSMS build instructions](https://github.com/sverx/devkitSMS/#how-to-use-devkitsmssmslib-to-code-your-own-master-system-program).

## From a source file to a cartridge

A **compiler** translates a higher-level language into instructions for a target processor. An **assembler** turns assembly instructions into bytes. A **linker** resolves names to addresses and places code and data in memory. A **ROM packager** takes that layout and writes a cartridge image with the correct size, header, and checksum.

```mermaid
flowchart LR
    C["v1.2 C and Z80 assembly"] --> SDCC["SDCC compiler, assembler, and linker"]
    SDCC --> HEX["Intel HEX address records"]
    HEX --> Pack["smsbuild cartridge packaging"]
    Go["Version 2 Go source"] --> Backend["Go-to-Z80 compiler and layout"]
    Assets["Tile, palette, and PSG exports"] --> Backend
    Assets --> Arrays["smsbuild generates C arrays"]
    Arrays --> SDCC
    Backend --> Pack
    Pack --> ROM["32 KiB .sms cartridge"]
    ROM --> CPU["Z80 executes the ROM"]
```

In the v1.2 workflow, `smsbuild` prepares assets for C and calls SDCC to compile the C sources, assemble startup code, and link the result. The linker emits Intel HEX records that describe which bytes belong at which addresses. The Go builder reads those records and writes the final SMS image. This follows the stages documented by devkitSMS. [v1.2 build implementation](https://github.com/marciodojr/mastersystem-design/blob/v1.2.0/internal/romkit/rombuild/sdcc.go)

## What Go replaces

Go has two roles in the new workflow. The regular Go toolchain builds the `smsengine` executable for your computer. Then `smsengine build` reads your ROM project's `.go` files, checks the supported Go subset, generates native Z80 instructions, and resolves their addresses. Its own startup code initializes the cartridge program's memory and calls `main`. The builder links the same editor exports as read-only bytes and packages the result for the same console. [Go compiler entry point](../../internal/romkit/rombuild/gocompile/compiler.go) · [Go ROM contract](../rom-development/20-go-rom-contract.md)

For example, `sms.FillScreen(0x0c)` is written as a Go function call. The ROM compiler recognizes it and emits Z80 code that configures the SMS video chip and writes a green color to its palette. The current subset uses fixed-size data and predictable RAM and stack usage. It supports values such as `bool`, `uint8`, and `uint16`. Features such as goroutines, maps, and heap allocation are outside this target contract. [Screen-fill source](../../romkit/examples/gofill/cmd/main.go) · [Target memory layout](../hardware-decisions/20-go-rom-target.md) · [Go numeric types](https://go.dev/ref/spec#Numeric_types)

The current kit uses version 2 Go projects. The hardware target and tile, palette, and PSG formats carry forward from v1.2. To port an old project, use the [version 1 migration guide](https://github.com/marciodojr/mastersystem-design/blob/v1.4.0/romkit/README.md#migrate-a-version-1-project).

## Try a Go ROM build test

From the repository root, run:

```sh
go test -count=1 -v ./internal/romkit/rombuild -run '^(TestGoFillROM|TestGoROMAssets)$'
```

Expect both tests to pass. `TestGoFillROM` builds the same source twice and checks that every pixel in the emulator frame is green. `TestGoROMAssets` builds a ROM with the example tile, palette, and sound exports, presses Player 1 Button 1, and verifies the gem and chime. Both tests build their own ROMs with an isolated `PATH` and run headlessly. For the interactive versions, follow the [Go ROM walkthroughs](../guides/first-go-rom.md).
