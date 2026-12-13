package client

import (
	"math"

	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *game) drawDungeonGroundCoin(coin protocol.DungeonCoin, now int64) {
	center := rl.NewVector2(coin.X, coin.Y)
	seconds := float64(now%60000) / 1000
	bob := float32(math.Sin(seconds*2*math.Pi + float64(coin.ID)*1.3))
	rl.DrawEllipse(int32(center.X), int32(center.Y+1), 4, 1.8, rl.NewColor(24, 19, 25, 145))
	if g.elevatedDungeon() {
		center = raiseDungeonPoint(center, 6-1.6*bob)
	} else {
		center.Y += bob - 4
	}
	drawDungeonCoin(center)
}

func drawDungeonCoin(center rl.Vector2) {
	x, y := int32(center.X), int32(center.Y)
	rl.DrawEllipse(x, y, 4.5, 5.5, rl.NewColor(71, 41, 28, 255))
	rl.DrawEllipse(x, y, 3.5, 4.5, rl.NewColor(233, 161, 52, 255))
	rl.DrawLine(x-1, y-2, x-1, y+1, rl.NewColor(255, 229, 136, 255))
	rl.DrawPixel(x+1, y+2, rl.NewColor(173, 101, 34, 255))
}
