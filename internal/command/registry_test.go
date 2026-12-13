package command

import (
	"errors"
	"testing"
)

func TestRegistrationAndExecution(t *testing.T) {
	enabled := false
	calls := 0
	failure := errors.New("operation failed")
	d := Definition[int]{ID: "test.run", Enabled: func() bool { return enabled }, Run: func(n int) error { calls += n; return failure }}
	for _, bad := range []Definition[int]{d, {ID: "missing.run"}, {Run: d.Run}} {
		if r, err := New(d, bad); err == nil || len(r.entries) != 0 {
			t.Fatal("accepted invalid or partial registration")
		}
	}
	r, err := New(d)
	if err != nil {
		t.Fatal(err)
	}
	if r.Enabled(d.ID) || !errors.Is(r.Execute(d.ID, 1), ErrDisabled) {
		t.Fatal("disabled command accepted")
	}
	if r.Enabled("missing") || r.Execute("missing", 1) == nil || calls != 0 {
		t.Fatal("rejected commands must not run")
	}
	enabled = true
	if !r.Enabled(d.ID) || !errors.Is(r.Execute(d.ID, 2), failure) || calls != 2 {
		t.Fatal("execution did not use current state, context and result")
	}
}
