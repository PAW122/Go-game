package client

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *game) drawDungeonCoins() {
	combat := g.onlineState.Combat
	if combat == nil || len(combat.CoinDrops) == 0 {
		return
	}
	topLeft, bottomRight := g.dungeonViewport()
	now := float64(g.dungeonClock()%60000) / 1000
	for _, coin := range combat.CoinDrops {
		if coin.X < topLeft.X-8 || coin.X > bottomRight.X+8 || coin.Y < topLeft.Y-8 || coin.Y > bottomRight.Y+8 {
			continue
		}
		bob := float32(math.Sin(now*2*math.Pi + float64(coin.ID)*1.3))
		rl.DrawEllipse(int32(coin.X), int32(coin.Y+1), 4, 1.8, rl.NewColor(24, 19, 25, 145))
		drawDungeonCoin(rl.NewVector2(coin.X, coin.Y-4+bob))
	}
}

func drawDungeonCoin(center rl.Vector2) {
	x, y := int32(center.X), int32(center.Y)
	rl.DrawEllipse(x, y, 4.5, 5.5, rl.NewColor(71, 41, 28, 255))
	rl.DrawEllipse(x, y, 3.5, 4.5, rl.NewColor(233, 161, 52, 255))
	rl.DrawLine(x-1, y-2, x-1, y+1, rl.NewColor(255, 229, 136, 255))
	rl.DrawPixel(x+1, y+2, rl.NewColor(173, 101, 34, 255))
}
