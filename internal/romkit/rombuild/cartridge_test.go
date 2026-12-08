package rombuild

import (
	"strings"
	"testing"
)

func TestCartridgeRejectsInvalidHEX(t *testing.T) {
	const reset = ":01000000F30C\n"
	const eof = ":00000001FF\n"
	for name, source := range map[string]string{
		"missing reset":                eof,
		"missing EOF":                  reset,
		"bad checksum":                 ":01000000F30D\n" + eof,
		"reserved header":              reset + ":017FF0000090\n" + eof,
		"overlapping bytes":            reset + reset + eof,
		"data after EOF":               reset + eof + reset,
		"extended address outside ROM": reset + ":020000040001F9\n" + ":0100000000FF\n" + eof,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := cartridge(strings.NewReader(source)); err == nil {
				t.Fatal("invalid input accepted")
			}
		})
	}
}
