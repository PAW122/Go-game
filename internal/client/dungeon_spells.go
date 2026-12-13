package client

import (
	"math"

	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const dungeonHealGroundMillis = 450

func (g *game) drawDungeonSpellGround() {
	combat := g.onlineState.Combat
	if combat == nil || len(combat.Spells) == 0 {
		return
	}
	now := g.dungeonClock()
	for _, spell := range combat.Spells {
		center := rl.NewVector2(spell.X, spell.Y)
		age := now - spell.At
		switch spell.Kind {
		case protocol.SpellHeal:
			if age >= 0 && age < dungeonHealGroundMillis {
				progress := float32(age) / dungeonHealGroundMillis
				drawDungeonHealPulse(center, progress)
				if len(spell.Targets) == 0 && !g.elevatedDungeon() {
					drawDungeonHealCross(center, progress)
				}
			}
		case protocol.SpellMeteor:
			if age < 0 {
				remaining := -float32(age) / float32(protocol.DungeonMeteorWindup.Milliseconds())
				g.drawMeteorWarning(center, 1-min(1, remaining))
			} else if g.elevatedDungeon() && age < protocol.DungeonMeteorEffectMillis {
				drawMeteorExplosionGround(center, float32(age)/protocol.DungeonMeteorEffectMillis)
			}
		}
	}
}

func drawDungeonHealPulse(center rl.Vector2, progress float32) {
	fade := 1 - progress
	radius := protocol.DungeonHealRadius * (0.25 + 0.75*progress)
	rl.DrawCircleV(center, radius, rl.NewColor(98, 231, 145, uint8(35*fade)))
	rl.DrawCircleLines(int32(center.X), int32(center.Y), radius, rl.NewColor(138, 243, 163, uint8(210*fade)))
}

func drawDungeonHealCross(center rl.Vector2, progress float32) {
	crossY := center.Y - 13 - 15*progress
	ink := rl.NewColor(189, 255, 193, uint8(250*(1-progress)))
	rl.DrawRectangleV(rl.NewVector2(center.X-2, crossY-6), rl.NewVector2(4, 12), ink)
	rl.DrawRectangleV(rl.NewVector2(center.X-6, crossY-2), rl.NewVector2(12, 4), ink)
}

var dungeonHealPlusParticles = [...]struct {
	x, y, spread float32
	radius       int32
	delay        int64
}{
	{x: -8, y: -2, spread: -5, radius: 3},
	{x: 1, y: -6, spread: 1, radius: 4, delay: 32},
	{x: 9, y: 1, spread: 4, radius: 3, delay: 70},
	{x: -1, y: 3, spread: -3, radius: 2, delay: 112},
}

func (g *game) drawDungeonHealParticles(targets []int, age int64) {
	for _, index := range targets {
		if index < 0 || index >= len(g.dungeonFloor.Enemies) {
			continue
		}
		enemy := g.dungeonEnemyVisual(index)
		if enemy.hp <= 0 {
			continue
		}
		_, height := protocol.EnemySpriteDimensions(enemy.kind)
		anchor := enemy.position
		anchor.Y -= float32(height*protocol.EnemySpriteScale + 16)
		if g.settings.ShowEnemyLevels {
			anchor.Y -= 14
		}
		for _, particle := range dungeonHealPlusParticles {
			if age < particle.delay {
				continue
			}
			progress := float32(age-particle.delay) / float32(protocol.DungeonHealEffectMillis-particle.delay)
			fade := min(1, (1-progress)*1.6)
			point := rl.NewVector2(anchor.X+particle.x+particle.spread*progress, anchor.Y+particle.y-19*progress)
			drawDungeonHealPlus(point, particle.radius, uint8(255*fade))
		}
	}
}

func drawDungeonHealPlus(point rl.Vector2, radius int32, alpha uint8) {
	x, y := int32(math.Round(float64(point.X))), int32(math.Round(float64(point.Y)))
	outline := rl.NewColor(21, 64, 46, alpha)
	bright := rl.NewColor(143, 255, 166, alpha)
	rl.DrawRectangle(x-2, y-radius-1, 5, 2*radius+3, outline)
	rl.DrawRectangle(x-radius-1, y-2, 2*radius+3, 5, outline)
	rl.DrawRectangle(x-1, y-radius, 3, 2*radius+1, bright)
	rl.DrawRectangle(x-radius, y-1, 2*radius+1, 3, bright)
}

func (g *game) drawMeteorWarning(center rl.Vector2, progress float32) {
	const radius = protocol.DungeonMeteorRadius
	x, y := int32(center.X), int32(center.Y)
	fill := rl.NewColor(248, 76, 52, uint8(45+50*progress))
	outline := rl.NewColor(255, 120, 75, 235)
	if g.elevatedDungeon() {
		fill.A += 35
	}
	rl.DrawCircleV(center, radius, fill)
	rl.DrawCircleLines(x, y, radius, outline)
	if g.elevatedDungeon() {
		rl.DrawCircleLines(x, y, radius-1.5, outline)
	}
	rl.DrawCircleLines(x, y, max(2, radius*(1-progress)), rl.NewColor(255, 199, 101, 230))
}

func (g *game) drawDungeonSpellAirborne() {
	combat := g.onlineState.Combat
	if combat == nil || len(combat.Spells) == 0 {
		return
	}
	now := g.dungeonClock()
	for _, spell := range combat.Spells {
		center := rl.NewVector2(spell.X, spell.Y)
		age := now - spell.At
		if spell.Kind == protocol.SpellHeal {
			if age >= 0 && age < protocol.DungeonHealEffectMillis {
				if len(spell.Targets) > 0 {
					g.drawDungeonHealParticles(spell.Targets, age)
				} else if g.elevatedDungeon() && age < dungeonHealGroundMillis {
					drawDungeonHealCross(center, float32(age)/dungeonHealGroundMillis)
				}
			}
			continue
		}
		if spell.Kind != protocol.SpellMeteor {
			continue
		}
		switch {
		case age < 0:
			const fallMillis = 650
			if age >= -fallMillis {
				drawFallingMeteor(center, 1+float32(age)/fallMillis)
			}
		case age < protocol.DungeonMeteorEffectMillis:
			progress := float32(age) / protocol.DungeonMeteorEffectMillis
			if !g.elevatedDungeon() {
				drawMeteorExplosionGround(center, progress)
			}
			g.drawMeteorExplosionParticles(center, progress)
		}
	}
}

func drawFallingMeteor(center rl.Vector2, progress float32) {
	height := 112 * (1 - progress*progress)
	rock := rl.NewVector2(center.X-0.45*height, center.Y-height)
	tail := rl.NewVector2(rock.X-19, rock.Y-37)
	rl.DrawLineEx(tail, rock, 9, rl.NewColor(233, 75, 53, 185))
	rl.DrawLineEx(tail, rock, 4, rl.NewColor(255, 196, 81, 240))
	rl.DrawPoly(rock, 6, 9, 22+progress*90, rl.NewColor(255, 141, 63, 255))
	rl.DrawPoly(rock, 6, 6, 22+progress*90, rl.NewColor(105, 50, 42, 255))
	rl.DrawCircleV(rl.NewVector2(rock.X+3, rock.Y+3), 2.8, rl.NewColor(255, 223, 125, 255))
}

func drawMeteorExplosionGround(center rl.Vector2, progress float32) {
	fade := 1 - progress
	radius := protocol.DungeonMeteorRadius * (0.30 + 0.70*progress)
	rl.DrawCircleV(center, radius, rl.NewColor(255, 119, 52, uint8(155*fade)))
	rl.DrawCircleLines(int32(center.X), int32(center.Y), radius, rl.NewColor(255, 204, 104, uint8(255*fade)))
	rl.DrawCircleV(center, max(1, 15*fade), rl.NewColor(255, 226, 151, uint8(235*fade)))
}

func (g *game) drawMeteorExplosionParticles(center rl.Vector2, progress float32) {
	fade := 1 - progress
	radius := protocol.DungeonMeteorRadius * (0.30 + 0.70*progress)
	height := float32(0)
	if g.elevatedDungeon() {
		height = 75 * progress * fade
	}
	for i := 0; i < 8; i++ {
		angle := (float64(i) + 0.25) * math.Pi / 4
		y, x := math.Sincos(angle)
		distance := radius * (0.55 + float32(i%3)*0.20)
		fragment := rl.NewVector2(center.X+float32(x)*distance, center.Y+float32(y)*distance)
		rl.DrawCircleV(raiseDungeonPoint(fragment, height), 1+2*fade, rl.NewColor(255, 223, 151, uint8(230*fade)))
	}
}
