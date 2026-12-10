package client

import "game/internal/protocol"

type minimapRun struct {
	row, start, end int
}

type dungeonMinimap struct {
	width, height int
	roomByTile    []int
	roomsSeen     []bool
	tilesSeen     []bool
	visibleRuns   []minimapRun
	lastTile      protocol.Tile
	fullyRevealed bool
}

func (m *dungeonMinimap) reset(floor *protocol.DungeonFloor) {
	*m = dungeonMinimap{
		width: floor.Width, height: floor.Height,
		roomByTile: make([]int, len(floor.Tiles)),
		roomsSeen:  make([]bool, len(floor.Rooms)+1),
		tilesSeen:  make([]bool, len(floor.Tiles)),
		lastTile:   protocol.Tile{Column: -1, Row: -1},
	}
	// Room zero represents corridors and floors without room metadata.
	m.roomsSeen[0] = true
	for index, room := range floor.Rooms {
		for row := room.Row; row < room.Row+room.Height; row++ {
			for column := room.Column; column < room.Column+room.Width; column++ {
				m.roomByTile[row*m.width+column] = index + 1
			}
		}
	}
}

func (m *dungeonMinimap) discover(floor *protocol.DungeonFloor, tile protocol.Tile) {
	if m.fullyRevealed || tile == m.lastTile || !floor.Walkable(tile) {
		return
	}
	m.lastTile = tile
	roomNumber := m.roomByTile[tile.Row*m.width+tile.Column]
	newRoom := !m.roomsSeen[roomNumber]
	if newRoom {
		m.roomsSeen[roomNumber] = true
		room := floor.Rooms[roomNumber-1]
		for row := room.Row; row < room.Row+room.Height; row++ {
			for column := room.Column; column < room.Column+room.Width; column++ {
				index := row*m.width + column
				m.tilesSeen[index] = floor.Tiles[index] == '.'
			}
		}
	}
	if m.discoverNearby(floor, tile) || newRoom {
		m.rebuildRuns()
	}
}

func (m *dungeonMinimap) revealClearedFloor(floor *protocol.DungeonFloor, combat *protocol.DungeonCombat) {
	if m.fullyRevealed || floor == nil || combat == nil || len(combat.EnemyHP) == 0 ||
		len(combat.EnemyHP) != len(floor.Enemies) {
		return
	}
	for _, hp := range combat.EnemyHP {
		if hp > 0 {
			return
		}
	}
	for i, room := range floor.Rooms {
		if room.Waves > 0 && (i >= len(combat.RoomWaves) || combat.RoomWaves[i] < room.Waves) {
			return
		}
	}
	for i := range m.tilesSeen {
		m.tilesSeen[i] = floor.Tiles[i] == '.'
	}
	m.fullyRevealed = true
	m.rebuildRuns()
}

func (m *dungeonMinimap) discoverNearby(floor *protocol.DungeonFloor, origin protocol.Tile) bool {
	const radius = 4
	const side = 2*radius + 1
	type step struct {
		tile     protocol.Tile
		distance int
	}
	queue := make([]step, 1, side*side)
	queue[0] = step{tile: origin}
	checked := [side * side]bool{radius*side + radius: true}
	directions := [...]protocol.Tile{{Column: 1}, {Column: -1}, {Row: 1}, {Row: -1}}
	changed := false
	for cursor := 0; cursor < len(queue); cursor++ {
		current := queue[cursor]
		index := current.tile.Row*m.width + current.tile.Column
		if !m.tilesSeen[index] {
			m.tilesSeen[index] = true
			changed = true
		}
		if current.distance == radius {
			continue
		}
		for _, direction := range directions {
			tile := protocol.Tile{
				Column: current.tile.Column + direction.Column,
				Row:    current.tile.Row + direction.Row,
			}
			local := (tile.Row-origin.Row+radius)*side + tile.Column - origin.Column + radius
			if checked[local] || !floor.Walkable(tile) {
				continue
			}
			if !m.roomsSeen[m.roomByTile[tile.Row*m.width+tile.Column]] {
				continue
			}
			checked[local] = true
			queue = append(queue, step{tile: tile, distance: current.distance + 1})
		}
	}
	return changed
}

func (m *dungeonMinimap) discovered(tile protocol.Tile) bool {
	return tile.Column >= 0 && tile.Column < m.width && tile.Row >= 0 && tile.Row < m.height &&
		m.tilesSeen[tile.Row*m.width+tile.Column]
}

func (m *dungeonMinimap) rebuildRuns() {
	m.visibleRuns = m.visibleRuns[:0]
	for row := 0; row < m.height; row++ {
		tiles := m.tilesSeen[row*m.width : (row+1)*m.width]
		for column := 0; column < m.width; {
			if !tiles[column] {
				column++
				continue
			}
			start := column
			for column < m.width && tiles[column] {
				column++
			}
			m.visibleRuns = append(m.visibleRuns, minimapRun{row: row, start: start, end: column})
		}
	}
}
