package server

import (
	"testing"
	"time"

	"game/internal/protocol"
)

func TestDungeonDoorsKeepPartyFromTrappingPlayersInThreshold(t *testing.T) {
	room := dungeonDoorTestRoom()
	host, guest := room.host, room.members["guest"]
	gate := room.dungeon.Doors[0].Tile
	setDungeonDoorTestPosition(host, protocol.Tile{Column: 4, Row: 3})
	setDungeonDoorTestPosition(guest, gate)
	if room.refreshDungeonDoors() || !room.dungeonWalkable(gate) {
		t.Fatal("the room sealed while a player stood in the doorway")
	}
	setDungeonDoorTestPosition(guest, protocol.Tile{Column: 4, Row: 3})
	if !room.refreshDungeonDoors() || room.dungeonWalkable(gate) || !room.combat.doors.closedRooms[0] {
		t.Fatal("room did not seal when both players reached the interior")
	}
	x, y := combatTileCenter(gate).x, combatTileCenter(gate).y
	if room.dungeonPositionWalkable(float32(x), float32(y)) {
		t.Fatal("a closed gate accepts player movement")
	}
	from, target := combatTileCenter(protocol.Tile{Column: 2, Row: 3}), combatTileCenter(protocol.Tile{Column: 4, Row: 3})
	if room.dungeonLineClear(from, target.x-from.x, 0, target.x-from.x) {
		t.Fatal("a closed gate allows line of sight")
	}

	guest.session = nil
	if room.refreshDungeonDoors() {
		t.Fatal("room reopened while the host was still fighting")
	}
	host.combat.vitals.HP = 0
	if !room.refreshDungeonDoors() || !room.dungeonWalkable(gate) {
		t.Fatal("room stayed sealed after the remaining player was defeated")
	}
	guest.session = &onlineSession{}
	if !room.refreshDungeonDoors() || room.dungeonWalkable(gate) {
		t.Fatal("a returning living player did not resume the encounter")
	}
	room.combat.enemyHP[0] = 0
	if !room.refreshDungeonDoors() || !room.dungeonWalkable(gate) {
		t.Fatal("doors stayed closed after the enemies were defeated")
	}
}

func TestDungeonPortalWaitsForLockedPartyAfterClearingAnEncounter(t *testing.T) {
	room := dungeonDoorTestRoom()
	setDungeonDoorTestPosition(room.host, room.dungeon.Exit)
	if reason := room.dungeonPortalBlockReason(); reason != "Clear at least one combat room before using the portal" {
		t.Fatalf("portal rejected initial state for reason %q", reason)
	}
	room.combat.enemyHP[0] = 0
	guest := room.members["guest"]
	setDungeonDoorTestPosition(guest, protocol.Tile{Column: 10, Row: 3})
	room.refreshDungeonDoors()
	if reason := room.dungeonPortalBlockReason(); reason != "Clear the locked rooms before using the portal" {
		t.Fatalf("portal did not wait for locked teammate: %q", reason)
	}
	room.combat.enemyHP[1] = 0
	room.refreshDungeonDoors()
	if reason := room.dungeonPortalBlockReason(); reason != "" {
		t.Fatalf("portal blocked a safe party: %q", reason)
	}
}

func TestOnlineDungeonDoorsSealBlockMovementAndReopenAfterAxeKill(t *testing.T) {
	address, hub := onlineTestServer(t, reconnectGrace)
	host, identity := onlineConnect(t, address, "Ada", "")
	guest, peer := onlineConnect(t, address, "Jan", "")
	joined := onlineJoinRoom(t, host, identity.ID, guest, peer.ID)
	floor := dungeonDoorTestRoom().dungeon
	hub.mu.Lock()
	hub.switchRoomWorld(hub.players[identity.ID].room, protocol.DungeonWorld(1), floor)
	hub.mu.Unlock()
	first := readDungeonFloor(t, host, 1)
	readDungeonFloor(t, guest, 1)

	inside := combatTileCenter(protocol.Tile{Column: 4, Row: 3})
	sendOnline(t, host, onlinePosition(joined.Room, first.World, float32(inside.x), float32(inside.y), false))
	readOnlineUntil(t, host, dungeonDoorCombatHasState(true))
	readOnlineUntil(t, guest, dungeonDoorCombatHasState(true))

	outside := combatTileCenter(floor.Spawn)
	time.Sleep(messageInterval)
	sendOnline(t, host, onlinePosition(joined.Room, first.World, float32(outside.x), float32(outside.y), false))
	correction := readOnlineAction(t, host, protocol.ActionDungeonPositionCorrected)
	if correction.ID != identity.ID || correction.Room != joined.Room || correction.World != first.World ||
		correction.X != float32(inside.x) || correction.Y != float32(inside.y) || correction.Seq == 0 {
		t.Fatalf("server did not correct predicted movement: %+v", correction)
	}
	sendOnline(t, host, protocol.Message{Action: "heartbeat", ClientTime: 123})
	readOnlineAction(t, host, "heartbeat")
	hub.mu.Lock()
	accepted := hub.players[identity.ID].position
	hub.mu.Unlock()
	if accepted.X != float32(inside.x) || accepted.Y != float32(inside.y) {
		t.Fatal("server accepted movement jumping out of the locked room")
	}

	target := combatTileCenter(floor.Enemies[0].Tile)
	sendOnline(t, host, protocol.Message{
		Action: protocol.ActionDungeonUse, Room: joined.Room, World: first.World,
		Item: protocol.ItemAxe, X: float32(target.x), Y: float32(target.y),
	})
	hostOpen := readOnlineUntil(t, host, dungeonDoorCombatHasState(false))
	guestOpen := readOnlineUntil(t, guest, dungeonDoorCombatHasState(false))
	if hostOpen.Combat.EnemyHP[0] != 0 || guestOpen.Combat.EnemyHP[0] != 0 {
		t.Fatal("the rooms reopened before both players saw the enemy defeated")
	}
}

func dungeonDoorCombatHasState(closed bool) func(protocol.Message) bool {
	return func(message protocol.Message) bool {
		return message.Action == protocol.ActionDungeonCombat && message.Combat != nil &&
			len(message.Combat.ClosedRooms) > 0 && message.Combat.ClosedRooms[0] == closed
	}
}

func dungeonDoorTestRoom() *onlineRoom {
	const width, height = 16, 7
	floor := &protocol.DungeonFloor{
		Width: width, Height: height,
		Tiles: "################" +
			"################" +
			"###....##....###" +
			"#..............#" +
			"###....##....###" +
			"################" +
			"################",
		Level: 1,
		Spawn: protocol.Tile{Column: 1, Row: 3},
		Exit:  protocol.Tile{Column: 14, Row: 3},
		Rooms: []protocol.DungeonRoom{
			{Column: 3, Row: 2, Width: 4, Height: 3},
			{Column: 9, Row: 2, Width: 4, Height: 3},
		},
		Enemies: []protocol.EnemySpawn{
			{Tile: protocol.Tile{Column: 5, Row: 3}, Kind: protocol.EnemySlime},
			{Tile: protocol.Tile{Column: 11, Row: 3}, Kind: protocol.EnemySkeleton},
		},
		Doors: []protocol.DungeonDoor{
			{Tile: protocol.Tile{Column: 3, Row: 3}, Room: 0},
			{Tile: protocol.Tile{Column: 6, Row: 3}, Room: 0},
			{Tile: protocol.Tile{Column: 9, Row: 3}, Room: 1},
			{Tile: protocol.Tile{Column: 12, Row: 3}, Room: 1},
		},
	}
	room := &onlineRoom{world: protocol.DungeonWorld(1), members: make(map[string]*onlinePlayer)}
	for _, id := range []string{"host", "guest"} {
		player := &onlinePlayer{id: id, room: room, session: &onlineSession{}}
		room.members[id] = player
		setDungeonDoorTestPosition(player, floor.Spawn)
	}
	room.host = room.members["host"]
	room.setDungeonCombat(floor)
	room.dungeon = floor
	return room
}

func setDungeonDoorTestPosition(player *onlinePlayer, tile protocol.Tile) {
	center := combatTileCenter(tile)
	player.position = protocol.PlayerState{ID: player.id, X: float32(center.x), Y: float32(center.y), World: player.room.world}
}
