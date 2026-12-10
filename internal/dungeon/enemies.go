package dungeon

import (
	"math/rand/v2"

	"game/internal/protocol"
)

func spawnEnemies(random *rand.Rand, floor *protocol.DungeonFloor, combatAreas []room, partySize int) []protocol.EnemySpawn {
	crates := make(map[protocol.Tile]struct{}, len(floor.Crates))
	for _, tile := range floor.Crates {
		crates[tile] = struct{}{}
	}
	castle := floor.Layout == protocol.DungeonLayoutCastle
	spawnGroups := make([][]protocol.Tile, 0, len(combatAreas)+1)
	for areaIndex, area := range combatAreas {
		if area.contains(floor.Spawn) || area.contains(floor.Exit) || roomHasFeature(floor, areaIndex) {
			continue
		}
		positions := enemyPositions(random, floor, area, crates)
		if len(positions) == 0 {
			continue
		}
		if castle && areaIndex == 0 && len(positions) > 1 {
			// The larger hall gets two groups in the round-robin allocation.
			middle := (len(positions) + 1) / 2
			spawnGroups = append(spawnGroups, positions[:middle], positions[middle:])
		} else {
			spawnGroups = append(spawnGroups, positions)
		}
	}
	random.Shuffle(len(spawnGroups), func(i, j int) {
		spawnGroups[i], spawnGroups[j] = spawnGroups[j], spawnGroups[i]
	})

	const enemiesPerPlayer, enemiesPerFloor = 10, 3
	extraPlayers := min(max(partySize, 1)-1, protocol.MaxDungeonEnemies/enemiesPerPlayer)
	depth := min(max(floor.Level, 1)-1, 8)
	soloEnemies := 30
	if castle {
		soloEnemies = 42
	} else {
		combatCount := min(len(spawnGroups), (len(spawnGroups)+len(floor.Features)+1)/2+extraPlayers+depth/3)
		spawnGroups = spawnGroups[:combatCount]
	}
	capacity := 0
	for _, positions := range spawnGroups {
		capacity += len(positions)
	}
	limit := protocol.MaxDungeonEnemies
	for _, feature := range floor.Features {
		if feature.Kind == protocol.FeatureChest {
			limit--
		}
	}
	count := min(capacity, limit, soloEnemies+enemiesPerPlayer*extraPlayers+enemiesPerFloor*depth)

	enemies := make([]protocol.EnemySpawn, 0, count)
	kinds := [...]string{protocol.EnemySlime, protocol.EnemySkeleton}
	// Fill each group in turn to distribute enemies across encounters.
	for slot := 0; len(enemies) < count; slot++ {
		for _, positions := range spawnGroups {
			if slot < len(positions) {
				enemies = append(enemies, protocol.EnemySpawn{Tile: positions[slot], Kind: kinds[random.IntN(len(kinds))]})
			}
			if len(enemies) == count {
				break
			}
		}
	}
	specialists := random.Perm(len(enemies))
	for _, group := range [...]struct {
		kind  string
		every int
	}{
		{protocol.EnemyArcher, 6}, {protocol.EnemyShotgunner, 10}, {protocol.EnemySniper, 12},
		{protocol.EnemyGunner, 12}, {protocol.EnemyHealer, 30}, {protocol.EnemyMeteorMage, 30},
	} {
		count := len(enemies) / group.every
		for _, index := range specialists[:count] {
			enemies[index].Kind = group.kind
		}
		specialists = specialists[count:]
	}
	return enemies
}

func (area room) contains(tile protocol.Tile) bool {
	return tile.Column >= area.left && tile.Column < area.left+area.width &&
		tile.Row >= area.top && tile.Row < area.top+area.height
}

func enemyPositions(random *rand.Rand, floor *protocol.DungeonFloor, area room, crates map[protocol.Tile]struct{}) []protocol.Tile {
	const clearance, spacing, portalClearance = 2, 3, 5
	// A grid with a randomized starting position keeps enemies far enough apart,
	// and the inset keeps the edges of combat areas clear for movement.
	firstColumn := area.left + clearance + random.IntN(spacing)
	firstRow := area.top + clearance + random.IntN(spacing)
	var positions []protocol.Tile
	for row := firstRow; row < area.top+area.height-clearance; row += spacing {
		for column := firstColumn; column < area.left+area.width-clearance; column += spacing {
			tile := protocol.Tile{Column: column, Row: row}
			if !nearTile(tile, floor.Spawn, portalClearance) && !nearTile(tile, floor.Exit, portalClearance) &&
				openAround(floor, tile, clearance, crates) {
				positions = append(positions, tile)
			}
		}
	}
	random.Shuffle(len(positions), func(i, j int) { positions[i], positions[j] = positions[j], positions[i] })
	return positions
}

func nearTile(tile, center protocol.Tile, radius int) bool {
	dx, dy := tile.Column-center.Column, tile.Row-center.Row
	return dx >= -radius && dx <= radius && dy >= -radius && dy <= radius
}

func openAround(floor *protocol.DungeonFloor, tile protocol.Tile, clearance int, blocked map[protocol.Tile]struct{}) bool {
	for row := tile.Row - clearance; row <= tile.Row+clearance; row++ {
		for column := tile.Column - clearance; column <= tile.Column+clearance; column++ {
			neighbor := protocol.Tile{Column: column, Row: row}
			if _, occupied := blocked[neighbor]; occupied || !floor.Walkable(neighbor) {
				return false
			}
		}
	}
	return true
}
