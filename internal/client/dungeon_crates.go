package client

import (
	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *game) dungeonCrateHP(index int) int {
	if combat := g.onlineState.Combat; combat != nil && index < len(combat.CrateHP) {
		return combat.CrateHP[index]
	}
	return protocol.CrateMaxHP
}

func (g *game) dungeonCrateBlocks(column, row int) bool {
	if len(g.dungeonCrateIndex) == 0 {
		return false
	}
	index := g.dungeonCrateIndex[row*g.world.Width+column]
	return index > 0 && g.dungeonCrateHP(index-1) > 0
}

func (g *game) drawDungeonCrates() {
	topLeft, bottomRight := g.dungeonViewport()
	for index, tile := range g.dungeonFloor.Crates {
		hp := g.dungeonCrateHP(index)
		x, y := int32(tile.Column*tileSize), int32(tile.Row*tileSize)
		if hp <= 0 || float32(x+tileSize) < topLeft.X || float32(x) > bottomRight.X ||
			float32(y+tileSize) < topLeft.Y || float32(y) > bottomRight.Y {
			continue
		}
		drawDungeonCrate(x, y, hp)
	}
}

func drawDungeonCrate(x, y int32, hp int) {
	outline := rl.NewColor(55, 37, 36, 255)
	wood := rl.NewColor(132, 83, 53, 255)
	trim := rl.NewColor(183, 120, 67, 255)
	rl.DrawRectangle(x, y, tileSize, tileSize, outline)
	rl.DrawRectangle(x+1, y+1, tileSize-2, tileSize-2, trim)
	rl.DrawRectangle(x+3, y+3, tileSize-6, tileSize-6, wood)
	rl.DrawRectangle(x+3, y+7, tileSize-6, 1, rl.NewColor(98, 60, 45, 255))
	rl.DrawLineEx(rl.NewVector2(float32(x+3), float32(y+12)), rl.NewVector2(float32(x+12), float32(y+3)), 2, trim)
	for _, dx := range [...]int32{2, 13} {
		rl.DrawPixel(x+dx, y+2, outline)
		rl.DrawPixel(x+dx, y+13, outline)
	}
	if hp < protocol.CrateMaxHP {
		rl.DrawLine(x+9, y+3, x+7, y+7, outline)
		rl.DrawLine(x+7, y+7, x+10, y+9, outline)
		if hp <= protocol.CrateMaxHP/2 {
			rl.DrawLine(x+10, y+9, x+8, y+13, outline)
		}
	}
}
