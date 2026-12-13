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

func drawElevatedDungeonCrate(center rl.Vector2, hp int) {
	const crateHeight = 14
	base := dungeonPropFootprint(center, 7, 7)
	lid := raiseDungeonFootprint(base, crateHeight)
	outline := rl.NewColor(57, 34, 37, 255)
	highlight := rl.NewColor(206, 132, 75, 255)
	drawDungeonBox(base, lid, rl.NewColor(178, 113, 69, 255),
		rl.NewColor(110, 63, 49, 255), rl.NewColor(147, 84, 55, 255))
	for side := 1; side <= 2; side++ {
		rl.DrawLineEx(base[side], base[side+1], 1, outline)
		rl.DrawLineEx(lid[side], base[side], 1, outline)
		rl.DrawLineEx(raiseDungeonPoint(base[side], 6), raiseDungeonPoint(base[side+1], 6), 1, outline)
		rl.DrawLineEx(raiseDungeonPoint(base[side], 2), raiseDungeonPoint(base[side+1], 11), 2, highlight)
	}
	rl.DrawLineEx(lid[3], base[3], 1, outline)
	for index, point := range lid {
		rl.DrawLineEx(point, lid[(index+1)%len(lid)], 1.4, highlight)
	}
	rl.DrawLineEx(rl.Vector2Lerp(lid[0], lid[1], .58), rl.Vector2Lerp(lid[3], lid[2], .58), 1, outline)
	if hp < protocol.CrateMaxHP {
		from := rl.Vector2Lerp(lid[2], lid[1], .35)
		middle := rl.Vector2Lerp(lid[2], base[1], .45)
		rl.DrawLineEx(from, middle, 1.5, outline)
		if hp <= protocol.CrateMaxHP/2 {
			rl.DrawLineEx(middle, rl.Vector2Lerp(lid[2], base[2], .68), 1.5, outline)
		}
	}
}
