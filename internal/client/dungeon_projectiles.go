package client

import (
	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *game) drawDungeonProjectiles() {
	now := g.dungeonClock()
	for _, projectile := range g.onlineState.Projectiles {
		age := max(int64(0), now-projectile.ServerTime)
		if age >= projectile.FlightMillis {
			continue
		}
		from := g.renderDungeonWeaponPoint(rl.NewVector2(projectile.FromX, projectile.FromY))
		to := g.renderDungeonWeaponPoint(rl.NewVector2(projectile.ToX, projectile.ToY))
		if from == to {
			continue
		}
		direction := rl.Vector2Normalize(rl.Vector2Subtract(to, from))
		progress := float32(age) / float32(projectile.FlightMillis)
		position := rl.Vector2Lerp(from, to, progress)
		switch projectile.Item {
		case protocol.ItemBow, protocol.ItemCrossbow:
			drawFlyingArrow(position, direction, projectile.Hostile)
		case protocol.ItemShotgun:
			drawFlyingPellet(position)
		default:
			drawFlyingBullet(position, direction, projectile.Item, projectile.Hostile)
		}
	}
	for _, impact := range g.onlineState.Impacts {
		g.drawProjectileImpact(impact, now)
	}
}

func projectileOffset(point, direction rl.Vector2, forward, sideways float32) rl.Vector2 {
	return rl.NewVector2(
		point.X+direction.X*forward-direction.Y*sideways,
		point.Y+direction.Y*forward+direction.X*sideways,
	)
}

func drawFlyingArrow(tip, direction rl.Vector2, hostile bool) {
	outline := rl.NewColor(34, 30, 42, 255)
	shaft := rl.NewColor(196, 146, 97, 255)
	fletching := rl.NewColor(215, 144, 166, 255)
	arrowhead := rl.NewColor(240, 238, 227, 255)
	if hostile {
		outline = rl.NewColor(94, 37, 46, 255)
		shaft = rl.NewColor(249, 112, 90, 255)
		fletching = rl.NewColor(255, 151, 92, 255)
		arrowhead = rl.NewColor(255, 211, 142, 255)
	}
	tail := projectileOffset(tip, direction, -14, 0)
	base := projectileOffset(tip, direction, -5, 0)
	rl.DrawLineEx(tail, base, 3.2, outline)
	rl.DrawLineEx(tail, base, 1.6, shaft)
	rl.DrawLineEx(projectileOffset(tip, direction, -10, 0), projectileOffset(tip, direction, -14, -2.6), 1.6, fletching)
	rl.DrawLineEx(projectileOffset(tip, direction, -10, 0), projectileOffset(tip, direction, -14, 2.6), 1.6, fletching)
	rl.DrawTriangle(tip, projectileOffset(tip, direction, -5.7, -3.2), projectileOffset(tip, direction, -5.7, 3.2), outline)
	rl.DrawTriangle(projectileOffset(tip, direction, -1.1, 0),
		projectileOffset(tip, direction, -4.8, -2), projectileOffset(tip, direction, -4.8, 2),
		arrowhead)
}

func drawFlyingPellet(position rl.Vector2) {
	rl.DrawCircleV(position, 2.2, rl.NewColor(92, 40, 41, 255))
	rl.DrawCircleV(position, 1.35, rl.NewColor(255, 161, 91, 255))
}

func drawFlyingBullet(tip, direction rl.Vector2, item protocol.ItemKind, hostile bool) {
	length, radius := float32(5.5), float32(2.1)
	brass := rl.NewColor(227, 170, 88, 255)
	if item == protocol.ItemRifle {
		length, radius = 8, 2.5
		brass = rl.NewColor(241, 134, 73, 255)
	}
	outline := rl.NewColor(42, 28, 38, 255)
	highlight := rl.NewColor(255, 227, 155, 255)
	if hostile {
		length, radius = 11, 2.1
		outline = rl.NewColor(94, 37, 46, 255)
		brass = rl.NewColor(247, 89, 107, 255)
		highlight = rl.NewColor(255, 199, 144, 255)
	}
	tail := projectileOffset(tip, direction, -length, 0)
	nose := projectileOffset(tip, direction, -radius, 0)
	rl.DrawLineEx(tail, nose, 2*radius+1.6, outline)
	rl.DrawCircleV(tail, radius+0.8, outline)
	rl.DrawCircleV(nose, radius+0.8, outline)
	rl.DrawLineEx(tail, nose, 2*radius-1, brass)
	rl.DrawCircleV(tail, radius-0.5, brass)
	rl.DrawCircleV(nose, radius-0.5, highlight)
}

func (g *game) drawProjectileImpact(impact protocol.DungeonImpact, now int64) {
	const lifetime = 145
	age := max(int64(0), now-impact.ServerTime)
	if age >= lifetime {
		return
	}
	progress := float32(age) / lifetime
	fade := uint8((1 - progress) * 255)
	center := g.renderDungeonWeaponPoint(rl.NewVector2(impact.X, impact.Y))
	ink := rl.NewColor(247, 204, 129, fade)
	switch {
	case impact.Player:
		ink = rl.NewColor(255, 103, 113, fade)
	case impact.Enemy:
		ink = rl.NewColor(255, 145, 128, fade)
	case impact.Hostile:
		ink = rl.NewColor(250, 168, 96, fade)
	}
	directions := [...]rl.Vector2{{X: -0.8, Y: -0.6}, {X: 0.6, Y: -0.8}, {X: 1}, {X: -0.45, Y: 0.9}}
	for index, direction := range directions {
		distance := 2.5 + float32(index) + 7*progress
		fragment := projectileOffset(center, direction, distance, 0)
		rl.DrawRectangleV(fragment, rl.NewVector2(1.7, 1.7), ink)
	}
	if age < 45 {
		rl.DrawCircleV(center, 2.5, ink)
	}
}
