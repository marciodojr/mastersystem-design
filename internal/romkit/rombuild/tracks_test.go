package rombuild_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild/gocompile"
	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

func TestTrackPriorityAndResume(t *testing.T) {
	assets := []gocompile.Asset{
		{Name: "Song", Kind: "psg", Data: []byte{2, 11, 0x81, 4, 0x92, 0xa2, 5, 0xb3, 0xc3, 6, 0xd4, 0xe7, 0xf6, 2, 3, 0xc8, 7, 0xd5, 0}},
		{Name: "Water", Kind: "psg", Data: []byte{1, 2, 0xe5, 0xf8, 0}},
		{Name: "Bell", Kind: "psg", Data: []byte{3, 3, 0xca, 8, 0xd2, 0}},
	}
	const template = `sms.StartMusic(Song)
 for n:=uint8(0);n<10;n++{
  sms.WaitVBlank()
  EDIT
  sms.StepAudio()
 }`
	clean := romtest.TraceTracks(t, strings.ReplaceAll(template, "EDIT", ""), assets...)
	mixed := romtest.TraceTracks(t, strings.ReplaceAll(template, "EDIT", `
  if n==1 {sms.StartAmbience(Water);sms.SetAmbienceAttenuation(2)}
  if n==3 {sms.PlayCue(Bell)}
  if n==5 {sms.StopAmbience()}
  if n==8 {sms.SetMusicAttenuation(14)}
  if n==9 {sms.SetMusicAttenuation(0)}`), assets...)
	if len(clean) != 10 || len(mixed) != 10 {
		t.Fatal("wrong update count")
	}
	for i, w := range mixed {
		if len(w) < 10 || len(clean[i]) < 10 {
			t.Fatalf("missing writes on frame %d: %x", i, w)
		}
		if i != 8 && !bytes.Equal(w[:6], clean[i][:6]) {
			t.Fatalf("melody drift on frame %d: %x", i, w)
		}
		if i >= 3 && i <= 5 && !bytes.Equal(w[6:9], []byte{0xca, 8, 0xd2}) {
			t.Fatalf("lost cue: %x", w)
		}
		if i >= 1 && i < 5 && w[len(w)-1] != 0xfa {
			t.Fatalf("wrong water fade: %x", w)
		}
		if (i == 0 || i == 1 || i == 6) != (len(w) == 11) {
			t.Fatalf("noise reseed on wrong frame %d: %x", i, w)
		}
	}
	if !bytes.Equal(mixed[5][9:], []byte{0xff}) || !bytes.Equal(mixed[6][6:], []byte{0xc8, 7, 0xd5, 0xe7, 0xf6}) {
		t.Fatalf("dependent noise or divider not restored: %x", mixed)
	}
	if !bytes.Equal(mixed[8], []byte{0x81, 4, 0x9f, 0xa2, 5, 0xbf, 0xc3, 6, 0xdf, 0xff}) || !bytes.Equal(mixed[9], clean[9]) {
		t.Fatal("music fade failed")
	}
}
