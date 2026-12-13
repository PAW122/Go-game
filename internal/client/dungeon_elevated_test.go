package client

import (
	"math"
	"testing"

	"game/internal/protocol"
	"game/internal/worldmap"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestElevatedDungeonScreenToWorld(t *testing.T) {
	g := game{camera: rl.NewCamera2D(rl.NewVector2(810, 430), rl.NewVector2(-120, 450), 0, 1.65)}
	ground := rl.NewVector2(132.5, 720.25)
	for _, test := range []struct {
		zone  string
		level int
	}{
		{zone: protocol.WorldLobby}, {zone: protocol.WorldPractice},
		{zone: protocol.DungeonWorld(1), level: 1}, {zone: protocol.DungeonWorld(2), level: 2},
	} {
		g.zone = test.zone
		if test.level > 0 {
			g.dungeonFloor = &protocol.DungeonFloor{Level: test.level}
		}
		if g.elevatedDungeon() != (test.level > 0) {
			t.Fatalf("unexpected dungeon view for %s", test.zone)
		}
		for _, height := range []float32{0, 18} {
			anchor := ground
			if test.zone != protocol.WorldLobby {
				anchor = raiseDungeonPoint(ground, height)
			}
			screen := rl.GetWorldToScreen2D(anchor, g.camera)
			world := g.worldAtScreen(screen, height)
			if distance := math.Hypot(float64(ground.X-world.X), float64(ground.Y-world.Y)); distance > 0.001 {
				t.Errorf("%s, height %g: screen coordinate aims at %+v, want %+v", test.zone, height, world, ground)
			}
		}
	}
}

func TestElevatedDungeonMovementHasEqualScreenSpeed(t *testing.T) {
	const side, duration, zoom = 12, 0.2, 1.65
	g := game{
		dungeonFloor: &protocol.DungeonFloor{Level: 1},
		world:        worldmap.Map{Width: side, Height: side, Collision: make([]string, side*side)},
		camera:       rl.NewCamera2D(rl.NewVector2(810, 430), tileCenter(5, 5), 0, zoom),
		moving:       true,
	}
	for index := range g.world.Collision {
		g.world.Collision[index] = "@"
	}
	wantSpeed := playerSpeed * zoom
	for _, test := range []struct {
		name      string
		direction rl.Vector2
	}{
		{"right", rl.Vector2{X: 1}}, {"left", rl.Vector2{X: -1}},
		{"down", rl.Vector2{Y: 1}}, {"up", rl.Vector2{Y: -1}},
		{"diagonal", rl.Vector2{X: 1, Y: -1}},
	} {
		t.Run(test.name, func(t *testing.T) {
			spawn := tileCenter(5, 5)
			g.playerDest.X, g.playerDest.Y = spawn.X, spawn.Y
			g.movement = rl.NewVector2(test.direction.X*playerSpeed, test.direction.Y*playerSpeed)
			start := rl.GetWorldToScreen2D(spawn, g.camera)
			g.movePlayer(duration)
			end := rl.GetWorldToScreen2D(rl.NewVector2(g.playerDest.X, g.playerDest.Y), g.camera)
			dx, dy := end.X-start.X, end.Y-start.Y
			if speed := math.Hypot(float64(dx), float64(dy)) / duration; math.Abs(speed-wantSpeed) > 0.01 {
				t.Errorf("screen speed = %g, want %g pixels per second", speed, wantSpeed)
			}
			if cross := dx*test.direction.Y - dy*test.direction.X; math.Abs(float64(cross)) > 0.01 ||
				dx*test.direction.X+dy*test.direction.Y <= 0 {
				t.Errorf("direction %+v moved by (%g, %g) on screen", test.direction, dx, dy)
			}
		})
	}
}
