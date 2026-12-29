package shell

import (
	"context"
	"encoding/binary"
	"fmt"
	"image"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

// EditLine adds explicit desktop copy and paste to a single-line text field.
// Reject a bad paste before replacing the selection or moving the caret.
func (w *State) EditLine(field *interaction.TextInput, bounds image.Rectangle, cursor image.Point, clicked bool, value string, limit int) (string, error) {
	in := w.Events
	if field.Focused() && !clicked {
		first, last := field.Selection()
		switch {
		case in.Pressed("text.copy"):
			if first != last {
				if err := w.Clipboard.Copy(string([]rune(value)[first:last])); err != nil {
					return value, fmt.Errorf("could not copy the selected text")
				}
			}
			return value, nil
		case in.Pressed("text.paste"):
			text := string(in.Text)
			if text == "" {
				var err error
				text, err = readClipboard()
				if err != nil {
					return value, fmt.Errorf("could not read text from the clipboard")
				}
			}
			text = strings.TrimRight(text, "\r\n")
			if text == "" || !utf8.ValidString(text) || strings.IndexFunc(text, unicode.IsControl) >= 0 {
				return value, fmt.Errorf("paste a single line of text")
			}
			if utf8.RuneCountInString(value)-(last-first)+utf8.RuneCountInString(text) > limit {
				return value, fmt.Errorf("pasted text would exceed %d characters", limit)
			}
			in.Text = []rune(text)
		}
	}
	value, _ = ui.EditTextInput(w.Face.Source, field, in, bounds, cursor, clicked, value, limit, nil)
	return value, nil
}

type Clipboard struct {
	connection *xgb.Conn
}

func (clipboard *Clipboard) Copy(value string) error {
	var command string
	switch runtime.GOOS {
	case "darwin":
		command = "pbcopy"
	case "windows":
		command = "clip.exe"
	default:
		if os.Getenv("WAYLAND_DISPLAY") != "" {
			if _, err := exec.LookPath("wl-copy"); err == nil {
				command = "wl-copy"
			}
		}
	}
	if command != "" {
		cmd := exec.Command(command)
		cmd.Stdin = strings.NewReader(value)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("copy selection: %w", err)
		}
		return nil
	}
	connection, err := xgb.NewConn()
	if err != nil {
		return fmt.Errorf("copy selection: %w", err)
	}
	if err := serveClipboard(connection, value); err != nil {
		connection.Close()
		return fmt.Errorf("copy selection: %w", err)
	}
	clipboard.Close()
	clipboard.connection = connection
	return nil
}

func (clipboard *Clipboard) Close() {
	if clipboard.connection != nil {
		clipboard.connection.Close()
		clipboard.connection = nil
	}
}

func clipboardWindow(connection *xgb.Conn) (xproto.Window, []xproto.Atom, error) {
	root := xproto.Setup(connection).DefaultScreen(connection).Root
	window, err := xproto.NewWindowId(connection)
	if err != nil {
		return 0, nil, err
	}
	if err := xproto.CreateWindowChecked(connection, 0, window, root, 0, 0, 1, 1, 0,
		xproto.WindowClassInputOnly, 0, 0, nil).Check(); err != nil {
		return 0, nil, err
	}
	atoms := make([]xproto.Atom, 3)
	for i, name := range []string{"CLIPBOARD", "UTF8_STRING", "TARGETS"} {
		reply, err := xproto.InternAtom(connection, false, uint16(len(name)), name).Reply()
		if err != nil {
			return 0, nil, err
		}
		atoms[i] = reply.Atom
	}
	return window, atoms, nil
}

func serveClipboard(connection *xgb.Conn, value string) error {
	window, atoms, err := clipboardWindow(connection)
	if err != nil {
		return err
	}
	selection, utf8, targets := atoms[0], atoms[1], atoms[2]
	if err := xproto.SetSelectionOwnerChecked(connection, window, selection, xproto.TimeCurrentTime).Check(); err != nil {
		return err
	}
	go func() {
		for {
			event, err := connection.WaitForEvent()
			if err != nil || event == nil {
				return
			}
			switch event := event.(type) {
			case xproto.SelectionClearEvent:
				return
			case xproto.SelectionRequestEvent:
				replyClipboard(connection, event, utf8, targets, value)
			}
		}
	}()
	return nil
}

func replyClipboard(connection *xgb.Conn, request xproto.SelectionRequestEvent, utf8, targets xproto.Atom, value string) {
	property := request.Property
	if property == xproto.AtomNone {
		property = request.Target
	}
	var err error
	switch request.Target {
	case targets:
		data := make([]byte, 12)
		binary.LittleEndian.PutUint32(data, uint32(targets))
		binary.LittleEndian.PutUint32(data[4:], uint32(utf8))
		binary.LittleEndian.PutUint32(data[8:], uint32(xproto.AtomString))
		err = xproto.ChangePropertyChecked(connection, xproto.PropModeReplace, request.Requestor, property, xproto.AtomAtom, 32, 3, data).Check()
	case utf8, xproto.AtomString:
		data := []byte(value)
		if request.Target == xproto.AtomString {
			data = data[:0]
			for _, char := range value {
				if char > 255 {
					char = '?'
				}
				data = append(data, byte(char))
			}
		}
		mode := byte(xproto.PropModeReplace)
		for len(data) > 0 && err == nil {
			count := min(len(data), 64*1024)
			err = xproto.ChangePropertyChecked(connection, mode, request.Requestor, property, request.Target, 8, uint32(count), data[:count]).Check()
			data, mode = data[count:], xproto.PropModeAppend
		}
	default:
		property = xproto.AtomNone
	}
	if err != nil {
		property = xproto.AtomNone
	}
	reply := xproto.SelectionNotifyEvent{Time: request.Time, Requestor: request.Requestor,
		Selection: request.Selection, Target: request.Target, Property: property}
	xproto.SendEvent(connection, false, request.Requestor, 0, string(reply.Bytes()))
}

// Only read the desktop clipboard on an explicit paste in the focused field.
// A clipboard owner may disappear or never answer the selection request.
func readClipboard() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	switch runtime.GOOS {
	case "darwin":
		return clipboardOutput(ctx, "pbpaste")
	case "windows":
		return clipboardOutput(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command",
			"[Console]::OutputEncoding = [Text.Encoding]::UTF8; [Console]::Write((Get-Clipboard -Raw))")
	default:
		if os.Getenv("WAYLAND_DISPLAY") != "" {
			if _, err := exec.LookPath("wl-paste"); err == nil {
				return clipboardOutput(ctx, "wl-paste", "--no-newline", "--type", "text")
			}
		}
	}
	c, err := xgb.NewConn()
	if err != nil {
		return "", err
	}
	defer c.Close()
	window, atoms, err := clipboardWindow(c)
	if err != nil {
		return "", err
	}
	selection, target := atoms[0], atoms[1]
	xproto.ConvertSelection(c, window, selection, target, target, xproto.TimeCurrentTime)
	ready := make(chan bool, 1)
	go func() {
		event, _ := c.WaitForEvent()
		reply, ok := event.(xproto.SelectionNotifyEvent)
		ready <- ok && reply.Property == target
	}()
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case ok := <-ready:
		if !ok {
			return "", fmt.Errorf("clipboard has no text")
		}
	}
	data, err := xproto.GetProperty(c, true, window, target, target, 0, 16384).Reply()
	if err != nil {
		return "", err
	}
	if data.Type != target || data.Format != 8 || data.BytesAfter != 0 {
		return "", fmt.Errorf("unsupported clipboard data")
	}
	return string(data.Value), nil
}

func clipboardOutput(ctx context.Context, program string, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, program, args...).Output()
	return string(out), err
}

// Paste reads the unmodified clipboard for multiline source editing.
func (*Clipboard) Paste() (string, error) { return readClipboard() }
