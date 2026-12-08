package rombuild

import "testing"

func TestCartridgeRejectsInvalidPayloadSize(t *testing.T) {
	for _, size := range []int{0, headerOffset + 1} {
		if _, err := cartridge(make([]byte, size)); err == nil {
			t.Fatalf("accepted payload of size %d", size)
		}
	}
}
