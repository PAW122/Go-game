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

func TestDungeonWeaponsStopAtOpenAndClosedGates(t *testing.T) {
	for _, test := range []struct {
		name   string
		sealed bool
	}{{name: "open"}, {name: "closed", sealed: true}} {
		t.Run(test.name, func(t *testing.T) {
			room, player, floor := dungeonGateAttackTestRoom()
			if test.sealed {
				inside := &onlinePlayer{id: "inside", room: room, session: &onlineSession{outgoing: make(chan protocol.Message, 8)}}
				inside.combat.vitals = protocol.DefaultVitals()
				setDungeonDoorTestPosition(inside, protocol.Tile{Column: 3, Row: 4})
				room.members[inside.id] = inside
				if !room.refreshDungeonDoors() || !room.dungeonDoorClosed(floor.Doors[0].Tile) {
					t.Fatal("expected the room to seal")
				}
			}
			hub := &onlineHub{}
			hub.mu.Lock()
			defer hub.mu.Unlock()
			defer room.stopCombat()

			// Close enough to the threshold that the pistol grip or the enemy's upper sprite could overlap it.
			const gateEdge = 3 * protocol.TileSize
			player.position.X, player.position.Y = 72, gateEdge-2
			room.combat.enemies[0].position.y = 4*protocol.TileSize + 1
			message := protocol.Message{Room: room.id, World: room.world, X: 72, Y: 96, Item: protocol.ItemAxe}
			hub.useDungeonItem(player, message)
			attack := readProjectileMessage(t, player).Attack
			if attack == nil || attack.ToY != gateEdge {
				t.Fatalf("axe did not end at the gate: %+v", attack)
			}
			for _, point := range attack.Sweep {
				if point.Y > gateEdge {
					t.Fatalf("axe sweep passed through the gate: %+v", point)
				}
			}
			player.combat.nextUse = time.Time{}
			message.Item = protocol.ItemPistol
			hub.useDungeonItem(player, message)
			shot := readProjectileMessage(t, player).Projectile
			if shot == nil || shot.FromY != player.position.Y || shot.ToY != gateEdge {
				t.Fatalf("pistol skipped the threshold or advertised a shot through it: %+v", shot)
			}
			hub.advanceDungeonProjectiles(room, time.Now().Add(time.Second))
			impact := readProjectileMessage(t, player).Impact
			if impact == nil || impact.Enemy || impact.Y != gateEdge || room.combat.enemyHP[0] != floor.EnemyMaxHP(protocol.EnemySkeleton) {
				t.Fatalf("attack crossed the gate: impact %+v, enemy HP %d", impact, room.combat.enemyHP[0])
			}
		})
	}
}

func TestDungeonWeaponCannotFireWhileStandingOnAnOpenGate(t *testing.T) {
	room, player, floor := dungeonGateAttackTestRoom()
	hub := &onlineHub{}
	setDungeonDoorTestPosition(player, floor.Doors[0].Tile)
	if room.refreshDungeonDoors() || room.dungeonDoorClosed(floor.Doors[0].Tile) {
		t.Fatal("a player in the doorway should leave the gate open")
	}
	message := protocol.Message{Room: room.id, World: room.world, X: 72, Y: 78}
	for _, item := range []protocol.ItemKind{protocol.ItemAxe, protocol.ItemPistol} {
		message.Item = item
		hub.useDungeonItem(player, message)
		if !player.combat.nextUse.IsZero() || len(player.session.outgoing) > 0 {
			t.Fatalf("%s activated from the doorway", item)
		}
	}

	inside := combatTileCenter(protocol.Tile{Column: 3, Row: 4})
	hub.updateRoomPosition(player, protocol.Message{
		Room: room.id, World: room.world, X: float32(inside.x), Y: float32(inside.y),
		ControlSum: protocol.PositionChecksum(float32(inside.x), float32(inside.y)),
	})
	if player.position.X != float32(inside.x) || !room.dungeonDoorClosed(floor.Doors[0].Tile) {
		t.Fatal("the player did not walk through the open gate and seal the room")
	}
	readProjectileMessage(t, player) // Animation state.
	readProjectileMessage(t, player) // Door state.
	message.Item = protocol.ItemAxe
	hub.useDungeonItem(player, message)
	if attack := readProjectileMessage(t, player).Attack; attack == nil || room.combat.enemyHP[0] >= floor.EnemyMaxHP(protocol.EnemySkeleton) {
		t.Fatalf("axe failed to hit inside the encounter: %+v", attack)
	}
}

func dungeonGateAttackTestRoom() (*onlineRoom, *onlinePlayer, *protocol.DungeonFloor) {
	room, player, floor := projectileTestRoom([]protocol.EnemySpawn{
		{Kind: protocol.EnemySkeleton, Tile: protocol.Tile{Column: 4, Row: 4}},
	})
	floor.Height = 8
	floor.Tiles = "################" +
		"#..............#" +
		"#..............#" +
		"####.###########" +
		"###....#########" +
		"###....#########" +
		"###....#########" +
		"################"
	floor.Rooms = []protocol.DungeonRoom{{Column: 3, Row: 3, Width: 4, Height: 4}}
	floor.Doors = []protocol.DungeonDoor{{Tile: protocol.Tile{Column: 4, Row: 3}, Room: 0, Horizontal: true}}
	room.setDungeonCombat(floor)
	return room, player, floor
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
