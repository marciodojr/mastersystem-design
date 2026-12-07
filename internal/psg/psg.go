package psg

import (
	"fmt"

	"github.com/marciodojr/mastersystem-design/internal/audio"
)

const (
	machineClockHz uint64 = 10_738_635
	maxChannelPeak int64  = 8191
)

var attenuation = [16]int64{
	8191, 6507, 5168, 4105, 3261, 2590, 2057, 1634,
	1298, 1031, 819, 651, 517, 411, 326, 0,
}

// PSG models the SMS II PSG and queues deterministic mono PCM16 samples.
type PSG struct {
	sampleRate uint32

	tonePeriod   [3]uint16
	toneVolume   [3]uint8
	noiseVolume  uint8
	noiseControl uint8
	latchChannel uint8
	latchVolume  bool

	toneCounter [3]uint16
	toneOutput  [3]bool
	inputPhase  uint8
	clockPhase  uint8

	noiseCounter uint8
	noiseDivider bool
	noiseLFSR    uint16
	noiseOutput  bool

	samplePhase uint64
	samples     []int16
}

// New constructs a PSG for a configured PCM sample rate.
func New(sampleRateHz uint32) (*PSG, error) {
	if sampleRateHz == 0 {
		return nil, fmt.Errorf("PSG sample rate must be nonzero")
	}
	device := &PSG{sampleRate: sampleRateHz}
	device.Reset()
	return device, nil
}

// Reset restores the deterministic silent SMS II project reset state.
func (device *PSG) Reset() {
	device.tonePeriod = [3]uint16{}
	device.toneVolume = [3]uint8{0x0F, 0x0F, 0x0F}
	device.noiseVolume = 0x0F
	device.noiseControl = 0
	device.latchChannel = 0
	device.latchVolume = false
	device.toneCounter = [3]uint16{}
	device.toneOutput = [3]bool{}
	device.inputPhase = 0
	device.clockPhase = 0
	device.noiseCounter = 0
	device.noiseDivider = false
	device.noiseLFSR = 0x8000
	device.noiseOutput = false
	device.samplePhase = 0
	device.samples = nil
}

// Write applies one SN76489 latch/data byte.
func (device *PSG) Write(value byte) {
	if value&0x80 != 0 {
		device.latchChannel = (value >> 5) & 0x03
		device.latchVolume = value&0x10 != 0
		device.writeLatchedLow(value & 0x0F)
		return
	}

	if device.latchVolume {
		device.writeVolume(value & 0x0F)
		return
	}
	if device.latchChannel < 3 {
		period := device.tonePeriod[device.latchChannel]
		period = (period & 0x000F) | (uint16(value&0x3F) << 4)
		device.setTonePeriod(device.latchChannel, period)
		return
	}
	device.writeNoise(value & 0x07)
}

func (device *PSG) writeLatchedLow(value uint8) {
	if device.latchVolume {
		device.writeVolume(value)
		return
	}
	if device.latchChannel < 3 {
		channel := device.latchChannel
		period := (device.tonePeriod[channel] & 0x03F0) | uint16(value&0x0F)
		device.setTonePeriod(channel, period)
		return
	}
	device.writeNoise(value & 0x07)
}

func (device *PSG) writeVolume(value uint8) {
	if device.latchChannel == 3 {
		device.noiseVolume = value & 0x0F
		return
	}
	device.toneVolume[device.latchChannel] = value & 0x0F
}

func (device *PSG) writeNoise(value uint8) {
	device.noiseControl = value & 0x07
	device.noiseCounter = 0
	device.noiseDivider = false
	device.noiseLFSR = 0x8000
	device.noiseOutput = false
}

func (device *PSG) setTonePeriod(channel uint8, period uint16) {
	device.tonePeriod[channel] = period & 0x03FF
	if device.tonePeriod[channel] <= 1 {
		device.toneCounter[channel] = 0
		device.toneOutput[channel] = true
	}
}

// Advance advances the PSG by exact machine oscillator ticks.
func (device *PSG) Advance(ticks uint64) {
	for ticks > 0 {
		untilClock := uint64(48) - uint64(device.clockPhase)*3 - uint64(device.inputPhase)
		if ticks < untilClock {
			device.advanceInterval(ticks, false)
			phase := uint64(device.clockPhase)*3 + uint64(device.inputPhase) + ticks
			device.clockPhase = uint8(phase / 3)
			device.inputPhase = uint8(phase % 3)
			return
		}

		device.advanceInterval(untilClock, true)
		ticks -= untilClock
		device.inputPhase = 0
		device.clockPhase = 0
		device.clockPSG()
		if device.samplePhase == 0 {
			device.appendSamples(1)
		}
	}
}

func (device *PSG) advanceInterval(ticks uint64, transitionAtEnd bool) {
	totalSamplePhase := device.samplePhase + ticks*uint64(device.sampleRate)
	sampleCount := totalSamplePhase / machineClockHz
	device.samplePhase = totalSamplePhase % machineClockHz
	if transitionAtEnd && device.samplePhase == 0 {
		sampleCount--
	}
	device.appendSamples(sampleCount)
}

func (device *PSG) clockPSG() {
	for channel := range device.tonePeriod {
		period := device.tonePeriod[channel]
		if period <= 1 {
			device.toneOutput[channel] = true
			continue
		}
		device.toneCounter[channel]++
		if device.toneCounter[channel] < period {
			continue
		}
		device.toneCounter[channel] = 0
		wasHigh := device.toneOutput[channel]
		device.toneOutput[channel] = !wasHigh
		if channel == 2 && wasHigh && device.noiseControl&0x03 == 3 {
			device.shiftNoise()
		}
	}

	if device.noiseControl&0x03 == 3 {
		return
	}
	divisors := [...]uint8{16, 32, 64}
	device.noiseCounter++
	if device.noiseCounter < divisors[device.noiseControl&0x03] {
		return
	}
	device.noiseCounter = 0
	device.noiseDivider = !device.noiseDivider
	if !device.noiseDivider {
		device.shiftNoise()
	}
}

func (device *PSG) shiftNoise() {
	feedback := uint16(device.noiseLFSR & 1)
	if device.noiseControl&0x04 != 0 {
		feedback = uint16((device.noiseLFSR ^ (device.noiseLFSR >> 3)) & 1)
	}
	device.noiseLFSR = (device.noiseLFSR >> 1) | (feedback << 15)
	device.noiseOutput = device.noiseLFSR&1 != 0
}

func (device *PSG) appendSamples(count uint64) {
	for range count {
		device.samples = append(device.samples, device.sample())
	}
}

func (device *PSG) sample() int16 {
	var sum int64
	for channel, volume := range device.toneVolume {
		high := device.toneOutput[channel]
		if device.tonePeriod[channel] <= 1 {
			high = true
		}
		if high {
			sum += attenuation[volume]
		} else {
			sum -= attenuation[volume]
		}
	}
	if device.noiseOutput {
		sum += attenuation[device.noiseVolume]
	} else {
		sum -= attenuation[device.noiseVolume]
	}
	return clampPCM16(sum / 4)
}

func clampPCM16(value int64) int16 {
	if value > 32767 {
		return 32767
	}
	if value < -32768 {
		return -32768
	}
	return int16(value)
}

// DrainAudio transfers queued samples without advancing emulated time or phase.
func (device *PSG) DrainAudio() audio.Batch {
	batch := audio.Batch{
		SampleRateHz: device.sampleRate,
		Format:       audio.SampleFormatSignedPCM16,
		Samples:      device.samples,
	}
	device.samples = nil
	return batch
}

var _ audio.BatchSource = (*PSG)(nil)
