# ROM authoring

- For editor UI changes, inspect the relevant YAML and [component catalog](../../docs/frontend-catalog.md) first. Prefer concise YAML changes for presentation and reuse registered components, actions and bindings. Add Go for new behavior or capabilities. Follow the [generation and validation workflow](../../CONTRIBUTING.md#generate-and-check-the-ui) before rebuilding.
- Keep `internal/romkit` and `romkit` free of Ebitengine dependencies, including transitive and test imports. Check with `go test -count=1 ./internal/romkit`.
- Keep builds Go-only and independent of desktop initialization. Use the [Go ROM target contract](../../docs/rom-development/20-go-rom-contract.md) for compiler, layout, and hardware API changes. Verify affected image metadata and behavior with original samples.
- Keep editor state and export formats aligned with the [asset contracts](../../docs/rom-development/14-kit-tooling-and-asset-contracts.md). For tile or sound format changes, check saved project round trips and verify the exported assets through the ROM build.
- Pin reused upstream code or data and record component-specific licenses and notices. Compare clean builds before claiming reproducibility. Record ROM hashes with the source revision and distinguish emulator observations from physical hardware results.
