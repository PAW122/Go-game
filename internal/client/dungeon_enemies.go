package client

import (
	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *game) drawDungeonEnemies() {
	idleFrames := [...]int{0, 1, 2, 1}
	tick := int(rl.GetTime() * 6)
	shadow := rl.NewColor(22, 18, 30, 130)
	for index, enemy := range g.dungeonFloor.Enemies {
		position := tileCenter(enemy.Tile.Column, enemy.Tile.Row)
		texture := g.skeletonTexture
		source := rl.NewRectangle(0, 0, 16, 16)
		if enemy.Kind == protocol.EnemySlime {
			texture = g.slimeTexture
			frame := idleFrames[(tick+index)%len(idleFrames)]
			source = rl.NewRectangle(float32(frame*18), 0, 18, 12)
		}
		rl.DrawEllipse(int32(position.X), int32(position.Y+5), 10, 4, shadow)
		destination := rl.NewRectangle(position.X-source.Width, position.Y+6-2*source.Height, 2*source.Width, 2*source.Height)
		rl.DrawTexturePro(texture, source, destination, rl.Vector2{}, 0, rl.White)
	}
}
