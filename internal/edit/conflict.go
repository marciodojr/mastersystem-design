package edit

import "errors"

// ErrHistoryConflict prevents a restore that would overwrite another editor's changes.
var ErrHistoryConflict = errors.New("Undo or Redo would affect changes in another editor")
