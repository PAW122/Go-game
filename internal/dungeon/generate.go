// Package dungeon builds the tile layout for a server-generated dungeon floor.
package dungeon

import (
	"bytes"
	"math/rand/v2"

	"game/internal/protocol"
)

const (
	gridSize    = 4
	cellSize    = 24
	mapSize     = gridSize * cellSize
	minRoomSide = 17
	maxRoomSide = 20
)

var directions = [...]protocol.Tile{
	{Column: 1}, {Column: -1}, {Row: 1}, {Row: -1},
}

type passage struct {
	from, to protocol.Tile
}

type room struct {
	left, top, width, height int
}

func (r room) center() protocol.Tile {
	return protocol.Tile{Column: r.left + r.width/2, Row: r.top + r.height/2}
}

// Generate builds a floor for a single player.
func Generate(seed int64, level int) *protocol.DungeonFloor {
	return GenerateForParty(seed, level, 1)
}

// GenerateForParty builds the floor shared by a party. The seed and level
// determine the map, while party size affects the enemy spawns.
func GenerateForParty(seed int64, level, partySize int) *protocol.DungeonFloor {
	random := rand.New(rand.NewPCG(uint64(seed), uint64(level)))
	tiles := bytes.Repeat([]byte{'#'}, mapSize*mapSize)
	layout := protocol.DungeonLayoutClassic
	var rooms, portalRooms []room
	if level%2 == 0 {
		layout = protocol.DungeonLayoutCastle
		rooms, portalRooms = carveCastle(tiles, random)
	} else {
		rooms = carveClassic(tiles, random)
		portalRooms = rooms
	}

	start := portalRooms[random.IntN(len(portalRooms))].center()
	spawn := farthestRoom(tiles, portalRooms, start)
	exit := farthestRoom(tiles, portalRooms, spawn)
	floor := &protocol.DungeonFloor{
		Seed: seed, Level: level, Layout: layout, Width: mapSize, Height: mapSize,
		Tiles: string(tiles), Spawn: spawn, Exit: exit, Rooms: make([]protocol.DungeonRoom, len(rooms)),
	}
	for i, area := range rooms {
		floor.Rooms[i] = protocol.DungeonRoom{Column: area.left, Row: area.top, Width: area.width, Height: area.height}
	}
	featureRandom := rand.New(rand.NewPCG(^uint64(seed), uint64(level)))
	floor.Features = placeDungeonFeatures(featureRandom, floor, rooms)
	crateRandom := rand.New(rand.NewPCG(uint64(seed), ^uint64(level)))
	floor.Crates = placeCrateWalls(crateRandom, floor, rooms)
	floor.Enemies = spawnEnemies(random, floor, rooms, partySize)
	assignEncounterWaves(featureRandom, floor)
	for _, feature := range floor.Features {
		if feature.Kind == protocol.FeatureChest {
			// The dormant slot lets the server reveal a mimic without changing enemy indices.
			floor.Enemies = append(floor.Enemies, protocol.EnemySpawn{Kind: protocol.EnemyMimic, Tile: feature.Tile})
		}
	}
	floor.Doors = placeEncounterDoors(floor)
	obstacleRandom := rand.New(rand.NewPCG(uint64(seed)^0x6d2b79f5, uint64(level)))
	floor.Obstacles = placeDungeonObstacles(obstacleRandom, floor, rooms)
	return floor
}

func carveClassic(tiles []byte, random *rand.Rand) []room {
	const minRooms = 12
	roomCount := minRooms + random.IntN(gridSize*gridSize-minRooms+1)
	rooms := make([]room, 0, roomCount)
	var roomCenters [gridSize][gridSize]protocol.Tile
	var frontier []passage

	addRoom := func(cell protocol.Tile) protocol.Tile {
		const sizeOptions = maxRoomSide - minRoomSide + 1
		width, height := minRoomSide+random.IntN(sizeOptions), minRoomSide+random.IntN(sizeOptions)
		left := cell.Column*cellSize + 2 + random.IntN(cellSize-width-3)
		top := cell.Row*cellSize + 2 + random.IntN(cellSize-height-3)
		bounds := room{left: left, top: top, width: width, height: height}
		paintArea(tiles, bounds, '.')
		center := bounds.center()
		roomCenters[cell.Row][cell.Column] = center
		rooms = append(rooms, bounds)
		for _, direction := range directions {
			neighbor := protocol.Tile{Column: cell.Column + direction.Column, Row: cell.Row + direction.Row}
			if neighbor.Column >= 0 && neighbor.Column < gridSize &&
				neighbor.Row >= 0 && neighbor.Row < gridSize && roomCenters[neighbor.Row][neighbor.Column].Column == 0 {
				frontier = append(frontier, passage{from: cell, to: neighbor})
			}
		}
		return center
	}

	addRoom(protocol.Tile{Column: random.IntN(gridSize), Row: random.IntN(gridSize)})
	// Each new room is attached by one passage to the existing layout.
	for len(rooms) < roomCount {
		index := random.IntN(len(frontier))
		connection := frontier[index]
		frontier[index] = frontier[len(frontier)-1]
		frontier = frontier[:len(frontier)-1]
		if roomCenters[connection.to.Row][connection.to.Column].Column != 0 {
			continue
		}
		from := roomCenters[connection.from.Row][connection.from.Column]
		to := addRoom(connection.to)
		carvePassage(tiles, from, to, connection)
	}

	return rooms
}

func paintArea(tiles []byte, area room, tile byte) {
	for row := area.top; row < area.top+area.height; row++ {
		for column := area.left; column < area.left+area.width; column++ {
			tiles[row*mapSize+column] = tile
		}
	}
}

func carveBetween(tiles []byte, from, to protocol.Tile, halfWidth int) {
	left, top := min(from.Column, to.Column), min(from.Row, to.Row)
	paintArea(tiles, room{
		left: left - halfWidth, top: top - halfWidth,
		width:  max(from.Column, to.Column) - left + 2*halfWidth + 1,
		height: max(from.Row, to.Row) - top + 2*halfWidth + 1,
	}, '.')
}

func carvePassage(tiles []byte, from, to protocol.Tile, cells passage) {
	bendFrom, bendTo := from, to
	if cells.from.Row == cells.to.Row {
		boundary := max(cells.from.Column, cells.to.Column) * cellSize
		bendFrom.Column, bendTo.Column = boundary, boundary
	} else {
		boundary := max(cells.from.Row, cells.to.Row) * cellSize
		bendFrom.Row, bendTo.Row = boundary, boundary
	}
	const halfWidth = 2
	carveBetween(tiles, from, bendFrom, halfWidth)
	carveBetween(tiles, bendFrom, bendTo, halfWidth)
	carveBetween(tiles, bendTo, to, halfWidth)
}

func farthestRoom(tiles []byte, rooms []room, start protocol.Tile) protocol.Tile {
	index := start.Row*mapSize + start.Column
	queue := []int{index}
	var distances [mapSize * mapSize]int
	distances[index] = 1
	for cursor := 0; cursor < len(queue); cursor++ {
		index = queue[cursor]
		// Floor tiles never touch the outer border, so these neighbors stay in bounds.
		for _, neighbor := range [...]int{index - 1, index + 1, index - mapSize, index + mapSize} {
			if tiles[neighbor] == '.' && distances[neighbor] == 0 {
				distances[neighbor] = distances[index] + 1
				queue = append(queue, neighbor)
			}
		}
	}
	farthest := start
	for _, room := range rooms {
		center := room.center()
		if distances[center.Row*mapSize+center.Column] > distances[farthest.Row*mapSize+farthest.Column] {
			farthest = center
		}
	}
	return farthest
}
