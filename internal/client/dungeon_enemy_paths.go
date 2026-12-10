package client

import rl "github.com/gen2brain/raylib-go/raylib"

func (g *game) drawDungeonEnemyPaths() {
	combat := g.onlineState.Combat
	if combat == nil || len(combat.EnemyPaths) == 0 {
		return
	}
	topLeft, bottomRight := g.dungeonViewport()
	ink := rl.NewColor(108, 240, 218, 210)
	for index, path := range combat.EnemyPaths {
		if len(path) == 0 || combat.EnemyHP[index] == 0 || index >= len(g.onlineState.EnemyPositions) {
			continue
		}
		enemy := g.onlineState.EnemyPositions[index]
		if enemy.X < topLeft.X || enemy.X > bottomRight.X || enemy.Y < topLeft.Y || enemy.Y > bottomRight.Y {
			continue
		}
		from := rl.NewVector2(enemy.X, enemy.Y)
		for _, tile := range path {
			to := tileCenter(tile.Column, tile.Row)
			rl.DrawLineEx(from, to, 1.5, ink)
			rl.DrawCircleV(to, 2, ink)
			from = to
		}
		rl.DrawCircleLines(int32(from.X), int32(from.Y), 5, ink)
	}
}
