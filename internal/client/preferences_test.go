package client

import (
	"path/filepath"
	"testing"
)

func TestEnemyDebugPreferencesDefaultAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	initial, err := readPreferences(path)
	if err != nil || initial.showEnemyPaths || initial.showEnemyLevels {
		t.Fatalf("enemy paths and levels should be disabled by default: %v", err)
	}
	initial.showEnemyPaths = true
	initial.showEnemyLevels = true
	if err := initial.save(path); err != nil {
		t.Fatal(err)
	}
	saved, err := readPreferences(path)
	if err != nil || !saved.showEnemyPaths || !saved.showEnemyLevels {
		t.Fatalf("enemy display settings did not persist: %v", err)
	}
}
