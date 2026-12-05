# Master System Emulator

A Sega Master System emulator written in Go. This repository currently contains the project scaffold only; ROM loading and emulation are not implemented yet.

## Project layout

```text
.
|-- cmd/mastersystem/       Emulator command-line entry point
|-- docs/                   Architecture notes and implementation decisions
|-- internal/
|   |-- audio/              Audio output and timing integration
|   |-- bus/                System bus and memory-mapped device access
|   |-- cartridge/          ROM parsing and cartridge metadata
|   |-- cpu/z80/            Z80 CPU state, instructions, and execution
|   |-- emulator/           Top-level machine lifecycle and frame stepping
|   |-- frontend/           Host window, rendering, and audio integration
|   |-- input/              Controller state and input mapping
|   |-- memory/             RAM, address decoding, and memory banking
|   |-- psg/                Programmable sound generator
|   `-- vdp/                Video display processor and video memory
|-- testdata/
|   `-- roms/                Locally supplied ROMs for manual testing
`-- .github/agents/          Workspace-specific Copilot agents
```

Keep emulator hardware and timing logic independent of the host frontend. Hardware-focused tests should live beside their package; shared test fixtures belong under `testdata/`.

## Requirements

- Go 1.23 or newer

## Build and test

```sh
go test ./...
go run ./cmd/mastersystem
```

The command currently reports that emulation is not implemented. No ROM files are included. Only use ROMs you are legally permitted to use; keep personal ROM files out of version control.

## Suggested implementation order

1. Define machine configuration, clocking, and the system bus.
2. Implement cartridge parsing, memory mapping, and Z80 execution with focused tests.
3. Add VDP timing/rendering, controller input, and PSG audio.
4. Connect a frontend and validate behavior with legally distributable test ROMs or synthetic test fixtures.

See [docs/roadmap.md](docs/roadmap.md) for milestones, dependencies, and completion criteria. Document hardware assumptions and test evidence as each subsystem is added.