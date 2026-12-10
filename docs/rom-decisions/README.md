# ROM Acquisition Decisions

Before downloading or concluding a fixture search, record candidate sources, rights holders, permission for the actual ROM binary, attribution or redistribution limits, and acceptance or rejection in a dated `YYYY-MM-DD-<topic>.md` record. Follow the [ROM provenance policy](../../testdata/roms/README.md).

Confirm the destination is ignored with `git check-ignore` before downloading. Prefer direct downloads from the rights holder or an explicitly authorized source. For archives, inspect members before extracting only the intended ROM to the ignored destination. Reject unsafe paths or ambiguous candidates. Treat downloads as untrusted and never execute bundled software.

For each download, record the ignored local path and SHA-256 and link the decision from the tracked provenance ledger. Keep compatibility observations tied to the exact image and repeatable test procedure.
