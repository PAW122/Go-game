package client

import (
	"slices"
	"testing"

	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestDungeonGateRunsJoinOnlyConsecutiveTilesOfOneRoom(t *testing.T) {
	floor := &protocol.DungeonFloor{
		Rooms: []protocol.DungeonRoom{
			{Column: 4, Row: 5, Width: 8, Height: 7},
			{Column: 12, Row: 5, Width: 8, Height: 7},
		},
		Doors: []protocol.DungeonDoor{
			{Tile: protocol.Tile{Column: 7, Row: 5}, Horizontal: true},
			{Tile: protocol.Tile{Column: 12, Row: 5}, Room: 1, Horizontal: true},
			{Tile: protocol.Tile{Column: 11, Row: 8}},
			{Tile: protocol.Tile{Column: 6, Row: 11}, Horizontal: true},
			{Tile: protocol.Tile{Column: 9, Row: 5}, Horizontal: true},
			{Tile: protocol.Tile{Column: 4, Row: 8}},
			{Tile: protocol.Tile{Column: 6, Row: 5}, Horizontal: true},
			{Tile: protocol.Tile{Column: 13, Row: 5}, Room: 1, Horizontal: true},
			{Tile: protocol.Tile{Column: 10, Row: 5}, Horizontal: true},
			{Tile: protocol.Tile{Column: 4, Row: 7}},
			{Tile: protocol.Tile{Column: 11, Row: 5}, Horizontal: true},
		},
	}
	want := []dungeonGateRun{
		{room: 0, horizontal: true, line: 5, outward: -1, first: 6, last: 7},
		{room: 0, horizontal: true, line: 5, outward: -1, first: 9, last: 11},
		{room: 0, horizontal: true, line: 11, outward: 1, first: 6, last: 6},
		{room: 0, line: 4, outward: -1, first: 7, last: 8},
		{room: 0, line: 11, outward: 1, first: 8, last: 8},
		{room: 1, horizontal: true, line: 5, outward: -1, first: 12, last: 13},
	}
	got := buildDungeonGateRuns(floor)
	if len(got) != len(want) {
		t.Fatalf("got %d gate runs, want %d: %+v", len(got), len(want), got)
	}
	for _, run := range want {
		if !slices.Contains(got, run) {
			t.Errorf("missing run %+v in %+v", run, got)
		}
	}
}

func TestDungeonGateRunAnchorsToCorridorMouth(t *testing.T) {
	for _, test := range []struct {
		name               string
		run                dungeonGateRun
		mouth, room, other rl.Vector2
	}{
		{"north", dungeonGateRun{horizontal: true, line: 5, outward: -1, first: 6, last: 7},
			rl.Vector2{X: 96, Y: 80}, rl.Vector2{X: 96, Y: 96}, rl.Vector2{X: 128, Y: 80}},
		{"south", dungeonGateRun{horizontal: true, line: 11, outward: 1, first: 6, last: 7},
			rl.Vector2{X: 96, Y: 192}, rl.Vector2{X: 96, Y: 176}, rl.Vector2{X: 128, Y: 192}},
		{"west", dungeonGateRun{line: 4, outward: -1, first: 6, last: 7},
			rl.Vector2{X: 64, Y: 96}, rl.Vector2{X: 80, Y: 96}, rl.Vector2{X: 64, Y: 128}},
		{"east", dungeonGateRun{line: 11, outward: 1, first: 6, last: 7},
			rl.Vector2{X: 192, Y: 96}, rl.Vector2{X: 176, Y: 96}, rl.Vector2{X: 192, Y: 128}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if start, inside, end := test.run.point(0, 0), test.run.point(0, tileSize), test.run.point(test.run.width(), 0); start != test.mouth || inside != test.room || end != test.other {
				t.Fatalf("mouth spans %v–%v with inside point %v, want %v–%v and %v", start, end, inside, test.mouth, test.other, test.room)
			}
		})
	}
}
