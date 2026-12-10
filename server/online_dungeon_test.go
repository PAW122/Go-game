package server

import (
	"reflect"
	"slices"
	"testing"

	"game/internal/dungeon"
	"game/internal/protocol"

	"github.com/gorilla/websocket"
)

func TestSoloDungeonStartsAResumableRoomAndAdvances(t *testing.T) {
	address, hub := onlineTestServer(t, reconnectGrace)
	player, identity := onlineConnect(t, address, "Ala", "")
	if initial := readOnlineAction(t, player, "room"); initial.Room != "" {
		t.Fatal("the room should be created when entering the dungeon")
	}

	sendOnline(t, player, protocol.Message{Action: "dungeon_enter"})
	first := readDungeonFloor(t, player, 1)
	if first.Host != identity.ID || len(first.Players) != 1 {
		t.Fatalf("solo dungeon room has host %q and %d players", first.Host, len(first.Players))
	}

	other, secondIdentity := onlineConnect(t, address, "Jan", "")
	sendOnline(t, other, protocol.Message{Action: "dungeon_enter"})
	independent := readDungeonFloor(t, other, 1)
	if independent.Room == first.Room || independent.Host != secondIdentity.ID {
		t.Fatal("players entering separately should get separate rooms")
	}

	if err := player.Close(); err != nil {
		t.Fatal(err)
	}
	resumed, restoredIdentity := onlineConnect(t, address, "Ala", identity.Token)
	restored := readDungeonFloor(t, resumed, 1)
	if restoredIdentity.ID != identity.ID || restored.Room != first.Room || !reflect.DeepEqual(restored.Dungeon, first.Dungeon) {
		t.Fatal("reconnecting changed the dungeon room or map")
	}

	next := protocol.Message{Action: "dungeon_next", Room: first.Room, World: first.World}
	sendOnline(t, resumed, next)
	if rejected := readOnlineAction(t, resumed, "error"); rejected.Text != "Move closer to the next floor portal" {
		t.Fatalf("unexpected portal rejection: %q", rejected.Text)
	}
	sendDungeonExitPosition(t, resumed, first)
	sendOnline(t, resumed, next)
	if rejected := readOnlineAction(t, resumed, "error"); rejected.Text != "Clear at least one combat room before using the portal" {
		t.Fatalf("the portal should reject a floor with no cleared rooms, got %q", rejected.Text)
	}
	clearDungeonEncounterForTest(t, hub, first.Room, -1)
	sendOnline(t, resumed, next)
	second := readDungeonFloor(t, resumed, 2)
	if second.Room != first.Room || second.World == first.World || len(second.States) != 0 {
		t.Fatal("the second floor should keep the room and reset positions")
	}

	sendOnline(t, resumed, next)
	sendOnline(t, resumed, protocol.Message{Action: "heartbeat", ClientTime: 1234})
	readOnlineUntil(t, resumed, func(message protocol.Message) bool {
		if message.Action == "room" || message.Action == "error" {
			t.Fatalf("stale portal request affected floor two: %s", message.Action)
		}
		return message.Action == "heartbeat"
	})

	sendOnline(t, resumed, protocol.Message{Action: "world", Room: first.Room, World: protocol.WorldLobby})
	back := readOnlineAction(t, resumed, "room")
	if back.World != protocol.WorldLobby || back.Dungeon != nil {
		t.Fatal("returning to the lobby should clear the dungeon map")
	}
}

func TestSharedDungeonSynchronizesFloorForAllMembers(t *testing.T) {
	address, hub := onlineTestServer(t, reconnectGrace)
	host, hostIdentity := onlineConnect(t, address, "Ala", "")
	guest, guestIdentity := onlineConnect(t, address, "Jan", "")
	lobby := onlineJoinRoom(t, host, hostIdentity.ID, guest, guestIdentity.ID)

	enter := protocol.Message{Action: "dungeon_enter", Room: lobby.Room}
	sendOnline(t, guest, enter)
	readOnlineAction(t, guest, "error")
	sendOnline(t, host, enter)
	first := readDungeonFloor(t, host, 1)
	peerFirst := readDungeonFloor(t, guest, 1)
	if first.Room != lobby.Room || peerFirst.Room != first.Room || !reflect.DeepEqual(peerFirst.Dungeon, first.Dungeon) {
		t.Fatal("host and guest should receive the same first floor in their room")
	}
	if first.Dungeon.Layout != protocol.DungeonLayoutClassic {
		t.Errorf("first floor layout = %q, want classic", first.Dungeon.Layout)
	}
	solo := dungeon.Generate(first.Dungeon.Seed, first.Dungeon.Level)
	if len(first.Dungeon.Enemies) <= len(solo.Enemies) {
		t.Errorf("two-player floor has %d enemies, solo floor has %d", len(first.Dungeon.Enemies), len(solo.Enemies))
	}

	next := protocol.Message{Action: "dungeon_next", Room: first.Room, World: first.World}
	sendOnline(t, guest, next)
	if rejected := readOnlineAction(t, guest, "error"); rejected.Text != "Only the host can open the next floor" {
		t.Fatalf("guest portal interaction should be rejected, got %q", rejected.Text)
	}
	sendDungeonExitPosition(t, host, first)
	clearDungeonEncounterForTest(t, hub, first.Room, -1)
	sendOnline(t, host, next)
	second := readDungeonFloor(t, host, 2)
	peerSecond := readDungeonFloor(t, guest, 2)
	if peerSecond.Room != second.Room || !reflect.DeepEqual(peerSecond.Dungeon, second.Dungeon) || second.Dungeon.Seed == first.Dungeon.Seed {
		t.Fatal("host and guest should receive the same newly seeded second floor")
	}
	if second.Dungeon.Layout != protocol.DungeonLayoutCastle {
		t.Errorf("second floor layout = %q, want castle", second.Dungeon.Layout)
	}
}

func clearDungeonEncounterForTest(t *testing.T, hub *onlineHub, roomID string, enemyIndex int) {
	t.Helper()
	hub.mu.Lock()
	defer hub.mu.Unlock()
	room := hub.rooms[roomID]
	if room == nil || room.combat == nil || len(room.combat.doors.rooms) == 0 {
		t.Fatal("test floor has no combat encounter")
	}
	for _, encounter := range room.combat.doors.rooms {
		if enemyIndex < 0 || slices.Contains(encounter.enemies, enemyIndex) {
			for _, index := range encounter.enemies {
				room.combat.enemyHP[index] = 0
			}
			if len(room.combat.doors.waves) > 0 {
				room.combat.doors.waves[encounter.room] = room.dungeon.Rooms[encounter.room].Waves
			}
			room.refreshDungeonDoors()
			return
		}
	}
	t.Fatal("test enemy is not part of a combat encounter")
}

func readDungeonFloor(t *testing.T, conn *websocket.Conn, level int) protocol.Message {
	t.Helper()
	message := readOnlineUntil(t, conn, func(message protocol.Message) bool {
		return message.Action == "room" && message.World == protocol.DungeonWorld(level)
	})
	if !message.Dungeon.Valid() || message.Dungeon.Level != level || message.Room == "" {
		t.Fatalf("invalid room snapshot for dungeon floor %d", level)
	}
	return message
}

func sendDungeonExitPosition(t *testing.T, conn *websocket.Conn, message protocol.Message) {
	t.Helper()
	exit := message.Dungeon.Exit
	x := float32(exit.Column*protocol.TileSize + protocol.TileSize/2)
	y := float32(exit.Row*protocol.TileSize + protocol.TileSize/2)
	sendOnline(t, conn, onlinePosition(message.Room, message.World, x, y, false))
	readOnlineAction(t, conn, "animation")
}
