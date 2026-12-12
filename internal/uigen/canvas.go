package main

import (
	"errors"
	"fmt"
	"go/format"
)

const editorCanvasID = "editor_canvas"

// A use of the shared frame supplies editor-owned content. An omitted
// scrollbar setting inherits the component default, including false.
type canvasUse struct {
	Component  string
	Content    string
	Scrollbars *bool
}

func (use canvasUse) expression(content string) (string, error) {
	if use.Component != editorCanvasID || use.Content != content {
		return "", fmt.Errorf("requires canvas component %q with content %q", editorCanvasID, content)
	}
	if use.Scrollbars != nil {
		return fmt.Sprintf("ui.EditorCanvas.WithScrollbars(%t)", *use.Scrollbars), nil
	}
	return "ui.EditorCanvas", nil
}

func generateCanvas(data []byte) ([]byte, error) {
	var config struct {
		Version           int
		ID, Type, Padding string
		HeaderHeight      string `yaml:"header_height"`
		StatusHeight      string `yaml:"status_height"`
		Scrollbars        *bool
		Thickness         string          `yaml:"scrollbar_thickness"`
		Gutter            scrollbarGutter `yaml:"scrollbar_gutter"`
	}
	if err := decode(data, &config); err != nil {
		return nil, err
	}
	if config.Version != 1 || config.ID != editorCanvasID || config.Type != "canvas" {
		return nil, fmt.Errorf("canvas requires version 1, ID %s and type canvas", editorCanvasID)
	}
	if config.Scrollbars == nil {
		return nil, errors.New("canvas requires a scrollbars boolean")
	}
	if err := config.Gutter.validate(); err != nil {
		return nil, err
	}
	names := map[string]string{}
	for _, token := range dimensions {
		names[token.key] = token.name
	}
	for _, key := range []string{config.Padding, config.HeaderHeight, config.StatusHeight, config.Thickness} {
		if names[key] == "" {
			return nil, fmt.Errorf("unknown canvas dimension %q", key)
		}
	}
	source := fmt.Sprintf(`%spackage ui

import "image"

var EditorCanvas = CanvasDefinition{
 Padding:%s, HeaderHeight:%s, StatusHeight:%s,
 Scrollbars:%t, ScrollbarThickness:%s, ScrollbarGutter:image.Pt(%d,%d),
}
`, header, names[config.Padding], names[config.HeaderHeight], names[config.StatusHeight], *config.Scrollbars, names[config.Thickness], config.Gutter.Right, config.Gutter.Bottom)
	return format.Source([]byte(source))
}
