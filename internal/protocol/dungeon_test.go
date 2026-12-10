package protocol

import (
	"encoding/json"
	"math"
	"testing"
)

func TestDungeonFloorAcceptsLegacySnapshot(t *testing.T) {
	snapshot := []byte(`{"level":1,"width":4,"height":3,"tiles":"#####..#####","spawn":{"column":1,"row":1},"exit":{"column":2,"row":1}}`)
	var floor DungeonFloor
	if err := json.Unmarshal(snapshot, &floor); err != nil {
		t.Fatal(err)
	}
	if !floor.Valid() {
		t.Fatal("floor without layout or room bounds should still be valid")
	}
}

func TestDungeonFloorValidatesRoomBounds(t *testing.T) {
	floor := DungeonFloor{
		Level: 1, Width: 4, Height: 3, Tiles: "#####..#####",
		Spawn: Tile{Column: 1, Row: 1}, Exit: Tile{Column: 2, Row: 1},
	}
	first := DungeonRoom{Column: 1, Row: 1, Width: 1, Height: 1}
	for _, test := range []struct {
		name string
		room DungeonRoom
		want bool
	}{
		{"touching", DungeonRoom{Column: 2, Row: 1, Width: 1, Height: 1}, true},
		{"overlap", first, false},
		{"empty", DungeonRoom{Column: 2, Row: 1, Height: 1}, false},
		{"negative origin", DungeonRoom{Column: -1, Row: 1, Width: 1, Height: 1}, false},
		{"outside map", DungeonRoom{Column: 3, Row: 1, Width: 2, Height: 1}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			floor.Rooms = []DungeonRoom{first, test.room}
			if got := floor.Valid(); got != test.want {
				t.Errorf("floor.Valid() = %t, want %t", got, test.want)
			}
		})
	}
}

func TestDungeonFloorValidatesCrateTiles(t *testing.T) {
	floor := dungeonCrateTestFloor()
	firstCrate := floor.Crates[0]
	secondCrate := floor.Crates[1]
	for _, test := range []struct {
		name   string
		crates []Tile
		want   bool
	}{
		{"wall segment", []Tile{firstCrate, secondCrate}, true},
		{"duplicate", []Tile{firstCrate, firstCrate}, false},
		{"entrance", []Tile{floor.Spawn}, false},
		{"exit", []Tile{floor.Exit}, false},
		{"enemy spawn", []Tile{floor.Enemies[0].Tile}, false},
		{"solid wall", []Tile{{Column: 0, Row: 1}}, false},
		{"outside", []Tile{{Column: 1, Row: -1}}, false},
		{"too many", make([]Tile, MaxDungeonCrates+1), false},
	} {
		t.Run(test.name, func(t *testing.T) {
			floor.Crates = test.crates
			if got := floor.Valid(); got != test.want {
				t.Errorf("floor.Valid() = %t, want %t", got, test.want)
			}
		})
	}
}

func TestDungeonCombatValidatesEnemyPositionsAndCrateHP(t *testing.T) {
	floor := dungeonCrateTestFloor()
	valid := []DungeonEnemyState{{X: 55, Y: 26, Moving: true}}
	fullCrates := []int{CrateMaxHP, CrateMaxHP}
	for _, test := range []struct {
		name      string
		positions []DungeonEnemyState
		crateHP   []int
		want      bool
	}{
		{"mobile enemy and intact crates", valid, fullCrates, true},
		{"optional enemy positions", nil, fullCrates, true},
		{"damaged and broken crates", valid, []int{7, 0}, true},
		{"missing crate", valid, []int{7}, false},
		{"negative crate health", valid, []int{-1, CrateMaxHP}, false},
		{"excessive crate health", valid, []int{CrateMaxHP, CrateMaxHP + 1}, false},
		{"excess enemy position", []DungeonEnemyState{valid[0], valid[0]}, fullCrates, false},
		{"enemy on wall", []DungeonEnemyState{{X: 8, Y: 26}}, fullCrates, false},
		{"enemy outside floor", []DungeonEnemyState{{X: float32(floor.Width * TileSize), Y: 26}}, fullCrates, false},
		{"invalid enemy coordinate", []DungeonEnemyState{{X: float32(math.NaN()), Y: 26}}, fullCrates, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			combat := DungeonCombat{
				Vitals: DefaultVitals(), EnemyHP: []int{EnemyMaxHP(EnemySlime)},
				EnemyPositions: test.positions, CrateHP: test.crateHP,
			}
			if got := combat.Valid(floor); got != test.want {
				t.Errorf("combat.Valid() = %t, want %t", got, test.want)
			}
		})
	}
}

func TestDungeonDoorsAndRoutesAreBoundedByTheirFloor(t *testing.T) {
	floor := &DungeonFloor{
		Level: 1, Width: 7, Height: 6, Tiles: "#######" + "#.....#" + "#.....#" + "#.....#" + "#.....#" + "#######",
		Spawn: Tile{Column: 1, Row: 1}, Exit: Tile{Column: 5, Row: 4},
		Rooms:   []DungeonRoom{{Column: 2, Row: 1, Width: 3, Height: 3}},
		Enemies: []EnemySpawn{{Tile: Tile{Column: 3, Row: 2}, Kind: EnemySniper}},
		Doors:   []DungeonDoor{{Tile: Tile{Column: 2, Row: 2}, Room: 0}},
	}
	combat := &DungeonCombat{
		Vitals: DefaultVitals(), EnemyHP: []int{EnemyMaxHP(EnemySniper)}, ClosedRooms: []bool{true},
		EnemyPaths: [][]Tile{{{Column: 4, Row: 2}, {Column: 4, Row: 3}}},
	}
	if !floor.Valid() || !combat.Valid(floor) {
		t.Fatal("valid encounter doors and routes were rejected")
	}
	combat.ClosedRooms = nil
	if combat.Valid(floor) {
		t.Fatal("floor with doors accepted unspecified encounter state")
	}
	combat.ClosedRooms = []bool{true}
	combat.EnemyPaths[0][0] = Tile{Column: 0, Row: 2}
	if combat.Valid(floor) {
		t.Fatal("accepted a route through solid terrain")
	}
	combat.EnemyPaths[0] = make([]Tile, MaxEnemyPath+1)
	if combat.Valid(floor) {
		t.Fatal("accepted more than the maximum number of route steps")
	}
	floor.Doors[0].Tile = Tile{Column: 1, Row: 2}
	if floor.Valid() {
		t.Fatal("accepted a door outside its owning room")
	}
}

func dungeonCrateTestFloor() *DungeonFloor {
	return &DungeonFloor{
		Level: 1, Width: 5, Height: 4, Tiles: "#####" + "#...#" + "#...#" + "#####",
		Spawn: Tile{Column: 1, Row: 1}, Exit: Tile{Column: 3, Row: 2},
		Enemies: []EnemySpawn{{Tile: Tile{Column: 3, Row: 1}, Kind: EnemySlime}},
		Crates:  []Tile{{Column: 2, Row: 1}, {Column: 2, Row: 2}},
	}
}
