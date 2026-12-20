package tiles

import (
	"image"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/history"
)

func TestStrokeNotifiesLocalCardsOnlyOnCommit(t *testing.T) {
	project := tile.NewProject()
	if err := project.CreateSet("Other"); err != nil {
		t.Fatal(err)
	}
	v, err := NewEmbedded(project, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	p := &v.setLibrary
	p.publish = true
	v.refreshLocalTileSet()
	p.name = "Draft"
	original := &p.comparison.set.Patterns[0]
	other := v.project.PreviewSet(2).Tiles[0]
	var calls int
	v.OnTilesChanged(func(c projectassets.TileChange) {
		calls++
		if c.Revision != v.EditRevision() || !c.Changed(0) || c.Changed(1) {
			t.Errorf("wrong revision or pattern: %+v", c)
		}
		if p.comparison.set.Patterns[0][3] != 1 {
			t.Error("subscriber missed end of drag")
		}
		// Public reads during delivery cannot leak a writable handle.
		snapshot := v.Snapshot()
		snapshot.Tiles[0][0] = 8
		v.RestoreHistory(history.TileState{Project: snapshot})
		v.dispatch("clear", v.layout())
		v.MarkSaved()
	})
	for _, commit := range []bool{false, true} {
		v.startStroke(image.Point{}, false)
		v.gesture.Route(true, true, image.Pt(3, 0), true)
		if calls != 0 || original[0] != 0 {
			t.Fatal("published an unfinished edit")
		}
		if commit {
			v.CommitGesture()
		} else {
			v.CancelGesture()
		}
	}
	if calls != 1 || !v.dirty || v.EditRevision() != 1 || v.project.Tiles[0][0] != 1 || p.name != "Draft" || &p.comparison.set.Patterns[0] == original || v.project.PreviewSet(2).Tiles[0] != other {
		t.Fatal("nested edit, extra refresh or discarded draft")
	}
	v.startStroke(image.Point{}, false)
	v.CommitGesture()
	if err := v.removeTiles([]int{0, 1}); err == nil || calls != 1 {
		t.Fatal("no-op or rejected removal notified observers")
	}
	v.Dispose()
	v.RestoreHistory(history.TileState{Project: project})
	if calls != 1 {
		t.Fatal("disposed editor delivered a change")
	}
}

func TestLibraryChangeKeepsPublicationIndependent(t *testing.T) {
	v := &View{commandView(t)}
	defer v.Dispose()
	if err := v.tileSets.PublishTileSet("Original", v.project.CopySet(1)); err != nil {
		t.Fatal(err)
	}
	v.selectMode(tileModeLibrary)
	p := &v.setLibrary
	v.selectLibraryTileSet(p.entries[0])
	original := &p.preview.Tiles[0]
	state := v.CaptureHistory()
	state.Project.Tiles[0][0] = 2
	v.RestoreHistory(state)
	if &p.preview.Tiles[0] != original || original[0] != 0 {
		t.Fatal("local edit replaced the published preview")
	}
	p.publish = true
	v.refreshLocalTileSet()
	p.review = true
	state.Project.Palette[1] ^= 1
	v.RestoreHistory(state)
	if p.review || p.comparison.set.Palette != state.Project.Palette {
		t.Fatal("palette change kept stale publication review")
	}
	if err := state.Project.CreateSet("Extra"); err != nil {
		t.Fatal(err)
	}
	v.RestoreHistory(state)
	if src := v.sheetSource(&p.publishBrowser); src.count != 2 || src.active != 0 {
		t.Fatal("local cards missed a catalog change")
	}
}
