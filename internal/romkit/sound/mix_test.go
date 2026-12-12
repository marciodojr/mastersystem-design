package sound

import (
	"bytes"
	"io"
	"testing"
)

func TestPreviewMixKeepsNoiseClockAndPhase(t *testing.T) {
	effect := Effect{Name: "Clocked", Steps: []Step{
		{Frames: 6, Updates: []Update{{Channel: 2, Value: 13, Attenuation: 3}, {Channel: 3, Value: 7, Attenuation: 2}}},
		{Frames: 3},
	}}
	read := func(r io.Reader, err error) []byte {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	original := read(effect.Preview())
	mix := &PreviewMix{}
	if got := read(mix.Stream(effect)); !bytes.Equal(got, original) || len(got) != int(PreviewSamples(9))*4 {
		t.Fatal("default preview changed")
	}
	mix.SetMuted(4)
	noise := read(mix.Stream(effect))
	effect.Steps[0].Updates[0].Attenuation = 15
	if !bytes.Equal(noise, read(effect.Preview())) || bytes.Equal(noise, bytes.Repeat(noise[:4], len(noise)/4)) {
		t.Fatal("muting Tone 3 stopped or altered noise")
	}
	effect.Steps[0].Updates[0].Attenuation = 3
	mix.SetMuted(15)
	effect.Loop = true
	r, err := mix.Stream(effect)
	if err != nil {
		t.Fatal(err)
	}
	quiet := make([]byte, len(original)+2048)
	if _, err := io.ReadFull(r, quiet); err != nil || !bytes.Equal(quiet, make([]byte, len(quiet))) {
		t.Fatal("mute did not persist through loop")
	}
	mix.SetMuted(0)
	tail := make([]byte, len(original)-2048)
	if _, err := io.ReadFull(r, tail); err != nil || !bytes.Equal(tail, original[2048:]) {
		t.Fatal("muted channels lost phase")
	}
}
