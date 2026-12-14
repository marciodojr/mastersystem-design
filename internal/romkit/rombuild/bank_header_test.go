package rombuild

import "testing"

func TestBankedHeaderBoundaries(t *testing.T) {
	image := make([]byte, 65536)
	image[0x8000], image[0xffff] = 0x55, 0xaa
	writeHeader(image)
	if image[0x8000] != 0x55 || image[0xffff] != 0xaa || image[0x7fff] != 0x4c {
		t.Fatal("header escaped fixed region")
	}
}
