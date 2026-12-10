package client

import (
	"path/filepath"
	"testing"
)

func TestEnemyPathDebugPreferenceDefaultAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	initial, err := readPreferences(path)
	if err != nil || initial.showEnemyPaths {
		t.Fatalf("enemy paths should be disabled by default: %v", err)
	}
	initial.showEnemyPaths = true
	if err := initial.save(path); err != nil {
		t.Fatal(err)
	}
	saved, err := readPreferences(path)
	if err != nil || !saved.showEnemyPaths {
		t.Fatalf("enemy path setting did not persist: %v", err)
	}
}
