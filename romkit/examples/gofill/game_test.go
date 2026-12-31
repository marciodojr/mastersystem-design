package gofill_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"testing"

	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

func TestGoFillROM(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	manifest := romtest.ManifestName
	first := romtest.Build(t, manifest)
	second := romtest.Build(t, manifest)
	if !bytes.Equal(first, second) {
		t.Fatal("clean Go builds produced different ROMs")
	}
	if len(first) != 0x8000 || string(first[0x7ff0:0x7ff8]) != "TMR SEGA" || first[0x7fff] != 0x4c {
		t.Fatal("incorrect fixed 32 KiB export cartridge")
	}
	var sum uint16
	for _, value := range first[:0x7ff0] {
		sum += uint16(value)
	}
	if stored := binary.LittleEndian.Uint16(first[0x7ffa:]); sum != stored {
		t.Fatalf("checksum = %#04x, want %#04x", stored, sum)
	}
	romtest.CheckMode4Frame(t, first, func(_, _ int) [3]byte { return [3]byte{0, 255, 0} })
	t.Logf("all 49,152 pixels are green; matching ROM SHA-256 %x", sha256.Sum256(first))
}
