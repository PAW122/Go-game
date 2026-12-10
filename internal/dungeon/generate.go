// Package dungeon builds the tile layout for a server-generated dungeon floor.
package dungeon

import (
	"bytes"
	"math/rand/v2"

	"game/internal/protocol"
)

const (
	gridSize    = 4
	cellSize    = 18
	mapSize     = gridSize * cellSize
	minRoomSide = 10
	maxRoomSide = 13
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

// Generate places connected rooms and chooses an entrance and exit on
// opposite ends of a long path. The seed and level also determine enemy spawns.
func Generate(seed int64, level int) *protocol.DungeonFloor {
	random := rand.New(rand.NewPCG(uint64(seed), uint64(level)))
	tiles := bytes.Repeat([]byte{'#'}, mapSize*mapSize)
	roomCount := 8 + random.IntN(4)
	rooms := make([]room, 0, roomCount)
	var roomCenters [gridSize][gridSize]protocol.Tile
	var frontier []passage

	addRoom := func(cell protocol.Tile) protocol.Tile {
		const sizeOptions = maxRoomSide - minRoomSide + 1
		width, height := minRoomSide+random.IntN(sizeOptions), minRoomSide+random.IntN(sizeOptions)
		left := cell.Column*cellSize + 2 + random.IntN(cellSize-width-3)
		top := cell.Row*cellSize + 2 + random.IntN(cellSize-height-3)
		carve(tiles, left, top, left+width-1, top+height-1)
		bounds := room{left: left, top: top, width: width, height: height}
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

	start := addRoom(protocol.Tile{Column: random.IntN(gridSize), Row: random.IntN(gridSize)})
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

	spawn := farthestRoom(tiles, rooms, start)
	exit := farthestRoom(tiles, rooms, spawn)
	return &protocol.DungeonFloor{
		Seed: seed, Level: level, Width: mapSize, Height: mapSize, Tiles: string(tiles),
		Spawn: spawn, Exit: exit, Enemies: spawnEnemies(random, rooms, spawn, exit),
	}
}

func carve(tiles []byte, left, top, right, bottom int) {
	for row := top; row <= bottom; row++ {
		for column := left; column <= right; column++ {
			tiles[row*mapSize+column] = '.'
		}
	}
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
	for _, segment := range [...]passage{{from, bendFrom}, {bendFrom, bendTo}, {bendTo, to}} {
		a, b := segment.from, segment.to
		carve(tiles, min(a.Column, b.Column)-1, min(a.Row, b.Row)-1, max(a.Column, b.Column)+1, max(a.Row, b.Row)+1)
	}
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
