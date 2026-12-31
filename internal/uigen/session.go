package main

import (
	"encoding/hex"
	"fmt"
	"go/format"
	"maps"
	"regexp"
	"slices"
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
		Projects map[string]dialogPrompt
		Welcome  struct {
			Version, Name, Released string
			Pages                   []string
			TidePages               []string `yaml:"tide_pages"`
			Icons                   [][]string
			Highlights              []dialogPrompt
			Colors                  map[string]string
		}
		Width                  int
		BodyHeight             int    `yaml:"body_height"`
		GeneratorMessage       string `yaml:"generator_message"`
		GeneratorImportMessage string `yaml:"generator_import_message"`
		Folder                 struct {
			Title, Confirm, Hint string
			CancelHint           string `yaml:"cancel_hint"`
			ReturnPathHint       string `yaml:"return_path_hint"`
			Field                struct{ Type, Binding, Placeholder string }
		}
		Replace, Close struct{ Title, Message, Confirm, Hint string }
		CloseImport    dialogPrompt `yaml:"close_import"`
		CloseBoth      dialogPrompt `yaml:"close_both"`
		CancelImport   struct {
			dialogPrompt `yaml:",inline"`
			Hint         string
			CancelHint   string `yaml:"cancel_hint"`
		} `yaml:"cancel_import"`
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
	if strings.TrimSpace(d.GeneratorMessage) == "" || strings.TrimSpace(d.GeneratorImportMessage) == "" {
		return nil, fmt.Errorf("missing Generator discard message")
	}
	for _, prompt := range []dialogPrompt{d.CloseImport, d.CloseBoth, d.CancelImport.dialogPrompt} {
		if strings.TrimSpace(prompt.Title) == "" || strings.TrimSpace(prompt.Message) == "" || strings.TrimSpace(prompt.Confirm) == "" {
			return nil, fmt.Errorf("missing draft confirmation caption")
		}
	}
	for _, label := range []string{d.Folder.Title, d.Folder.Confirm, d.Folder.Hint, d.Folder.CancelHint, d.Folder.ReturnPathHint, field.Placeholder, d.Close.Hint, d.CancelImport.Hint, d.CancelImport.CancelHint, d.Replace.Hint, d.Replace.Title, d.Replace.Message, d.Replace.Confirm, d.Close.Title, d.Close.Message, d.Close.Confirm} {
		if strings.TrimSpace(label) == "" {
			return nil, fmt.Errorf("dialog captions must not be empty")
		}
	}
	var out strings.Builder
	fmt.Fprintf(&out, `%spackage shell

import (
 "image/color"
 "log/slog"
 "github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)
const (
 PlaybackPadding=%d
 PlaybackMessage=%q
 PlaybackMessageInset=%d
 LogFilterWidth=%d
 LogMultiSelect=%t
 LogAllLabel=%q
 LogLineHeight=ui.LogFontSize+%d
 LogWheelRows=%d
 LogScrollbarWidth=%d
 LogScrollbarGap=%d
 workspaceDialogWidth=%d
 workspaceDialogBodyHeight=%d
 folderPlaceholder=%q
 folderConfirmHint=%q
 FolderCancelHint=%q
 folderReturnPathHint=%q
 replaceConfirmHint=%q
 closeConfirmHint=%q
 generatorMessage=%q
 generatorImportMessage=%q
 discardImportHint=%q
 keepDraftHint=%q
)
var dialogPrompts = [...]ui.DialogPrompt{
 FolderDialog:{Title:%q,Confirm:%q},
 ReplaceDialog:{Title:%q,Message:%q,Confirm:%q},
 CloseDialog:{Title:%q,Message:%q,Confirm:%q},
 CloseImportDialog:{Title:%q,Message:%q,Confirm:%q},
 CloseBothDialog:{Title:%q,Message:%q,Confirm:%q},
 CancelImportDialog:{Title:%q,Message:%q,Confirm:%q},
}
var LogFilters = [...]logFilterOption{
`, header, e.Padding, e.EmptyMessage, e.MessageInset, f.Width, f.MultiSelect, f.AllLabel, l.LineGap, l.WheelRows, l.ScrollbarWidth, l.ScrollbarGap, d.Width, d.BodyHeight, field.Placeholder, d.Folder.Hint, d.Folder.CancelHint, d.Folder.ReturnPathHint, d.Replace.Hint, d.Close.Hint, d.GeneratorMessage, d.GeneratorImportMessage, d.CancelImport.Hint, d.CancelImport.CancelHint, d.Folder.Title, d.Folder.Confirm, d.Replace.Title, d.Replace.Message, d.Replace.Confirm, d.Close.Title, d.Close.Message, d.Close.Confirm, d.CloseImport.Title, d.CloseImport.Message, d.CloseImport.Confirm, d.CloseBoth.Title, d.CloseBoth.Message, d.CloseBoth.Confirm, d.CancelImport.Title, d.CancelImport.Message, d.CancelImport.Confirm)
	levels := map[string]string{"trace": "LogTrace", "debug": "slog.LevelDebug", "info": "slog.LevelInfo", "warning": "slog.LevelWarn", "error": "slog.LevelError"}
	for _, o := range f.Options {
		level, ok := levels[o.ID]
		if !ok || strings.TrimSpace(o.Label) == "" {
			return nil, fmt.Errorf("unknown or duplicate severity %q or empty label", o.ID)
		}
		delete(levels, o.ID)
		fmt.Fprintf(&out, "{ID:%q,Label:%q,Level:%s},\n", o.ID, o.Label, level)
	}
	if len(levels) != 0 {
		return nil, fmt.Errorf("Log requires trace, debug, info, warning and error levels")
	}
	out.WriteString("}\nvar DefaultLogFilter=[...]bool{")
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
	out.WriteString("var Projects=map[string]ui.DialogPrompt{\n")
	for _, key := range slices.Sorted(maps.Keys(d.Projects)) {
		p := d.Projects[key]
		if strings.TrimSpace(p.Title) == "" {
			return nil, fmt.Errorf("missing project action label %q", key)
		}
		fmt.Fprintf(&out, "%q:{Title:%q,Message:%q,Confirm:%q},\n", key, p.Title, p.Message, p.Confirm)
	}
	out.WriteString("}\n")
	w := d.Welcome
	if !regexp.MustCompile(`^v[0-9]+[.][0-9]+[.][0-9]+$`).MatchString(w.Version) || w.Name == "" || (w.Released == "" && d.Projects["preview"].Title == "") || len(w.Highlights) != 3 {
		return nil, fmt.Errorf("invalid Welcome release or course")
	}
	if len(w.Icons) != 32 {
		return nil, fmt.Errorf("expected 32 project icon categories")
	}
	out.WriteString("var ProjectIcons = [...]struct { Category string; Names [8]string }{\n")
	categories, names := map[string]bool{}, map[string]bool{}
	for i, row := range w.Icons {
		if len(row) != 9 || strings.TrimSpace(row[0]) == "" || categories[row[0]] {
			return nil, fmt.Errorf("invalid project icon category %d", i+1)
		}
		categories[row[0]] = true
		fmt.Fprintf(&out, "{%q, [8]string{", row[0])
		for _, name := range row[1:] {
			if strings.TrimSpace(name) == "" || names[name] {
				return nil, fmt.Errorf("empty or duplicate project icon %q", name)
			}
			names[name] = true
			fmt.Fprintf(&out, "%q,", name)
		}
		out.WriteString("}},\n")
	}
	out.WriteString("}\n")
	fmt.Fprintf(&out, "const ReleaseVersion=%q\nconst ReleaseName=%q\nconst ReleaseDate=%q\n", w.Version, w.Name, w.Released)
	out.WriteString("var ReleaseHighlights = [...]ui.DialogPrompt{\n")
	for _, item := range w.Highlights {
		if item.Title == "" || item.Message == "" {
			return nil, fmt.Errorf("empty Welcome highlight")
		}
		fmt.Fprintf(&out, "{Title:%q,Message:%q},\n", item.Title, item.Message)
	}
	slug := regexp.MustCompile(`^[a-z0-9-]+$`)
	for _, course := range []struct {
		name, label string
		pages       []string
	}{
		{"LessonPages", "lesson", w.Pages},
		{"TideLessonPages", "tideLesson", w.TidePages},
	} {
		if len(course.pages) != 7 {
			return nil, fmt.Errorf("expected seven pages in %s", course.name)
		}
		fmt.Fprintf(&out, "}\nvar %s = [...]string{\n", course.name)
		for i, page := range course.pages {
			if !slug.MatchString(page) || d.Projects[fmt.Sprintf("%s%d", course.label, i+1)].Title == "" {
				return nil, fmt.Errorf("invalid Welcome lesson %d in %s", i+1, course.name)
			}
			fmt.Fprintf(&out, "%q,\n", page+".html")
		}
	}
	colors := []string{"Base", "Card", "Line", "Primary", "Ink", "Course", "Purple", "Green", "Teal", "Plum", "Blue"}
	fmt.Fprintf(&out, "}\nvar Welcome = struct { %s color.RGBA }{\n", strings.Join(colors, ", "))
	if len(w.Colors) != len(colors) {
		return nil, fmt.Errorf("invalid Welcome palette")
	}
	for _, name := range colors {
		rgb, err := hex.DecodeString(strings.TrimPrefix(w.Colors[name], "#"))
		if err != nil || len(rgb) != 3 {
			return nil, fmt.Errorf("invalid Welcome color %s", name)
		}
		fmt.Fprintf(&out, "%s:color.RGBA{R:%d,G:%d,B:%d,A:255},\n", name, rgb[0], rgb[1], rgb[2])
	}
	out.WriteString("}\n")
	return format.Source([]byte(out.String()))
}
