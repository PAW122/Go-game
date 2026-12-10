package dungeon

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"

	"game/internal/protocol"
)

func TestGenerateReproducesLayout(t *testing.T) {
	first := Generate(315, 1)
	if again := Generate(315, 1); !reflect.DeepEqual(again, first) {
		t.Fatal("same seed and level produced different floors")
	}
	if Generate(316, 1).Tiles == first.Tiles {
		t.Error("different seed produced the same layout")
	}
	if Generate(315, 2).Tiles == first.Tiles {
		t.Error("different level produced the same layout")
	}
}

func TestGeneratedFloorsAreConnectedAndEnclosed(t *testing.T) {
	for seed := int64(-20); seed < 80; seed++ {
		for level := 1; level <= 3; level++ {
			t.Run(fmt.Sprintf("seed_%d_level_%d", seed, level), func(t *testing.T) {
				floor := Generate(seed, level)
				if floor.Seed != seed || floor.Level != level || !floor.Valid() {
					t.Fatal("invalid floor or missing generation metadata")
				}
				for column := 0; column < floor.Width; column++ {
					if floor.Walkable(protocol.Tile{Column: column}) ||
						floor.Walkable(protocol.Tile{Column: column, Row: floor.Height - 1}) {
						t.Fatalf("open outer wall at column %d", column)
					}
				}
				for row := 0; row < floor.Height; row++ {
					if floor.Walkable(protocol.Tile{Row: row}) ||
						floor.Walkable(protocol.Tile{Column: floor.Width - 1, Row: row}) {
						t.Fatalf("open outer wall at row %d", row)
					}
				}
				distances := walkDistances(floor)
				if len(distances) != strings.Count(floor.Tiles, ".") {
					t.Error("some floor tiles are unreachable from the spawn")
				}
				if distance := distances[floor.Exit]; distance < 3*cellSize {
					t.Errorf("exit is only %d steps away", distance)
				}
			})
		}
	}
}

func TestGeneratedRoomsHaveSpaceForCombat(t *testing.T) {
	const roomSide = 10
	for seed := int64(0); seed < 10; seed++ {
		floor := Generate(seed, 1)
		roomCount := 0
		for row := 0; row < floor.Height; row += cellSize {
			for column := 0; column < floor.Width; column += cellSize {
				if cellHasOpenSquare(floor, column, row, roomSide) {
					roomCount++
				}
			}
		}
		if roomCount < 8 || roomCount > 11 {
			t.Errorf("seed %d: found %d rooms with an open %d×%d square, want 8–11", seed, roomCount, roomSide, roomSide)
		}
	}
}

func TestEnemySpawnsStayInsideSelectedRooms(t *testing.T) {
	cellAt := func(tile protocol.Tile) protocol.Tile {
		return protocol.Tile{Column: tile.Column / cellSize, Row: tile.Row / cellSize}
	}
	for seed := int64(0); seed < 20; seed++ {
		floor := Generate(seed, 1)
		byRoom := make(map[protocol.Tile][]protocol.Tile)
		for _, enemy := range floor.Enemies {
			cell := cellAt(enemy.Tile)
			if cell == cellAt(floor.Spawn) || cell == cellAt(floor.Exit) {
				t.Fatalf("seed %d: enemy spawned in the entrance or exit room", seed)
			}
			for row := enemy.Tile.Row - 2; row <= enemy.Tile.Row+2; row++ {
				for column := enemy.Tile.Column - 2; column <= enemy.Tile.Column+2; column++ {
					if !floor.Walkable(protocol.Tile{Column: column, Row: row}) {
						t.Fatalf("seed %d: enemy at %+v is too close to a wall", seed, enemy.Tile)
					}
				}
			}
			for _, other := range byRoom[cell] {
				dx, dy := enemy.Tile.Column-other.Column, enemy.Tile.Row-other.Row
				if dx > -3 && dx < 3 && dy > -3 && dy < 3 {
					t.Fatalf("seed %d: enemy spawns %+v and %+v are too close", seed, enemy.Tile, other)
				}
			}
			byRoom[cell] = append(byRoom[cell], enemy.Tile)
		}
		if len(byRoom) < 3 || len(byRoom) > 5 {
			t.Errorf("seed %d: got %d populated rooms, want 3–5", seed, len(byRoom))
		}
		for cell, positions := range byRoom {
			if len(positions) < 2 || len(positions) > 4 {
				t.Errorf("seed %d: room %+v has %d enemies, want 2–4", seed, cell, len(positions))
			}
		}
	}
}

func TestCombatRoomEnemyCountScalesWithArea(t *testing.T) {
	for _, test := range []struct {
		width, height, count int
	}{
		{10, 10, 2},
		{10, 13, 3},
		{13, 13, 4},
	} {
		bounds := room{left: 2, top: 2, width: test.width, height: test.height}
		random := rand.New(rand.NewPCG(123, 1))
		enemies := spawnEnemies(random, []room{bounds}, protocol.Tile{}, protocol.Tile{})
		if len(enemies) != test.count {
			t.Errorf("%d×%d room has %d enemies, want %d", test.width, test.height, len(enemies), test.count)
		}
	}
}

func cellHasOpenSquare(floor *protocol.DungeonFloor, left, top, side int) bool {
	openRow := strings.Repeat(".", side)
	for row := top; row <= top+cellSize-side; row++ {
		for column := left; column <= left+cellSize-side; column++ {
			height := 0
			for height < side {
				start := (row+height)*floor.Width + column
				if floor.Tiles[start:start+side] != openRow {
					break
				}
				height++
			}
			if height == side {
				return true
			}
		}
	}
	return false
}

func walkDistances(floor *protocol.DungeonFloor) map[protocol.Tile]int {
	queue := []protocol.Tile{floor.Spawn}
	distances := map[protocol.Tile]int{floor.Spawn: 0}
	for cursor := 0; cursor < len(queue); cursor++ {
		current := queue[cursor]
		for _, direction := range directions {
			next := protocol.Tile{Column: current.Column + direction.Column, Row: current.Row + direction.Row}
			if _, visited := distances[next]; !visited && floor.Walkable(next) {
				distances[next] = distances[current] + 1
				queue = append(queue, next)
			}
		}
	}
	return distances
}
