package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
)

const (
	defaultConfigPath = "config/server.json"
	legacyConfigPath  = "game_config.json"
	defaultMaxPlayers = 10
	defaultBind       = "127.0.0.1"
)

type serverConfig struct {
	Bind       string
	Port       int
	Password   string
	MaxPlayers int
}

func loadConfig(path string) (serverConfig, error) {
	if path != "" {
		return readConfig(path)
	}
	config, err := readConfig(defaultConfigPath)
	if !errors.Is(err, os.ErrNotExist) {
		return config, err
	}
	config, err = readConfig(legacyConfigPath)
	if !errors.Is(err, os.ErrNotExist) {
		return config, err
	}
	config = serverConfig{Bind: defaultBind, Port: 3000, Password: "password", MaxPlayers: defaultMaxPlayers}
	return config, writeDefaultConfig(defaultConfigPath, config)
}

func readConfig(path string) (serverConfig, error) {
	config := serverConfig{Bind: defaultBind, MaxPlayers: defaultMaxPlayers}
	data, err := os.ReadFile(path)
	if err != nil {
		return config, fmt.Errorf("read server config %s: %w", path, err)
	}
	if err := json.Unmarshal(data, &config); err != nil {
		return config, fmt.Errorf("parse server config %s: %w", path, err)
	}
	address, err := netip.ParseAddr(config.Bind)
	if err != nil || (!address.Unmap().IsLoopback() && !address.Unmap().IsPrivate()) {
		return config, fmt.Errorf("server config %s: Bind must be a loopback or private IP address", path)
	}
	if config.Port < 1 || config.Port > 65535 {
		return config, fmt.Errorf("server config %s: Port must be between 1 and 65535", path)
	}
	if config.MaxPlayers < 1 {
		return config, fmt.Errorf("server config %s: MaxPlayers must be at least 1", path)
	}
	return config, nil
}

func writeDefaultConfig(path string, config serverConfig) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("create server config directory: %w", err)
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Errorf("create server config %s: %w", path, err)
	}
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := errors.Join(encoder.Encode(config), file.Close()); err != nil {
		_ = os.Remove(path)
		return fmt.Errorf("write server config %s: %w", path, err)
	}
	return nil
}
