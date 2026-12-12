package sound

import (
	"encoding/binary"
	"io"
	"sync/atomic"
)

const (
	SampleRate = 44_100
	clockHz    = 10_738_635
	frameTicks = 342 * 262 * 2
	psgTicks   = 48
)

var levels = [...]int{8191, 6507, 5168, 4105, 3261, 2590, 2057, 1634, 1298, 1031, 819, 651, 517, 411, 326, 0}

// Preview renders the exported effect as a stream of signed, little-endian
// stereo PCM16 at SampleRate. Both channels contain the same PSG mix.
func (project Project) Preview() (io.Reader, error) {
	return project.stream(false, nil)
}

// Preview plays the editable effect using its saved loop setting.
func (effect Effect) Preview() (io.Reader, error) {
	return effect.Project().stream(effect.Loop, nil)
}

// PreviewMix controls audible outputs only. All dividers and the noise
// shift register keep advancing even when their output is muted.
type PreviewMix struct{ muted atomic.Uint32 }

// SetMuted uses bits 0–2 for tone and bit 3 for noise. It is safe during playback.
func (m *PreviewMix) SetMuted(mask uint8) { m.muted.Store(uint32(mask)) }

// Stream snapshots the same encoded writes as Effect.Preview.
func (m *PreviewMix) Stream(effect Effect) (io.Reader, error) {
	return effect.Project().stream(effect.Loop, m)
}

func (project Project) stream(loop bool, mix *PreviewMix) (io.Reader, error) {
	records, err := project.Encode()
	if err != nil {
		return nil, err
	}
	player := preview{mix: mix, records: records, volume: [4]byte{15, 15, 15, 15}, noise: 0x8000}
	if loop {
		player.loopRecords = records
	}
	return &player, nil
}

type preview struct {
	mix           *PreviewMix
	records       []byte
	loopRecords   []byte
	period        [3]int
	toneCountdown [3]int
	toneHigh      [3]bool
	volume        [4]byte
	noiseMode     byte
	noise         uint16
	noiseClock    int

	sampleNumber uint64
	endSample    uint64
	frameCount   uint64
	clockPhase   int
	sample       [4]byte
	pending      int
}

func (p *preview) Read(dst []byte) (int, error) {
	total := 0
	for len(dst) > 0 {
		if p.pending == 0 {
			if !p.nextSample() {
				return total, io.EOF
			}
			p.pending = len(p.sample)
		}
		count := copy(dst, p.sample[len(p.sample)-p.pending:])
		p.pending -= count
		total += count
		dst = dst[count:]
	}
	return total, nil
}

func (p *preview) nextSample() bool {
	for p.sampleNumber == p.endSample {
		frames := p.records[0]
		if frames == 0 {
			if p.loopRecords == nil {
				return false
			}
			*p = preview{mix: p.mix, records: p.loopRecords, loopRecords: p.loopRecords, volume: [4]byte{15, 15, 15, 15}, noise: 0x8000}
			continue
		}
		count := int(p.records[1])
		p.apply(p.records[2 : 2+count])
		p.records = p.records[2+count:]
		p.frameCount += uint64(frames)
		p.endSample = PreviewSamples(p.frameCount)
	}
	p.clockPhase += clockHz
	for p.clockPhase >= SampleRate*psgTicks {
		p.clockPhase -= SampleRate * psgTicks
		p.tick()
	}
	var muted uint32
	if p.mix != nil {
		muted = p.mix.muted.Load()
	}
	mix := 0
	if muted&8 == 0 {
		mix = p.amplitude(3, p.noise&1 != 0)
	}
	for channel := range p.period {
		if muted&(1<<channel) != 0 {
			continue
		}
		mix += p.amplitude(channel, p.period[channel] <= 1 || p.toneHigh[channel])
	}
	binary.LittleEndian.PutUint16(p.sample[:2], uint16(int16(mix/4)))
	copy(p.sample[2:], p.sample[:2])
	p.sampleNumber++
	return true
}

// The encoder emits complete register updates, so each data byte has a
// preceding tone latch and volume writes always carry a latch.
func (p *preview) apply(writes []byte) {
	for len(writes) > 0 {
		latch := writes[0]
		channel := int(latch >> 5 & 3)
		if channel == 3 {
			p.noiseMode = latch & 7
			p.noise = 0x8000
			p.noiseClock = 0
			p.volume[channel] = writes[1] & 15
			writes = writes[2:]
			continue
		}
		p.period[channel] = int(latch&15) | int(writes[1])<<4
		if p.period[channel] <= 1 {
			p.toneHigh[channel] = true
			p.toneCountdown[channel] = 0
		}
		p.volume[channel] = writes[2] & 15
		writes = writes[3:]
	}
}

func (p *preview) tick() {
	for channel, period := range p.period {
		if period <= 1 {
			continue
		}
		p.toneCountdown[channel]++
		if p.toneCountdown[channel] >= period {
			p.toneCountdown[channel] = 0
			p.toneHigh[channel] = !p.toneHigh[channel]
			if channel == 2 && !p.toneHigh[channel] && p.noiseMode&3 == 3 {
				p.shiftNoise()
			}
		}
	}
	rate := p.noiseMode & 3
	if rate != 3 {
		p.noiseClock++
		if p.noiseClock == 32<<rate {
			p.noiseClock = 0
			p.shiftNoise()
		}
	}
}

func (p *preview) shiftNoise() {
	feedback := p.noise & 1
	if p.noiseMode&4 != 0 {
		feedback ^= p.noise >> 3 & 1
	}
	p.noise = p.noise>>1 | feedback<<15
}

func (p *preview) amplitude(channel int, high bool) int {
	level := levels[p.volume[channel]]
	if high {
		return level
	}
	return -level
}

// PreviewMilliseconds converts PSG frames using the preview stream's clock.
func PreviewMilliseconds(frames int) float64 {
	return float64(frames) * frameTicks * 1000 / clockHz
}

// PreviewSamples returns the cumulative stereo sample count at a frame boundary.
func PreviewSamples(frames uint64) uint64 { return frames * frameTicks * SampleRate / clockHz }

// ToneHz follows the preview divider. Period one produces a constant level.
func ToneHz(period int) float64 {
	if period <= 1 || period > 1023 {
		return 0
	}
	return float64(clockHz) / (2 * psgTicks * float64(period))
}
