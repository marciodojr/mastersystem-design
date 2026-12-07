# Contributor Learning Path

Start here if you are new to Go, the Master System, or the emulator. Each page links to the relevant implementation and/or existing project decisions. The [contribution guide](../../CONTRIBUTING.md) covers setup and a first change; the [user manual](../user-manual.md) covers running the emulator.

## Suggested Order

1. [Go for contributors](11-go-for-contributors.md): modules, packages, interfaces, errors, tests, and a ROM-free cartridge test.
2. [Master System overview](00-mastersystem-overview.md): the CPU, memory, graphics, sound, input, and how they fit together.
3. [ROM images](07-rom-images.md) and [cartridges and mapping](04-zilog-za80a-and-cartridge.md): the data a cartridge supplies and how the CPU accesses it.
4. [Z80A CPU](01-zilog-z80a-cpu-overview.md), [clock frequency](02-zilog-z80a-frenquency-discussion.md), [bus](03-zilog-z80a-bus.md), and [work RAM](05-work-ram.md): processor and memory foundations.
5. [Controllers](06-controllers.md), [video and the VDP](08-video-and-vdp.md), and [PSG and audio](09-psg-and-audio.md): input, pictures, and sound, with test examples.
6. [Machine timing and interrupts](10-machine-timing-and-interrupts.md): how CPU steps, device time, and interrupt requests interact.
7. [Ebitengine and the frontend](12-ebitengine-frontend.md): how a host window, controls, graphics, and audio connect to the emulated machine.

## Scope and Evidence

The existing CPU, memory, controller, cartridge, and ROM pages explain console concepts. The video, audio, machine-timing, Go, and frontend pages fill gaps between those concepts and the current code. Hardware references, implementation choices, and passing synthetic tests are different kinds of evidence: no learning example claims full hardware accuracy, audible host output, or general ROM compatibility. See [known accuracy limits](../compatibility/known-issues.md).

The new pages include commands and expected `PASS` results for existing tests. These exercises need no ROM file, window, GPU, or physical audio device. Building frontend tests can still require native development packages; see the [README requirements](../../README.md#requirements).