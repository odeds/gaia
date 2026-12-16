package level

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

func writeLevels(t *testing.T, circus string) string {
	t.Helper()
	dir := t.TempDir()
	doughnut := `{"id":"doughnut","name":"Doughnut","width":100,"height":100,"frames":[{"placements":[]}]}`
	for name, data := range map[string]string{CircusID: circus, DoughnutID: doughnut} {
		if err := os.WriteFile(filepath.Join(dir, name+".json"), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestLoadsLevelsAndSelectsThem(t *testing.T) {
	dir := writeLevels(t, `{"id":"circus","name":"Circus","width":100,"height":100,"frames":[{"placements":[{"asset_id":"known","x":12,"y":0,"scale":1}]}]}`)
	manager, err := NewManager(dir, func(id string) bool { return id == "known" })
	if err != nil {
		t.Fatal(err)
	}
	if got := manager.CurrentFrame().Placements[0].X; got != 12 {
		t.Fatalf("circus placement x = %v, want 12", got)
	}
	if err := manager.SelectLevel(DoughnutID); err != nil || manager.CurrentID() != DoughnutID {
		t.Fatalf("SelectLevel(doughnut): err=%v current=%q", err, manager.CurrentID())
	}
	if err := manager.SelectLevel("nope"); err == nil {
		t.Fatal("SelectLevel accepted an unknown level")
	}
}

func TestRejectsUnknownAssetWhenLoadingLevel(t *testing.T) {
	dir := writeLevels(t, `{"id":"circus","name":"Circus","width":100,"height":100,"frames":[{"placements":[{"asset_id":"missing","x":0,"y":0,"scale":1}]}]}`)
	if _, err := NewManager(dir, func(id string) bool { return id == "known" }); err == nil {
		t.Fatal("NewManager accepted a placement with an unknown asset ID")
	}
}

func TestRejectsInvalidPlacements(t *testing.T) {
	dir := writeLevels(t, `{"id":"circus","name":"Circus","width":100,"height":100,"frames":[{"placements":[{"asset_id":"known","x":0,"y":0,"scale":0}]}]}`)
	if _, err := NewManager(dir, func(id string) bool { return id == "known" }); err == nil {
		t.Fatal("NewManager accepted a zero scale")
	}
}

func TestMissingLevelFileIsAnError(t *testing.T) {
	if _, err := NewManager(t.TempDir(), func(string) bool { return true }); err == nil {
		t.Fatal("NewManager should fail when the level files are missing")
	}
}

func TestGlidingPlacementEasesThereAndBack(t *testing.T) {
	p := Placement{MoveX: 300, MoveY: -100, MoveSeconds: 4}
	if x, y := p.Offset(0); x != 0 || y != 0 {
		t.Fatalf("offset at start = (%v,%v), want (0,0)", x, y)
	}
	if x, y := p.Offset(2); math.Abs(x-300) > 1e-9 || math.Abs(y+100) > 1e-9 {
		t.Fatalf("offset at half period = (%v,%v), want (300,-100)", x, y)
	}
	if x, _ := p.Offset(4); math.Abs(x) > 1e-9 {
		t.Fatalf("offset after a full period = %v, want back at 0", x)
	}
	if x, y := (Placement{MoveX: 300}).Offset(2); x != 0 || y != 0 {
		t.Fatal("a placement without move_seconds must stay still")
	}
}

func TestRejectsNegativeMoveSeconds(t *testing.T) {
	dir := writeLevels(t, `{"id":"circus","name":"Circus","width":100,"height":100,"frames":[{"placements":[{"asset_id":"known","x":0,"y":0,"scale":1,"move_seconds":-2}]}]}`)
	if _, err := NewManager(dir, func(id string) bool { return id == "known" }); err == nil {
		t.Fatal("NewManager accepted a negative move_seconds")
	}
}
