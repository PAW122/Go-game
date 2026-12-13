package server

import (
	"testing"
	"time"

	"game/internal/protocol"
)

func TestDungeonWaveWaitsForPlayersToEnterAfterClearingFromOutside(t *testing.T) {
	room := dungeonDoorTestRoom()
	floor := dungeonWaveTestFloor(2)
	floor.Level = 3
	fullHP := floor.EnemyMaxHP(protocol.EnemySlime)
	room.setDungeonCombat(floor)
	room.dungeon = floor
	player := room.host
	setDungeonDoorTestPosition(player, floor.Spawn)
	if room.combat.enemyHP[0] != fullHP || room.combat.enemyHP[1] != 0 {
		t.Fatal("future enemies were alive before the first wave started")
	}
	room.damageEnemy(0, fullHP, nil)
	if room.refreshDungeonDoors() || room.combat.doors.waves[0] != 1 || room.combat.enemyHP[1] != 0 {
		t.Fatal("a doorway kill started another wave in an empty room")
	}
	if room.dungeonPortalBlockReason() == "" {
		t.Fatal("the portal accepted a room with an unfinished wave")
	}
	gate := floor.Doors[0].Tile
	setDungeonDoorTestPosition(player, gate)
	if room.refreshDungeonDoors() || room.combat.doors.waves[0] != 1 {
		t.Fatal("standing on the threshold started the next wave")
	}
	setDungeonDoorTestPosition(player, protocol.Tile{Column: 4, Row: 3})
	if !room.refreshDungeonDoors() || room.combat.doors.waves[0] != 2 || room.combat.enemyHP[1] != fullHP ||
		room.dungeonWalkable(gate) {
		t.Fatal("entering the room did not start its final wave and close its doors")
	}
	room.damageEnemy(1, fullHP, nil)
	if !room.refreshDungeonDoors() || !room.dungeonWalkable(gate) || room.dungeonPortalBlockReason() != "" {
		t.Fatal("defeating the final wave did not open the room and unlock progression")
	}
}

func TestOnlineDungeonThreeWavesKeepDoorsClosedUntilFinalKill(t *testing.T) {
	address, hub := onlineTestServer(t, reconnectGrace)
	host, identity := onlineConnect(t, address, "Ada", "")
	guest, peer := onlineConnect(t, address, "Jan", "")
	joined := onlineJoinRoom(t, host, identity.ID, guest, peer.ID)
	floor := dungeonWaveTestFloor(3)
	hub.mu.Lock()
	hub.switchRoomWorld(hub.players[identity.ID].room, protocol.DungeonWorld(1), floor)
	hub.mu.Unlock()
	first := readDungeonFloor(t, host, 1)
	readDungeonFloor(t, guest, 1)
	inside := combatTileCenter(protocol.Tile{Column: 4, Row: 3})
	sendOnline(t, host, onlinePosition(joined.Room, first.World, float32(inside.x), float32(inside.y), false))
	readOnlineUntil(t, host, dungeonDoorCombatHasState(true))
	readOnlineUntil(t, guest, dungeonDoorCombatHasState(true))

	weapon, _ := protocol.Weapon(protocol.ItemAxe)
	for i, enemy := range floor.Enemies {
		if i > 0 {
			time.Sleep(weapon.Cooldown)
		}
		point := combatTileCenter(enemy.Tile)
		sendOnline(t, host, protocol.Message{
			Action: protocol.ActionDungeonUse, Room: joined.Room, World: first.World,
			Item: protocol.ItemAxe, X: float32(point.x), Y: float32(point.y),
		})
		progress := func(message protocol.Message) bool {
			return message.Action == protocol.ActionDungeonCombat && message.Combat != nil && message.Combat.EnemyHP[i] == 0
		}
		hostState := readOnlineUntil(t, host, progress).Combat
		guestState := readOnlineUntil(t, guest, progress).Combat
		for _, state := range []protocol.DungeonCombat{*hostState, *guestState} {
			wave := min(i+2, 3)
			moreEnemies := i+1 < len(floor.Enemies)
			if !state.Valid(floor) || state.RoomWaves[0] != wave || state.ClosedRooms[0] != moreEnemies ||
				(moreEnemies && state.EnemyHP[i+1] == 0) {
				t.Fatalf("unexpected state after wave %d: %+v", i+1, state)
			}
		}
	}
}

func dungeonWaveTestFloor(waves int) *protocol.DungeonFloor {
	floor := &protocol.DungeonFloor{
		Width: 17, Height: 7, Level: 1,
		Tiles: "#################" +
			"###........######" +
			"###........######" +
			"#...............#" +
			"###........######" +
			"###........######" +
			"#################",
		Spawn: protocol.Tile{Column: 1, Row: 3},
		Exit:  protocol.Tile{Column: 15, Row: 3},
		Rooms: []protocol.DungeonRoom{{Column: 3, Row: 1, Width: 8, Height: 5, Waves: waves}},
		Doors: []protocol.DungeonDoor{
			{Tile: protocol.Tile{Column: 3, Row: 3}, Room: 0},
			{Tile: protocol.Tile{Column: 10, Row: 3}, Room: 0},
		},
	}
	for wave := range waves {
		floor.Enemies = append(floor.Enemies, protocol.EnemySpawn{
			Tile: protocol.Tile{Column: 5 + wave, Row: 3}, Kind: protocol.EnemySlime, Wave: wave,
		})
	}
	return floor
}
