// Package command resolves application operations without depending on a desktop toolkit.
package command

import (
	"errors"
	"fmt"
)

var ErrDisabled = errors.New("command disabled")

// Definition binds an operation to its owner. C supplies per-invocation data.
type Definition[C any] struct {
	ID      string
	Enabled func() bool
	Run     func(C) error
}

type Registry[C any] struct {
	entries map[string]Definition[C]
}

// New rejects invalid registrations before exposing any of the commands.
func New[C any](definitions ...Definition[C]) (Registry[C], error) {
	entries := make(map[string]Definition[C], len(definitions))
	for _, d := range definitions {
		if d.ID == "" || d.Run == nil {
			return Registry[C]{}, fmt.Errorf("invalid command %q", d.ID)
		}
		if _, ok := entries[d.ID]; ok {
			return Registry[C]{}, fmt.Errorf("duplicate command %q", d.ID)
		}
		entries[d.ID] = d
	}
	return Registry[C]{entries}, nil
}

// Has checks registration independently of the current editor focus.
func (r Registry[C]) Has(id string) bool { _, ok := r.entries[id]; return ok }

func (r Registry[C]) Enabled(id string) bool {
	d, ok := r.entries[id]
	return ok && (d.Enabled == nil || d.Enabled())
}

func (r Registry[C]) Execute(id string, ctx C) error {
	d, ok := r.entries[id]
	if !ok {
		return fmt.Errorf("unknown command %q", id)
	}
	if !r.Enabled(id) {
		return fmt.Errorf("%w: %s", ErrDisabled, id)
	}
	return d.Run(ctx)
}
