package main

import (
	"fmt"
	"go/format"
	"strings"
)

type sessionViews struct {
	Version  int
	ID       string
	Emulator struct {
		Toolbar, Content string
		Padding          int
		EmptyMessage     string `yaml:"empty_message"`
		MessageInset     int    `yaml:"message_inset"`
	}
	Log struct {
		Content string
		Filter  struct {
			Type, Binding, Default string
			MultiSelect            bool   `yaml:"multi_select"`
			AllLabel               string `yaml:"all_label"`
			Width                  int
			Options                []struct{ ID, Label string }
		}
		LineGap        int `yaml:"line_gap"`
		WheelRows      int `yaml:"wheel_rows"`
		ScrollbarWidth int `yaml:"scrollbar_width"`
		ScrollbarGap   int `yaml:"scrollbar_gap"`
	}
	Dialogs struct {
		Width      int
		BodyHeight int `yaml:"body_height"`
		Folder     struct {
			Title, Confirm string
			Field          struct{ Type, Binding, Placeholder string }
		}
		Replace, Close dialogPrompt
	}
}

func generateSession(data []byte) ([]byte, error) {
	var c sessionViews
	if err := decode(data, &c); err != nil {
		return nil, err
	}
	if c.Version != 1 || c.ID != "session_views" {
		return nil, fmt.Errorf("expected version 1 and ID session_views")
	}
	e, l, d := c.Emulator, c.Log, c.Dialogs
	if e.Content != "playback" || e.Toolbar != "emulator_actions" || strings.TrimSpace(e.EmptyMessage) == "" || e.Padding < 0 || e.Padding > 96 || e.MessageInset < 0 || e.MessageInset > 96 {
		return nil, fmt.Errorf("invalid playback component, toolbar or empty state")
	}
	f := l.Filter
	if l.Content != "log_text" || f.Type != "dropdown" || f.Binding != "log.severity" || f.Width < 120 || f.Width > 480 || strings.TrimSpace(f.AllLabel) == "" {
		return nil, fmt.Errorf("invalid Log component or severity dropdown")
	}
	if l.LineGap < 0 || l.LineGap > 32 || l.WheelRows < 1 || l.WheelRows > 50 || l.ScrollbarWidth < 4 || l.ScrollbarWidth > 32 || l.ScrollbarGap < 0 || l.ScrollbarGap > 32 {
		return nil, fmt.Errorf("invalid Log line or scrollbar dimensions")
	}
	field := d.Folder.Field
	if d.Width < 320 || d.Width > 824 || d.BodyHeight < 64 || d.BodyHeight > 360 || field.Type != "text_input" || field.Binding != "workspace.folder" {
		return nil, fmt.Errorf("invalid dialog dimensions or folder input")
	}
	for _, label := range []string{d.Folder.Title, d.Folder.Confirm, field.Placeholder, d.Replace.Title, d.Replace.Message, d.Replace.Confirm, d.Close.Title, d.Close.Message, d.Close.Confirm} {
		if strings.TrimSpace(label) == "" {
			return nil, fmt.Errorf("dialog captions must not be empty")
		}
	}
	var out strings.Builder
	fmt.Fprintf(&out, `%spackage smsengine

import (
 "log/slog"
 "github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)
const (
 playbackPadding=%d
 playbackMessage=%q
 playbackMessageInset=%d
 logFilterWidth=%d
 logMultiSelect=%t
 logAllLabel=%q
 logLineHeight=ui.LogFontSize+%d
 logWheelRows=%d
 logScrollbarWidth=%d
 logScrollbarGap=%d
 workspaceDialogWidth=%d
 workspaceDialogBodyHeight=%d
 folderPlaceholder=%q
)
var dialogPrompts = [...]ui.DialogPrompt{
 folderDialog:{Title:%q,Confirm:%q},
 replaceDialog:{Title:%q,Message:%q,Confirm:%q},
 closeDialog:{Title:%q,Message:%q,Confirm:%q},
}
var logFilters = [...]logFilterOption{
`, header, e.Padding, e.EmptyMessage, e.MessageInset, f.Width, f.MultiSelect, f.AllLabel, l.LineGap, l.WheelRows, l.ScrollbarWidth, l.ScrollbarGap, d.Width, d.BodyHeight, field.Placeholder, d.Folder.Title, d.Folder.Confirm, d.Replace.Title, d.Replace.Message, d.Replace.Confirm, d.Close.Title, d.Close.Message, d.Close.Confirm)
	levels := map[string]string{"trace": "logTrace", "debug": "slog.LevelDebug", "info": "slog.LevelInfo", "warning": "slog.LevelWarn", "error": "slog.LevelError"}
	for _, o := range f.Options {
		level, ok := levels[o.ID]
		if !ok || strings.TrimSpace(o.Label) == "" {
			return nil, fmt.Errorf("unknown or duplicate severity %q or empty label", o.ID)
		}
		delete(levels, o.ID)
		fmt.Fprintf(&out, "{id:%q,label:%q,level:%s},\n", o.ID, o.Label, level)
	}
	if len(levels) != 0 {
		return nil, fmt.Errorf("Log requires trace, debug, info, warning and error levels")
	}
	out.WriteString("}\nvar defaultLogFilter=logSelection{")
	found := false
	for _, o := range f.Options {
		selected := f.Default == "all" || f.Default == o.ID
		found = found || selected
		fmt.Fprintf(&out, "%t,", selected)
	}
	if !found {
		return nil, fmt.Errorf("unknown Log default %q", f.Default)
	}
	out.WriteString("}\n")
	return format.Source([]byte(out.String()))
}
