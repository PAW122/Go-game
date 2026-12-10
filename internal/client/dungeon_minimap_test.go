package client

import (
	"strings"
	"testing"

	"game/internal/protocol"
)

func TestDungeonMinimapRevealsRoomsOnEntry(t *testing.T) {
	floor := &protocol.DungeonFloor{
		Width: 16, Height: 7,
		Tiles: strings.Join([]string{
			"################",
			"#....######....#",
			"#....######.#..#",
			"#..............#",
			"#....######....#",
			"#....######....#",
			"################",
		}, ""),
		Spawn: protocol.Tile{Column: 2, Row: 2},
		Exit:  protocol.Tile{Column: 14, Row: 5},
		Rooms: []protocol.DungeonRoom{
			{Column: 1, Row: 1, Width: 4, Height: 5},
			{Column: 11, Row: 1, Width: 4, Height: 5},
		},
	}
	var minimap dungeonMinimap
	minimap.reset(floor)
	minimap.discover(floor, floor.Spawn)
	startCorner := protocol.Tile{Column: 4, Row: 5}
	if !minimap.discovered(startCorner) {
		t.Fatal("the starting room should be fully revealed")
	}
	if minimap.discovered(protocol.Tile{Column: 9, Row: 3}) {
		t.Fatal("the far end of the corridor should start hidden")
	}
	minimap.discover(floor, protocol.Tile{Column: 8, Row: 3})
	doorway := protocol.Tile{Column: 11, Row: 3}
	if !minimap.discovered(protocol.Tile{Column: 10, Row: 3}) || minimap.discovered(doorway) || minimap.discovered(floor.Exit) {
		t.Fatal("approaching the doorway should reveal the corridor and keep the next room hidden")
	}
	minimap.discover(floor, doorway)
	pillar := protocol.Tile{Column: 12, Row: 2}
	if !minimap.discovered(floor.Exit) || !minimap.discovered(startCorner) || minimap.discovered(pillar) {
		t.Fatal("entering a new room should reveal its floor, preserve earlier discoveries and leave pillars blocked")
	}
	for _, run := range minimap.visibleRuns {
		for column := run.start; column < run.end; column++ {
			if !minimap.discovered(protocol.Tile{Column: column, Row: run.row}) {
				t.Fatal("the rendered minimap would expose an undiscovered tile")
			}
		}
	}
	minimap.reset(floor)
	minimap.discover(floor, floor.Spawn)
	if minimap.discovered(floor.Exit) {
		t.Fatal("the minimap carried discoveries over after a floor reset")
	}
}

func TestDungeonMinimapFollowsPassagesOnLegacyFloors(t *testing.T) {
	floor := &protocol.DungeonFloor{
		Width: 7, Height: 5,
		Tiles: strings.Join([]string{
			"#######",
			"#.....#",
			"#####.#",
			"#.....#",
			"#######",
		}, ""),
	}
	var minimap dungeonMinimap
	minimap.reset(floor)
	minimap.discover(floor, protocol.Tile{Column: 2, Row: 1})
	behindWall := protocol.Tile{Column: 2, Row: 3}
	if minimap.discovered(behindWall) {
		t.Fatal("the minimap revealed an area through a wall")
	}
	minimap.discover(floor, protocol.Tile{Column: 5, Row: 2})
	if !minimap.discovered(behindWall) {
		t.Fatal("the minimap failed to reveal the passage around the wall")
	}
}

func TestDungeonMinimapRevealsAllWalkableTilesAfterLastEnemy(t *testing.T) {
	floor := &protocol.DungeonFloor{
		Width: 9, Height: 5, Tiles: "#########" + "#.......#" + "#.#####.#" + "#.......#" + "#########",
		Spawn: protocol.Tile{Column: 1, Row: 1}, Exit: protocol.Tile{Column: 7, Row: 3},
		Enemies: []protocol.EnemySpawn{{Kind: protocol.EnemySlime}, {Kind: protocol.EnemyHealer}},
	}
	var minimap dungeonMinimap
	minimap.reset(floor)
	minimap.discover(floor, floor.Spawn)
	combat := &protocol.DungeonCombat{EnemyHP: []int{0, 1}}
	minimap.revealClearedFloor(floor, combat)
	if minimap.discovered(floor.Exit) {
		t.Fatal("the exit was revealed while an enemy was still alive")
	}
	combat.EnemyHP[1] = 0
	minimap.revealClearedFloor(floor, combat)
	for i, tile := range floor.Tiles {
		position := protocol.Tile{Column: i % floor.Width, Row: i / floor.Width}
		if minimap.discovered(position) != (tile == '.') {
			t.Fatalf("incorrect discovery at %+v after clearing the floor", position)
		}
	}
	minimap.reset(floor)
	minimap.discover(floor, floor.Spawn)
	if minimap.discovered(floor.Exit) {
		t.Fatal("full map discovery carried over to a fresh floor")
	}
}

func TestDungeonMinimapWaitsForFinalWave(t *testing.T) {
	floor := &protocol.DungeonFloor{
		Width: 12, Height: 3, Tiles: "############" + "#..........#" + "############",
		Spawn: protocol.Tile{Column: 1, Row: 1}, Exit: protocol.Tile{Column: 10, Row: 1},
		Rooms:   []protocol.DungeonRoom{{Column: 7, Row: 1, Width: 3, Height: 1, Waves: 2}},
		Enemies: []protocol.EnemySpawn{{Kind: protocol.EnemySlime}, {Kind: protocol.EnemySlime, Wave: 1}},
	}
	var minimap dungeonMinimap
	minimap.reset(floor)
	minimap.discover(floor, floor.Spawn)
	combat := &protocol.DungeonCombat{EnemyHP: []int{0, 0}, RoomWaves: []int{1}}
	minimap.revealClearedFloor(floor, combat)
	if minimap.discovered(floor.Exit) {
		t.Fatal("an unspawned wave did not keep the floor hidden")
	}
	combat.RoomWaves[0] = 2
	minimap.revealClearedFloor(floor, combat)
	if !minimap.discovered(floor.Exit) {
		t.Fatal("the floor remains hidden after the final wave")
	}
}
