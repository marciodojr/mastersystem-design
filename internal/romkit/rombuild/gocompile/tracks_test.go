package gocompile

import (
	"strings"
	"testing"
)

func TestTrackInputValidation(t *testing.T) {
	for _, d := range [][]byte{{0}, {1, 3, 0x80, 0}, {1, 2, 0x80, 3, 0}, {1, 2, 0xe7, 0xf0, 0}, {1, 3, 0xa0, 2, 0x90, 0}} {
		if _, err := trackRecords(d); err == nil {
			t.Fatalf("accepted %x", d)
		}
	}
	path := sourceFile(t, "import \""+smsPath+"\"\nfunc main(){sms.StepAudio();sms.StepEffect()}")
	if _, err := Compile([]string{path}); err == nil || !strings.Contains(err.Error(), "cannot combine") {
		t.Fatalf("mixed playback: %v", err)
	}
}
