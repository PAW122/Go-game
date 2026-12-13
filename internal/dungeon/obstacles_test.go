package dungeon

import (
	"fmt"
	"maps"
	"testing"

	"game/internal/protocol"
)

func TestDungeonObstaclesLeaveDetoursInBothLayouts(t *testing.T) {
	minCount, maxCount := protocol.MaxDungeonObstacles, 0
	for _, seed := range [...]int64{-83, -1, 0, 9, 38, 151} {
		for _, level := range [...]int{1, 2, 7, 8} {
			for _, party := range [...]int{1, 10} {
				t.Run(fmt.Sprintf("seed_%d_level_%d_party_%d", seed, level, party), func(t *testing.T) {
					floor := GenerateForParty(seed, level, party)
					if !floor.Valid() {
						t.Fatal("invalid floor with obstacles")
					}
					minCount = min(minCount, len(floor.Obstacles))
					maxCount = max(maxCount, len(floor.Obstacles))
					obstacleRooms, hazards := checkObstacleRooms(t, floor)
					before := make(map[protocol.Tile]bool, len(floor.Crates))
					for _, crate := range floor.Crates {
						before[crate] = true
					}
					after := maps.Clone(before)
					maps.Copy(after, hazards)
					checkObstacleDetour(t, floor.Spawn, floor.Walkable, before, after, hazards)
					for index := range obstacleRooms {
						checkSealedRoomObstacleDetour(t, floor, floor.Rooms[index], before, after, hazards)
					}
				})
			}
		}
	}
	t.Logf("generated %d-%d obstacle tiles per floor", minCount, maxCount)
}

func checkObstacleRooms(t *testing.T, floor *protocol.DungeonFloor) (map[int]bool, map[protocol.Tile]bool) {
	t.Helper()
	occupied := make(map[protocol.Tile]bool)
	for _, crate := range floor.Crates {
		occupied[crate] = true
	}
	for _, door := range floor.Doors {
		occupied[door.Tile] = true
	}
	for _, enemy := range floor.Enemies {
		occupied[enemy.Tile] = true
	}
	for _, feature := range floor.Features {
		occupied[feature.Tile] = true
	}
	allRooms := make(map[int]bool)
	hazards := make(map[protocol.Tile]bool)
	roomsByKind := map[protocol.DungeonObstacleKind]map[int]bool{
		protocol.ObstacleSpikes: {},
		protocol.ObstacleWater:  {},
	}
	for _, obstacle := range floor.Obstacles {
		tile := obstacle.Tile
		if occupied[tile] || hazards[tile] || !floor.Walkable(tile) {
			t.Fatalf("obstacle overlaps a wall, spawn, door, feature or another obstacle: %+v", obstacle)
		}
		if obstacle.Kind == protocol.ObstacleWater {
			for _, enemy := range floor.Enemies {
				if nearTile(tile, enemy.Tile, 2) {
					t.Fatalf("water enters the clear 5x5 enemy spawn area at %+v: %+v", enemy.Tile, obstacle)
				}
			}
		}
		found := false
		for index, area := range floor.Rooms {
			inner := protocol.DungeonRoom{Column: area.Column + 2, Row: area.Row + 2, Width: area.Width - 4, Height: area.Height - 4}
			if !inner.Contains(tile) {
				continue
			}
			if area.Contains(floor.Spawn) || area.Contains(floor.Exit) || roomHasFeature(floor, index) ||
				(floor.Layout == protocol.DungeonLayoutCastle && index == 0) {
				t.Fatalf("obstacle in reserved room %d: %+v", index, obstacle)
			}
			allRooms[index], roomsByKind[obstacle.Kind][index], hazards[tile] = true, true, true
			found = true
			break
		}
		if !found {
			t.Fatalf("obstacle outside a room interior: %+v", obstacle)
		}
	}
	for kind, rooms := range roomsByKind {
		if len(rooms) < 3 {
			t.Fatalf("expected %s in several rooms, found %d", kind, len(rooms))
		}
	}
	return allRooms, hazards
}

func checkSealedRoomObstacleDetour(t *testing.T, floor *protocol.DungeonFloor, area protocol.DungeonRoom,
	before, after, hazards map[protocol.Tile]bool,
) {
	t.Helper()
	// Match the room interior used by enemy navigation when the doors close.
	inside := protocol.DungeonRoom{Column: area.Column + 1, Row: area.Row + 1, Width: area.Width - 2, Height: area.Height - 2}
	walkable := func(tile protocol.Tile) bool { return inside.Contains(tile) && floor.Walkable(tile) }
	for row := inside.Row; row < inside.Row+inside.Height; row++ {
		for column := inside.Column; column < inside.Column+inside.Width; column++ {
			start := protocol.Tile{Column: column, Row: row}
			if walkable(start) && !after[start] {
				checkObstacleDetour(t, start, walkable, before, after, hazards)
				return
			}
		}
	}
	t.Fatalf("room %+v has no free interior after obstacle placement", area)
}

func checkObstacleDetour(t *testing.T, start protocol.Tile, walkable func(protocol.Tile) bool,
	before, after, hazards map[protocol.Tile]bool,
) {
	t.Helper()
	accessible := obstacleTestReachable(start, walkable, after)
	for tile := range obstacleTestReachable(start, walkable, before) {
		// Treat both obstacles as blocked to check there is also a route around spikes.
		if !hazards[tile] && !accessible[tile] {
			t.Fatalf("obstacles separated tile %+v from %+v", tile, start)
		}
	}
}

func obstacleTestReachable(start protocol.Tile, walkable func(protocol.Tile) bool, blocked map[protocol.Tile]bool) map[protocol.Tile]bool {
	reached := map[protocol.Tile]bool{start: true}
	queue := []protocol.Tile{start}
	for cursor := 0; cursor < len(queue); cursor++ {
		current := queue[cursor]
		for _, direction := range directions {
			next := protocol.Tile{Column: current.Column + direction.Column, Row: current.Row + direction.Row}
			if !reached[next] && !blocked[next] && walkable(next) {
				reached[next] = true
				queue = append(queue, next)
			}
		}
	}
	return reached
}
