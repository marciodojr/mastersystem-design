package sound

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/command"
	"github.com/marciodojr/mastersystem-design/internal/edit"
)

type soundPanel struct {
	update func(image.Point, soundLayout)
	draw   func(*ebiten.Image, soundLayout)
}
type panelFactory = edit.PanelFactory[string, *editor, soundPanel]
type soundModule struct {
	panels   map[string]soundPanel
	commands command.Registry[struct{}]
}

func newView(e *editor) (*View, error) {
	if err := e.assemble(); err != nil {
		return nil, err
	}
	return &View{e}, nil
}

func (e *editor) assemble() error {
	factories := []panelFactory{
		{ID: "editor", Create: func(e *editor) soundPanel { return soundPanel{e.updateEditor, e.drawEditor} }},
		{ID: "generator", Create: func(e *editor) soundPanel { return soundPanel{e.updateGeneration, e.drawGeneration} }},
		{ID: "library", Create: func(e *editor) soundPanel { return soundPanel{e.updateSoundLibrary, e.drawSoundLibrary} }},
	}
	var required []string
	for _, m := range soundModes {
		required = append(required, m.action)
	}
	if err := edit.ValidatePanels(factories, required); err != nil {
		return err
	}
	commands, err := command.New(e.definitions()...)
	if err != nil {
		return err
	}
	for _, group := range []struct {
		prefix   string
		controls soundControls
	}{
		{"mode", soundModes}, {"tool", editorTools}, {"tool", generatorTools},
		{"step", stepControls}, {"effect", effectControls}, {"candidate", candidateControls}, {"tab", libraryTabs}, {"library", libraryActions},
	} {
		for _, c := range group.controls {
			id := commandID(group.prefix, c.action)
			if !commands.Has(id) {
				return fmt.Errorf("unregistered Sound action %q", id)
			}
		}
	}
	panels := make(map[string]soundPanel, len(factories))
	for _, f := range factories {
		panels[f.ID] = f.Create(e)
	}
	e.module = soundModule{panels, commands}
	return nil
}

func commandID(group, action string) string { return "sound." + group + "." + action }

func (e *editor) enabled(group, action string) bool {
	if e.module.panels == nil {
		if err := e.assemble(); err != nil {
			e.report(err.Error(), true)
			return false
		}
	}
	return e.module.commands.Enabled(commandID(group, action))
}

func (e *editor) execute(group, action string) {
	if !e.enabled(group, action) {
		return
	}
	if err := e.module.commands.Execute(commandID(group, action), struct{}{}); err != nil {
		e.report(err.Error(), true)
	}
}

func (e *editor) definitions() []command.Definition[struct{}] {
	var defs []command.Definition[struct{}]
	bind := func(group, action string, available func() bool, run func()) {
		defs = append(defs, command.Definition[struct{}]{
			ID:      commandID(group, action),
			Enabled: func() bool { return !e.confirmDialog.Open && !e.gesture.Active() && (available == nil || available()) },
			Run:     func(struct{}) error { run(); return nil },
		})
	}
	editing := func() bool { return e.mode() == "editor" }
	generating := func() bool { return e.mode() == "generator" }
	browsing := func() bool { return e.mode() == "library" }
	hasCue := func() bool { return !browsing() || e.generation.curation.pick != nil }
	for _, mode := range []string{"editor", "generator", "library"} {
		bind("mode", mode, nil, func() { e.switchMode(mode) })
	}
	for _, action := range []string{"zoom_out", "zoom_in", "fit"} {
		bind("tool", action, hasCue, func() { e.zoomTimeline(action) })
	}
	for _, action := range []string{"restart", "step", "from", "channel"} {
		bind("tool", action, editing, func() { e.audition(action) })
	}
	bind("tool", "preview", hasCue, func() {
		if e.generation.open {
			e.preview(e.currentCue())
		} else {
			e.togglePreview()
		}
	})
	bind("tool", "loop", func() bool { return editing() && !e.pianoRoll }, func() { e.effect().Loop = !e.effect().Loop; e.changed() })
	bind("tool", "back", func() bool { return e.generation.open }, e.closeGeneration)
	step := func(action string, available func() bool, run func()) {
		bind("step", action, func() bool { return editing() && !e.pianoRoll && (available == nil || available()) }, func() { run(); e.selectStep(e.selected) })
	}
	step("add", nil, func() { e.insertStep(false) })
	step("duplicate", nil, func() { e.insertStep(true) })
	step("remove", func() bool { return len(e.effect().Steps) > 1 }, e.removeStep)
	step("up", func() bool { return e.selected > 0 }, func() { e.moveStep(e.selected - 1) })
	step("down", func() bool { return e.selected+1 < len(e.effect().Steps) }, func() { e.moveStep(e.selected + 1) })
	bind("effect", "add", func() bool { return editing() && !e.pianoRoll }, e.addEffect)
	bind("effect", "remove", func() bool { return editing() && !e.pianoRoll && len(e.project.Effects) > 1 }, e.removeEffect)
	bind("effect", "left", func() bool { return editing() && !e.pianoRoll && e.selectedEffect > 0 }, func() { e.moveEffect(e.selectedEffect - 1) })
	bind("effect", "right", func() bool { return editing() && !e.pianoRoll && e.selectedEffect+1 < len(e.project.Effects) }, func() { e.moveEffect(e.selectedEffect + 1) })
	bind("candidate", "batch", generating, func() { g := &e.generation; e.generateStyle(g.role, g.style, g.seed+1) })
	bind("candidate", "save_batch", generating, e.saveBatch)
	bind("candidate", "insert", generating, e.insertGeneratedEffect)
	bind("tab", "browse", browsing, e.loadSounds)
	bind("tab", "publish", browsing, e.startPublishing)
	for _, action := range []string{"preview", "import", "publish"} {
		bind("library", action, func() bool {
			return browsing() && hasCue() && (action == "preview" || (action == "publish") == e.generation.curation.publish)
		}, func() { e.libraryAction(action) })
	}
	return defs
}
