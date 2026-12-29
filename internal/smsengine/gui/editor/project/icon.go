package project

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// The one-based number is a permanent slot in the bundled icon sheet. Zero
// means the project predates icons or its icon is unavailable. Keep this small
// piece of desktop metadata independent of the game's build manifest.
const IconFile = "smsengine.icon"

func iconData(id int) string { return fmt.Sprintf("SMS Engine icon %03d\n", id) }

func readIcon(dir string) (int, error) {
	path := filepath.Join(dir, IconFile)
	info, err := os.Lstat(path)
	if err != nil {
		return 0, err
	}
	if !info.Mode().IsRegular() || info.Size() != int64(len(iconData(1))) {
		return 0, fmt.Errorf("unexpected file at %s", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	var id int
	if _, err := fmt.Sscanf(string(data), "SMS Engine icon %d", &id); err != nil || id < 1 || id > 256 || string(data) != iconData(id) {
		return 0, fmt.Errorf("unrecognized icon at %s", path)
	}
	return id, nil
}

func ReadIcon(dir string) int {
	id, _ := readIcon(dir)
	return id
}

// SaveIcon never replaces unrelated files, unknown formats or links.
func SaveIcon(dir string, id int) error {
	if id < 1 || id > 256 {
		return fmt.Errorf("invalid project icon %d", id)
	}
	old, err := readIcon(dir)
	path := filepath.Join(dir, IconFile)
	if errors.Is(err, fs.ErrNotExist) {
		return writeNew(path, []byte(iconData(id)))
	}
	if err != nil || old == id {
		return err
	}
	return replaceFile(path, []byte(iconData(id)), 0644)
}
