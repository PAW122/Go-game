package dungeon

import "game/internal/protocol"

func placeEncounterDoors(floor *protocol.DungeonFloor) []protocol.DungeonDoor {
	var doors []protocol.DungeonDoor
	for index, room := range floor.Rooms {
		if !roomHasEnemies(room, floor.Enemies) {
			continue
		}
		left, right := room.Column, room.Column+room.Width-1
		top, bottom := room.Row, room.Row+room.Height-1
		for row := top; row <= bottom; row++ {
			for column := left; column <= right; column++ {
				tile := protocol.Tile{Column: column, Row: row}
				if !floor.Walkable(tile) {
					continue
				}
				horizontal := (row == top && floor.Walkable(protocol.Tile{Column: column, Row: row - 1})) ||
					(row == bottom && floor.Walkable(protocol.Tile{Column: column, Row: row + 1}))
				vertical := (column == left && floor.Walkable(protocol.Tile{Column: column - 1, Row: row})) ||
					(column == right && floor.Walkable(protocol.Tile{Column: column + 1, Row: row}))
				if horizontal || vertical {
					doors = append(doors, protocol.DungeonDoor{Tile: tile, Room: index, Horizontal: horizontal})
				}
			}
		}
	}
	return doors
}

func roomHasEnemies(room protocol.DungeonRoom, enemies []protocol.EnemySpawn) bool {
	for _, enemy := range enemies {
		if enemy.Kind != protocol.EnemyMimic && room.Contains(enemy.Tile) {
			return true
		}
	}
	return false
}
