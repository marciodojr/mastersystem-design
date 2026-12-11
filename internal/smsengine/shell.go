package smsengine

import (
	"image"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

type shellAction int

const (
	saveAction shellAction = iota
	buildAction
	buildPlayAction
	restartAction
	openAction
	playAction
	shellActionCount
)

var actionLabels = [shellActionCount]string{"Save", "Build", "Build & Play", "Restart", "Open folder", "Play"}

func applicationToolbar(width int) ui.Toolbar {
	return ui.Toolbar{Bounds: image.Rect(0, 0, width, ui.ApplicationToolbarHeight), Orientation: ui.ToolbarHorizontal}
}

func navRect(width, index int) image.Rectangle {
	return applicationToolbar(width).Button(ui.PanelPadding + index*ui.ToolbarButtonStride)
}

func actionRects(width int) [shellActionCount]image.Rectangle {
	var bounds [shellActionCount]image.Rectangle
	toolbar := applicationToolbar(width)
	right := [...]shellAction{saveAction, openAction}
	rightStart := width - ui.PanelPadding - ui.ToolbarGroupWidth(len(right))
	for i, action := range right {
		bounds[action] = toolbar.Button(rightStart + i*ui.ToolbarButtonStride)
	}
	return bounds
}

func (w *workspace) frame() ui.Frame {
	return ui.LayoutFrame(w.size, toolbarHeight, statusHeight)
}

func (w *workspace) contentBounds() image.Rectangle {
	return w.frame().Content
}

func (w *workspace) secondaryToolbar() ui.EditorToolbar {
	content := w.contentBounds()
	toolbar, _ := ui.LayoutEditorToolbar(content.Size())
	toolbar.Bounds = toolbar.Bounds.Add(content.Min)
	return toolbar
}

// workspaceColumns returns editor-local regions inside the shared outer margin.
func (w *workspace) workspaceColumns(leftWidth, rightWidth int) (ui.EditorToolbar, ui.Columns) {
	toolbar, body := ui.LayoutEditorToolbar(w.contentBounds().Size())
	return toolbar, ui.LayoutColumns(ui.WorkspaceBody(body), leftWidth, rightWidth, ui.WorkspacePanelGap)
}

// embeddedView is the host contract for fixed-size editors shared with
// the standalone Tiles and Sound commands.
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
	width, height := editor.Layout(0, 0)
	return ui.FitSurface(content, image.Pt(width, height))
}

func (w *workspace) hasTextFocus() bool {
	return (w.tab == entitiesTab && w.actors.graphicPicker.open) ||
		((w.tab == spritesTab || w.tab == entitiesTab) && w.actors.field != "") ||
		(w.tab == soundTab && w.sound != nil && w.sound.HasTextFocus()) ||
		(w.tab == tilesTab && w.tiles != nil && w.tiles.HasTextFocus())
}

func (w *workspace) drawShell(screen *ebiten.Image) {
	frame := w.frame()
	ui.FillRect(screen, frame.Top, theme.Panel)
	for i, label := range navLabels {
		w.toolbarButton(screen, navRect(w.size.X, i), label, w.tab == navTabs[i])
	}
	for i, bounds := range actionRects(w.size.X) {
		if bounds.Empty() {
			continue
		}
		action := shellAction(i)
		highlighted := action == buildPlayAction || action == openAction && w.dialog == folderDialog || action == playAction && w.tab == playTab
		w.toolbarButton(screen, bounds, actionLabels[action], highlighted)
	}

	theme.DrawStatusBar(screen, w.face.Source, frame.Bottom, w.statusBar())
	w.buildStatusDrawn = w.queuedBuild != saveAction
}

func (w *workspace) statusBar() ui.StatusBar {
	_, message, _ := strings.Cut(w.latest.text, "] ")
	status := ui.StatusBar{
		Context: w.name, Message: message, Kind: w.latest.kind,
		Unsaved: w.hasUnsavedChanges(), ROMLoaded: w.play != nil,
	}
	if w.queuedBuild != saveAction {
		status.Kind, status.Message = ui.StatusProgress, "Compiling ROM"
	}
	return status
}

func (w *workspace) click(point image.Point) bool {
	for i := range navLabels {
		if point.In(navRect(w.size.X, i)) {
			w.selectTab(navTabs[i])
			return true
		}
	}
	buttons := actionRects(w.size.X)
	switch {
	case point.In(buttons[saveAction]):
		w.reportSave()
	case point.In(buttons[openAction]):
		w.folder, w.folderError = w.project.root, ""
		w.showDialog(folderDialog)
	case w.tab == playTab && point.In(w.secondaryToolbar().Bounds):
		w.clickEmulatorToolbar(point)
	default:
		return !point.In(w.contentBounds())
	}
	return true
}
