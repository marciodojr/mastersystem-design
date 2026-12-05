package emulator

import "fmt"

// Tick is one tick of the machine's canonical oscillator timebase.
type Tick uint64

const (
	NTSCClockHz            uint64 = 10_738_635
	Z80TStateTicks         Tick   = 3
	VDPPixelPositionTicks  Tick   = 2
	NTSCPixelPositionsLine uint64 = 342
	NTSCScanlinesFrame     uint64 = 262
	NTSCFrameTicks         Tick   = Tick(NTSCPixelPositionsLine * NTSCScanlinesFrame * uint64(VDPPixelPositionTicks))
	DefaultAudioSampleRate uint32 = 44_100
)

type Model uint8

const (
	ModelUnknown Model = iota
	ModelSMSII
)

type Region uint8

const (
	RegionUnknown Region = iota
	RegionNTSC
)

type VDPRevision uint32

const (
	VDPUnknown VDPRevision = 0
	VDP3155246 VDPRevision = 3155246
)

type DisplayMode uint8

const (
	DisplayModeUnknown DisplayMode = iota
	DisplayMode4
)

// Profile describes the hardware and timing selected for a machine.
type Profile struct {
	Name                  string
	Model                 Model
	Region                Region
	VDP                   VDPRevision
	DisplayMode           DisplayMode
	FrameWidth            uint16
	FrameHeight           uint16
	ClockHz               uint64
	TicksPerZ80TState     Tick
	TicksPerVDPPixel      Tick
	PixelPositionsPerLine uint16
	ScanlinesPerFrame     uint16
}

// SMSIINTSCProfile returns the approved initial SMS II profile.
func SMSIINTSCProfile() Profile {
	return Profile{
		Name:                  "sms-ii-ntsc",
		Model:                 ModelSMSII,
		Region:                RegionNTSC,
		VDP:                   VDP3155246,
		DisplayMode:           DisplayMode4,
		FrameWidth:            256,
		FrameHeight:           192,
		ClockHz:               NTSCClockHz,
		TicksPerZ80TState:     Z80TStateTicks,
		TicksPerVDPPixel:      VDPPixelPositionTicks,
		PixelPositionsPerLine: uint16(NTSCPixelPositionsLine),
		ScanlinesPerFrame:     uint16(NTSCScanlinesFrame),
	}
}

// Validate reports whether the profile matches the currently supported scope.
func (profile Profile) Validate() error {
	if profile != SMSIINTSCProfile() {
		return fmt.Errorf("unsupported machine profile %q", profile.Name)
	}
	return nil
}

// Config contains explicit machine and host-independent audio output settings.
type Config struct {
	Profile           Profile
	AudioSampleRateHz uint32
}

// DefaultConfig returns configuration for the approved initial profile.
func DefaultConfig() Config {
	return Config{
		Profile:           SMSIINTSCProfile(),
		AudioSampleRateHz: DefaultAudioSampleRate,
	}
}

// Validate reports whether all required configuration values are supported.
func (config Config) Validate() error {
	if err := config.Profile.Validate(); err != nil {
		return err
	}
	if config.AudioSampleRateHz == 0 {
		return fmt.Errorf("audio sample rate must be nonzero")
	}
	return nil
}
