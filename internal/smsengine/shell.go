package smsengine

import (
	"image"
	"log/slog"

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
	center := [...]shellAction{buildAction, playAction, buildPlayAction}
	right := [...]shellAction{saveAction, restartAction, openAction}
	centerWidth := ui.ToolbarGroupWidth(len(center))
	navEnd := ui.PanelPadding + ui.ToolbarGroupWidth(len(navLabels))
	rightStart := width - ui.PanelPadding - ui.ToolbarGroupWidth(len(right))
	x := min(max(width/2-centerWidth/2, navEnd+ui.ToolbarButtonGap), rightStart-centerWidth-ui.ToolbarButtonGap)
	for i, action := range center {
		bounds[action] = toolbar.Button(x + i*ui.ToolbarButtonStride)
	}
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
	return (w.tab == logTab && w.entering) ||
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
		action := shellAction(i)
		highlighted := action == buildPlayAction || action == openAction && w.entering || action == playAction && w.tab == playTab
		w.toolbarButton(screen, bounds, actionLabels[action], highlighted)
	}

	statusY := frame.Bottom.Min.Y
	ui.FillRect(screen, frame.Bottom, theme.Panel)
	w.label(screen, w.short(w.name, 220), 12, statusY+5, theme.Text)
	w.label(screen, w.short(w.latest.text, w.size.X-256), 244, statusY+5, workspaceLevelColor(w.latest.level))
}

func (w *workspace) click(point image.Point) bool {
	for i := range navLabels {
		if point.In(navRect(w.size.X, i)) {
			w.selectTab(navTabs[i])
			return true
		}
	}
	buttons := actionRects(w.size.X)
	_, folderSubmit := w.folderRects()
	switch {
	case point.In(buttons[saveAction]):
		w.reportSave()
	case point.In(buttons[buildAction]):
		_ = w.build(false)
	case point.In(buttons[buildPlayAction]):
		_ = w.build(true)
	case point.In(buttons[restartAction]):
		if err := w.restart(); err != nil {
			w.event(slog.LevelError, "EMU", "Restart failed", slog.String("error", err.Error()))
		}
	case point.In(buttons[playAction]):
		_ = w.playBuiltROM(false)
	case point.In(buttons[openAction]):
		w.selectTab(logTab)
		w.folder = w.project.root
		w.entering = true
	case w.tab == logTab && w.entering && point.In(folderSubmit):
		w.submitFolder()
	default:
		return !point.In(w.contentBounds())
	}
	return true
}
