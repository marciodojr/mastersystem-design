package smsengine

import (
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

type logClipboard struct {
	connection *xgb.Conn
}

func (clipboard *logClipboard) copy(value string) error {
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
			return fmt.Errorf("copy Log selection: %w", err)
		}
		return nil
	}
	connection, err := xgb.NewConn()
	if err != nil {
		return fmt.Errorf("copy Log selection: %w", err)
	}
	if err := serveLogClipboard(connection, value); err != nil {
		connection.Close()
		return fmt.Errorf("copy Log selection: %w", err)
	}
	clipboard.close()
	clipboard.connection = connection
	return nil
}

func (clipboard *logClipboard) close() {
	if clipboard.connection != nil {
		clipboard.connection.Close()
		clipboard.connection = nil
	}
}

func serveLogClipboard(connection *xgb.Conn, value string) error {
	root := xproto.Setup(connection).DefaultScreen(connection).Root
	window, err := xproto.NewWindowId(connection)
	if err != nil {
		return err
	}
	if err := xproto.CreateWindowChecked(connection, 0, window, root, 0, 0, 1, 1, 0,
		xproto.WindowClassInputOnly, 0, 0, nil).Check(); err != nil {
		return err
	}
	atoms := make([]xproto.Atom, 3)
	for i, name := range []string{"CLIPBOARD", "UTF8_STRING", "TARGETS"} {
		reply, err := xproto.InternAtom(connection, false, uint16(len(name)), name).Reply()
		if err != nil {
			return err
		}
		atoms[i] = reply.Atom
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
				replyLogClipboard(connection, event, utf8, targets, value)
			}
		}
	}()
	return nil
}

func replyLogClipboard(connection *xgb.Conn, request xproto.SelectionRequestEvent, utf8, targets xproto.Atom, value string) {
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
