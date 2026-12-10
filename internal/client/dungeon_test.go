package client

import (
	"testing"

	"game/internal/dungeon"
	"game/internal/protocol"
)

func TestDungeonSpawnFitsDefaultMultiplayerLobby(t *testing.T) {
	for level := 1; level <= 2; level++ {
		floor := dungeon.GenerateForParty(123, level, 10)
		occupied := make(map[protocol.Tile]bool)
		for slot := 0; slot < 10; slot++ {
			tile := dungeonSpawnTile(floor, slot)
			if !floor.Walkable(tile) || tile == floor.Exit {
				t.Fatalf("floor %d, slot %d: invalid start tile %+v", level, slot, tile)
			}
			for other := range occupied {
				dx, dy := tile.Column-other.Column, tile.Row-other.Row
				if max(dx, -dx, dy, -dy) < 2 {
					t.Fatalf("floor %d, slot %d: start tiles %+v and %+v are too close", level, slot, tile, other)
				}
			}
			occupied[tile] = true
		}
	}
}
