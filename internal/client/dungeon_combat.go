package client

import (
	"math"
	"time"

	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *game) dungeonPlayerDown() bool {
	combat := g.onlineState.Combat
	return g.dungeonFloor != nil && combat != nil && combat.Vitals.HP == 0
}

func (g *game) selectDungeonHotbar() {
	count := len(g.onlineState.Combat.ActiveLoadout())
	for slot := 0; slot < count; slot++ {
		if rl.IsKeyPressed(rl.KeyOne+int32(slot)) || rl.IsKeyPressed(rl.KeyKp1+int32(slot)) {
			g.hotbarSlot = slot
			return
		}
	}
	switch wheel := rl.GetMouseWheelMove(); {
	case wheel > 0:
		g.hotbarSlot = (g.hotbarSlot + count - 1) % count
	case wheel < 0:
		g.hotbarSlot = (g.hotbarSlot + 1) % count
	}
}

func (g *game) useDungeonHotbarItem() {
	item := g.onlineState.Combat.ActiveLoadout()[g.hotbarSlot]
	if item == protocol.ItemBow {
		g.useDungeonBow()
		return
	}
	g.cancelDungeonBowDraw()
	weapon, armed := protocol.Weapon(item)
	pressed := rl.IsMouseButtonPressed(rl.MouseButtonLeft)
	if !pressed && !(armed && weapon.AutoFire && rl.IsMouseButtonDown(rl.MouseButtonLeft)) {
		return
	}
	now := time.UnixMilli(g.dungeonClock())
	if g.online == nil || !g.onlineState.RoomReady || now.Before(g.nextItemUse) {
		return
	}
	combat := g.onlineState.Combat
	if combat == nil {
		if pressed {
			g.notify("Combat requires an updated server.")
		}
		return
	}
	aim := rl.GetScreenToWorld2D(rl.GetMousePosition(), g.camera)
	cooldown := weapon.Cooldown
	if item == protocol.ItemHealingPotion {
		switch {
		case combat.Vitals.Potions == 0:
			g.notify("No healing potions left.")
			return
		case combat.Vitals.HP == protocol.MaxHP:
			g.notify("Health is already full.")
			return
		}
		cooldown = 350 * time.Millisecond
	}
	if g.online.UseDungeonItem(item, aim.X, aim.Y) {
		g.nextItemUse = now.Add(cooldown)
	}
}

func (g *game) drawHeldItem(item protocol.ItemKind) {
	player := rl.NewVector2(g.playerDest.X, g.playerDest.Y)
	weapon, _ := protocol.Weapon(item)
	gripY := player.Y + protocol.DungeonWeaponGripY
	if weapon.ProjectileSpeed > 0 && !g.canWalk(player.X, gripY) {
		gripY = player.Y
	}
	aimY := gripY
	if weapon.Melee {
		aimY = player.Y
	}
	aim := rl.GetScreenToWorld2D(rl.GetMousePosition(), g.camera)
	angle := math.Atan2(float64(aim.Y-aimY), float64(aim.X-player.X))
	direction := rl.NewVector2(float32(math.Cos(angle)), float32(math.Sin(angle)))
	hand := rl.NewVector2(player.X+9*direction.X, gripY)
	if item == protocol.ItemBow && !g.bowDrawStarted.IsZero() {
		progress := min(1, float32(time.Since(g.bowDrawStarted))/float32(protocol.BowDrawTime))
		drawDrawnBow(hand, direction, progress)
		drawBowDrawMeter(player, progress)
		return
	}
	if item == protocol.ItemHealingPotion {
		if combat := g.onlineState.Combat; combat != nil && combat.Vitals.Potions == 0 {
			return
		}
		angle = 0
	}
	g.drawCombatItemIcon(item, hand, 18, float32(angle*180/math.Pi))
}

func (g *game) drawDungeonAttacks() {
	const lifetime = 155
	now := g.dungeonClock()
	for _, attack := range g.onlineState.Attacks {
		age := max(int64(0), now-attack.ServerTime)
		if age >= lifetime {
			continue
		}
		from := rl.NewVector2(attack.FromX, attack.FromY)
		alpha := uint8((lifetime - age) * 255 / lifetime)
		switch attack.Item {
		case protocol.ItemAxe:
			drawMeleeSweep(from, attack.Sweep, rl.NewColor(240, 178, 107, alpha))
		case protocol.ItemSword:
			drawMeleeSweep(from, attack.Sweep, rl.NewColor(186, 239, 250, alpha))
		case protocol.ItemSpear:
			drawMeleeSweep(from, attack.Sweep, rl.NewColor(189, 221, 175, alpha))
		}
	}
}

func drawMeleeSweep(from rl.Vector2, sweep []protocol.DungeonAttackPoint, ink rl.Color) {
	if len(sweep) < 2 {
		return
	}
	fill := ink
	fill.A /= 5
	previous := rl.NewVector2(sweep[0].X, sweep[0].Y)
	for _, point := range sweep[1:] {
		next := rl.NewVector2(point.X, point.Y)
		a, b := previous, next
		if (a.X-from.X)*(b.Y-from.Y) > (a.Y-from.Y)*(b.X-from.X) {
			a, b = b, a
		}
		rl.DrawTriangle(from, a, b, fill)
		// Keep the bright rim inside the same fan as the damage.
		const innerRadius = 0.96
		innerA := rl.Vector2Lerp(from, a, innerRadius)
		innerB := rl.Vector2Lerp(from, b, innerRadius)
		rl.DrawTriangle(innerA, a, b, ink)
		rl.DrawTriangle(innerA, b, innerB, ink)
		previous = next
	}
}
