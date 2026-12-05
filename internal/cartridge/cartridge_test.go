package cartridge

import (
	"strconv"
	"strings"
	"testing"
)

func TestLoadAcceptsSupportedSizesAndDoesNotRequireHeader(t *testing.T) {
	sizes := []int{8 * 1024, 16 * 1024, 32 * 1024, 48 * 1024}
	for size := 64 * 1024; size <= maximumROMSize; size *= 2 {
		sizes = append(sizes, size)
	}

	for _, size := range sizes {
		t.Run(strconv.Itoa(size), func(t *testing.T) {
			image := make([]byte, size)
			for index := range image {
				image[index] = byte(index*31 + 17)
			}
			cart, err := Load(image)
			if err != nil {
				t.Fatalf("Load(%d bytes): %v", size, err)
			}
			if got, want := cart.Read(0), image[0]; got != want {
				t.Fatalf("Read(0) = %#02x, want %#02x", got, want)
			}
		})
	}
}

func TestLoadDoesNotGateOnHeaderContents(t *testing.T) {
	for _, header := range []struct {
		name  string
		value string
	}{
		{name: "absent"},
		{name: "valid-looking", value: "TMR SEGA"},
		{name: "mismatching", value: "not a header"},
	} {
		t.Run(header.name, func(t *testing.T) {
			image := make([]byte, 16*1024)
			copy(image[0x1FF0:], header.value)
			if _, err := Load(image); err != nil {
				t.Fatalf("Load() rejected header case %q: %v", header.name, err)
			}
		})
	}
}

func TestLoadRejectsUnsupportedSizesWithActionableError(t *testing.T) {
	for _, size := range []int{0, 8*1024 - 1, 64*1024 - 1, 96 * 1024, maximumROMSize + 1} {
		_, err := Load(make([]byte, size))
		if err == nil {
			t.Errorf("Load(%d bytes) succeeded, want unsupported-size error", size)
			continue
		}
		if !strings.Contains(err.Error(), strconv.Itoa(size)) || !strings.Contains(err.Error(), "supported sizes") {
			t.Errorf("Load(%d bytes) error = %q, want size and supported format", size, err)
		}
	}
}

func TestSmallImagesMirrorAcrossCartridgeWindow(t *testing.T) {
	for _, size := range []int{8 * 1024, 16 * 1024, 32 * 1024, 48 * 1024} {
		image := make([]byte, size)
		for index := range image {
			image[index] = byte(index*13 + size/1024)
		}
		cart, err := Load(image)
		if err != nil {
			t.Fatal(err)
		}
		for _, address := range []uint16{0, 0x03FF, 0x0400, 0x3FFF, 0x4000, 0x7FFF, 0x8000, 0xBFFF} {
			if got, want := cart.Read(address), image[int(address)%size]; got != want {
				t.Errorf("%d KiB Read(%#04x) = %#02x, want mirrored byte %#02x", size/1024, address, got, want)
			}
		}
		cart.Write(0xFFFD, 3)
		if got, want := cart.Read(0x0400), image[0x0400%size]; got != want {
			t.Errorf("%d KiB mapper write changed fixed mapping: got %#02x, want %#02x", size/1024, got, want)
		}
	}
}

func TestSegaMapperSelectsBanksAndPreservesFixedKilobyte(t *testing.T) {
	image := bankPattern(4)
	cart, err := Load(image)
	if err != nil {
		t.Fatal(err)
	}

	for _, check := range []struct {
		address uint16
		bank    byte
	}{
		{0x0000, 0}, {0x03FF, 0}, {0x0400, 0}, {0x3FFF, 0},
		{0x4000, 1}, {0x7FFF, 1}, {0x8000, 2}, {0xBFFF, 2},
	} {
		if got := cart.Read(check.address); got != check.bank {
			t.Errorf("Read(%#04x) = bank marker %d, want %d", check.address, got, check.bank)
		}
	}

	cart.Write(0xFFFD, 3)
	cart.Write(0xFFFE, 2)
	cart.Write(0xFFFF, 7)
	for _, check := range []struct {
		address uint16
		bank    byte
	}{
		{0x0000, 0}, {0x03FF, 0}, {0x0400, 3}, {0x3FFF, 3},
		{0x4000, 2}, {0x7FFF, 2}, {0x8000, 3}, {0xBFFF, 3},
	} {
		if got := cart.Read(check.address); got != check.bank {
			t.Errorf("after bank writes Read(%#04x) = bank marker %d, want %d", check.address, got, check.bank)
		}
	}

	cart.Write(0xFFFD, 4)
	if got := cart.Read(0x0400); got != 0 {
		t.Errorf("bank register did not wrap by address lines: got marker %d, want 0", got)
	}
	cart.Write(0xFFFC, 3)
	if got := cart.Read(0x0400); got != 0 {
		t.Errorf("unsupported $FFFC control changed mapping: got marker %d, want 0", got)
	}

	cart.Write(0x0400, 0xAA)
	if got := cart.Read(0x0400); got != 0 {
		t.Errorf("ROM write changed mapped byte: got %#02x, want 0", got)
	}

	cart.Reset()
	for _, check := range []struct {
		address uint16
		bank    byte
	}{{0x0400, 0}, {0x4000, 1}, {0x8000, 2}} {
		if got := cart.Read(check.address); got != check.bank {
			t.Errorf("after reset Read(%#04x) = bank marker %d, want %d", check.address, got, check.bank)
		}
	}
}

func bankPattern(bankCount int) []byte {
	image := make([]byte, bankCount*bankSize)
	for bank := 0; bank < bankCount; bank++ {
		start := bank * bankSize
		for index := start; index < start+bankSize; index++ {
			image[index] = byte(bank)
		}
	}
	return image
}
