package server

import (
	"time"

	"game/internal/protocol"
)

func (r *onlineRoom) dungeonTime(now time.Time) time.Time {
	if !r.dungeonPausedAt.IsZero() {
		now = r.dungeonPausedAt
	}
	return now.Add(-r.dungeonPauseDuration)
}

func (r *onlineRoom) dungeonClock() *protocol.DungeonClock {
	clock := protocol.DungeonClock{PausedMillis: r.dungeonPauseDuration.Milliseconds()}
	if !r.dungeonPausedAt.IsZero() {
		clock.PausedAt = r.dungeonPausedAt.UnixMilli()
	}
	return &clock
}

func (h *onlineHub) setDungeonPaused(player *onlinePlayer, message protocol.Message, now time.Time) {
	room := player.room
	if room == nil || room.combat == nil || room.host != player || len(room.members) != 1 ||
		message.Room != room.id || message.World != room.world {
		return
	}
	paused := !room.dungeonPausedAt.IsZero()
	if message.Paused == paused {
		return
	}
	if message.Paused {
		room.dungeonPausedAt = now
		player.combat.bowDrawAt = time.Time{}
		room.stopCombat()
	} else {
		room.dungeonPauseDuration += now.Sub(room.dungeonPausedAt)
		room.dungeonPausedAt = time.Time{}
		h.scheduleDungeonCombat(room)
		h.scheduleDungeonProjectiles(room)
	}
	player.send(protocol.Message{
		Action: protocol.ActionDungeonPause, Room: room.id, World: room.world,
		DungeonClock: room.dungeonClock(),
	})
}
