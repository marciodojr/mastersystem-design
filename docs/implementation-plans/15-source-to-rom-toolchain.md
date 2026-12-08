# M15 implementation and validation plan

- Use an independent Go CLI around SDCC 4.5.0, sdasz80, and the SDCC linker. Read a versioned project manifest, compile sources to temporary objects in manifest order, and generate a C source and header for validated binary asset exports.
- Link fixed ROM code at `$0100` and static data from `$C000`, with the startup reset vector at `$0000`. Parse Intel HEX records and validate input ranges, overlaps, their checksums and EOF. Package a 32 KiB export SMS image with deterministic padding and a Sega header.
- Publish a ROM only after all build stages succeed. Keep intermediate and output files out of Git. Document the starter and its build requirements.
- Exercise cartridge packaging and asset validation with focused tests. Run an opt-in end-to-end test with the pinned SDCC toolchain, two fresh build directories, independent header checks and Mode 4 frame assertions. Run the repository tests and vet where prerequisites permit.
