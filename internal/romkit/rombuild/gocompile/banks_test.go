package gocompile

import (
	"bytes"
	"strings"
	"testing"
)

func TestBankPlacement(t *testing.T) {
	b := newBankLayout(2)
	for _, tc := range []struct {
		size  int
		entry []byte
	}{
		{bankSize - 1, []byte{2, 0, 0, 255, 63}},
		{bankSize, []byte{3, 0, 0, 0, 64}},
		{1, []byte{2, 255, 63, 1, 0}},
	} {
		got, err := b.place("Art", bytes.Repeat([]byte{42}, tc.size))
		if err != nil || !bytes.Equal(got, tc.entry) {
			t.Fatalf("placement %v, %v", got, err)
		}
	}
	if !bytes.Equal(b.data, bytes.Repeat([]byte{42}, 2*bankSize)) {
		t.Fatal("wrong bank boundaries")
	}
	if _, err := b.place("Extra", []byte{1}); err == nil || !strings.Contains(err.Error(), "Extra") {
		t.Fatalf("overflow: %v", err)
	}
}

func TestBankedFixedCapacityIncludesDirectory(t *testing.T) {
	paths := []string{sourceFile(t, "func main() {}")}
	art := Asset{Name: "Art", Kind: "tiles", Data: make([]byte, 32)}
	_, _, base, err := CompileBanked64(paths, art)
	if err != nil {
		t.Fatal(err)
	}
	resident := Asset{Name: "Resident", Kind: "psg", Data: make([]byte, base.RemainingBytes())}
	fixed, _, usage, err := CompileBanked64(paths, art, resident)
	if err != nil || len(fixed) != romLimit || usage.RemainingBytes() != 0 {
		t.Fatalf("exact fit: %v %v", usage, err)
	}
	resident.Data = append(resident.Data, 0)
	if _, _, _, err := CompileBanked64(paths, art, resident); err == nil || !strings.Contains(err.Error(), "fixed ROM exceeds capacity by 1 byte") {
		t.Fatalf("one over: %v", err)
	}
}
