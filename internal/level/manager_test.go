package level

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAutosavesPlacementsAndFrameSnapshots(t *testing.T) {
	dir := t.TempDir()
	manager, err := NewManager(dir, func(id string) bool { return id == "circus/grass-platform" })
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.AddPlacement("circus/grass-platform", 120, 240, 1); err != nil {
		t.Fatal(err)
	}
	if err := manager.AddFrame(); err != nil {
		t.Fatal(err)
	}
	if manager.CurrentFrameIndex() != 1 {
		t.Fatalf("current frame index is %d, want 1", manager.CurrentFrameIndex())
	}

	reloaded, err := NewManager(dir, func(id string) bool { return id == "circus/grass-platform" })
	if err != nil {
		t.Fatal(err)
	}
	if got := len(reloaded.Current().Frames); got != 2 {
		t.Fatalf("reloaded frame count is %d, want 2", got)
	}
	if got := reloaded.Current().Frames[0].Placements[0].AssetID; got != "circus/grass-platform" {
		t.Fatalf("reloaded asset ID is %q", got)
	}
	if got := reloaded.Current().Frames[1].Placements[0].X; got != 120 {
		t.Fatalf("duplicated frame placement x is %v, want 120", got)
	}
}

func TestRejectsUnknownAssetWhenLoadingSavedLevel(t *testing.T) {
	dir := t.TempDir()
	if _, err := NewManager(dir, func(id string) bool { return id == "known" }); err != nil {
		t.Fatal(err)
	}
	filePath := filepath.Join(dir, CircusID+".json")
	data := []byte(`{"id":"circus","name":"Circus","width":100,"height":100,"frames":[{"placements":[{"asset_id":"missing","x":0,"y":0,"scale":1}]}]}`)
	if err := os.WriteFile(filePath, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := NewManager(dir, func(id string) bool { return id == "known" }); err == nil {
		t.Fatal("NewManager accepted a saved placement with an unknown asset ID")
	}
}

func TestRejectsInvalidPlacements(t *testing.T) {
	manager, err := NewManager(t.TempDir(), func(id string) bool { return id == "known" })
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.AddPlacement("unknown", 0, 0, 1); err == nil {
		t.Fatal("AddPlacement accepted an unknown asset ID")
	}
	if err := manager.AddPlacement("known", 0, 0, 0); err == nil {
		t.Fatal("AddPlacement accepted a zero scale")
	}
}
