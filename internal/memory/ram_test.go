package memory

import "testing"

func TestRAMMirrorsAddressRange(t *testing.T) {
	ram := NewRAM()
	for _, pair := range []struct {
		workRAM uint16
		mirror  uint16
		value   byte
	}{
		{0xC000, 0xE000, 0x31},
		{0xDFFF, 0xFFFF, 0xA7},
		{0xC123, 0xE123, 0x5C},
	} {
		ram.Write(pair.workRAM, pair.value)
		if got := ram.Read(pair.mirror); got != pair.value {
			t.Errorf("Read(%#04x) after Write(%#04x) = %#02x, want %#02x", pair.mirror, pair.workRAM, got, pair.value)
		}

		ram.Write(pair.mirror, pair.value+1)
		if got := ram.Read(pair.workRAM); got != pair.value+1 {
			t.Errorf("Read(%#04x) after Write(%#04x) = %#02x, want %#02x", pair.workRAM, pair.mirror, got, pair.value+1)
		}
	}
}

func TestRAMResetClearsStorage(t *testing.T) {
	ram := NewRAM()
	ram.Write(0xC000, 0x12)
	ram.Write(0xDFFF, 0x34)
	ram.Reset()

	for _, address := range []uint16{0xC000, 0xE000, 0xDFFF, 0xFFFF} {
		if got := ram.Read(address); got != 0 {
			t.Errorf("Read(%#04x) after Reset() = %#02x, want 0", address, got)
		}
	}
}
