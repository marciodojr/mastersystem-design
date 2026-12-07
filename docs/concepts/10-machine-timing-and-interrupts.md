# Machine Timing and Interrupts

The CPU, VDP, and PSG must progress on a shared timeline even though they perform different jobs. An **interrupt request** is a signal that lets a device request CPU attention; the CPU's interrupt state determines whether it accepts the request. For example, the VDP can request a frame or line interrupt. A request is not the same as the CPU immediately running a handler.

## The Shared Clock

The selected NTSC profile uses a 10,738,635 Hz oscillator timebase. One machine tick is one oscillator period; one Z80 T-state takes three ticks, and one VDP pixel position takes two ticks. The constants are in [`profile.go`](../../internal/emulator/profile.go), with the model and rationale in the [machine timing decision](../hardware-decisions/03-machine-lifecycle-and-shared-timing.md).

[`Machine.Step`](../../internal/emulator/machine.go) samples the current interrupt-request level, runs one complete CPU instruction, interrupt, or HALT step, advances the clocked devices by the reported machine ticks, then samples the resulting request level for the next step. A VDP interrupt raised while devices advance can therefore be handled at a later instruction boundary, not in the middle of the completed instruction. Reset starts the machine timeline and devices over.

This is **instruction-stepped** timing: aggregate device advancement follows each whole CPU step. It is not bus-cycle timing, so exact mid-instruction reads/writes or CPU/VDP races are not claimed. The frontend schedules work, but drawing and audio reads do not advance the machine. See [known accuracy limits](../compatibility/known-issues.md).

## Try a ROM-Free Test

```sh
go test -count=1 ./internal/emulator -run '^TestMachineStepRetainsIRQRaisedDuringDeviceAdvance$' -v
```

Run it from the repository root; it should report `PASS`. Read the test in [`contracts_test.go`](../../internal/emulator/contracts_test.go): it uses synthetic components to raise an interrupt while a device advances and checks that the machine retains the request for the next CPU step. No ROM file or host device is required. This establishes that boundary behavior in the test, not all real-hardware interrupt races.