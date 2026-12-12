package soundeditor

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// The integrated workspace owns history including effect bindings. The direct
// editor uses the same snapshots and groups pointer changes until release.
type localHistory struct {
	undo, redo []HistoryState
	pending    *HistoryState
	revision   uint64
}

func (game windowGame) beginLocalEdit() {
	if !game.confirmDialog.Open && !game.HasTextFocus() && (ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)) {
		if inpututil.IsKeyJustPressed(ebiten.KeyZ) {
			game.restoreLocal(ebiten.IsKeyPressed(ebiten.KeyShift))
			return
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyY) {
			game.restoreLocal(true)
			return
		}
	}
	if game.local.pending == nil && (inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) || inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) || game.HasTextFocus() && inpututil.IsKeyJustPressed(ebiten.KeyS)) {
		state := game.CaptureHistory()
		game.local.pending = &state
		game.local.revision = game.editRevision
	}
}

func (game windowGame) finishLocalEdit() {
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		return
	}
	game.local.finish(game.editRevision)
}

func (h *localHistory) finish(revision uint64) {
	if h.pending != nil && h.revision != revision {
		if len(h.undo) >= 64 {
			h.undo = h.undo[1:]
		}
		h.undo = append(h.undo, *h.pending)
		h.redo = nil
	}
	h.pending = nil
}

func (e *editor) restoreLocal(redo bool) {
	h := &e.local
	h.finish(e.editRevision)
	from, to := &h.undo, &h.redo
	if redo {
		from, to = to, from
	}
	if len(*from) == 0 {
		return
	}
	v := View{e}
	*to = append(*to, v.CaptureHistory())
	last := len(*from) - 1
	v.RestoreHistory((*from)[last])
	*from = (*from)[:last]
}
