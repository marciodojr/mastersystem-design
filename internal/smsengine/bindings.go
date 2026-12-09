package smsengine

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
)

const bindingsFile = ".smsengine-bindings.json"

type editorBinding struct {
	Project string `json:"project"`
	Effect  string `json:"effect,omitempty"`
}

type bindingChange struct {
	Asset  string
	Editor editorBinding
}

func (p project) loadBindings() (map[string]editorBinding, error) {
	bindings := make(map[string]editorBinding)
	path := filepath.Join(p.root, bindingsFile)
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return bindings, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &bindings); err != nil {
		return nil, fmt.Errorf("read editor bindings: %w", err)
	}
	if bindings == nil {
		return nil, fmt.Errorf("editor bindings must be an object")
	}
	return bindings, nil
}

func bindingPublication(bindings map[string]editorBinding) (publication, error) {
	data, err := json.MarshalIndent(bindings, "", "  ")
	return publication{rombuild.Asset{Path: bindingsFile}, append(data, '\n')}, err
}
