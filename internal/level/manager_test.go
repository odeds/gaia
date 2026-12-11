package level

import (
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
