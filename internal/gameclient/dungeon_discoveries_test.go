package gameclient

import (
	"slices"
	"testing"
	"time"

	"game/internal/protocol"
)

func TestOnlineDungeonDiscoveriesAccumulateAcrossRoomUpdates(t *testing.T) {
	session := Online{}
	now := time.Now()
	floor := &protocol.DungeonFloor{
		Level: 1, Width: 3, Height: 3, Tiles: ".........",
		Spawn: protocol.Tile{Column: 1}, Exit: protocol.Tile{Column: 1, Row: 2},
		Enemies: []protocol.EnemySpawn{{Tile: protocol.Tile{Column: 1, Row: 1}, Kind: protocol.EnemySlime}},
	}
	combat := &protocol.DungeonCombat{Vitals: protocol.DefaultVitals(), EnemyHP: []int{protocol.EnemyMaxHP(protocol.EnemySlime)}}
	world := protocol.DungeonWorld(1)
	session.receive(protocol.Message{
		Action: "room", Room: "room", World: world, Combat: combat, Dungeon: floor,
		Discoveries: &protocol.DungeonDiscoveries{Items: []protocol.ItemKind{protocol.ItemAxe}},
	}, now, time.Time{})
	session.receive(protocol.Message{
		Action: protocol.ActionDungeonCombat, Room: "room", World: world, Combat: combat,
		Discoveries: &protocol.DungeonDiscoveries{Enemies: []string{protocol.EnemySlime}},
	}, now, time.Time{})
	session.receive(protocol.Message{
		Action: protocol.ActionDungeonCombat, Room: "other-room", World: world, Combat: combat,
		Discoveries: &protocol.DungeonDiscoveries{Enemies: []string{protocol.EnemyMimic}},
	}, now, time.Time{})
	session.receive(protocol.Message{
		Action: "room", Discoveries: &protocol.DungeonDiscoveries{Items: []protocol.ItemKind{protocol.ItemCrossbow, protocol.ItemShotgun}},
	}, now, time.Time{})
	session.receive(protocol.Message{
		Action: "room", Discoveries: &protocol.DungeonDiscoveries{Enemies: []string{protocol.EnemyMimic, protocol.EnemyMimic}},
	}, now, time.Time{})
	session.disconnected("Reconnecting", true, false)
	snapshot := session.Snapshot()
	if snapshot.Dungeon != nil || !slices.Equal(snapshot.Discoveries.Enemies, []string{protocol.EnemySlime}) ||
		!slices.Equal(snapshot.Discoveries.Items, []protocol.ItemKind{protocol.ItemAxe}) {
		t.Fatalf("room change, disconnect or invalid update changed discoveries: %+v", snapshot.Discoveries)
	}
	snapshot.Discoveries.Enemies[0] = protocol.EnemyMimic
	snapshot.Discoveries.Items[0] = protocol.ItemCrossbow
	kept := session.Snapshot().Discoveries
	if kept.Enemies[0] != protocol.EnemySlime || kept.Items[0] != protocol.ItemAxe {
		t.Fatalf("mutating a snapshot changed the online session: %+v", kept)
	}
}
