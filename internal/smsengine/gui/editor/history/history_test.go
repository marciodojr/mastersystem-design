package history

import (
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func TestLogHasNoHistory(t *testing.T) {
	h := Session{State: &shell.State{Tab: shell.LogTab}, HasTextFocus: func() bool { return false }}
	if h.CanRestore(false) || h.CanRestore(true) {
		t.Fatal("Log history must be disabled")
	}
}
