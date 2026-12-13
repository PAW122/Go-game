package client

import (
	"time"

	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *game) useDungeonBow() {
	pressed := rl.IsMouseButtonPressed(rl.MouseButtonLeft)
	if g.online == nil || !g.onlineState.RoomReady || g.onlineState.Combat == nil {
		g.cancelDungeonBowDraw()
		if pressed && g.onlineState.RoomReady && g.onlineState.Combat == nil {
			g.notify("Combat requires an updated server.")
		}
		return
	}
	if !g.bowDrawStarted.IsZero() && !rl.IsWindowFocused() {
		g.cancelDungeonBowDraw()
		return
	}

	switch {
	case pressed:
		if g.online.BeginDungeonBowDraw() {
			g.bowDrawStarted = time.Now()
		}
	case g.bowDrawStarted.IsZero():
		return
	case rl.IsMouseButtonReleased(rl.MouseButtonLeft):
		if g.dungeonDoorwayAt(g.playerDest.X, g.playerDest.Y) {
			g.cancelDungeonBowDraw()
			g.notify("Step away from the gate to attack.")
			return
		}
		now := time.UnixMilli(g.dungeonClock())
		aim := g.aimWorldAtHeight(g.dungeonWeaponElevation())
		if g.itemCooldown.progress(now) < 1 || !g.online.UseDungeonItem(protocol.ItemBow, aim.X, aim.Y) {
			g.cancelDungeonBowDraw()
			return
		}
		weapon, _ := protocol.Weapon(protocol.ItemBow)
		g.itemCooldown = hotbarCooldown{item: protocol.ItemBow, started: now, duration: weapon.Cooldown}
		g.bowDrawStarted = time.Time{}
	case !rl.IsMouseButtonDown(rl.MouseButtonLeft):
		g.cancelDungeonBowDraw()
	}
}

func (g *game) cancelDungeonBowDraw() {
	if g.bowDrawStarted.IsZero() {
		return
	}
	g.bowDrawStarted = time.Time{}
	if g.online != nil {
		g.online.CancelDungeonBowDraw()
	}
}

func drawDrawnBow(hand, aim rl.Vector2, progress float32) {
	point := func(along, side float32) rl.Vector2 {
		along -= 4 // Anchor the bow at the center of the grip.
		return rl.NewVector2(hand.X+aim.X*along-aim.Y*side, hand.Y+aim.Y*along+aim.X*side)
	}
	tip := -3 - 2*progress
	nock := -3 - 8*progress
	upper, lower := point(tip, -8), point(tip, 8)
	stringCenter := point(nock, 0)
	stringInk := rl.NewColor(217, 214, 193, 255)
	rl.DrawLineEx(upper, stringCenter, 1, stringInk)
	rl.DrawLineEx(stringCenter, lower, 1, stringInk)

	wood := rl.NewColor(196, 128, 69, 255)
	limbs := [...]rl.Vector2{upper, point(2, -5), point(4, 0), point(2, 5), lower}
	for i := 1; i < len(limbs); i++ {
		rl.DrawLineEx(limbs[i-1], limbs[i], 2.4, rl.NewColor(56, 35, 38, 255))
		rl.DrawLineEx(limbs[i-1], limbs[i], 1.3, wood)
	}

	arrowInk := rl.NewColor(236, 220, 178, 255)
	if progress == 1 {
		arrowInk = rl.NewColor(255, 207, 114, 255)
	}
	arrowhead := point(nock+18, 0)
	rl.DrawLineEx(stringCenter, arrowhead, 1.1, arrowInk)
	rl.DrawLineEx(point(nock+15, -1.5), arrowhead, 1, arrowInk)
	rl.DrawLineEx(point(nock+15, 1.5), arrowhead, 1, arrowInk)
}

func drawBowDrawMeter(player rl.Vector2, progress float32) {
	const width = 25
	x, y := int32(player.X)-width/2, int32(player.Y)+19
	rl.DrawRectangle(x-1, y-1, width+2, 5, rl.NewColor(17, 16, 25, 235))
	rl.DrawRectangle(x, y, width, 3, rl.NewColor(71, 62, 72, 255))
	ink := rl.NewColor(184, 159, 134, 255)
	if progress == 1 {
		ink = rl.NewColor(255, 207, 114, 255)
	}
	rl.DrawRectangle(x, y, int32(width*progress), 3, ink)
}
