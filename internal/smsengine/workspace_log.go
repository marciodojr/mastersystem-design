package smsengine

import (
	"fmt"
	"image/color"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const (
	logTrace   = slog.LevelDebug - 4
	logColumns = 84
)

type logLine struct {
	text         string
	level        slog.Level
	continuation bool
}

func workspaceLevelName(level slog.Level) string {
	if level == logTrace {
		return "TRACE"
	}
	return level.String()
}

func workspaceLevelColor(level slog.Level) color.Color {
	switch {
	case level >= slog.LevelError:
		return theme.Warning
	case level >= slog.LevelWarn:
		return color.RGBA{245, 201, 93, 255}
	case level >= slog.LevelInfo:
		return color.RGBA{113, 189, 249, 255}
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

func (w *workspace) event(level slog.Level, component, message string, attrs ...slog.Attr) {
	if message == "" {
		return
	}
	record := slog.NewRecord(time.Now(), level, message, 0)
	record.AddAttrs(attrs...)
	entry := formatWorkspaceEvent(record, component, true)
	if level >= slog.LevelInfo {
		w.latest = logLine{text: formatWorkspaceEvent(record, component, false), level: level}
	}
	if level >= slog.LevelError {
		fmt.Fprintln(os.Stderr, entry)
	}
	before := len(w.log)
	runes := []rune(entry)
	for continuation := false; len(runes) > 0; continuation = true {
		count := min(logColumns, len(runes))
		w.log = append(w.log, logLine{text: string(runes[:count]), level: level, continuation: continuation})
		runes = runes[count:]
	}
	if w.logOffset > 0 {
		w.logOffset += len(w.log) - before
	}
	if len(w.log) > logLimit {
		w.log = append([]logLine(nil), w.log[len(w.log)-logLimit:]...)
	}
}

func (w *workspace) warn(err error) {
	component := [...]string{"TILES", "SPRITES", "ENTITY", "SOUND", "MAP", "EMU", "PROJECT"}[w.tab]
	w.event(slog.LevelWarn, component, "Action unavailable", slog.String("reason", err.Error()))
}

func (w *workspace) editorNotifier(component string) func(string, bool) {
	return func(message string, failed bool) {
		level := slog.LevelInfo
		if failed {
			level = slog.LevelError
		}
		w.event(level, component, message)
	}
}
