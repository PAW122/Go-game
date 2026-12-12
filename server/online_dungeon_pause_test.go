package server

import (
	"testing"
	"time"

	"game/internal/protocol"
)

func TestSoloDungeonPauseStopsTimersAndKeepsCombatTime(t *testing.T) {
	room, player, _ := projectileTestRoom(nil)
	room.host = player
	hub := &onlineHub{}
	hub.mu.Lock()
	defer hub.mu.Unlock()
	defer room.setDungeonCombat(nil)
	now := time.Now().Truncate(time.Millisecond)
	player.combat.vitals = protocol.Vitals{HP: 50, Potions: 1}
	player.combat.nextArmor = now.Add(500 * time.Millisecond)
	weapon, _ := protocol.Weapon(protocol.ItemPistol)
	hub.launchDungeonProjectile(player, protocol.ItemPistol, weapon, combatPoint{40, 40}, combatPoint{x: 1}, now)
	hub.scheduleDungeonCombat(room)
	if room.combat.timer == nil || room.combat.projectileTimer == nil {
		t.Fatal("test did not start both combat timers")
	}
	readProjectileMessage(t, player)
	message := protocol.Message{Action: protocol.ActionDungeonPause, Room: room.id, World: room.world, Paused: true}
	pausedAt := now.Add(100 * time.Millisecond)
	hub.handleDungeonPauseForTest(t, player, message, pausedAt)
	hub.scheduleDungeonCombat(room)
	hub.scheduleDungeonProjectiles(room)
	if room.combat.timer != nil || room.combat.projectileTimer != nil || len(room.combat.projectiles) != 1 {
		t.Fatal("pausing should stop both timers and preserve the projectile")
	}
	later := now.Add(10 * time.Second)
	if room.dungeonTime(later) != pausedAt || room.dungeonClock().Time(later.UnixMilli()) != pausedAt.UnixMilli() {
		t.Fatal("dungeon time elapsed during pause")
	}
	hub.useDungeonItem(player, protocol.Message{Room: room.id, World: room.world, Item: protocol.ItemHealingPotion})
	hub.updateRoomPosition(player, onlinePosition(room.id, room.world, 60, 40, true))
	if player.combat.vitals.HP != 50 || player.position.X != 40 {
		t.Fatal("the paused player changed vitals or position")
	}
	message.Paused = false
	hub.handleDungeonPauseForTest(t, player, message, later)
	if room.combat.timer == nil || room.combat.projectileTimer == nil {
		t.Fatal("resuming should restart both timers")
	}
	if room.dungeonTime(later) != pausedAt || room.dungeonClock().Time(later.UnixMilli()) != pausedAt.UnixMilli() ||
		player.combat.recoverArmor(room.dungeonTime(later)) {
		t.Fatal("the time spent paused should not advance regeneration or projectiles")
	}
}

func (h *onlineHub) handleDungeonPauseForTest(t *testing.T, player *onlinePlayer, message protocol.Message, now time.Time) {
	t.Helper()
	h.setDungeonPaused(player, message, now)
	select {
	case ack := <-player.session.outgoing:
		if ack.Action != protocol.ActionDungeonPause || ack.DungeonClock == nil || (ack.DungeonClock.PausedAt != 0) != message.Paused {
			t.Fatalf("unexpected pause response: %+v", ack)
		}
	default:
		t.Fatal("server did not acknowledge a change to the pause state")
	}
}

func TestSharedDungeonGhostFliesThroughWallsWithoutInteracting(t *testing.T) {
	address, hub := onlineTestServer(t, reconnectGrace)
	host, identity := onlineConnect(t, address, "Ada", "")
	guest, peer := onlineConnect(t, address, "Jan", "")
	joined := onlineJoinRoom(t, host, identity.ID, guest, peer.ID)
	floor := dungeonDoorTestRoom().dungeon
	hub.mu.Lock()
	player := hub.players[identity.ID]
	room := player.room
	hub.switchRoomWorld(room, protocol.DungeonWorld(1), floor)
	hub.mu.Unlock()
	first := readDungeonFloor(t, host, 1)
	readDungeonFloor(t, guest, 1)

	sendOnline(t, host, protocol.Message{Action: protocol.ActionDungeonPause, Room: joined.Room, World: first.World, Paused: true})
	sendDungeonExitPosition(t, host, first)
	hub.mu.Lock()
	paused := !room.dungeonPausedAt.IsZero()
	player.combat.vitals.HP = 0
	hub.stopDefeatedDungeonPlayer(player, time.Now())
	hub.mu.Unlock()
	if paused {
		t.Fatal("the host paused a shared game")
	}
	stopped := readOnlineUntil(t, guest, func(message protocol.Message) bool { return message.Action == "loop" && message.Ghost })
	if stopped.ID != identity.ID || stopped.Moving {
		t.Fatalf("unexpected ghost state after death: %+v", stopped)
	}

	time.Sleep(messageInterval)
	wall := combatTileCenter(protocol.Tile{Column: 7, Row: 2})
	sendOnline(t, host, onlinePosition(joined.Room, first.World, float32(wall.x), float32(wall.y), true))
	flown := readOnlineUntil(t, guest, func(message protocol.Message) bool { return message.Action == "loop" && message.Moving })
	if !flown.Ghost || flown.X != float32(wall.x) || flown.Y != float32(wall.y) {
		t.Fatalf("ghost position through a wall did not synchronize: %+v", flown)
	}

	time.Sleep(messageInterval)
	sendOnline(t, host, onlinePosition(joined.Room, first.World, -1, float32(wall.y), true))
	sendOnline(t, host, protocol.Message{Action: protocol.ActionDungeonUse, Room: first.Room, World: first.World, Item: protocol.ItemPistol, X: 180, Y: 40})
	sendOnline(t, host, protocol.Message{Action: "heartbeat", ClientTime: 123})
	readOnlineAction(t, host, "heartbeat")
	hub.mu.Lock()
	position := player.position
	projectiles, nextUse := len(room.combat.projectiles), player.combat.nextUse
	hub.mu.Unlock()
	if position.X != flown.X || projectiles != 0 || !nextUse.IsZero() {
		t.Fatalf("the ghost moved out of bounds or used a weapon: %+v", position)
	}

	sendDungeonExitPosition(t, host, first)
	clearDungeonEncounterForTest(t, hub, room.id, -1)
	next := protocol.Message{Action: "dungeon_next", Room: first.Room, World: first.World}
	sendOnline(t, host, next)
	sendOnline(t, host, protocol.Message{Action: "chat", Room: first.Room, Text: "Watching the portal"})
	readOnlineAction(t, host, "chat")
	hub.mu.Lock()
	current := room.dungeon
	hub.mu.Unlock()
	if current != floor {
		t.Fatal("the ghost opened the portal")
	}
	sendDungeonExitPosition(t, guest, first)
	sendOnline(t, guest, next)
	if snapshot := readDungeonFloor(t, host, 2); snapshot.Combat.Vitals.HP != 0 {
		t.Fatal("the host stopped spectating when the guest advanced")
	}
	readDungeonFloor(t, guest, 2)
}
