package audio

// SampleFormat identifies the representation used by an audio batch.
type SampleFormat uint8

const (
	SampleFormatUnknown SampleFormat = iota
	SampleFormatSignedPCM16
)

// Batch is deterministic mono PCM data generated at the configured sample rate.
type Batch struct {
	SampleRateHz uint32
	Format       SampleFormat
	Samples      []int16
}

// BatchSource exposes generated audio without depending on a host audio API.
type BatchSource interface {
	DrainAudio() Batch
}
