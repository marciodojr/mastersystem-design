package shell

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

type BuildRequest uint8

const (
	NoBuild BuildRequest = iota
	BuildROM
	BuildAndPlayROM
)

func (w *State) Frame() ui.Frame {
	return ui.LayoutFrame(w.Size, ToolbarHeight, StatusHeight)
}

func (w *State) ContentBounds() image.Rectangle {
	return w.Frame().Content
}

func (w *State) SecondaryToolbar() ui.EditorToolbar {
	content := w.ContentBounds()
	toolbar, _ := ui.LayoutWorkspaceToolbar(content.Size())
	if w.Tab == PlayTab && EmulatorToolbar.Orientation == ui.ToolbarVertical {
		toolbar.Orientation = ui.ToolbarVertical
		toolbar.Bounds = image.Rect(0, 0, toolbar.Bounds.Dy(), content.Dy())
	}
	toolbar.Bounds = toolbar.Bounds.Add(content.Min)
	return toolbar
}

// workspaceColumns returns editor-local regions inside the shared outer margin.
func (w *State) Columns(leftWidth, rightWidth int) (ui.EditorToolbar, ui.Columns) {
	return w.workspaceColumnsWithGap(leftWidth, rightWidth, ui.WorkspacePanelGap)
}

func (w *State) workspaceColumnsWithGap(leftWidth, rightWidth, gap int) (ui.EditorToolbar, ui.Columns) {
	toolbar, body := ui.LayoutWorkspaceToolbar(w.ContentBounds().Size())
	content := ui.WorkspaceBody(body)
	return toolbar, ui.LayoutColumns(content, leftWidth, rightWidth, gap)
}

func (w *State) DrawShell(screen *ebiten.Image, status ui.StatusBar, saveHint string) {
	frame := w.Frame()
	ui.FillRect(screen, frame.Top, theme.Panel)
	for i, item := range Navigation {
		r := NavRect(w.Size.X, i)
		w.toolbarButton(screen, r, item.Label, w.Tab == item.Tab)
		ui.Hint(screen, r, item.Hint)
	}
	for i, bounds := range ActionRects(w.Size.X) {
		item := Actions[i]
		highlighted := item.Action == "project.open_folder" && w.Dialog == FolderDialog
		state := ui.SelectionState(highlighted, w.DrawCursor(screen).In(bounds))
		if item.Action == "project.save" && !status.Unsaved {
			state = ui.ButtonDisabled
		}
		theme.DrawActionButtonWithIcon(screen, w.Face.Source, bounds, item.Label, item.Icon, state)
		if ui.Hovered(screen, bounds) {
			hint := item.Hint
			if hint == "" {
				hint = "Run " + item.Label
			}
			if item.Action == "project.save" && saveHint != "" {
				ui.Hint(screen, bounds, saveHint)
			} else {
				ui.Hint(screen, bounds, interaction.Shortcut(item.Action).Hint(hint))
			}
		}
	}

	frame.Bottom.Max.X -= w.StatusInset
	theme.DrawStatusBar(screen, w.Face.Source, frame.Bottom, status)
	w.BuildStatusDrawn = w.QueuedBuild != NoBuild
}

func (w *State) Click(point image.Point, selectTab func(Tab), runAction func(Action), emulatorClick func(image.Point)) bool {
	for i := range Navigation {
		if point.In(NavRect(w.Size.X, i)) {
			selectTab(Navigation[i].Tab)
			return true
		}
	}
	buttons := ActionRects(w.Size.X)
	switch {
	case w.Tab == PlayTab && point.In(w.SecondaryToolbar().Bounds):
		emulatorClick(point)
	default:
		for index, bounds := range buttons {
			if !point.In(bounds) {
				continue
			}
			runAction(Actions[index])
			return true
		}
		return !point.In(w.ContentBounds())
	}
	return true
}
