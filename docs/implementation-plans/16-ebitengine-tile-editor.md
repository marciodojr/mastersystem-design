# M16 implementation and verification plan

- Keep the CLI entry point at `cmd/smstile`, the GUI at `internal/smsengine/gui/editor/tiles`, and the Ebitengine-independent data model and codecs at `internal/romkit/tile`. Keep the kit's existing Go module and Ebitengine pin.
- Use version 1 JSON with a shared 16-entry SMS palette and a list of 64-index tiles. Check field lengths and ranges before loading or publishing. Save through a temporary file and export both binary files into one newly published snapshot directory.
- Include a magnified paint grid, a live tile preview, indexed palette and per-channel RGB controls, and an ordered tile browser. Keep the project and export locations explicit in CLI flags and surface failures in the editor.
- Add a source-only Mode 4 sample variant which reads export files through the M15 builder. Exercise export codecs headlessly and build/render a known tile. On Ubuntu, exercise the actual application controls, save and reopen the project, export, and verify the resulting tile through the emulator independently of the editor.
