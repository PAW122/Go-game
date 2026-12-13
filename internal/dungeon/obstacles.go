package dungeon

import (
	"math/rand/v2"

	"game/internal/protocol"
)

func placeDungeonObstacles(random *rand.Rand, floor *protocol.DungeonFloor, rooms []room) []protocol.DungeonObstacle {
	blocked := make(map[protocol.Tile]bool, len(floor.Crates)+len(floor.Doors))
	for _, tile := range floor.Crates {
		blocked[tile] = true
	}
	for _, door := range floor.Doors {
		blocked[door.Tile] = true
	}
	enemies := make(map[protocol.Tile]bool, len(floor.Enemies))
	waterReserved := make(map[protocol.Tile]bool)
	const enemyClearance = 2
	for _, enemy := range floor.Enemies {
		enemies[enemy.Tile] = true
		for row := enemy.Tile.Row - enemyClearance; row <= enemy.Tile.Row+enemyClearance; row++ {
			for column := enemy.Tile.Column - enemyClearance; column <= enemy.Tile.Column+enemyClearance; column++ {
				waterReserved[protocol.Tile{Column: column, Row: row}] = true
			}
		}
	}

	var candidates []int
	for _, index := range random.Perm(len(rooms)) {
		area := rooms[index]
		if area.contains(floor.Spawn) || area.contains(floor.Exit) || roomHasFeature(floor, index) ||
			(floor.Layout == protocol.DungeonLayoutCastle && index == 0) {
			continue
		}
		candidates = append(candidates, index)
	}

	waterRooms := make(map[int]bool)
	var obstacles []protocol.DungeonObstacle
	for _, kind := range [...]protocol.DungeonObstacleKind{protocol.ObstacleWater, protocol.ObstacleSpikes} {
		reserved := enemies
		if kind == protocol.ObstacleWater {
			reserved = waterReserved
		}
		for _, index := range candidates {
			if kind == protocol.ObstacleWater && len(waterRooms) >= len(candidates)/2 {
				break
			}
			if waterRooms[index] {
				continue
			}
			patch, found := chooseObstaclePatch(random, floor, rooms[index], kind, blocked, reserved)
			if !found || len(obstacles)+patch.width*patch.height > protocol.MaxDungeonObstacles {
				continue
			}
			for row := patch.top; row < patch.top+patch.height; row++ {
				for column := patch.left; column < patch.left+patch.width; column++ {
					tile := protocol.Tile{Column: column, Row: row}
					blocked[tile] = true
					obstacles = append(obstacles, protocol.DungeonObstacle{Tile: tile, Kind: kind})
				}
			}
			if kind == protocol.ObstacleWater {
				waterRooms[index] = true
			}
		}
	}
	return obstacles
}

func chooseObstaclePatch(random *rand.Rand, floor *protocol.DungeonFloor, area room, kind protocol.DungeonObstacleKind,
	blocked, reserved map[protocol.Tile]bool,
) (room, bool) {
	width, height := obstacleDimensions(random, kind)
	sizes := [][2]int{{width, height}, {height, width}}
	if kind == protocol.ObstacleWater {
		sizes = append(sizes, [2]int{3, 1}, [2]int{1, 3}, [2]int{2, 1}, [2]int{1, 2})
	} else {
		sizes = append(sizes, [2]int{2, 2})
	}
	for _, size := range sizes {
		if patch, found := findObstaclePatch(random, floor, area, size[0], size[1], blocked, reserved); found {
			return patch, true
		}
	}
	return room{}, false
}

func obstacleDimensions(random *rand.Rand, kind protocol.DungeonObstacleKind) (width, height int) {
	width, height = 2+random.IntN(2), 2
	if kind == protocol.ObstacleWater {
		width, height = 3+random.IntN(2), 1
		if random.IntN(3) == 0 {
			height = 2
		}
	}
	if random.IntN(2) == 0 {
		width, height = height, width
	}
	return width, height
}

func findObstaclePatch(random *rand.Rand, floor *protocol.DungeonFloor, area room, width, height int,
	blocked, reserved map[protocol.Tile]bool,
) (room, bool) {
	// The perimeter and its gates stay clear. The next tile inside the room is
	// a bypass even when enemies are restricted to the room interior.
	const inset = 2
	columns, rows := area.width-2*inset-width+1, area.height-2*inset-height+1
	if columns <= 0 || rows <= 0 {
		return room{}, false
	}
	positions := columns * rows
	start := random.IntN(positions)
	for step := range positions {
		index := (start + step) % positions
		patch := room{left: area.left + inset + index%columns, top: area.top + inset + index/columns,
			width: width, height: height}
		if obstaclePatchFits(floor, patch, blocked, reserved) {
			return patch, true
		}
	}
	return room{}, false
}

func obstaclePatchFits(floor *protocol.DungeonFloor, patch room, blocked, reserved map[protocol.Tile]bool) bool {
	// The open ring replaces any path that would otherwise cross the patch.
	for row := patch.top - 1; row <= patch.top+patch.height; row++ {
		for column := patch.left - 1; column <= patch.left+patch.width; column++ {
			tile := protocol.Tile{Column: column, Row: row}
			if blocked[tile] || !floor.Walkable(tile) || (reserved[tile] && patch.contains(tile)) {
				return false
			}
		}
	}
	return true
}
