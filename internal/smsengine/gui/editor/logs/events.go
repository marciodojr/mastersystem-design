package logs

import (
	"fmt"
	"image/color"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

type Line struct {
	Text   string
	Footer string
	Level  slog.Level
	Kind   ui.StatusKind
}

func workspaceLevelName(level slog.Level) string {
	if level == shell.LogTrace {
		return "TRACE"
	}
	return level.String()
}

func workspaceLevelColor(level slog.Level) color.Color {
	switch {
	case level >= slog.LevelError:
		return theme.Warning
	case level >= slog.LevelWarn:
		return theme.Caution
	case level >= slog.LevelInfo:
		return theme.Focus
	default:
		return theme.SecondaryText
	}
}

func workspaceLogValue(value slog.Value) string {
	value = value.Resolve()
	if value.Kind() != slog.KindString {
		return value.String()
	}
	s := value.String()
	if s == "" || strings.ContainsAny(s, "=\"\\") || strings.ContainsFunc(s, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	}) {
		return strconv.Quote(s)
	}
	return s
}

func formatWorkspaceEvent(record slog.Record, component string, timestamp bool) string {
	var line strings.Builder
	level := workspaceLevelName(record.Level)
	if timestamp {
		fmt.Fprintf(&line, "%s %-5s %-9s ", record.Time.Format("15:04:05.000"), level, "["+component+"]")
	} else {
		fmt.Fprintf(&line, "%s [%s] ", level, component)
	}
	line.WriteString(strings.NewReplacer("\n", "\\n", "\r", "\\r", "\t", "\\t").Replace(record.Message))
	record.Attrs(func(attr slog.Attr) bool {
		fmt.Fprintf(&line, " %s=%s", attr.Key, workspaceLogValue(attr.Value))
		return true
	})
	return line.String()
}

func (w *Editor) Event(level slog.Level, component, message string, attrs ...slog.Attr) {
	kind := ui.StatusInfo
	switch {
	case level >= slog.LevelError:
		kind = ui.StatusError
	case level >= slog.LevelWarn:
		kind = ui.StatusWarning
	}
	w.recordEvent(level, kind, component, message, attrs...)
}

func (w *Editor) Success(component, message string, attrs ...slog.Attr) {
	w.recordEvent(slog.LevelInfo, ui.StatusSuccess, component, message, attrs...)
}

func (w *Editor) recordEvent(level slog.Level, kind ui.StatusKind, component, message string, attrs ...slog.Attr) {
	if message == "" {
		return
	}
	record := slog.NewRecord(time.Now(), level, message, 0)
	record.AddAttrs(attrs...)
	entry := formatWorkspaceEvent(record, component, true)
	if level >= slog.LevelInfo {
		w.Latest = Line{Text: formatWorkspaceEvent(record, component, false), Level: level, Kind: kind}
	}
	if level >= slog.LevelError {
		fmt.Fprintln(os.Stderr, entry)
	}
	w.Lines = append(w.Lines, Line{Text: entry, Level: level})
	w.logRevision++
	if w.LogOffset > 0 && w.logRowWidth > 0 && w.includeLog(level) {
		w.LogOffset += max(1, (len([]rune(entry))+w.logRowWidth-1)/w.logRowWidth)
	}
	if removed := len(w.Lines) - logLimit; removed > 0 {
		w.Lines = append([]Line(nil), w.Lines[removed:]...)
		for _, point := range []*logPosition{&w.logAnchor, &w.logCaret} {
			if point.line < removed {
				*point = logPosition{}
			} else {
				point.line -= removed
			}
		}
	}
}

func (w *Editor) Warn(err error) {
	component := [...]string{
		shell.TilesTab: "TILES", shell.PalettesTab: "PALETTES", shell.SpritesTab: "SPRITES", shell.EntitiesTab: "ENTITY",
		shell.SoundTab: "SOUND", shell.MapTab: "MAP", shell.PlayTab: "EMU", shell.LogTab: "PROJECT",
	}[w.Tab]
	w.Event(slog.LevelWarn, component, "Action unavailable", slog.String("reason", err.Error()))
}

func (w *Editor) Notifier(component string) func(string, bool) {
	return func(message string, failed bool) {
		level := slog.LevelInfo
		if failed {
			level = slog.LevelError
		}
		w.Event(level, component, message)
	}
}
