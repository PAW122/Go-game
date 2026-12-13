package server

import (
	"crypto/rand"
	"encoding/binary"
	"time"

	"game/internal/dungeon"
	"game/internal/protocol"
)

func (h *onlineHub) enterDungeon(player *onlinePlayer, roomID string) {
	room := player.room
	if room != nil {
		if roomID != room.id || room.world != protocol.WorldLobby {
			return
		}
		if room.host != player {
			player.showError("Only the host can start the dungeon")
			return
		}
	} else if roomID != "" {
		return
	}

	floor := generateDungeonFloor(player, 1)
	if floor == nil {
		return
	}
	newRoom := room == nil
	if newRoom {
		room = h.createRoom(player, time.Now())
	}
	for _, invite := range h.invites {
		if invite.from.room == room || invite.to.room == room {
			h.closeInvite(invite)
		}
	}
	h.switchRoomWorld(room, protocol.DungeonWorld(floor.Level), floor)
	if newRoom {
		h.broadcastPresence()
	}
}

func (h *onlineHub) advanceDungeon(player *onlinePlayer, roomID, world string) {
	room := player.room
	if room == nil || room.dungeon == nil || roomID != room.id || world != room.world {
		return
	}
	if room.host != player && room.host.combat.vitals.HP > 0 {
		player.showError("Only the host can open the next floor")
		return
	}
	if player.combat.vitals.HP == 0 || !room.dungeonPausedAt.IsZero() {
		return
	}
	if !atDungeonExit(player.position, room.dungeon.Exit) {
		player.showError("Move closer to the next floor portal")
		return
	}
	if room.refreshDungeonDoors() {
		h.broadcastDungeonCombat(room, room.dungeonTime(time.Now()))
	}
	if reason := room.dungeonPortalBlockReason(); reason != "" {
		player.showError(reason)
		return
	}
	if floor := generateDungeonFloor(player, room.dungeon.Level+1); floor != nil {
		h.switchRoomWorld(room, protocol.DungeonWorld(floor.Level), floor)
	}
}

func generateDungeonFloor(player *onlinePlayer, level int) *protocol.DungeonFloor {
	var seed [8]byte
	if _, err := rand.Read(seed[:]); err != nil {
		player.showError("Could not generate the dungeon floor")
		return nil
	}
	partySize := 1
	if room := player.room; room != nil {
		// Players in their reconnect grace period are still part of the room.
		partySize = len(room.members)
	}
	return dungeon.GenerateForParty(int64(binary.LittleEndian.Uint64(seed[:])), level, partySize)
}

func dungeonPositionWalkable(floor *protocol.DungeonFloor, x, y float32) bool {
	if !floor.ContainsPosition(x, y) {
		return false
	}
	column, row := int(x/protocol.TileSize), int(y/protocol.TileSize)
	return floor.Tiles[row*floor.Width+column] == '.'
}

func atDungeonExit(position protocol.PlayerState, exit protocol.Tile) bool {
	if position.ID == "" {
		return false
	}
	x := float32(exit.Column*protocol.TileSize + protocol.TileSize/2)
	y := float32(exit.Row*protocol.TileSize + protocol.TileSize/2)
	dx, dy := position.X-x, position.Y-y
	// Allow for the gap between the latest position update and the portal interaction.
	const radius = 3 * protocol.TileSize
	return dx*dx+dy*dy <= radius*radius
}
