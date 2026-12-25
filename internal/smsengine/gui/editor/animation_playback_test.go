package editor

import (
	"image"
	"reflect"
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func TestAnimationPlayback(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		t.Run(size.String(), func(t *testing.T) {
			w := animationWorkspace(t, size)
			e := &w.actors
			a := e.SelectedAnimation()
			a.Frames[0].Ticks, a.Frames[1].Ticks = 3, 9
			send, click := navigationInput(t, w)
			key := func(k string) { send(image.Point{}, interaction.Input{Keys: []string{k}}) }
			advance := func() { send(image.Point{}, interaction.Input{}) }
			seek := func(tick int) {
				l := w.actorLayout()
				click(image.Pt(l.Timeline.X(tick), l.Ruler.Min.Y))
			}
			check := func(tick uint32, playing bool) {
				t.Helper()
				i := a.IndexAt(tick)
				if e.PreviewTicks != tick || e.Playing != playing || e.Frame != i ||
					a.Frames[e.Frame].Sprite != a.FrameAt(tick) || !slices.Equal(e.Track.Selection.Items, []int{i}) {
					t.Fatalf("want tick %d playing %t frame %d, got %d %t %d selection %v", tick, playing, i, e.PreviewTicks, e.Playing, e.Frame, e.Track.Selection.Items)
				}
			}

			// Navigation clamps at the ends and starts playback on the selected pose.
			for _, k := range []string{"ArrowRight", "ArrowRight", "ArrowLeft", "ArrowLeft", "End"} {
				key(k)
				if e.Playing || (e.Frame == 0) != (k == "ArrowLeft") {
					t.Fatal("navigation", k, e.Frame)
				}
			}
			key("Space")
			check(3, true)

			// Exercise the wrap on the same update as ROMKit.
			key("Home")
			key("Space")
			for tick := range uint32(13) {
				if tick != 0 {
					advance()
				}
				check(tick%12, true)
				if e.Frame != a.IndexAt(tick) {
					t.Fatal("loop disagrees with ROMKit", tick)
				}
			}
			key("Home")
			check(0, false)

			// Pause before transition.
			seek(2)
			key("Space")
			key("Space")
			check(2, false)
			key("Space")
			advance()
			check(3, true)

			// Selecting all pauses. Play narrows the edit target immediately.
			send(image.Point{}, interaction.Input{Keys: []string{"A"}, Primary: true})
			if e.Playing || len(e.Track.Selection.Items) != 2 {
				t.Fatal("select all")
			}
			key("Space")
			check(3, true)
			key("Space")
			check(3, false)

			// A half tick survives a pause, but never a restart or seek.
			key("Home")
			clickAnimationControl(t, w, "speed")
			key("Space")
			advance()
			check(2, true)
			key("Home")
			clickAnimationControl(t, w, "speed")
			key("Space")
			advance()
			check(0, true)
			key("Home")
			key("Space")
			advance()
			check(0, true)
			key("Space")
			key("Space")
			advance()
			check(1, true)
			advance()
			seek(7)
			key("Space")
			advance()
			check(7, true)
			advance()
			check(8, true)
			key("Home")
			clickAnimationControl(t, w, "speed")

			// Pause and switch modes.
			key("Home")
			if e.Track.Speed != 0 {
				t.Fatal("speed cycle")
			}
			seek(6)
			key("Space")
			advance()
			click(ui.ToolButtonBounds(w.actorLayout().List, 0).Min)
			click(ui.ToolButtonBounds(w.actorLayout().List, 1).Min)
			check(7, false)
			key("Space")
			w.selectTab(shell.EntitiesTab)
			advance()
			w.selectTab(shell.SpritesTab)
			check(7, false)
			if w.canRestore(false) || w.hasProjectEdits() {
				t.Fatal("transport created an edit")
			}
			clickAnimationControl(t, w, "loop")
			if a.Loop {
				t.Fatal("loop still active")
			}

			// Completion restarts on Play. An explicit seek to the last tick resumes there.
			key("Home")
			key("Space")
			for tick := range uint32(12) {
				if tick != 0 {
					advance()
				}
				check(tick, true)
			}
			advance()
			check(11, false)
			if e.Frame != a.IndexAt(12) {
				t.Fatal("hold disagrees with ROMKit")
			}
			advance()
			check(11, false)
			key("Space")
			check(0, true)
			key("Home")
			seek(11)
			key("Space")
			check(11, true)
			key("Space")
			check(11, false)
		})
	}
}

func TestAnimationTimingRecovery(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		t.Run(size.String(), func(t *testing.T) {
			w := animationWorkspace(t, size)
			e := &w.actors
			send, click := navigationInput(t, w)
			key := func(k string) { send(image.Point{}, interaction.Input{Keys: []string{k}}) }
			control := func(action string) { t.Helper(); clickAnimationControl(t, w, action) }
			enter := func(value string) {
				e.InputField.SelectAll(e.Input)
				send(image.Point{}, interaction.Input{Text: []rune(value)})
				key("Enter")
			}
			check := func(first, second uint16, loop bool) {
				t.Helper()
				a := e.SelectedAnimation()
				if a == nil || a.ID != "coin-spin" || a.Loop != loop || len(a.Frames) != 2 ||
					a.Frames[0].Ticks != first || a.Frames[1].Ticks != second ||
					a.Frames[0].Sprite != "gold-coin" || a.Frames[1].Sprite != "coin-edge" {
					t.Fatalf("unexpected animation %+v", a)
				}
			}
			// The expanded animation list can put Duration below the inspector clip.
			click(w.actorLayout().Explorer.Header.Min)
			control("duration")
			for _, bad := range []string{"0", "abc", "65536", "65528"} {
				enter(bad)
				if e.Field != "frame duration" || e.Input != bad || !w.hasTextFocus() || w.hasProjectEdits() || w.canRestore(false) {
					t.Fatal("invalid hold", bad, e.Input)
				}
				check(8, 8, true)
			}
			key("Escape")
			if w.hasUnsavedChanges() {
				t.Fatal("cancel left a pending field")
			}
			control("duration")
			enter("65527")
			check(65527, 8, true)
			w.restore(false)
			send(image.Point{}, interaction.Input{Primary: true, Keys: []string{"A"}})
			control("duration")
			enter("32768")
			if e.Field == "" {
				t.Fatal("accepted 65536 total ticks")
			}
			key("Escape")
			if !w.canRestore(true) {
				t.Fatal("rejection lost redo")
			}
			key("Home")
			control("duration")
			enter("3")
			if w.canRestore(true) {
				t.Fatal("duration did not branch")
			}
			control("next")
			control("duration")
			enter("9")
			check(3, 9, true)

			// Opening Duration on the final tick of the first pose must edit that pose.
			l := w.actorLayout()
			click(image.Pt(l.Timeline.X(2), l.Ruler.Min.Y))
			key("Space")
			for i, c := range l.View.Controls {
				if c.Action == "duration" {
					click(l.ControlBounds(i).Min)
				}
			}
			if e.Playing || e.Frame != 0 || e.PreviewTicks != 2 || e.Input != "3" || e.Field != "frame duration" {
				t.Fatal("wrong duration target", e.Frame, e.Input)
			}
			enter("03")
			key("Space")
			key("Space")
			control("speed")
			control("loop")
			check(3, 9, false)
			w.restore(false)
			check(3, 9, true)
			w.restore(false)
			check(3, 8, true)
			w.restore(true)
			w.restore(true)
			check(3, 9, false)

			root := w.project.Root
			w.project.Root = w.project.Manifest
			if w.save() == nil || !w.hasProjectEdits() {
				t.Fatal("failed save lost timing")
			}
			w.project.Root = root
			if err := w.save(); err != nil {
				t.Fatal(err)
			}
			saved, err := w.project.ReadConfig()
			if err != nil || !reflect.DeepEqual(saved.ActorLibrary, &e.Library) || w.hasUnsavedChanges() {
				t.Fatal("saved library differs", err)
			}
			w.restore(false)
			check(3, 9, true)
			key("End")
			key("Space")
			key("Home")
			w.restore(true)
			if w.hasUnsavedChanges() {
				t.Fatal("transport changed save point")
			}
			control("loop")
			other := openGraphicsFixture(t, "gotiles").project.Root
			w.ConfirmFolder(other)
			if w.Dialog != shell.ReplaceDialog {
				t.Fatal("missing replacement guard")
			}
			key("Escape")
			if err := w.requestClose(); err != nil || w.Dialog != shell.CloseDialog {
				t.Fatal("missing close guard", err)
			}
			key("Escape")
			check(3, 9, true)
			if size.X == 848 {
				w.ConfirmFolder(other)
				key("Enter")
				if w.project.Root != other || w.hasUnsavedChanges() {
					t.Fatal("replacement did not discard")
				}
			} else {
				if err := w.requestClose(); err != nil {
					t.Fatal(err)
				}
				if err := w.dispatch(interaction.Input{Keys: []string{"Enter"}}); err != ebiten.Termination {
					t.Fatal("close did not discard", err)
				}
			}
			if err := w.open(root); err != nil {
				t.Fatal(err)
			}
			check(3, 9, false)
			if !reflect.DeepEqual(&e.Library, saved.ActorLibrary) || w.canRestore(false) || w.hasUnsavedChanges() || e.PreviewTicks != 0 || e.Playing || e.Track.Speed != 0 || e.Track.Finished {
				t.Fatal("reopen retained preview state or changed data")
			}
		})
	}
}

func TestAnimationSeekLongHold(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := animationWorkspace(t, size)
		e := &w.actors
		e.SelectedAnimation().Frames[1].Ticks = 200
		send, click := navigationInput(t, w)
		l := w.actorLayout()
		tick := l.Timeline.Track.Dx()/l.Timeline.Scale - 3
		at := image.Pt(l.Timeline.X(tick), l.Ruler.Min.Y)
		click(at)
		if e.Frame != 1 || e.Playing || int(e.PreviewTicks) != tick || w.actorLayout().Timeline.X(tick) != at.X {
			t.Errorf("%v: ruler moved on click, wanted tick %d got %d", size, tick, e.PreviewTicks)
		}
		send(at, interaction.Input{Keys: []string{"Equal"}})
		v := w.actorLayout().Timeline
		if x := v.X(int(e.PreviewTicks)); x < v.Track.Min.X || x >= v.Track.Max.X {
			t.Errorf("%v: zoom hid paused tick at %d", size, x)
		}
	}
}
