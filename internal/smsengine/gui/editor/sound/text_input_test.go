package sound

import (
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

func TestEffectTextSelection(t *testing.T) {
	v, err := NewEmbedded(sound.NewLibrary(), t.TempDir(), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	v.Layout(1160, 820)
	send := func(in interaction.Input) {
		v.Events = in
		if err := v.UpdateAt(in.Cursor.X, in.Cursor.Y); err != nil {
			t.Fatal(err)
		}
	}
	all := interaction.Input{Primary: true, Keys: []string{"A"}, Text: []rune("a")}
	name := "Café"
	v.nameEdit = &name
	v.nameInput.Focus(name)
	send(all)
	if a, b := v.nameInput.Selection(); a != 0 || b != 4 || name != "Café" {
		t.Fatal("name", a, b, name)
	}
	send(interaction.Input{Text: []rune("Bell")})
	if name != "Bell" {
		t.Fatal(name)
	}
	send(interaction.Input{Keys: []string{"Escape"}})
	control := numberControl{field: framesField}
	_, field, _ := v.layout().number(control)
	v.beginNumberControl(control, field.Min)
	send(interaction.Input{Text: []rune("42")})
	send(all)
	send(interaction.Input{Text: []rune("x")})
	if v.numberEdit.text != "42" {
		t.Fatal("invalid character replaced selection")
	}
	send(interaction.Input{Text: []rune("7")})
	if v.numberEdit.text != "7" {
		t.Fatal(v.numberEdit.text)
	}
}
