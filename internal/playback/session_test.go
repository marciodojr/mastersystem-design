package playback

import (
	"bytes"
	"io"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
)

type testHost struct {
	fakeInput
	fakeVideo
	player  fakePlayerLifecycle
	reader  io.Reader
	rate    uint32
	focused bool
}

func (h *testHost) IsFocused() bool { return h.focused }
func (h *testHost) NewPlayer(r io.Reader, rate uint32) Player {
	h.reader, h.rate = r, rate
	return &h.player
}

func TestSessionHostLifecycle(t *testing.T) {
	config := emulator.DefaultConfig()
	m, err := emulator.NewROMMachine(config, make([]byte, 8*1024))
	if err != nil {
		t.Fatal(err)
	}
	h := &testHost{focused: true}
	var log bytes.Buffer
	s := NewSession(m, h, "1", &log)
	if h.rate != config.AudioSampleRateHz || h.player.starts != 0 || !bytes.Contains(log.Bytes(), []byte("event=diagnostics_start")) {
		t.Fatal("session did not configure diagnostics and defer audio startup")
	}
	for range 2 {
		if err := s.Update(true); err != nil {
			t.Fatal(err)
		}
	}
	if len(h.frames) != 1 || m.FrameNumber() != 1 || h.player.starts != 1 {
		t.Fatalf("frames=%d machine=%d starts=%d", len(h.frames), m.FrameNumber(), h.player.starts)
	}
	h.focused = false
	samples := []byte{1, 2, 3, 4}
	if n, err := h.reader.Read(samples); err != nil || n != len(samples) || !bytes.Equal(samples, make([]byte, len(samples))) {
		t.Fatalf("unfocused audio: %v %d %v", samples, n, err)
	}
	h.focused = true
	if err := s.Update(true); err != nil {
		t.Fatal(err)
	}
	if h.player.stops != 1 || h.player.starts != 2 || m.FrameNumber() != 1 {
		t.Fatal("audio focus loss did not suspend and rebase playback before resume")
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if h.player.stops != 2 {
		t.Fatal("audio device still active after closing session")
	}
}
