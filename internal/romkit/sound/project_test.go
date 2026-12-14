package sound

import (
	"bytes"
	"encoding/binary"
	"io"
	"path/filepath"
	"reflect"
	"testing"
)

func TestEffectLibraryRoundTripAndEncode(t *testing.T) {
	project := Project{Steps: []Step{
		{Frames: 260, Updates: []Update{
			{Channel: 3, Value: 7, Attenuation: 8},
			{Channel: 0, Value: 254, Attenuation: 4},
		}},
		{Frames: 3},
		{Frames: 1, Updates: []Update{{Channel: 0, Value: 127, Attenuation: 15}}},
	}}
	path := filepath.Join(t.TempDir(), "effect.json")
	library := Library{Version: 2, Effects: []Effect{{Name: "Chime", Steps: project.Steps}}}
	if err := library.Save(path); err != nil {
		t.Fatal(err)
	}
	saved, err := LoadLibrary(path)
	if err != nil {
		t.Fatal(err)
	}
	loaded := saved.Effects[0].Project()
	if !reflect.DeepEqual(loaded, project) {
		t.Fatalf("reopened project changed: %+v", loaded)
	}
	encoded, err := loaded.Encode()
	if err != nil {
		t.Fatal(err)
	}
	want := []byte{255, 5, 0x8e, 0x0f, 0x94, 0xe7, 0xf8, 5, 0, 3, 0, 1, 3, 0x8f, 7, 0x9f, 0}
	if !bytes.Equal(encoded, want) {
		t.Fatalf("encoded %x, want %x", encoded, want)
	}
	loaded.Steps[0].Updates = append(loaded.Steps[0].Updates, loaded.Steps[0].Updates[0])
	if _, err := loaded.Encode(); err == nil {
		t.Fatal("accepted a duplicate channel in a step")
	}
}

func TestPreviewDurationHoldAndMute(t *testing.T) {
	project := Project{Steps: []Step{
		{Frames: 2},
		{Frames: 5, Updates: []Update{{Channel: 3, Value: 4, Attenuation: 0}}},
		{Frames: 3},
		{Frames: 2, Updates: []Update{{Channel: 3, Value: 4, Attenuation: 15}}},
	}}
	src, err := project.Preview()
	if err != nil {
		t.Fatal(err)
	}
	// Deliberately use odd-sized reads to cover byte-boundary preservation.
	var data []byte
	buffer := make([]byte, 701)
	for {
		n, err := src.Read(buffer)
		data = append(data, buffer[:n]...)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	bytesAtFrame := func(frame int) int {
		return int(int64(frame)*342*262*2*44_100/10_738_635) * 4
	}
	if len(data) != bytesAtFrame(12) {
		t.Fatalf("preview has %d bytes, want %d", len(data), bytesAtFrame(12))
	}
	for _, silent := range [][]byte{data[:bytesAtFrame(2)], data[bytesAtFrame(10):]} {
		if !bytes.Equal(silent, make([]byte, len(silent))) {
			t.Fatal("preview leaked sound into a muted step")
		}
	}
	for _, interval := range [][2]int{{2, 7}, {7, 10}} {
		var positive, negative bool
		for offset := bytesAtFrame(interval[0]); offset < bytesAtFrame(interval[1]); offset += 4 {
			left := int16(binary.LittleEndian.Uint16(data[offset:]))
			right := int16(binary.LittleEndian.Uint16(data[offset+2:]))
			if left != right {
				t.Fatal("expected a mono mix in both channels")
			}
			positive = positive || left > 0
			negative = negative || left < 0
		}
		if !positive || !negative {
			t.Fatalf("noise did not transition in frames %v", interval)
		}
	}
}
