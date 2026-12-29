package brand

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
	"os"
	"testing"
)

func compareIcon(t *testing.T, data []byte, size int) {
	t.Helper()
	got, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	want := Icon(size)
	if got.Bounds() != image.Rect(0, 0, size, size) {
		t.Fatalf("expected %dpx, got %v", size, got.Bounds())
	}
	for y := range size {
		for x := range size {
			r, g, b, a := got.At(x, y).RGBA()
			rr, gg, bb, aa := want.At(x, y).RGBA()
			if r != rr || g != gg || b != bb || a != aa {
				t.Fatalf("%dpx icon differs at (%d,%d), run go generate ./internal/brand", size, x, y)
			}
		}
	}
}

func TestSiteIconsMatchApp(t *testing.T) {
	for _, size := range []int{16, 32, 48, 192, 512} {
		data, err := os.ReadFile(fmt.Sprintf("../../docs/site/icons/icon-%d.png", size))
		if err != nil {
			t.Fatal(err)
		}
		compareIcon(t, data, size)
	}
}

func TestIconDirectories(t *testing.T) {
	for path, sizes := range map[string][]int{
		"smsengine.ico":               {16, 32, 48, 64, 128, 256},
		"../../docs/site/favicon.ico": {16, 32, 48},
	} {
		t.Run(path, func(t *testing.T) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if len(data) < 6+16*len(sizes) || !bytes.Equal(data[:6], []byte{0, 0, 1, 0, byte(len(sizes)), 0}) {
				t.Fatal("invalid icon directory")
			}
			for i, size := range sizes {
				entry := data[6+16*i:]
				length := int(binary.LittleEndian.Uint32(entry[8:]))
				start := int(binary.LittleEndian.Uint32(entry[12:]))
				if entry[0] != byte(size) || entry[1] != byte(size) || start+length > len(data) {
					t.Fatalf("invalid %dpx icon", size)
				}
				compareIcon(t, data[start:start+length], size)
			}
		})
	}
}
