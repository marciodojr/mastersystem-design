package soundeditor

import (
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetgen"

	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

func TestInsertGeneratedEffectKeepsProjectAndBatchIndependent(t *testing.T) {
	e := editor{project: sound.NewLibrary(), dirty: true}
	e.openGeneration()
	e.generation.selected = 4
	if !e.generation.open || len(e.generation.candidates) != generationCount {
		t.Fatal("expected an open Error candidate batch")
	}
	e.insertGeneratedEffect()
	if e.generation.open || !e.dirty || e.selectedEffect != 1 || len(e.project.Effects) != 2 {
		t.Fatal("insert should add and select a new unsaved effect")
	}
	if e.project.Effects[0].Name != "Effect 1" || e.effect().Name != "Falling Beep 05" {
		t.Fatal("insert changed the original effect or copied the wrong candidate")
	}
	e.effect().Steps[0].Updates[0].Value++
	if e.effect().Steps[0].Updates[0].Value == e.generation.candidates[4].Steps[0].Updates[0].Value {
		t.Fatal("changing the inserted effect changed the candidate")
	}
	e.openGeneration()
	e.insertGeneratedEffect()
	if e.effect().Name != "Falling Beep 05 2" {
		t.Fatalf("duplicate insert got name %q", e.effect().Name)
	}
}

func TestSavedBatchCanBeReusedFromAnotherProject(t *testing.T) {
	dir := t.TempDir()
	first := editor{project: sound.NewLibrary(), batchDir: dir}
	first.openGeneration()
	for index, role := range cueRoles {
		style := ""
		if styles := assetgen.CueStyles(role); len(styles) > 0 {
			style = styles[len(styles)-1]
		}
		if !first.generateStyle(index, style, 43) || len(first.generation.candidates) != generationCount {
			t.Fatalf("failed to generate %s candidates", role)
		}
		first.saveBatch()
		if first.failed {
			t.Fatal(first.status)
		}
	}
	second := editor{project: sound.NewLibrary(), batchDir: dir}
	second.openGeneration()
	if len(second.generation.saved) != len(cueRoles) {
		t.Fatalf("found %d saved batches", len(second.generation.saved))
	}
	for _, name := range second.generation.saved {
		second.openBatch(name)
		if second.failed {
			t.Fatal(second.status)
		}
		role := cueRoles[second.generation.role]
		name := role
		if styles := assetgen.CueStyles(role); len(styles) > 0 {
			name = styles[len(styles)-1]
			if second.generation.style != name {
				t.Fatalf("lost saved style for %s", role)
			}
		}
		if second.generation.seed != 43 || second.generation.candidates[0].Name != name+" 01" ||
			second.generation.candidates[0].Loop != (role == "Ambience" || role == "Boss Battle") {
			t.Fatalf("loaded the wrong candidate batch for %s", role)
		}
	}
	second.generation.selected = 3
	name := second.generation.candidates[3].Name
	second.insertGeneratedEffect()
	if len(second.project.Effects) != 2 || second.project.Effects[1].Name != name {
		t.Fatal("could not add a saved candidate to another project")
	}
}
