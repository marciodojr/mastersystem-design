# Go for Contributors

This is a map for reading this project, not a full Go course. Start with [Go's Tour](https://go.dev/tour/) and the [Go documentation](https://go.dev/doc/) when a language feature is unfamiliar. The [contribution guide](../../CONTRIBUTING.md) covers installation and a first small change.

## Modules and Packages

A **module** groups Go packages and declares dependencies and the minimum Go version in [`go.mod`](../../go.mod). This module is `github.com/marciodojr/mastersystem-design`. A **package** is a collection of Go files in a directory; imports connect packages. Because `internal` is at the repository root, its packages can be imported only by code under that root, keeping implementation details from becoming a general public API.

The [standalone player command](../../internal/smsengine/gui/play.go) reads one ROM file and constructs a machine. [`internal/emulator`](../../internal/emulator/machine.go) creates the cartridge, CPU, VDP, input, PSG, and bus; [`internal/frontend/ebiten`](../../internal/frontend/ebiten/window.go) connects the machine to a window and audio. The [architecture](../architecture.md) describes the ownership boundaries.

## Types, Interfaces, and Errors

A **struct** groups data, and a method is a function associated with a type. An **interface** describes methods a value must provide. In [`orchestrator.go`](../../internal/playback/orchestrator.go), the playback package's `machine` interface lists the operations it needs. A value satisfies an interface by implementing its methods, without an explicit declaration. Tests can therefore supply a small fake machine instead of starting the real frontend.

Many Go functions return a value and an `error`. Check a non-nil error before using the result. For example, the CLI reports a ROM-read error instead of starting the frontend with invalid data. See [Effective Go](https://go.dev/doc/effective_go) and [Go's error-handling introduction](https://go.dev/blog/error-handling-and-go) for more context.

## Tests and a First Trace

Go finds tests in files ending in `_test.go`; a `Test...` function accepting `*testing.T` is run by `go test`. From the repository root:

```sh
go test -count=1 ./internal/cartridge -run '^TestLoadAcceptsSupportedSizesAndDoesNotRequireHeader$' -v
```

Expect `PASS` and one subtest per accepted size. Read [`cartridge_test.go`](../../internal/cartridge/cartridge_test.go), then follow the call to `Load` in [`cartridge.go`](../../internal/cartridge/cartridge.go). The test generates byte slices in memory and needs no ROM file. It checks size and header policy, not game compatibility. The [contribution guide's exercise](../../CONTRIBUTING.md#try-a-small-change) shows how to write and run a test of your own.