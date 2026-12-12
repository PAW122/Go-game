package client

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *game) leaveDungeonAsGhost() {
	if g.online != nil && g.online.Leave() {
		g.pause.Close()
	} else {
		g.notify("Waiting for the dungeon server. Try again.")
	}
}

func (g *game) drawDungeonGhostNotice() {
	remaining := 0
	for _, hp := range g.onlineState.Combat.EnemyHP {
		if hp > 0 {
			remaining++
		}
	}
	label := fmt.Sprintf("Ghost  |  Enemies alive: %d  |  Esc: Return to Lobby", remaining)
	drawGameNotice(label, int32(rl.GetScreenHeight())-60)
}

func drawDungeonGhost(center rl.Vector2, now int64) {
	x := int32(center.X)
	y := int32(center.Y) - 9 + int32(3*math.Sin(float64(now%1300)*2*math.Pi/1300))
	rl.DrawEllipse(x, int32(center.Y)+9, 12, 4, rl.NewColor(105, 212, 229, 55))
	rl.DrawCircle(x, y, 14, rl.NewColor(114, 223, 239, 35))
	rl.DrawCircle(x, y, 10, rl.NewColor(143, 226, 238, 195))
	rl.DrawRectangle(x-9, y, 18, 8, rl.NewColor(160, 231, 242, 170))
	rl.DrawRectangle(x-7, y+8, 5, 3, rl.NewColor(160, 231, 242, 125))
	rl.DrawRectangle(x+2, y+8, 5, 5, rl.NewColor(160, 231, 242, 125))
	rl.DrawRectangle(x-5, y-2, 3, 5, rl.NewColor(34, 64, 82, 230))
	rl.DrawRectangle(x+3, y-2, 3, 5, rl.NewColor(34, 64, 82, 230))
}
