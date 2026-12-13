package client

import (
	"math"

	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *game) drawDungeonObstacles() {
	obstacles := g.dungeonFloor.Obstacles
	if len(obstacles) == 0 {
		return
	}
	topLeft, bottomRight := g.dungeonViewport()
	visible := func(point rl.Vector2) bool {
		return point.X+tileSize >= topLeft.X && point.X <= bottomRight.X &&
			point.Y+tileSize >= topLeft.Y && point.Y <= bottomRight.Y
	}
	now := g.dungeonClock()
	phase := protocol.DungeonSpikePhase(g.dungeonFloor.Seed, now)
	pulse := float32((1 + math.Sin(float64(now%520)*2*math.Pi/520)) * .5)
	masonry := &dungeonSlate
	if g.dungeonFloor.Layout == protocol.DungeonLayoutCastle {
		masonry = &castleLimestone
	}
	for _, obstacle := range obstacles {
		origin := dungeonObstacleOrigin(obstacle.Tile)
		if !visible(origin) {
			continue
		}
		switch obstacle.Kind {
		case protocol.ObstacleWater:
			g.drawDungeonWater(obstacle.Tile, origin, now, masonry)
		case protocol.ObstacleSpikes:
			drawDungeonSpikePlate(origin, phase, pulse)
		}
	}
	if phase == protocol.SpikesRaised {
		// Draw tips after every plate so a neighboring plate never cuts off a tall spike.
		for _, obstacle := range obstacles {
			origin := dungeonObstacleOrigin(obstacle.Tile)
			if obstacle.Kind == protocol.ObstacleSpikes && visible(origin) {
				drawDungeonSpikeTips(origin)
			}
		}
	}
}

func dungeonObstacleOrigin(tile protocol.Tile) rl.Vector2 {
	return rl.NewVector2(float32(tile.Column*tileSize), float32(tile.Row*tileSize))
}

func (g *game) drawDungeonWater(tile protocol.Tile, origin rl.Vector2, now int64, masonry *dungeonMasonry) {
	x, y := origin.X, origin.Y
	rl.DrawRectangleRec(rl.NewRectangle(x, y, tileSize, tileSize), rl.NewColor(25, 52, 72, 255))
	// Animate glints without changing the solid water color at shared tile edges.
	phase := float64(now%3200)*2*math.Pi/3200 + float64(tile.Column*3+tile.Row*2)*.73
	sway := float32(math.Sin(phase))
	rl.DrawRectangleRec(rl.NewRectangle(x+3+sway*1.6, y+5+sway*.7, 5.2, 1), rl.NewColor(107, 181, 194, 80))
	rl.DrawRectangleRec(rl.NewRectangle(x+8-sway*1.5, y+10-sway*.7, 4.5, 1), rl.NewColor(83, 143, 164, 75))

	const rim = 2.2
	// Project the lip depth inward on each edge. Along the edge it stays continuous across tiles.
	depth := raiseDungeonPoint(rl.Vector2{}, -4.8)
	shadow := rl.NewColor(17, 33, 48, 255)
	highlight := rl.Fade(masonry.curbHighlight, .85)
	if g.dungeonObstacleAt(protocol.Tile{Column: tile.Column, Row: tile.Row - 1}) != protocol.ObstacleWater {
		rl.DrawRectangleRec(rl.NewRectangle(x, y+rim, tileSize, depth.Y), shadow)
		rl.DrawRectangleRec(rl.NewRectangle(x, y, tileSize, rim), masonry.curb)
		rl.DrawRectangleRec(rl.NewRectangle(x+1, y, tileSize-2, .8), highlight)
	}
	if g.dungeonObstacleAt(protocol.Tile{Column: tile.Column - 1, Row: tile.Row}) != protocol.ObstacleWater {
		rl.DrawRectangleRec(rl.NewRectangle(x+rim, y, depth.X, tileSize), shadow)
		rl.DrawRectangleRec(rl.NewRectangle(x, y, rim, tileSize), masonry.curb)
		rl.DrawRectangleRec(rl.NewRectangle(x, y+1, .8, tileSize-2), highlight)
	}
	if g.dungeonObstacleAt(protocol.Tile{Column: tile.Column, Row: tile.Row + 1}) != protocol.ObstacleWater {
		rl.DrawRectangleRec(rl.NewRectangle(x, y+tileSize-rim-1, tileSize, 1), shadow)
		rl.DrawRectangleRec(rl.NewRectangle(x, y+tileSize-rim, tileSize, rim), masonry.curb)
		rl.DrawRectangleRec(rl.NewRectangle(x+1, y+tileSize-rim, tileSize-2, .8), highlight)
	}
	if g.dungeonObstacleAt(protocol.Tile{Column: tile.Column + 1, Row: tile.Row}) != protocol.ObstacleWater {
		rl.DrawRectangleRec(rl.NewRectangle(x+tileSize-rim-1, y, 1, tileSize), shadow)
		rl.DrawRectangleRec(rl.NewRectangle(x+tileSize-rim, y, rim, tileSize), masonry.curb)
		rl.DrawRectangleRec(rl.NewRectangle(x+tileSize-rim, y+1, .8, tileSize-2), highlight)
	}
}

func drawDungeonSpikePlate(origin rl.Vector2, phase protocol.SpikePhase, pulse float32) {
	x, y := origin.X, origin.Y
	chassis, panel := rl.NewColor(35, 38, 48, 255), rl.NewColor(63, 66, 75, 255)
	trim, socket := rl.NewColor(111, 116, 128, 255), rl.NewColor(27, 30, 40, 255)
	switch phase {
	case protocol.SpikesWarning:
		panel = rl.NewColor(106, 73, 47, 255)
		trim = rl.NewColor(255, uint8(160+54*pulse), 83, 255)
		socket = rl.NewColor(196, uint8(91+57*pulse), 48, 255)
	case protocol.SpikesRaised:
		panel = rl.NewColor(88, 59, 61, 255)
		trim = rl.NewColor(204, 121, 102, 255)
	}
	rl.DrawRectangleRec(rl.NewRectangle(x+1, y+1, tileSize-2, tileSize-2), chassis)
	rl.DrawRectangleRec(rl.NewRectangle(x+2, y+2, tileSize-4, tileSize-4), panel)
	rl.DrawRectangleLinesEx(rl.NewRectangle(x+1.5, y+1.5, tileSize-3, tileSize-3), .8, trim)
	for _, dy := range [...]float32{5, 11} {
		for _, dx := range [...]float32{5, 11} {
			rl.DrawEllipse(int32(x+dx), int32(y+dy), 2.15, 1.65, socket)
		}
	}
	if phase == protocol.SpikesWarning {
		// Bright caps are visible independently of the warning hue.
		rl.DrawRectangleRec(rl.NewRectangle(x+3, y+3, 3, 1), trim)
		rl.DrawRectangleRec(rl.NewRectangle(x+tileSize-6, y+tileSize-4, 3, 1), trim)
	}
}

func drawDungeonSpikeTips(origin rl.Vector2) {
	bright := rl.NewColor(222, 226, 229, 255)
	shaded := rl.NewColor(121, 136, 152, 255)
	for _, y := range [...]float32{5, 11} {
		for _, x := range [...]float32{5, 11} {
			base := rl.NewVector2(origin.X+x, origin.Y+y)
			tip := raiseDungeonPoint(base, 12)
			left := rl.NewVector2(base.X-2.2, base.Y+.5)
			center := rl.NewVector2(base.X+.55, base.Y+1.1)
			right := rl.NewVector2(base.X+2.35, base.Y-.15)
			rl.DrawTriangle(tip, left, center, bright)
			rl.DrawTriangle(tip, center, right, shaded)
		}
	}
}
