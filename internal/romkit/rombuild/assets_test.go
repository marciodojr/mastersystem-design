package rombuild

import "testing"

func TestValidateAssets(t *testing.T) {
	for _, test := range []struct {
		name  string
		kind  string
		data  []byte
		valid bool
	}{
		{"one tile", "tiles", make([]byte, 32), true},
		{"partial tile", "tiles", make([]byte, 31), false},
		{"one palette", "palette", make([]byte, 16), true},
		{"oversized color", "palette", append(make([]byte, 15), 0x40), false},
		{"silent followup", "psg", []byte{1, 2, 0x80, 0x03, 20, 0, 0}, true},
		{"truncated writes", "psg", []byte{1, 3, 0x80}, false},
		{"missing terminator", "psg", []byte{1, 0}, false},
		{"trailing bytes", "psg", []byte{0, 0}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := validateAsset(test.kind, test.data); (err == nil) != test.valid {
				t.Fatalf("validateAsset returned %v, want valid = %t", err, test.valid)
			}
		})
	}
}
