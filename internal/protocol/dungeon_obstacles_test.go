package protocol

import "testing"

func TestDungeonFloorValidatesGroundObstacles(t *testing.T) {
	floor := DungeonFloor{
		Level: 1, Width: 5, Height: 5, Tiles: "#........................",
		Spawn: Tile{Column: 1, Row: 0}, Exit: Tile{Column: 4, Row: 4},
		Rooms:    []DungeonRoom{{Column: 1, Row: 1, Width: 3, Height: 3}},
		Features: []DungeonFeature{{Kind: FeatureShop, Room: 0, Tile: Tile{Column: 2, Row: 2}}},
		Crates:   []Tile{{Column: 2, Row: 0}},
	}
	water := DungeonObstacle{Tile: Tile{Column: 3, Row: 2}, Kind: ObstacleWater}
	spikes := DungeonObstacle{Tile: Tile{Column: 1, Row: 3}, Kind: ObstacleSpikes}
	for _, test := range []struct {
		name      string
		obstacles []DungeonObstacle
		valid     bool
	}{
		{"water and spikes", []DungeonObstacle{water, spikes}, true},
		{"duplicate tile", []DungeonObstacle{water, {Tile: water.Tile, Kind: ObstacleSpikes}}, false},
		{"wall", []DungeonObstacle{{Tile: Tile{}, Kind: ObstacleWater}}, false},
		{"outside", []DungeonObstacle{{Tile: Tile{Column: -1}, Kind: ObstacleSpikes}}, false},
		{"spawn", []DungeonObstacle{{Tile: floor.Spawn, Kind: ObstacleSpikes}}, false},
		{"exit", []DungeonObstacle{{Tile: floor.Exit, Kind: ObstacleWater}}, false},
		{"crate", []DungeonObstacle{{Tile: floor.Crates[0], Kind: ObstacleSpikes}}, false},
		{"shop", []DungeonObstacle{{Tile: floor.Features[0].Tile, Kind: ObstacleWater}}, false},
		{"unknown kind", []DungeonObstacle{{Tile: water.Tile, Kind: "lava"}}, false},
		{"too many", make([]DungeonObstacle, MaxDungeonObstacles+1), false},
	} {
		t.Run(test.name, func(t *testing.T) {
			floor.Obstacles = test.obstacles
			if got := floor.Valid(); got != test.valid {
				t.Errorf("floor.Valid() = %t, want %t", got, test.valid)
			}
		})
	}
}

func TestDungeonSpikePhaseUsesTheSuppliedClock(t *testing.T) {
	for _, test := range []struct {
		seed, now int64
		phase     SpikePhase
	}{
		{0, 0, SpikesDown}, {0, 1149, SpikesDown},
		{0, 1150, SpikesWarning}, {0, 1749, SpikesWarning},
		{0, 1750, SpikesRaised}, {0, 2399, SpikesRaised}, {0, 2400, SpikesDown},
		{100, 1050, SpikesWarning}, {100, 1650, SpikesRaised},
		{100, 2300, SpikesDown}, {0, -1, SpikesRaised},
	} {
		if got := DungeonSpikePhase(test.seed, test.now); got != test.phase {
			t.Errorf("DungeonSpikePhase(%d, %d) = %d, want %d", test.seed, test.now, got, test.phase)
		}
	}
}
