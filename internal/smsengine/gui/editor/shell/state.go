// Package shell owns window geometry, navigation and dialogs shared by the editors.
package shell

import (
	"image"
	"log/slog"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

type Tab int

const (
	TilesTab Tab = iota
	PalettesTab
	SpritesTab
	EntitiesTab
	SoundTab
	MapTab
	PlayTab
	LogTab
)

type State struct {
	StatusInset       int
	Events            interaction.Input
	HasUnsavedChanges func() bool
	Open              func(string) error
	DiscardImport     func()
	Playing           func() bool
	Event             func(slog.Level, string, string, ...slog.Attr)

	Clipboard           Clipboard
	FolderField         interaction.TextInput
	Face                *text.GoTextFace
	Tab                 Tab
	Size                image.Point
	QueuedBuild         BuildRequest
	BuildStatusDrawn    bool
	Folder, FolderError string
	returnToField       bool
	Dialog              Dialog
	PointerClaimed      bool
}

var theme = ui.DefaultTheme()

const ToolbarHeight = ui.ApplicationToolbarHeight
const StatusHeight = ui.StatusBarHeight
