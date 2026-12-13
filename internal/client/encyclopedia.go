package client

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"game/internal/protocol"
)

type encyclopedia struct {
	directory string
	enemies   map[string]bool
	items     map[protocol.ItemKind]bool
	pending   []string
}

func encyclopediaDirectory(configDirectory, playerName string) string {
	profile := "default"
	if name := strings.ToLower(strings.TrimSpace(playerName)); name != "" {
		digest := sha256.Sum256([]byte(name))
		profile = hex.EncodeToString(digest[:16])
	}
	return filepath.Join(configDirectory, "encyclopedia", profile)
}

func loadEncyclopedia(directory string) (encyclopedia, error) {
	book := encyclopedia{directory: directory, enemies: make(map[string]bool), items: make(map[protocol.ItemKind]bool)}
	if directory == "" {
		return book, nil
	}
	entries, err := os.ReadDir(directory)
	if errors.Is(err, os.ErrNotExist) {
		return book, nil
	}
	if err != nil {
		return book, err
	}
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		category, id, found := strings.Cut(entry.Name(), "-")
		if !found {
			continue
		}
		switch category {
		case "enemy":
			if protocol.EnemyMaxHP(id) > 0 {
				book.enemies[id] = true
			}
		case "item":
			item := protocol.ItemKind(id)
			if _, weapon := protocol.Weapon(item); weapon || item == protocol.ItemHealingPotion {
				book.items[item] = true
			}
		}
	}
	return book, nil
}

func (g *game) recordDiscoveries(discoveries protocol.DungeonDiscoveries) {
	if g.encyclopedia.learn(discoveries) {
		g.saveEncyclopedia()
	}
}

func (g *game) saveEncyclopedia() {
	if err := g.encyclopedia.save(); err != nil {
		log.Printf("save encyclopedia: %v", err)
	}
}

func (book *encyclopedia) learn(discoveries protocol.DungeonDiscoveries) bool {
	changed := false
	for _, enemy := range discoveries.Enemies {
		if book.enemies[enemy] || protocol.EnemyMaxHP(enemy) == 0 {
			continue
		}
		if book.enemies == nil {
			book.enemies = make(map[string]bool)
		}
		book.enemies[enemy] = true
		if book.directory != "" {
			book.pending = append(book.pending, "enemy-"+enemy)
		}
		changed = true
	}
	for _, item := range discoveries.Items {
		_, weapon := protocol.Weapon(item)
		if book.items[item] || (!weapon && item != protocol.ItemHealingPotion) {
			continue
		}
		if book.items == nil {
			book.items = make(map[protocol.ItemKind]bool)
		}
		book.items[item] = true
		if book.directory != "" {
			book.pending = append(book.pending, "item-"+string(item))
		}
		changed = true
	}
	return changed
}

func (book *encyclopedia) save() error {
	if len(book.pending) == 0 {
		return nil
	}
	if err := os.MkdirAll(book.directory, 0700); err != nil {
		return err
	}
	// An empty file is one discovery. Exclusive creation lets simultaneous clients add entries safely.
	var saveError error
	remaining := book.pending[:0]
	for _, marker := range book.pending {
		path := filepath.Join(book.directory, marker)
		file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if errors.Is(err, os.ErrExist) {
			if info, statErr := os.Lstat(path); statErr == nil && info.Mode().IsRegular() {
				continue
			}
		}
		if err == nil {
			err = file.Close()
		}
		if err != nil {
			remaining = append(remaining, marker)
			saveError = errors.Join(saveError, fmt.Errorf("record %s: %w", marker, err))
		}
	}
	book.pending = remaining
	return saveError
}
