package server

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"game/internal/protocol"
)

const (
	maxRoomMessages = 30
	chatInterval    = 350 * time.Millisecond
)

type onlineRoom struct {
	id, world            string
	host                 *onlinePlayer
	members              map[string]*onlinePlayer
	musicEpoch           int64
	chat                 []protocol.Message
	dungeon              *protocol.DungeonFloor
	combat               *dungeonCombat
	projectileSequence   uint64
	dungeonPausedAt      time.Time
	dungeonPauseDuration time.Duration
}

func (h *onlineHub) createRoom(host *onlinePlayer, now time.Time) *onlineRoom {
	h.nextRoom++
	room := &onlineRoom{
		id:         fmt.Sprintf("room-%d", h.nextRoom),
		world:      protocol.WorldLobby,
		host:       host,
		members:    map[string]*onlinePlayer{host.id: host},
		musicEpoch: now.UnixMilli(),
	}
	host.room = room
	h.rooms[room.id] = room
	return room
}

func (h *onlineHub) leaveRoom(player *onlinePlayer) bool {
	for _, invite := range h.invites {
		if invite.from == player || invite.to == player {
			h.closeInvite(invite)
		}
	}
	room := player.room
	if room == nil {
		return false
	}
	delete(room.members, player.id)
	player.room = nil
	player.position = protocol.PlayerState{}
	player.lastPosition = time.Time{}
	player.lastPositionCorrection = time.Time{}
	player.combat = dungeonPlayerCombat{}
	message := h.roomMessage(nil, time.Now())
	message.Discoveries = player.dungeonDiscoverySnapshot()
	player.send(message)
	if len(room.members) == 0 {
		room.setDungeonCombat(nil)
		delete(h.rooms, room.id)
		return true
	}
	if room.host == player {
		room.host = room.nextHost()
	}
	h.broadcastRoom(room, protocol.Message{Action: "player_left", ID: player.id, Room: room.id}, nil)
	h.broadcastRoomSnapshot(room)
	return true
}

func (r *onlineRoom) nextHost() *onlinePlayer {
	var host *onlinePlayer
	for _, player := range r.members {
		if host == nil || prefersHost(player, host) {
			host = player
		}
	}
	return host
}

func prefersHost(candidate, current *onlinePlayer) bool {
	candidateOnline := candidate.session != nil && !candidate.session.stopped
	currentOnline := current.session != nil && !current.session.stopped
	if candidateOnline != currentOnline {
		return candidateOnline
	}
	return candidate.id < current.id
}

func (h *onlineHub) setRoomWorld(player *onlinePlayer, world string) {
	room := player.room
	if room == nil {
		return
	}
	if room.host != player {
		player.showError("Only the host can switch the room map")
		return
	}
	if world == room.world || (world != protocol.WorldLobby && world != protocol.WorldPractice) {
		return
	}
	if room.dungeon != nil && (world != protocol.WorldLobby || player.combat.vitals.HP == 0 || !room.dungeonPausedAt.IsZero()) {
		return
	}
	h.switchRoomWorld(room, world, nil)
}

func (h *onlineHub) switchRoomWorld(room *onlineRoom, world string, floor *protocol.DungeonFloor) {
	room.setDungeonCombat(floor)
	room.world = world
	room.dungeon = floor
	room.musicEpoch = max(time.Now().UnixMilli(), room.musicEpoch+1)
	for _, member := range room.members {
		member.position = protocol.PlayerState{}
		member.lastPosition = time.Time{}
		member.lastPositionCorrection = time.Time{}
	}
	h.broadcastRoomSnapshot(room)
	h.scheduleDungeonCombat(room)
}

func (h *onlineHub) roomMessage(room *onlineRoom, now time.Time) protocol.Message {
	message := protocol.Message{Action: "room", ServerTime: now.UnixMilli()}
	if room == nil {
		return message
	}
	message.Room = room.id
	message.Host = room.host.id
	message.World = room.world
	message.Dungeon = room.dungeon
	if room.dungeon != nil {
		message.DungeonClock = room.dungeonClock()
	}
	message.MusicEpoch = room.musicEpoch
	message.Players = make([]protocol.Presence, 0, len(room.members))
	message.States = make([]protocol.PlayerState, 0, len(room.members))
	for _, player := range room.members {
		presence := player.presence()
		message.Players = append(message.Players, presence)
		if presence.Online && player.position.ID != "" {
			message.States = append(message.States, player.position)
		}
	}
	sort.Slice(message.Players, func(i, j int) bool { return message.Players[i].ID < message.Players[j].ID })
	sort.Slice(message.States, func(i, j int) bool { return message.States[i].ID < message.States[j].ID })
	return message
}

func (h *onlineHub) broadcastRoomSnapshot(room *onlineRoom) {
	h.sendRoomSnapshot(room, nil, time.Now())
}

// sendRoomSnapshot distributes shared floor data with each player's own vitals.
// The attaching player receives their snapshot as part of the initial messages.
func (h *onlineHub) sendRoomSnapshot(room *onlineRoom, attaching *onlinePlayer, now time.Time) protocol.Message {
	message := h.roomMessage(room, now)
	var combat protocol.DungeonCombat
	if room.combat != nil {
		if room.dungeonPausedAt.IsZero() {
			room.refreshDungeonDoors()
		}
		combat = room.dungeonCombatSnapshot(room.dungeonTime(now))
	}
	for _, member := range room.members {
		if member == attaching {
			continue
		}
		if room.combat != nil {
			message.Combat = member.combatSnapshot(combat)
		}
		message.Discoveries = member.dungeonDiscoverySnapshot()
		member.send(message)
	}
	if attaching != nil {
		if room.combat != nil {
			message.Combat = attaching.combatSnapshot(combat)
		}
		message.Discoveries = attaching.dungeonDiscoverySnapshot()
	}
	return message
}

func (h *onlineHub) broadcastRoom(room *onlineRoom, message protocol.Message, except *onlinePlayer) {
	for _, member := range room.members {
		if member != except {
			member.send(message)
		}
	}
}

func (h *onlineHub) updateRoomPosition(player *onlinePlayer, message protocol.Message) {
	room := player.room
	if room == nil || message.Room != room.id || message.World != room.world || message.Direction < 0 || message.Direction > 3 {
		return
	}
	if message.ControlSum != protocol.PositionChecksum(message.X, message.Y) {
		return
	}
	now := time.Now()
	ghost := room.dungeon != nil && player.combat.vitals.HP == 0
	previous := player.position
	if room.dungeon != nil && (!room.dungeonPausedAt.IsZero() || !room.dungeon.ContainsPosition(message.X, message.Y)) {
		return
	}
	if room.dungeon != nil && !ghost {
		if !dungeonPositionWalkable(room.dungeon, message.X, message.Y) {
			return
		}
		tile := dungeonPlayerTile(message.X, message.Y)
		_, water := room.dungeonMovementObstacle(previous, message.X, message.Y, protocol.ObstacleWater)
		if water || room.dungeonDoorClosed(tile) || room.crossesClosedDungeonRoom(previous, message.X, message.Y) {
			player.correctDungeonPosition(now)
			return
		}
		if room.crateAt(tile) >= 0 {
			return
		}
	}
	if now.Sub(player.lastPosition) < messageInterval {
		return
	}
	player.lastPosition = now
	player.sequence++
	milliseconds := now.UnixMilli()
	animationStart := player.position.AnimationStart
	phaseChanged := animationStart == 0 || player.position.Moving != message.Moving ||
		player.position.Direction != message.Direction || player.position.World != message.World
	if phaseChanged {
		animationStart = milliseconds
		player.send(protocol.Message{
			Action:         "animation",
			ID:             player.id,
			Room:           room.id,
			World:          room.world,
			Direction:      message.Direction,
			Seq:            player.sequence,
			ServerTime:     milliseconds,
			Moving:         message.Moving,
			AnimationStart: animationStart,
		})
	}
	player.position = protocol.PlayerState{
		ID:             player.id,
		World:          room.world,
		Direction:      message.Direction,
		X:              message.X,
		Y:              message.Y,
		PlayerFrame:    message.PlayerFrame,
		PlayerSrcX:     message.PlayerSrcX,
		PlayerSrcY:     message.PlayerSrcY,
		Seq:            player.sequence,
		ServerTime:     milliseconds,
		Moving:         message.Moving,
		Ghost:          ghost,
		AnimationStart: animationStart,
	}
	h.broadcastRoomPosition(player)
	if room.dungeon != nil && !ghost {
		dungeonNow := room.dungeonTime(now)
		hit := room.damagePlayerOnSpikes(player, previous, dungeonNow)
		if hit {
			h.stopDefeatedDungeonPlayer(player, dungeonNow)
		}
		if room.refreshDungeonDoors() || hit {
			h.broadcastDungeonCombat(room, dungeonNow)
		}
	}
}

func (h *onlineHub) broadcastRoomPosition(player *onlinePlayer) {
	position := player.position
	h.broadcastRoom(player.room, protocol.Message{
		Action:         "loop",
		ID:             player.id,
		Room:           player.room.id,
		World:          position.World,
		Direction:      position.Direction,
		X:              position.X,
		Y:              position.Y,
		PlayerFrame:    position.PlayerFrame,
		PlayerSrcX:     position.PlayerSrcX,
		PlayerSrcY:     position.PlayerSrcY,
		Seq:            position.Seq,
		ServerTime:     position.ServerTime,
		Moving:         position.Moving,
		Ghost:          position.Ghost,
		AnimationStart: position.AnimationStart,
	}, player)
}

func (h *onlineHub) sendRoomChat(player *onlinePlayer, text string) {
	room := player.room
	if room == nil {
		player.showError("Join a room before sending a chat message")
		return
	}
	now := time.Now()
	if now.Sub(player.lastChat) < chatInterval {
		return
	}
	player.lastChat = now
	text = strings.TrimSpace(text)
	if !validText(text, protocol.MaxChatRunes) {
		player.showError(fmt.Sprintf("Enter a chat message of 1–%d characters", protocol.MaxChatRunes))
		return
	}
	message := protocol.Message{
		Action: "chat", ID: player.id, Name: player.name, Room: room.id, World: room.world,
		Text: text, ServerTime: now.UnixMilli(),
	}
	if len(room.chat) == maxRoomMessages {
		copy(room.chat, room.chat[1:])
		room.chat = room.chat[:maxRoomMessages-1]
	}
	room.chat = append(room.chat, message)
	h.broadcastRoom(room, message, nil)
}
