package sound

import (
	"bytes"
	"io"
	"path/filepath"
	"testing"
)

func TestSavedLoopPreviewRepeatsWithoutChangingExport(t *testing.T) {
	effect := NewLibrary().Effects[0]
	effect.Loop = true
	library := Library{Version: 2, Effects: []Effect{effect}}
	path := filepath.Join(t.TempDir(), "loop.json")
	if err := library.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadLibrary(path)
	if err != nil {
		t.Fatal(err)
	}
	loop := loaded.Effects[0]
	if !loop.Loop {
		t.Fatal("loop setting was lost on reopen")
	}
	oneShot, err := effect.Project().Preview()
	if err != nil {
		t.Fatal(err)
	}
	cycle, err := io.ReadAll(oneShot)
	if err != nil || len(cycle) == 0 {
		t.Fatalf("could not render reference cycle: %v", err)
	}
	stream, err := loop.Preview()
	if err != nil {
		t.Fatal(err)
	}
	// An odd length also checks partial PCM samples across reads.
	pcm := make([]byte, 2*len(cycle)+7)
	if _, err := io.ReadFull(stream, pcm); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(pcm, bytes.Repeat(cycle, 3)[:len(pcm)]) {
		t.Fatal("the rendered loop does not repeat at the expected boundary")
	}
	original, err := effect.Project().Encode()
	if err != nil {
		t.Fatal(err)
	}
	exported, err := loop.Project().Encode()
	if err != nil || !bytes.Equal(original, exported) || exported[len(exported)-1] != 0 {
		t.Fatal("loop metadata changed the one-shot PSG stream")
	}
}
