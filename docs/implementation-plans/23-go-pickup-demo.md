# M23 Go implementation and test plan

Use the [milestone plan](../milestones/23-go-pickup-demo.md), [hardware decision](../hardware-decisions/23-go-pickup-demo.md), and [tooling plan](../rom-development/23-go-pickup-demo.md). The existing Go ROM compiler and emulator interfaces cover the port.

1. Add `romkit/examples/gopickup/main.go` and a version 2 project manifest. Initialize the background, place the gem on the left, then poll Player 1 Button 1 once per VBlank. On each press edge, clear the old cell, place the gem at the other position, and start the chime. Step the PSG stream on every loop iteration.
2. Reuse the existing pickup test assertions for the legacy and Go projects. Run the Go integration by default with an isolated `PATH`, repeat the build from separate output directories, and test both gem positions, idle and terminal silence, held input, release, and replay. Accept the existing test flags for desktop exports.
3. Run `go test -count=1 -v ./internal/romkit/rombuild -run '^TestGoPickupDemoROM$'`, then run the full tests, vet, and command builds. Update both guides and the user manual. Confirm CLI output matches the headless result from actual editor exports and validate desktop frame, input, and audio evidence.

The ROM initializes Mode 4 once and writes visible tile changes during VBlank. Test both the click-generated inputs and codec-generated defaults to confirm the actual export path. Desktop and physical hardware claims follow the recorded validation scope.
