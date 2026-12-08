# M21 implementation and verification plan

- Dispatch manifest version 2 to a Go parser, type checker, and Z80 backend. Keep the existing version 1 entry point. Share the final cartridge header and checksum writer.
- Assign static RAM and fixed IX-based stack slots. Emit reset, IRQ and NMI vectors, startup initialization, calls, branches, scalar expressions, control flow, and bounds-checked fixed-array access. Resolve absolute labels, use caller cleanup, and check the longest stack path. Reject unsupported source using file positions.
- Provide the kit's screen-fill operation and a small original Go program that invokes it. The operation initializes Mode 4 video and produces a solid frame.
- Cross-check representative encoder bytes independently, run focused compiler and emulator regressions, and verify the exact frame and matching clean build hashes with SDCC absent. Document version 2 usage, subset, and current limits in the contributor guide, user manual, and kit guide.
