package client

import (
	"time"

	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *game) gameplayCursorActive() bool {
	return (g.dungeonFloor != nil || g.zone == protocol.WorldPractice) && !g.dungeonPlayerDown() &&
		!g.assetInspector.IsOpen() && !g.pause.IsOpen() && !g.inventoryOpen && !g.lobbyMenu.IsOpen() && !g.chatOpen && !g.dungeonShopOpen &&
		g.onlineState.DungeonClock.PausedAt == 0
}

func (g *game) drawGameplayCursor() {
	active := g.gameplayCursorActive() && rl.IsWindowFocused() && rl.IsCursorOnScreen()
	if active != rl.IsCursorHidden() {
		if active {
			rl.HideCursor()
		} else {
			rl.ShowCursor()
		}
	}
	if !active {
		return
	}
	recovering := g.dungeonFloor != nil && g.itemCooldown.progress(time.UnixMilli(g.dungeonClock())) < 1
	drawCombatCrosshair(rl.GetMousePosition(), recovering)
}

func drawCombatCrosshair(point rl.Vector2, recovering bool) {
	x, y := int32(point.X), int32(point.Y)
	ink := rl.NewColor(236, 247, 237, 255)
	if recovering {
		ink = rl.NewColor(246, 184, 107, 255)
	}
	const gap, arm = 4, 6
	stroke := func(left, top, width, height int32) {
		rl.DrawRectangle(left-1, top-1, width+2, height+2, rl.NewColor(19, 20, 27, 238))
		rl.DrawRectangle(left, top, width, height, ink)
	}
	stroke(x-gap-arm, y-1, arm, 2)
	stroke(x+gap, y-1, arm, 2)
	stroke(x-1, y-gap-arm, 2, arm)
	stroke(x-1, y+gap, 2, arm)
	stroke(x-1, y-1, 2, 2)
}
