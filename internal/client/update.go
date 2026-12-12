package client

import (
	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *game) update() {
	remaining := min(rl.GetFrameTime(), 0.25)
	speedScale := float32(1)
	if g.movement.X != 0 && g.movement.Y != 0 {
		speedScale = 0.7071068
	}
	for remaining > 0 && g.moving {
		step := min(remaining, 0.04)
		x := g.playerDest.X + g.movement.X*step*speedScale
		y := g.playerDest.Y + g.movement.Y*step*speedScale
		if g.canMoveTo(x, g.playerDest.Y) {
			g.playerDest.X = x
		}
		if g.canMoveTo(g.playerDest.X, y) {
			g.playerDest.Y = y
		}
		remaining -= step
	}
	if g.dungeonFloor != nil {
		g.dungeonMap.discover(g.dungeonFloor, protocol.Tile{
			Column: int(g.playerDest.X / tileSize),
			Row:    int(g.playerDest.Y / tileSize),
		})
	}

	now := g.networkClock()
	if g.animationStart == 0 || g.wasMoving != g.moving || g.animationDirection != g.direction {
		g.animationStart = now
		g.wasMoving = g.moving
		g.animationDirection = g.direction
	}
	started := g.animationStart
	self := g.onlineState.Self
	if self.World == g.zone && self.Moving == g.moving && self.Direction == g.direction &&
		self.AnimationStart > 0 && self.AnimationStart >= started-75 {
		started = self.AnimationStart
	}
	g.frame = protocol.AnimationFrame(now, started, g.moving)
	g.playerSrc.X = g.playerSrc.Width * float32(g.frame)
	g.playerSrc.Y = g.playerSrc.Height * float32(g.direction)

	g.updateCamera()
}

func (g *game) canWalk(x, y float32) bool {
	column, row := int(x/tileSize), int(y/tileSize)
	return x >= 0 && y >= 0 && g.world.Walkable(column, row) &&
		!g.dungeonCrateBlocks(column, row) && !g.dungeonDoorBlocks(column, row)
}

func (g *game) canMoveTo(x, y float32) bool {
	if g.dungeonPlayerDown() {
		return g.dungeonFloor.ContainsPosition(x, y)
	}
	return g.canWalk(x, y)
}
