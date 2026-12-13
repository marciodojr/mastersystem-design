package projectassets

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestPaletteRoundTrip(t *testing.T) {
	p := Palettes{Assets: []Palette{{ID: 8, Name: "Summer", Colors: [16]byte{12, 12, 63}}, {ID: 2, Name: "Unused"}}, Slots: []PaletteID{8, 8}}
	data, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	var q Palettes
	if err = json.Unmarshal(data, &q); err != nil || !reflect.DeepEqual(p, q) {
		t.Fatalf("decoded %+v: %v", q, err)
	}
	pair, err := q.Resolve()
	if err != nil || pair[0] != p.Assets[0].Colors || pair[1] != pair[0] {
		t.Fatalf("resolved %v: %v", pair, err)
	}
}

func TestInvalidPaletteData(t *testing.T) {
	tail := strings.Repeat(",0", 15)
	for _, entries := range []string{"", "0", "0,0" + tail, "null" + tail, "-1" + tail, "64" + tail} {
		var a Palette
		if json.Unmarshal([]byte(`{"id":1,"name":"A","colors":[`+entries+`]}`), &a) == nil {
			t.Errorf("accepted %q", entries)
		}
	}
	for name, mutate := range map[string]func(*Palettes){
		"missing slot":   func(p *Palettes) { p.Slots = p.Slots[:1] },
		"extra slot":     func(p *Palettes) { p.Slots = append(p.Slots, 1) },
		"unknown":        func(p *Palettes) { p.Slots[1] = 7 },
		"duplicate":      func(p *Palettes) { p.Assets[1].ID = 1 },
		"zero":           func(p *Palettes) { p.Assets[1].ID = 0 },
		"blank":          func(p *Palettes) { p.Assets[1].Name = " " },
		"unused invalid": func(p *Palettes) { p.Slots[1] = 1; p.Assets[1].Colors[0] = 64 },
	} {
		p := NewPalettes(tile.NewProject().Palette)
		p.Assets = append(p.Assets, Palette{ID: 2, Name: "Second"})
		p.Slots[1] = 2
		mutate(p)
		if _, err := p.Resolve(); err == nil {
			t.Errorf("accepted %s", name)
		}
	}
}

func TestPaletteEditsAreIndependentAndDeletionIsAtomic(t *testing.T) {
	p := NewPalettes(tile.NewProject().Palette)
	initial := p.Clone()
	for _, id := range []PaletteID{0, 1, 99} {
		if p.Remove(1, id) == nil || !reflect.DeepEqual(*p, initial) {
			t.Fatalf("invalid replacement %d mutated catalog", id)
		}
	}
	if _, err := p.Add(" PRIMARY ", initial.Assets[0].Colors); err == nil {
		t.Fatal("duplicate name")
	}
	id, err := p.Add("Second", initial.Assets[0].Colors)
	if err != nil {
		t.Fatal(err)
	}
	p.Assets[1].Colors[0] = 63
	if p.Assets[0] != initial.Assets[0] {
		t.Fatal("copy changed original")
	}
	if err := p.Rename(id, " Winter "); err != nil || p.Assets[1].Name != "Winter" {
		t.Fatal("rename", err)
	}
	if err := p.Remove(1, id); err != nil {
		t.Fatal(err)
	}
	pair, err := p.Resolve()
	if err != nil || pair[0] != pair[1] || pair[0][0] != 63 {
		t.Fatal("slot replacement", err)
	}
}
