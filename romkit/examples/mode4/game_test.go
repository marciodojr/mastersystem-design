package mode4_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"testing"

	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

func TestMode4Starter(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	first := romtest.BuildCopy(t, ".")
	second := romtest.BuildCopy(t, ".")
	firstHash, secondHash := sha256.Sum256(first), sha256.Sum256(second)
	if firstHash != secondHash {
		t.Fatalf("clean build hashes differ: %x and %x", firstHash, secondHash)
	}
	t.Logf("both clean builds SHA-256 %x", firstHash)
	if len(first) != 32768 || string(first[0x7ff0:0x7ff8]) != "TMR SEGA" || first[0x7fff] != 0x4c {
		t.Fatal("unexpected fixed 32 KiB export SMS cartridge header")
	}
	var sum int
	for _, value := range first[:0x7ff0] {
		sum += int(value)
	}
	if want, got := sum%65536, int(binary.LittleEndian.Uint16(first[0x7ffa:0x7ffc])); got != want {
		t.Fatalf("header checksum = %#04x, want %#04x", got, want)
	}
	if !bytes.Equal(first[:7], []byte{0xf3, 0x31, 0xf0, 0xdf, 0xc3, 0x00, 0x01}) || !bytes.Equal(first[0x4000:0x7ff0], bytes.Repeat([]byte{0xff}, 0x3ff0)) {
		t.Fatal("unexpected reset entry or fixed second-slot padding")
	}
	t.Logf("validated export SMS header, checksum %04x, and fixed cartridge layout", sum%65536)

	red, green := [3]byte{255, 0, 0}, [3]byte{0, 255, 0}
	romtest.CheckMode4Frame(t, first, func(x, y int) [3]byte {
		if (x/4+y)%2 == 1 {
			return green
		}
		return red
	})
	t.Log("all 49,152 pixels match the expected red/green pattern")
}
