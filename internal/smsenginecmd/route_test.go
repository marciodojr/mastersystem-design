package smsenginecmd

import "testing"

func TestIsGUICommand(t *testing.T) {
	for _, test := range []struct {
		command string
		want    bool
	}{
		{"open", true},
		{"workspace", false},
		{"gallery", false},
		{"play", true},
		{"tiles", false},
		{"sound", false},
		{"build", false},
		{"asset-declarations", false},
		{"assets", false},
		{"unknown", false},
	} {
		if got := IsGUICommand(test.command); got != test.want {
			t.Errorf("IsGUICommand(%q) = %t, want %t", test.command, got, test.want)
		}
	}
}

func TestIsCLICommand(t *testing.T) {
	for _, test := range []struct {
		command string
		want    bool
	}{
		{"build", true},
		{"asset-declarations", true},
		{"assets", true},
		{"open", false},
		{"workspace", false},
		{"gallery", false},
		{"play", false},
		{"unknown", false},
	} {
		if got := IsCLICommand(test.command); got != test.want {
			t.Errorf("IsCLICommand(%q) = %t, want %t", test.command, got, test.want)
		}
	}
}
