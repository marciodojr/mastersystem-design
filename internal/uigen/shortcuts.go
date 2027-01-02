package main

import (
	"bytes"
	"fmt"
	"go/format"
	"maps"
	"slices"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tileui"
)

// Contexts describe which handlers can receive the same key in one update.
// The Map selection tool consumes arrows before the brush picker sees them.
type shortcutScope uint32

const (
	textScope shortcutScope = 1 << iota
	tileEdit
	tileImport
	tileGenerate
	tileLibrary
	spriteScope
	animationScope
	entityScope
	mapSelect
	mapBrush
	mapEntity
	soundScope
	logScope
	paletteScope
	iconScope
	helpScope
)
const (
	tileModes = tileEdit | tileGenerate | tileLibrary
	mapScopes = mapSelect | mapBrush | mapEntity
	documents = tileModes | mapScopes | paletteScope | animationScope | spriteScope | entityScope | soundScope
	desktop   = documents | logScope
)

func shortcutScopes() map[string]shortcutScope {
	scopes := make(map[string]shortcutScope)
	add := func(scope shortcutScope, names string) {
		for _, id := range strings.Fields(names) {
			scopes[id] = scope
		}
	}
	add(desktop, "project.save project.open_folder emulator.restart")
	add(desktop|textScope|tileImport|helpScope, "workspace.help")
	add(helpScope, "help.next help.previous help.play help.series help.youtube help.playlist help.step1 help.step2 help.step3")
	add(helpScope, "help.down help.up help.page_down help.page_up help.home help.end help.expand")
	add(iconScope, "project.icons_previous project.icons_next")
	add(documents, "undo redo")
	add(desktop|textScope|tileImport|iconScope|helpScope, "cancel confirm")
	add(textScope, "text.select_all text.copy text.paste text.backspace text.delete text.left text.right text.home text.end")
	add(tileImport, "tile.import.erase tile.import.clear tile.import.select_all tile.import.next tile.import.previous tile.import.activate tile.import.line tile.import.wand tile.import.fill tile.import.select tile.import.select_tiles")
	add(tileModes, "tile.zoom_in tile.zoom_out")
	add(tileEdit, "tile.navigate.left tile.navigate.right tile.navigate.up tile.navigate.down")
	for mode, scope := range map[tileui.Scope]shortcutScope{tileui.Editor: tileEdit, tileui.Generator: tileGenerate, tileui.Library: tileLibrary, tileui.Browser: tileEdit} {
		for _, id := range mode.Commands() {
			if id != "plus" && id != "minus" {
				scopes[mode.CommandID(id)] = scope
			}
		}
	}
	add(spriteScope, "sprite.delete_part sprite.select_parts")
	add(animationScope, "animation.left animation.right animation.up animation.down animation.play animation.previous animation.next animation.restart animation.last animation.remove animation.all animation.copy animation.cut animation.paste animation.duplicate animation.closer animation.farther")
	add(entityScope, "entity.previous entity.next")
	add(mapBrush|mapEntity|mapSelect, "map.tool.selection map.tool.inspect")
	add(mapSelect, "map.copy map.paste map.cut map.duplicate map.all map.delete map.left map.right map.up map.down")
	add(mapEntity, "map.move_entity map.remove_entity")
	add(mapBrush|mapEntity, "map.previous_brush map.next_brush")
	add(soundScope, "sound.previous_step sound.next_step sound.zoom_in sound.zoom_out sound.fit sound.preview")
	add(logScope, "log.page_up log.page_down log.home log.end log.select_all log.copy")
	return scopes
}

// Resolve key names without importing the desktop backend into uigen.
func shortcutKey(name string) (string, bool) {
	if len(name) == 1 && name[0] >= 'A' && name[0] <= 'Z' {
		return name, true
	}
	if len(name) == 1 && name[0] >= '0' && name[0] <= '9' {
		return "Digit" + name, true
	}
	switch name {
	case "Left", "Right", "Up", "Down":
		return "Arrow" + name, true
	case "Enter", "NumpadEnter", "Escape", "Space", "Tab", "Insert", "Delete", "Backspace", "Home", "End", "PageUp", "PageDown", "Equal", "Minus", "NumpadAdd", "NumpadSubtract", "Comma", "Period", "Slash", "Semicolon", "BracketLeft", "BracketRight", "F1", "F2", "F3", "F4", "F5", "F6", "F7", "F8", "F9", "F10", "F11", "F12":
		return name, true
	}
	return "", false
}

type shortcutConfig struct {
	Version   int
	Shortcuts map[string][]string
	Gestures  map[string]string
}

func generateShortcuts(data []byte) ([]byte, error) {
	var config shortcutConfig
	if err := decode(data, &config); err != nil {
		return nil, err
	}
	if config.Version != 1 {
		return nil, fmt.Errorf("shortcuts require version 1")
	}
	scopes := shortcutScopes()
	used := map[string][]string{}
	var source bytes.Buffer
	fmt.Fprintf(&source, "%spackage interaction\n\nvar shortcuts = map[Shortcut][]chord{\n", header)
	for _, id := range slices.Sorted(maps.Keys(config.Shortcuts)) {
		scope, ok := scopes[id]
		if !ok {
			return nil, fmt.Errorf("unknown shortcut action %q", id)
		}
		fmt.Fprintf(&source, "%q:{", id)
		for _, label := range config.Shortcuts[id] {
			rest, ctrl := strings.CutPrefix(label, "Ctrl+")
			rest, shift := strings.CutPrefix(rest, "Shift+")
			key, ok := shortcutKey(rest)
			if !ok {
				return nil, fmt.Errorf("invalid shortcut %q for %s", label, id)
			}
			for _, other := range used[label] {
				if scope&scopes[other] != 0 {
					return nil, fmt.Errorf("shortcut %q conflicts between %s and %s", label, other, id)
				}
			}
			used[label] = append(used[label], id)
			fmt.Fprintf(&source, "{key:%q, ctrl:%t, shift:%t, label:%q},", key, ctrl, shift, label)
		}
		fmt.Fprintln(&source, "},")
	}
	for _, id := range slices.Sorted(maps.Keys(scopes)) {
		if _, ok := config.Shortcuts[id]; !ok {
			return nil, fmt.Errorf("missing shortcut action %q", id)
		}
	}
	fmt.Fprintln(&source, "}")
	if err := generateGestures(&source, config.Gestures); err != nil {
		return nil, err
	}
	return format.Source(source.Bytes())
}

func generateGestures(source *bytes.Buffer, gestures map[string]string) error {
	// Only gestures that share the same pointer event compete.
	groups := map[string]string{
		"canvas.pan": "canvas drag", "canvas.zoom": "canvas wheel", "canvas.horizontal_scroll": "canvas wheel",
		"sprite.toggle_selection": "sprite click",
		"tile.toggle_selection":   "tile click", "tile.range_selection": "tile click",
		"map.add_selection": "map click", "map.scroll_inspector": "inspector wheel",
	}
	used := map[string]string{}
	fmt.Fprintln(source, "var gestureKeys = map[Gesture]string{")
	for _, id := range slices.Sorted(maps.Keys(gestures)) {
		group, ok := groups[id]
		if !ok {
			return fmt.Errorf("unknown gesture %q", id)
		}
		name := gestures[id]
		key, ok := map[string]string{"Ctrl": "Control", "Shift": "Shift", "Alt": "Alt", "Space": "Space"}[name]
		if !ok {
			return fmt.Errorf("invalid gesture key %q for %s", name, id)
		}
		if other := used[group+key]; other != "" {
			return fmt.Errorf("gesture key %q conflicts between %s and %s", name, other, id)
		}
		used[group+key] = id
		fmt.Fprintf(source, "%q:%q,\n", id, key)
	}
	for _, id := range slices.Sorted(maps.Keys(groups)) {
		if _, ok := gestures[id]; !ok {
			return fmt.Errorf("missing gesture %q", id)
		}
	}
	fmt.Fprintln(source, "}")
	return nil
}
