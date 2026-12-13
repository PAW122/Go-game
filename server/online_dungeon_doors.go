package server

import (
	"time"

	"game/internal/protocol"
)

type dungeonDoors struct {
	byTile      map[protocol.Tile]int
	rooms       []dungeonEncounter
	closedRooms []bool
	waves       []int
}

type dungeonEncounter struct {
	room    int
	enemies []int
}

func newDungeonDoors(floor *protocol.DungeonFloor) dungeonDoors {
	if len(floor.Doors) == 0 {
		return dungeonDoors{}
	}
	doors := dungeonDoors{
		byTile:      make(map[protocol.Tile]int, len(floor.Doors)),
		closedRooms: make([]bool, len(floor.Rooms)),
	}
	hasDoor := make([]bool, len(floor.Rooms))
	for _, door := range floor.Doors {
		hasDoor[door.Room] = true
		doors.byTile[door.Tile] = door.Room
	}
	for index, present := range hasDoor {
		if !present {
			continue
		}
		encounter := dungeonEncounter{room: index}
		for enemyIndex, enemy := range floor.Enemies {
			if enemy.Kind != protocol.EnemyMimic && floor.Rooms[index].Contains(enemy.Tile) {
				encounter.enemies = append(encounter.enemies, enemyIndex)
			}
		}
		if len(encounter.enemies) > 0 {
			doors.rooms = append(doors.rooms, encounter)
			if floor.Rooms[index].Waves > 1 {
				if doors.waves == nil {
					doors.waves = make([]int, len(floor.Rooms))
				}
				doors.waves[index] = 1
			}
		}
	}
	return doors
}

func (r *onlineRoom) dungeonDoorClosed(tile protocol.Tile) bool {
	if r.combat == nil {
		return false
	}
	doors := &r.combat.doors
	room, found := doors.byTile[tile]
	return found && doors.closedRooms[room]
}

func (r *onlineRoom) crossesClosedDungeonRoom(previous protocol.PlayerState, x, y float32) bool {
	if r.combat == nil || previous.ID == "" {
		return false
	}
	return r.separatedByClosedDungeonRoom(dungeonPlayerTile(previous.X, previous.Y), dungeonPlayerTile(x, y))
}

func (r *onlineRoom) separatedByClosedDungeonRoom(from, to protocol.Tile) bool {
	if from == to {
		return false
	}
	for index, closed := range r.combat.doors.closedRooms {
		if closed {
			room := r.dungeon.Rooms[index]
			if room.Contains(from) != room.Contains(to) {
				return true
			}
		}
	}
	return false
}

// Encounter boundaries block attacks while their gates remain traversable when open.
func (r *onlineRoom) dungeonAttackRoom(tile protocol.Tile) int {
	for _, encounter := range r.combat.doors.rooms {
		if r.dungeon.Rooms[encounter.room].Contains(tile) {
			return encounter.room
		}
	}
	return -1
}

func (r *onlineRoom) dungeonAttackWalkable(room int, walkable func(protocol.Tile) bool) func(protocol.Tile) bool {
	return func(tile protocol.Tile) bool {
		return walkable(tile) && r.dungeonAttackCanReachTile(room, tile)
	}
}

func (r *onlineRoom) dungeonAttackCanReachTile(room int, tile protocol.Tile) bool {
	_, gate := r.combat.doors.byTile[tile]
	return !gate && r.dungeonAttackRoom(tile) == room
}

func (player *onlinePlayer) correctDungeonPosition(now time.Time) {
	const correctionInterval = 100 * time.Millisecond
	position := player.position
	if position.ID == "" || now.Sub(player.lastPositionCorrection) < correctionInterval {
		return
	}
	player.lastPositionCorrection = now
	player.send(protocol.Message{
		Action: protocol.ActionDungeonPositionCorrected, Room: player.room.id, World: player.room.world,
		ID: player.id, Seq: position.Seq, X: position.X, Y: position.Y, ServerTime: now.UnixMilli(),
	})
}

func (r *onlineRoom) refreshDungeonDoors() bool {
	if r.combat == nil {
		return false
	}
	doors := &r.combat.doors
	changed := false
	for _, encounter := range doors.rooms {
		alive := encounter.hasLivingEnemy(r.combat.enemyHP)
		pending := r.encounterHasNextWave(encounter.room)
		close := (alive || pending) && r.canSealDungeonRoom(encounter.room)
		if close && !alive {
			// Start the next wave before broadcasting either the deaths or the door state.
			next := doors.waves[encounter.room]
			for _, index := range encounter.enemies {
				spawn := r.dungeon.Enemies[index]
				if spawn.Wave == next {
					r.combat.enemyHP[index] = r.dungeon.EnemyMaxHP(spawn.Kind)
				}
			}
			doors.waves[encounter.room]++
			changed = true
		}
		if doors.closedRooms[encounter.room] != close {
			doors.closedRooms[encounter.room] = close
			changed = true
		}
	}
	return changed
}

func (r *onlineRoom) dungeonPortalBlockReason() string {
	if r.combat == nil || len(r.combat.doors.rooms) == 0 {
		return ""
	}
	clearedRoom := false
	for _, encounter := range r.combat.doors.rooms {
		if r.combat.doors.closedRooms[encounter.room] {
			return "Clear the locked rooms before using the portal"
		}
		if !encounter.hasLivingEnemy(r.combat.enemyHP) && !r.encounterHasNextWave(encounter.room) {
			clearedRoom = true
		}
	}
	if !clearedRoom {
		return "Clear at least one combat room before using the portal"
	}
	return ""
}

func (r *onlineRoom) encounterHasNextWave(index int) bool {
	waves := r.combat.doors.waves
	return len(waves) > 0 && waves[index] < r.dungeon.Rooms[index].Waves
}

func (encounter dungeonEncounter) hasLivingEnemy(hp []int) bool {
	for _, index := range encounter.enemies {
		if hp[index] > 0 {
			return true
		}
	}
	return false
}

func (r *onlineRoom) canSealDungeonRoom(index int) bool {
	room := r.dungeon.Rooms[index]
	occupied := false
	for _, player := range r.members {
		if player.session == nil || player.session.stopped || player.position.ID == "" || player.combat.vitals.HP == 0 {
			continue
		}
		tile := dungeonPlayerTile(player.position.X, player.position.Y)
		if !room.Contains(tile) {
			continue
		}
		if gateRoom, atGate := r.combat.doors.byTile[tile]; atGate && gateRoom == index {
			return false
		}
		occupied = true
	}
	return occupied
}

func dungeonPlayerTile(x, y float32) protocol.Tile {
	return protocol.Tile{Column: int(x / protocol.TileSize), Row: int(y / protocol.TileSize)}
}
