package dungeon

import (
	"math/rand/v2"

	"game/internal/protocol"
)

func spawnEnemies(random *rand.Rand, rooms []room, spawn, exit protocol.Tile) []protocol.EnemySpawn {
	eligible := make([]room, 0, len(rooms))
	for _, room := range rooms {
		center := room.center()
		if center != spawn && center != exit {
			eligible = append(eligible, room)
		}
	}
	random.Shuffle(len(eligible), func(i, j int) { eligible[i], eligible[j] = eligible[j], eligible[i] })
	combatRooms := eligible[:(len(eligible)+1)/2]

	var enemies []protocol.EnemySpawn
	const inset, spacing = 2, 3
	kinds := [...]string{protocol.EnemySlime, protocol.EnemySkeleton}
	for _, room := range combatRooms {
		// Jitter a grid of spawn points inside the room to leave doorways
		// clear and keep enemies spaced apart.
		firstColumn := room.left + inset + random.IntN(spacing)
		firstRow := room.top + inset + random.IntN(spacing)
		var positions []protocol.Tile
		for row := firstRow; row < room.top+room.height-inset; row += spacing {
			for column := firstColumn; column < room.left+room.width-inset; column += spacing {
				positions = append(positions, protocol.Tile{Column: column, Row: row})
			}
		}
		random.Shuffle(len(positions), func(i, j int) { positions[i], positions[j] = positions[j], positions[i] })

		const tilesPerExtraEnemy = 25
		area := room.width * room.height
		count := 2 + (area-minRoomSide*minRoomSide)/tilesPerExtraEnemy
		for _, tile := range positions[:count] {
			enemies = append(enemies, protocol.EnemySpawn{Tile: tile, Kind: kinds[random.IntN(len(kinds))]})
		}
	}
	return enemies
}
