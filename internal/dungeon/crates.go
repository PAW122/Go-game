package dungeon

import (
	"math/rand/v2"

	"game/internal/protocol"
)

type crateShape uint8

const (
	crateLine crateShape = iota
	crateCorner
	crateRectangle
)

var cratePatterns = [...][]string{
	crateLine:      {"#####"},
	crateCorner:    {"#..", "#..", "###"},
	crateRectangle: {"####", "####"},
}

func placeCrateWalls(random *rand.Rand, floor *protocol.DungeonFloor, rooms []room) []protocol.Tile {
	var crates []protocol.Tile
	occupied := make(map[protocol.Tile]struct{})
	nextShape := random.IntN(len(cratePatterns))
	for index, area := range rooms {
		if area.contains(floor.Spawn) || area.contains(floor.Exit) || roomHasFeature(floor, index) {
			continue
		}
		grandHall := min(area.width, area.height) >= 26
		formations := 2
		if grandHall {
			formations = 4
		}
		for formation := range formations {
			shape := crateShape(nextShape)
			nextShape = (nextShape + 1) % len(cratePatterns)
			if grandHall && formation == 0 {
				shape = crateRectangle
			}
			const attempts = 32
			for attempt := range attempts {
				wall := crateWallCandidate(random, area, shape, shape == crateRectangle && attempt < attempts/2)
				if len(wall) == 0 || !canPlaceCrateWall(floor, occupied, wall) {
					continue
				}
				if len(crates)+len(wall) > protocol.MaxDungeonCrates {
					return crates
				}
				for _, tile := range wall {
					occupied[tile] = struct{}{}
				}
				crates = append(crates, wall...)
				break
			}
		}
	}
	return crates
}

func crateWallCandidate(random *rand.Rand, area room, shape crateShape, centered bool) []protocol.Tile {
	const inset = 2
	pattern := cratePatterns[shape]
	width, height := len(pattern[0]), len(pattern)
	transpose, reflectColumn, reflectRow := random.IntN(2) == 0, random.IntN(2) == 0, random.IntN(2) == 0
	layoutWidth, layoutHeight := width, height
	if transpose {
		layoutWidth, layoutHeight = height, width
	}
	left, top := area.left+inset, area.top+inset
	right, bottom := area.left+area.width-inset-layoutWidth, area.top+area.height-inset-layoutHeight
	if centered {
		const spread = 3
		center := area.center()
		centerColumn, centerRow := center.Column-layoutWidth/2, center.Row-layoutHeight/2
		left, right = max(left, centerColumn-spread), min(right, centerColumn+spread)
		top, bottom = max(top, centerRow-spread), min(bottom, centerRow+spread)
	}
	if right < left || bottom < top {
		return nil
	}
	origin := protocol.Tile{Column: left + random.IntN(right-left+1), Row: top + random.IntN(bottom-top+1)}
	var wall []protocol.Tile
	for y, line := range pattern {
		for x := range line {
			if line[x] != '#' {
				continue
			}
			column, row := x, y
			if reflectColumn {
				column = width - 1 - column
			}
			if reflectRow {
				row = height - 1 - row
			}
			if transpose {
				column, row = row, column
			}
			wall = append(wall, protocol.Tile{Column: origin.Column + column, Row: origin.Row + row})
		}
	}
	return wall
}

func canPlaceCrateWall(floor *protocol.DungeonFloor, occupied map[protocol.Tile]struct{}, wall []protocol.Tile) bool {
	// Each formation has no enclosed space and keeps a clear one-tile perimeter.
	for _, tile := range wall {
		if !openAround(floor, tile, 1, occupied) {
			return false
		}
	}
	return true
}
