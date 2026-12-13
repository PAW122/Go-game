package client

import (
	"os"
	"path/filepath"
	"testing"

	"game/internal/protocol"
)

func TestEncyclopediaPersistsDiscoveriesPerPlayer(t *testing.T) {
	root := t.TempDir()
	path := encyclopediaDirectory(root, "Alice")
	if encyclopediaDirectory(root, " ALICE ") != path {
		t.Fatal("equivalent names should load the same profile")
	}
	book, err := loadEncyclopedia(path)
	if err != nil {
		t.Fatal(err)
	}
	discoveries := protocol.DungeonDiscoveries{
		Enemies: []string{protocol.EnemySlime, protocol.EnemySlime, "unrecognized"},
		Items:   []protocol.ItemKind{protocol.ItemSpear, protocol.ItemHealingPotion, protocol.ItemShotgun},
	}
	if !book.learn(discoveries) || book.learn(discoveries) {
		t.Fatal("discoveries should be recorded once")
	}
	if err := book.save(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "enemy-unknown"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadEncyclopedia(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.enemies) != 1 || !loaded.enemies[protocol.EnemySlime] || len(loaded.items) != 2 ||
		!loaded.items[protocol.ItemSpear] || !loaded.items[protocol.ItemHealingPotion] {
		t.Fatalf("incorrect discoveries loaded: %+v", loaded)
	}
	other, err := loadEncyclopedia(encyclopediaDirectory(root, "Bob"))
	if err != nil || len(other.enemies) != 0 || len(other.items) != 0 {
		t.Fatalf("a new profile inherited discoveries: %+v, %v", other, err)
	}
}

func TestEncyclopediaMergesDiscoveriesFromSeparateClients(t *testing.T) {
	path := encyclopediaDirectory(t.TempDir(), "")
	first, err := loadEncyclopedia(path)
	if err != nil {
		t.Fatal(err)
	}
	second, err := loadEncyclopedia(path)
	if err != nil {
		t.Fatal(err)
	}
	first.learn(protocol.DungeonDiscoveries{Items: []protocol.ItemKind{protocol.ItemAxe}})
	second.learn(protocol.DungeonDiscoveries{
		Enemies: []string{protocol.EnemyMimic}, Items: []protocol.ItemKind{protocol.ItemAxe, protocol.ItemCrossbow},
	})
	if err := first.save(); err != nil {
		t.Fatal(err)
	}
	if err := second.save(); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadEncyclopedia(path)
	if err != nil || !loaded.items[protocol.ItemAxe] || !loaded.items[protocol.ItemCrossbow] ||
		!loaded.enemies[protocol.EnemyMimic] {
		t.Fatalf("separate clients lost discoveries: %+v, %v", loaded, err)
	}
}
