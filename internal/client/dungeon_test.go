package client

import (
	"testing"

	"game/internal/dungeon"
	"game/internal/gameclient"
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

func TestDungeonWaterBlocksMovementButNotShotsOrGhosts(t *testing.T) {
	water, spikes := protocol.Tile{Column: 3, Row: 2}, protocol.Tile{Column: 1, Row: 2}
	floor := &protocol.DungeonFloor{
		Level: 1, Width: 5, Height: 5, Tiles: ".........................",
		Spawn: protocol.Tile{}, Exit: protocol.Tile{Column: 4, Row: 4},
		Obstacles: []protocol.DungeonObstacle{
			{Tile: water, Kind: protocol.ObstacleWater}, {Tile: spikes, Kind: protocol.ObstacleSpikes},
		},
	}
	g := game{onlineState: gameclient.OnlineSnapshot{Combat: &protocol.DungeonCombat{Vitals: protocol.DefaultVitals()}}}
	g.enterDungeon(protocol.DungeonWorld(1), floor)
	channel := tileCenter(water.Column, water.Row)
	trap := tileCenter(spikes.Column, spikes.Row)
	if g.canMoveTo(channel.X, channel.Y) || !g.worldUnobstructed(channel.X, channel.Y) || !g.canMoveTo(trap.X, trap.Y) {
		t.Fatal("water should block feet, and both obstacles should allow aim over them")
	}
	g.onlineState.Combat.Vitals.HP = 0
	if !g.canMoveTo(channel.X, channel.Y) {
		t.Fatal("the ghost could not fly over the channel")
	}
	g.enterWorld(protocol.WorldLobby)
	if g.dungeonObstacleAt(water) != "" {
		t.Fatal("the previous floor's obstacles stayed in the lobby")
	}
}
