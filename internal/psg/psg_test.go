package psg

import (
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/audio"
)

func TestNewRejectsZeroRateAndResetIsSilent(t *testing.T) {
	if device, err := New(0); err == nil || device != nil {
		t.Fatalf("New(0) = (%v, %v), want an error and nil device", device, err)
	}
	device := newTestPSG(t, 44_100)
	if device.toneVolume != [3]uint8{15, 15, 15} || device.noiseVolume != 15 {
		t.Fatalf("reset volumes = %v / %d, want all muted", device.toneVolume, device.noiseVolume)
	}
	if device.noiseLFSR != 0x8000 || device.latchChannel != 0 || device.latchVolume {
		t.Fatalf("reset latch/LFSR = %d/%t/%04X", device.latchChannel, device.latchVolume, device.noiseLFSR)
	}
	if got := device.DrainAudio(); got.SampleRateHz != 44_100 || got.Format != audio.SampleFormatSignedPCM16 || len(got.Samples) != 0 {
		t.Fatalf("empty reset batch = %+v", got)
	}
}

func TestLatchAndDataProtocolUpdatesPartialRegistersAndRetainsLatch(t *testing.T) {
	device := newTestPSG(t, 44_100)
	device.Write(0xAC) // tone 1, low nibble C
	if got := device.tonePeriod[1]; got != 0x00C {
		t.Fatalf("tone latch period = %#03X, want %#03X", got, 0x00C)
	}
	device.Write(0x15)
	if got := device.tonePeriod[1]; got != 0x15C {
		t.Fatalf("tone data period = %#03X, want %#03X", got, 0x15C)
	}
	device.Write(0x02)
	if got := device.tonePeriod[1]; got != 0x02C {
		t.Fatalf("retained tone latch period = %#03X, want %#03X", got, 0x02C)
	}

	device.Write(0xB3) // tone 1 volume
	device.Write(0x0E)
	if got := device.toneVolume[1]; got != 0x0E {
		t.Fatalf("volume after latch/data = %#X, want E", got)
	}
	device.Write(0xE5) // white noise, rate 1
	if got := device.noiseControl; got != 5 {
		t.Fatalf("noise latch control = %#X, want 5", got)
	}
	device.Write(0x02)
	if got := device.noiseControl; got != 2 {
		t.Fatalf("noise data control = %#X, want 2", got)
	}
	if device.noiseLFSR != 0x8000 || device.noiseCounter != 0 || device.noiseDivider {
		t.Fatalf("noise data write did not reseed/reload: LFSR=%04X count=%d divider=%t", device.noiseLFSR, device.noiseCounter, device.noiseDivider)
	}
}

func TestLatchProtocolCoversEveryToneChannelAndVolumeRegister(t *testing.T) {
	device := newTestPSG(t, 44_100)
	for channel := uint8(0); channel < 3; channel++ {
		device.Write(0x80 | channel<<5 | 0x0B)
		device.Write(0x2A)
		if got := device.tonePeriod[channel]; got != 0x2AB {
			t.Errorf("tone channel %d period = %#03X, want %#03X", channel, got, 0x2AB)
		}
		device.Write(0x90 | channel<<5 | 0x06)
		device.Write(0x0E)
		if got := device.toneVolume[channel]; got != 14 {
			t.Errorf("tone channel %d attenuation = %d, want 14", channel, got)
		}
	}
	device.Write(0xF5)
	device.Write(0x0D)
	if device.noiseVolume != 13 {
		t.Fatalf("noise attenuation = %d, want 13", device.noiseVolume)
	}
}

func TestToneClockDividerAndConstantHighPeriods(t *testing.T) {
	device := newTestPSG(t, 44_100)
	device.Write(0x82) // tone 0, period 2
	device.Advance(95)
	if device.toneOutput[0] {
		t.Fatal("period 2 toggled before two internal PSG ticks")
	}
	device.Advance(1)
	if !device.toneOutput[0] {
		t.Fatal("period 2 did not toggle after 96 machine ticks")
	}
	device.Advance(96)
	if device.toneOutput[0] {
		t.Fatal("period 2 did not toggle back after another 96 machine ticks")
	}

	device.Reset()
	device.Write(0x85) // tone 0, period 5
	device.Advance(48 * 4)
	if device.toneOutput[0] {
		t.Fatal("period 5 toggled before its fifth internal PSG tick")
	}
	device.Advance(48)
	if !device.toneOutput[0] {
		t.Fatal("period 5 did not toggle on its fifth internal PSG tick")
	}

	device.Reset()
	device.Write(0x8E) // tone 0, period $FE; f = inputClock / (32 * N)
	device.Write(0x0F)
	interval := uint64(48 * 254)
	device.Advance(interval - 1)
	if device.toneOutput[0] {
		t.Fatal("period $FE toggled before its 254th internal PSG tick")
	}
	device.Advance(1)
	if !device.toneOutput[0] {
		t.Fatal("period $FE did not toggle after 254 internal PSG ticks")
	}
	device.Advance(interval)
	if device.toneOutput[0] {
		t.Fatal("period $FE did not complete its next half-wave interval")
	}

	for _, period := range []byte{0x80, 0x81} {
		device.Reset()
		device.Write(period)
		device.Advance(48 * 128)
		if !device.toneOutput[0] || device.toneCounter[0] != 0 {
			t.Fatalf("period %d state = high:%t counter:%d, want constant high", period&0x0F, device.toneOutput[0], device.toneCounter[0])
		}
	}
}

func TestToneAndNoiseMixingUsesFixedAttenuationAndHeadroom(t *testing.T) {
	device := newTestPSG(t, 44_100)
	for channel := uint8(0); channel < 3; channel++ {
		device.setTonePeriod(channel, 2)
		device.Write(0x90 | channel<<5)
	}
	device.toneOutput = [3]bool{true, true, true}
	device.Write(0xF0)
	device.noiseOutput = true
	if got := device.sample(); got != 8191 {
		t.Fatalf("four aligned maximum channels = %d, want 8191", got)
	}
	device.toneOutput = [3]bool{}
	device.noiseOutput = false
	if got := device.sample(); got != -8191 {
		t.Fatalf("four aligned minimum channels = %d, want -8191", got)
	}

	device.Write(0x9E)
	if got := device.sample(); got >= 0 {
		t.Fatalf("attenuated tone sample = %d, want negative low-state contribution", got)
	}
	for index := 1; index < 15; index++ {
		if attenuation[index] >= attenuation[index-1] {
			t.Fatalf("attenuation table is not decreasing at %d: %v", index, attenuation)
		}
	}
	if attenuation[0] != maxChannelPeak || attenuation[15] != 0 {
		t.Fatalf("attenuation endpoints = %d/%d", attenuation[0], attenuation[15])
	}
	device.Write(0x9F)
	device.Write(0xBF)
	device.Write(0xDF)
	device.Write(0xFF)
	if got := device.sample(); got != 0 {
		t.Fatalf("all-muted sample = %d, want zero", got)
	}
	if clampPCM16(50_000) != 32767 || clampPCM16(-50_000) != -32768 {
		t.Fatal("PCM clamp did not saturate both bounds")
	}
}

func TestNoiseLFSRPeriodicAndWhiteGoldenStates(t *testing.T) {
	periodic := newTestPSG(t, 44_100)
	periodic.Write(0xE0)
	periodicStates := []uint16{0x4000, 0x2000, 0x1000, 0x0800, 0x0400, 0x0200, 0x0100, 0x0080, 0x0040, 0x0020, 0x0010, 0x0008, 0x0004, 0x0002, 0x0001, 0x8000}
	for index, expected := range periodicStates {
		periodic.shiftNoise()
		if periodic.noiseLFSR != expected || periodic.noiseOutput != (expected&1 != 0) {
			t.Fatalf("periodic shift %d = %04X/output %t, want %04X/output %t", index+1, periodic.noiseLFSR, periodic.noiseOutput, expected, expected&1 != 0)
		}
	}

	white := newTestPSG(t, 44_100)
	white.Write(0xE4)
	whiteStates := []uint16{0x4000, 0x2000, 0x1000, 0x0800, 0x0400, 0x0200, 0x0100, 0x0080, 0x0040, 0x0020, 0x0010, 0x0008, 0x8004, 0x4002, 0x2001, 0x9000}
	for index, expected := range whiteStates {
		white.shiftNoise()
		if white.noiseLFSR != expected || white.noiseOutput != (expected&1 != 0) {
			t.Fatalf("white shift %d = %04X/output %t, want %04X/output %t", index+1, white.noiseLFSR, white.noiseOutput, expected, expected&1 != 0)
		}
	}
}

func TestNoiseRatesAndTone2ClockSelection(t *testing.T) {
	for rate, divider := range []uint64{16, 32, 64} {
		device := newTestPSG(t, 44_100)
		device.Write(0xE0 | byte(rate))
		device.Advance(48 * (2*divider - 1))
		if device.noiseLFSR != 0x8000 {
			t.Errorf("rate %d shifted before falling edge", rate)
		}
		device.Advance(48)
		if device.noiseLFSR == 0x8000 {
			t.Errorf("rate %d did not shift at its falling edge", rate)
		}
	}

	device := newTestPSG(t, 44_100)
	device.Write(0xC2) // tone 2, period 2
	device.Write(0xE3) // noise clock follows tone 2
	device.Advance(48 * 3)
	if device.noiseLFSR != 0x8000 {
		t.Fatal("tone-2 noise clock shifted before tone 2's first falling edge")
	}
	device.Advance(48)
	if device.noiseLFSR == 0x8000 {
		t.Fatal("tone-2 noise clock did not shift at tone 2's falling edge")
	}

	device.Reset()
	device.Write(0xC2)     // tone 2, period 2
	device.Advance(48 * 2) // tone 2 is high, with its phase halfway through a cycle
	device.Write(0xE3)
	device.Advance(48)
	if device.noiseLFSR != 0x8000 {
		t.Fatal("selecting tone-2 noise clock discarded its current phase")
	}
	device.Advance(48)
	if device.noiseLFSR == 0x8000 {
		t.Fatal("tone-2 noise clock did not follow the next falling edge")
	}
}

func TestExactSamplesTieOrderingAndChunkingInvariance(t *testing.T) {
	tieRate := uint32(machineClockHz)
	device := newTestPSG(t, tieRate)
	device.Write(0x82)
	device.Write(0x90)
	device.Advance(96)
	batch := device.DrainAudio()
	if len(batch.Samples) != 96 {
		t.Fatalf("one sample per machine tick produced %d samples, want 96", len(batch.Samples))
	}
	if batch.Samples[94] >= 0 || batch.Samples[95] <= 0 {
		t.Fatalf("sample at tone transition did not follow transition-first tie rule: %d, %d", batch.Samples[94], batch.Samples[95])
	}

	interiorRate := uint32(machineClockHz * 2)
	interior := newTestPSG(t, interiorRate)
	interior.Write(0x82)
	interior.Write(0x90)
	interior.Advance(96)
	interiorBatch := interior.DrainAudio()
	if len(interiorBatch.Samples) != 192 || interiorBatch.Samples[190] >= 0 || interiorBatch.Samples[191] <= 0 {
		t.Fatalf("fractional/tied transition samples = count %d values %d/%d", len(interiorBatch.Samples), interiorBatch.Samples[190], interiorBatch.Samples[191])
	}

	whole := newTestPSG(t, 48_000)
	chunked := newTestPSG(t, 48_000)
	for _, target := range []*PSG{whole, chunked} {
		target.Write(0x85)
		target.Write(0x01)
		target.Write(0x90)
		target.Write(0xE6)
	}
	whole.Advance(123_457)
	for _, ticks := range []uint64{1, 46, 9_001, 48_000, 66_409} {
		chunked.Advance(ticks)
	}
	if !reflect.DeepEqual(whole, chunked) {
		t.Fatal("split advances changed PSG samples or final phase/state")
	}
}

func TestOneSecondSampleCountDrainAndResetReplay(t *testing.T) {
	device := newTestPSG(t, 44_100)
	device.Advance(machineClockHz)
	batch := device.DrainAudio()
	if batch.SampleRateHz != 44_100 || batch.Format != audio.SampleFormatSignedPCM16 || len(batch.Samples) != 44_100 {
		t.Fatalf("one-second batch metadata/count = %d/%d/%d", batch.SampleRateHz, batch.Format, len(batch.Samples))
	}
	phase := device.samplePhase
	inputPhase, clockPhase := device.inputPhase, device.clockPhase
	noiseState := device.noiseLFSR
	if empty := device.DrainAudio(); empty.SampleRateHz != 44_100 || empty.Format != audio.SampleFormatSignedPCM16 || len(empty.Samples) != 0 {
		t.Fatalf("empty drain metadata = %+v", empty)
	}
	if device.samplePhase != phase || device.inputPhase != inputPhase || device.clockPhase != clockPhase || device.noiseLFSR != noiseState {
		t.Fatal("draining audio advanced or reset PSG phase")
	}

	device.Reset()
	program := func() audio.Batch {
		device.Write(0x83)
		device.Write(0x90)
		device.Write(0xE5)
		device.Advance(50_000)
		return device.DrainAudio()
	}
	first := program()
	device.Reset()
	if pending := device.DrainAudio(); len(pending.Samples) != 0 || device.samplePhase != 0 {
		t.Fatal("reset did not clear queued samples and sample phase")
	}
	second := program()
	if !reflect.DeepEqual(first, second) {
		t.Fatal("reset/replay did not reproduce the same audio batch")
	}
}

func newTestPSG(t *testing.T, sampleRate uint32) *PSG {
	t.Helper()
	device, err := New(sampleRate)
	if err != nil {
		t.Fatal(err)
	}
	return device
}
