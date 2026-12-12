package client

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"game/internal/controls"
)

const defaultVolume = 0.8

type preferences struct {
	bindings        controls.Bindings
	volume          float32
	showFPS         bool
	showEnemyPaths  bool
	showEnemyLevels bool
}

type savedPreferences struct {
	Bindings        map[string]int32 `json:"bindings"`
	Volume          *float32         `json:"music_volume"`
	ShowFPS         bool             `json:"show_fps"`
	ShowEnemyPaths  bool             `json:"show_enemy_paths,omitempty"`
	ShowEnemyLevels bool             `json:"show_enemy_levels,omitempty"`
}

func readPreferences(path string) (preferences, error) {
	current := preferences{volume: defaultVolume}
	current.bindings.Reset()
	if path == "" {
		return current, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return current, nil
	}
	if err != nil {
		return current, err
	}
	var saved savedPreferences
	if err := json.Unmarshal(data, &saved); err != nil {
		return current, err
	}
	current.bindings.Restore(saved.Bindings)
	current.showFPS = saved.ShowFPS
	current.showEnemyPaths = saved.ShowEnemyPaths
	current.showEnemyLevels = saved.ShowEnemyLevels
	if saved.Volume != nil && *saved.Volume >= 0 && *saved.Volume <= 1 {
		current.volume = *saved.Volume
	}
	return current, nil
}

func (p preferences) save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".settings-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	data := savedPreferences{
		Bindings: p.bindings.Values(), Volume: &p.volume, ShowFPS: p.showFPS,
		ShowEnemyPaths: p.showEnemyPaths, ShowEnemyLevels: p.showEnemyLevels,
	}
	if err := errors.Join(encoder.Encode(data), file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
