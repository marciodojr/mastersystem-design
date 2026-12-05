package vdp

const (
	InitialFrameWidth          uint16 = 256
	InitialFrameHeight         uint16 = 192
	InitialDisplayAspectWidth  uint8  = 8
	InitialDisplayAspectHeight uint8  = 7
)

// PixelFormat identifies the byte representation of frame pixels.
type PixelFormat uint8

const (
	PixelFormatUnknown PixelFormat = iota
	PixelFormatRGB24
)

// AspectRatio describes display geometry separately from stored pixel dimensions.
type AspectRatio struct {
	Width  uint8
	Height uint8
}

// Frame is a tightly packed native-size completed image.
// A FrameSource returns a caller-owned snapshot that remains valid independently
// of subsequent frames; Pixels contains RGB byte triples with no row padding.
type Frame struct {
	Width       uint16
	Height      uint16
	PixelFormat PixelFormat
	Display     AspectRatio
	Pixels      []byte
}

// FrameSource exposes completed frames without depending on a host display API.
type FrameSource interface {
	CompletedFrame() Frame
}
