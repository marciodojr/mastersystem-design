package redsuns

import (
	"fmt"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
)

// Bind by saved name so reordering cards never changes a game event.
func BindSounds(m *rombuild.Manifest) error {
	if m.Sound == nil {
		return fmt.Errorf("save the five effects from Lesson 6 first")
	}
	m.Effects = make(map[string]string)
	for _, name := range []string{"Ration", "Oxygen", "Warning", "Contact", "Launch"} {
		for _, effect := range m.Sound.Effects {
			if effect.Name == name {
				if effect.Loop {
					return fmt.Errorf("turn off Loop preview for %s", name)
				}
				m.Effects[name] = name
				break
			}
		}
		if m.Effects[name] == "" {
			return fmt.Errorf("save a sound named %s in Sound → Editor", name)
		}
		m.Assets = append(m.Assets, rombuild.Asset{
			Name: name, Type: "psg", Path: "build/assets/" + strings.ToLower(name) + ".psg",
		})
	}
	return nil
}
