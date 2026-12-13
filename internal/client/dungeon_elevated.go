package client

import (
	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *game) elevatedDungeon() bool {
	return g.dungeonFloor != nil
}

// Height moves toward the upper left. Both axes on the ground keep the same scale.
func raiseDungeonPoint(point rl.Vector2, height float32) rl.Vector2 {
	return rl.NewVector2(point.X-0.22*height, point.Y-0.64*height)
}

func (g *game) aimWorld() rl.Vector2 {
	return g.aimWorldAtHeight(0)
}

func (g *game) aimWorldAtHeight(height float32) rl.Vector2 {
	return g.worldAtScreen(rl.GetMousePosition(), height)
}

func (g *game) worldAtScreen(screen rl.Vector2, height float32) rl.Vector2 {
	point := rl.GetScreenToWorld2D(screen, g.camera)
	if g.elevatedDungeon() || g.zone == protocol.WorldPractice {
		return raiseDungeonPoint(point, -height)
	}
	return point
}
