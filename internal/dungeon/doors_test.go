package dungeon

import (
	"fmt"
	"testing"

	"game/internal/protocol"
)

func TestEncounterDoorsSealRoomsWithoutIsolatingEnemies(t *testing.T) {
	for seed := int64(0); seed < 45; seed++ {
		for level := 1; level <= 2; level++ {
			t.Run(fmt.Sprintf("seed_%d_level_%d", seed, level), func(t *testing.T) {
				floor := GenerateForParty(seed, level, 10)
				if len(floor.Doors) == 0 || !floor.Valid() {
					t.Fatal("generated floor has no valid doors")
				}
				for index, room := range floor.Rooms {
					checkEncounterRoom(t, floor, index, room)
				}
			})
		}
	}
}

func checkEncounterRoom(t *testing.T, floor *protocol.DungeonFloor, index int, room protocol.DungeonRoom) {
	t.Helper()
	gates := make(map[protocol.Tile]bool)
	for _, door := range floor.Doors {
		if door.Room == index {
			gates[door.Tile] = true
		}
	}
	if !roomHasEnemies(room, floor.Enemies) {
		if len(gates) != 0 {
			t.Fatalf("empty room %d has encounter doors", index)
		}
		return
	}
	if len(gates) == 0 {
		t.Fatalf("combat room %d has no gates", index)
	}
	var start protocol.Tile
	for _, enemy := range floor.Enemies {
		if room.Contains(enemy.Tile) {
			start = enemy.Tile
			break
		}
	}
	for _, crate := range floor.Crates {
		gates[crate] = true
	}
	seen := map[protocol.Tile]bool{start: true}
	queue := []protocol.Tile{start}
	for head := 0; head < len(queue); head++ {
		tile := queue[head]
		for _, offset := range directions {
			next := protocol.Tile{Column: tile.Column + offset.Column, Row: tile.Row + offset.Row}
			if seen[next] || gates[next] || !floor.Walkable(next) {
				continue
			}
			if !room.Contains(next) {
				t.Fatalf("combat room %d has unsealed route at %+v", index, next)
			}
			seen[next] = true
			queue = append(queue, next)
		}
	}
	for row := room.Row; row < room.Row+room.Height; row++ {
		for column := room.Column; column < room.Column+room.Width; column++ {
			tile := protocol.Tile{Column: column, Row: row}
			if floor.Walkable(tile) && !gates[tile] && !seen[tile] {
				t.Fatalf("sealed room %d strands tile %+v", index, tile)
			}
		}
	}
}
