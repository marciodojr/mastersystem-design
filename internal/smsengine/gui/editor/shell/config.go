package shell

import (
	"image"
	"log/slog"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

type toolbarConfig struct {
	Orientation               ui.ToolbarOrientation
	Alignment                 string
	Spacing, Padding          int
	ButtonWidth, ButtonHeight int
	Items                     []ToolbarItem
}

type ToolbarItem struct {
	Reset                                  bool
	ID, Type, Label, Icon, Variant, Action string
	Width, MinWidth                        int
}

type navigationItem struct {
	ID, Label, Hint string
	Tab             Tab
	Tasks           []HelpTask
}

type HelpTask struct {
	Title, GIF, Icon, Topic string
	Steps                   [3]HelpStep
}

type HelpStep struct {
	Text  string
	Frame int
}

func (tab Tab) NavigationItem() *navigationItem {
	for i := range Navigation {
		if Navigation[i].Tab == tab {
			return &Navigation[i]
		}
	}
	panic("unregistered workspace tab")
}

type Action struct {
	Label, Hint, Icon, Action string
}

func ApplicationToolbar(width int) ui.Toolbar {
	return ui.Toolbar{Bounds: image.Rect(0, 0, width, ui.ApplicationToolbarHeight), Orientation: ui.ToolbarHorizontal}
}

func NavRect(width, index int) image.Rectangle {
	return ApplicationToolbar(width).Button(ui.PanelPadding + index*ui.ToolbarButtonStride)
}

func ActionRects(width int) []image.Rectangle {
	toolbar := ApplicationToolbar(width)
	bounds := make([]image.Rectangle, len(Actions))
	start := width - ui.PanelPadding - ui.ToolbarGroupWidth(len(bounds))
	for index := range bounds {
		bounds[index] = toolbar.Button(start + index*ui.ToolbarButtonStride)
	}
	return bounds
}

type emulatorControls struct {
	History [2]image.Rectangle
	items   []image.Rectangle
}

func EmulatorToolbarLayout(cfg toolbarConfig, toolbar ui.EditorToolbar) emulatorControls {
	var controls emulatorControls
	// Calculate along the toolbar axis, then return screen-space rectangles.
	vertical := toolbar.Orientation == ui.ToolbarVertical
	if vertical {
		toolbar.Bounds = transposeBounds(toolbar.Bounds)
		cfg.ButtonWidth, cfg.ButtonHeight = cfg.ButtonHeight, cfg.ButtonWidth
	}
	widths := make([]int, len(cfg.Items))
	spacers := 0
	// History leads the configured items and participates in the same alignment.
	total := len(controls.History)*cfg.ButtonWidth + (len(controls.History)+len(cfg.Items)-1)*cfg.Spacing
	for i, item := range cfg.Items {
		switch item.Type {
		case "button":
			widths[i] = cfg.ButtonWidth
		case "separator":
			widths[i] = item.Width
		case "spacer":
			widths[i] = item.MinWidth
			spacers++
		}
		total += widths[i]
	}
	available := toolbar.Bounds.Inset(cfg.Padding)
	free := max(0, available.Dx()-total)
	if spacers > 0 {
		share, extra := free/spacers, free%spacers
		for i := range cfg.Items {
			if cfg.Items[i].Type == "spacer" {
				widths[i] += share
				if extra > 0 {
					widths[i]++
					extra--
				}
			}
		}
	}
	occupied := total
	if spacers > 0 {
		occupied = available.Dx()
	}
	start := available.Min.X
	switch cfg.Alignment {
	case "center":
		start += (available.Dx() - occupied) / 2
	case "end":
		start += available.Dx() - occupied
	}
	position := start
	place := func(width, height int) image.Rectangle {
		y := toolbar.Bounds.Min.Y + (toolbar.Bounds.Dy()-height)/2
		r := image.Rect(position, y, position+width, y+height)
		position += width + cfg.Spacing
		if vertical {
			return transposeBounds(r)
		}
		return r
	}
	for i := range controls.History {
		controls.History[i] = place(cfg.ButtonWidth, cfg.ButtonHeight)
	}
	controls.items = make([]image.Rectangle, len(cfg.Items))
	for i, item := range cfg.Items {
		height := cfg.ButtonHeight
		switch item.Type {
		case "separator":
			height = min(20, toolbar.Bounds.Dy())
		case "spacer":
			height = toolbar.Bounds.Dy()
		}
		controls.items[i] = place(widths[i], height)
	}
	return controls
}

func transposeBounds(r image.Rectangle) image.Rectangle {
	return image.Rect(r.Min.Y, r.Min.X, r.Max.Y, r.Max.X)
}

func emulatorToolbarButtonCount(cfg toolbarConfig) int {
	count := 0
	for _, item := range cfg.Items {
		if item.Type == "button" {
			count++
		}
	}
	return count
}

const LogTrace = slog.LevelDebug - 4

type logFilterOption struct {
	ID, Label string
	Level     slog.Level
}
