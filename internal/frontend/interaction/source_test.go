package interaction

import "testing"

func TestSourceRouteEdit(t *testing.T) {
	b := SourceBuffer{SourceState: SourceState{Text: "// órbita\n\t\tvisit(cinder)\n\t\treturnHome()"}}
	if !b.Find("visit(cinder)") || b.Selected() != "visit(cinder)" {
		t.Fatal(b.Selected())
	}
	press := func(key string) { b.Edit(Input{Keys: []string{key}}, false, 10) }
	press("End")
	for _, s := range []string{"visit(shoal)", "visit(shard)"} {
		press("Enter")
		b.Edit(Input{Text: []rune(s)}, false, 10)
	}
	want := "// órbita\n\t\tvisit(cinder)\n\t\tvisit(shoal)\n\t\tvisit(shard)\n\t\treturnHome()"
	if b.Text != want {
		t.Fatal(b.Text)
	}
	b.Undo(false)
	if b.Text == want {
		t.Fatal("no undo")
	}
	b.Undo(true)
	press("ArrowUp")
	press("Home")
	b.Edit(Input{Shift: true, Keys: []string{"End"}}, false, 10)
	if b.Selected() != "\t\tvisit(shoal)" {
		t.Fatal(b.Selected())
	}
	b.Edit(Input{Text: []rune("edit")}, true, 10)
	if b.Text != want || b.Find("missing") {
		t.Fatal(b.Text)
	}
}
