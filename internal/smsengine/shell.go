package smsengine

import (
	"image"
	"log/slog"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

type buildRequest uint8

const (
	noBuild buildRequest = iota
	buildROM
	buildAndPlayROM
)

func (w *workspace) frame() ui.Frame {
	return ui.LayoutFrame(w.size, toolbarHeight, statusHeight)
}

func (w *workspace) contentBounds() image.Rectangle {
	return w.frame().Content
}

func (w *workspace) secondaryToolbar() ui.EditorToolbar {
	content := w.contentBounds()
	toolbar, _ := ui.LayoutWorkspaceToolbar(content.Size())
	if w.tab == playTab && emulatorToolbar.Orientation == ui.ToolbarVertical {
		toolbar.Orientation = ui.ToolbarVertical
		toolbar.Bounds = image.Rect(0, 0, toolbar.Bounds.Dy(), content.Dy())
	}
	toolbar.Bounds = toolbar.Bounds.Add(content.Min)
	return toolbar
}

// workspaceColumns returns editor-local regions inside the shared outer margin.
func (w *workspace) workspaceColumns(leftWidth, rightWidth int) (ui.EditorToolbar, ui.Columns) {
	return w.workspaceColumnsWithGap(leftWidth, rightWidth, ui.WorkspacePanelGap)
}

func (w *workspace) workspaceColumnsWithGap(leftWidth, rightWidth, gap int) (ui.EditorToolbar, ui.Columns) {
	toolbar, body := ui.LayoutWorkspaceToolbar(w.contentBounds().Size())
	content := ui.WorkspaceBody(body)
	return toolbar, ui.LayoutColumns(content, leftWidth, rightWidth, gap)
}

// embeddedView lets the workspace fit editor content below a native-size toolbar.
type embeddedView interface {
	Layout(width, height int) (int, int)
	DrawAtScale(*ebiten.Image, float64)
	DrawToolbar(*ebiten.Image, ui.EditorToolbar, image.Point)
	ClickToolbar(image.Point, ui.EditorToolbar)
	UpdateAt(x, y int) error
}

func (w *workspace) embeddedEditor() embeddedView {
	switch w.tab {
	case soundTab:
		if w.sound != nil {
			return w.sound
		}
	}
	return nil
}

func fitEditor(content image.Rectangle, editor embeddedView) ui.Surface {
	width, height := editor.Layout(content.Dx(), content.Dy())
	return ui.FitSurface(content, image.Pt(width, height))
}

func (w *workspace) hasTextFocus() bool {
	return w.palettes.search.Focused() || w.palettes.field.Focused() || (w.tab == mapTab && (w.room.searchField.Focused() || w.room.entities.field.Focused() || w.room.position.focused())) ||
		(w.tab == entitiesTab && w.actors.graphicPicker.open) ||
		((w.tab == spritesTab || w.tab == entitiesTab) && w.actors.field != "") ||
		(w.tab == soundTab && w.sound != nil && w.sound.HasTextFocus()) ||
		(w.tab == tilesTab && w.tiles != nil && w.tiles.HasTextFocus())
}

func (w *workspace) drawShell(screen *ebiten.Image) {
	frame := w.frame()
	ui.FillRect(screen, frame.Top, theme.Panel)
	for i, item := range generatedNavigation {
		w.toolbarButton(screen, navRect(w.size.X, i), item.Label, w.tab == item.Tab)
	}
	for i, bounds := range actionRects(w.size.X) {
		item := generatedActions[i]
		highlighted := item.Action == "project.open_folder" && w.dialog == folderDialog
		w.toolbarButtonWithIcon(screen, bounds, item.Label, item.Icon, highlighted)
	}

	theme.DrawStatusBar(screen, w.face.Source, frame.Bottom, w.statusBar())
	w.buildStatusDrawn = w.queuedBuild != noBuild
}

func (w *workspace) statusBar() ui.StatusBar {
	_, message, _ := strings.Cut(w.latest.text, "] ")
	status := ui.StatusBar{
		Context: w.name, Message: message, Kind: w.latest.kind,
		Unsaved: w.hasUnsavedChanges(), ROMLoaded: w.play != nil,
	}
	if w.queuedBuild != noBuild {
		status.Kind, status.Message = ui.StatusProgress, "Compiling ROM"
	}
	return status
}

func (w *workspace) click(point image.Point) bool {
	for i := range generatedNavigation {
		if point.In(navRect(w.size.X, i)) {
			w.selectTab(generatedNavigation[i].Tab)
			return true
		}
	}
	buttons := actionRects(w.size.X)
	switch {
	case w.tab == playTab && point.In(w.secondaryToolbar().Bounds):
		w.clickEmulatorToolbar(point)
	default:
		for index, bounds := range buttons {
			if !point.In(bounds) {
				continue
			}
			w.runShellAction(generatedActions[index])
			return true
		}
		return !point.In(w.contentBounds())
	}
	return true
}

func (w *workspace) runShellAction(item applicationAction) {
	switch item.Action {
	case "project.save":
		w.reportSave()
	case "project.open_folder":
		w.folder, w.folderError = w.project.root, ""
		w.showDialog(folderDialog)
	case "emulator.restart":
		if err := w.restart(); err != nil {
			w.event(slog.LevelError, "EMU", "Restart failed", slog.String("error", err.Error()))
		}
	}
}
