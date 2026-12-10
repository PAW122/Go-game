package client

import (
	"math"

	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *game) drawDungeonSpellGround() {
	combat := g.onlineState.Combat
	if combat == nil || len(combat.Spells) == 0 {
		return
	}
	now := g.networkClock()
	for _, spell := range combat.Spells {
		center := rl.NewVector2(spell.X, spell.Y)
		switch spell.Kind {
		case protocol.SpellHeal:
			age := now - spell.At
			if age >= 0 && age < protocol.DungeonHealEffectMillis {
				drawDungeonHealPulse(center, float32(age)/protocol.DungeonHealEffectMillis)
			}
		case protocol.SpellMeteor:
			if now < spell.At {
				remaining := float32(spell.At-now) / float32(protocol.DungeonMeteorWindup.Milliseconds())
				drawMeteorWarning(center, 1-min(1, remaining))
			}
		}
	}
}

func drawDungeonHealPulse(center rl.Vector2, progress float32) {
	fade := 1 - progress
	radius := protocol.DungeonHealRadius * (0.25 + 0.75*progress)
	x, y := int32(center.X), int32(center.Y)
	rl.DrawCircleV(center, radius, rl.NewColor(98, 231, 145, uint8(35*fade)))
	rl.DrawCircleLines(x, y, radius, rl.NewColor(138, 243, 163, uint8(210*fade)))
	crossY := center.Y - 13 - 15*progress
	ink := rl.NewColor(189, 255, 193, uint8(250*fade))
	rl.DrawRectangleV(rl.NewVector2(center.X-2, crossY-6), rl.NewVector2(4, 12), ink)
	rl.DrawRectangleV(rl.NewVector2(center.X-6, crossY-2), rl.NewVector2(12, 4), ink)
}

func drawMeteorWarning(center rl.Vector2, progress float32) {
	const radius = protocol.DungeonMeteorRadius
	x, y := int32(center.X), int32(center.Y)
	rl.DrawCircleV(center, radius, rl.NewColor(248, 76, 52, uint8(45+50*progress)))
	rl.DrawCircleLines(x, y, radius, rl.NewColor(255, 120, 75, 235))
	rl.DrawCircleLines(x, y, max(2, radius*(1-progress)), rl.NewColor(255, 199, 101, 230))
}

func (g *game) drawDungeonMeteors() {
	combat := g.onlineState.Combat
	if combat == nil || len(combat.Spells) == 0 {
		return
	}
	now := g.networkClock()
	for _, spell := range combat.Spells {
		if spell.Kind != protocol.SpellMeteor {
			continue
		}
		center := rl.NewVector2(spell.X, spell.Y)
		age := now - spell.At
		switch {
		case age < 0:
			const fallMillis = 650
			if age >= -fallMillis {
				drawFallingMeteor(center, 1+float32(age)/fallMillis)
			}
		case age < protocol.DungeonMeteorEffectMillis:
			drawMeteorExplosion(center, float32(age)/protocol.DungeonMeteorEffectMillis)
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

func drawMeteorExplosion(center rl.Vector2, progress float32) {
	fade := 1 - progress
	radius := protocol.DungeonMeteorRadius * (0.30 + 0.70*progress)
	rl.DrawCircleV(center, radius, rl.NewColor(255, 119, 52, uint8(155*fade)))
	rl.DrawCircleLines(int32(center.X), int32(center.Y), radius, rl.NewColor(255, 204, 104, uint8(255*fade)))
	rl.DrawCircleV(center, max(1, 15*fade), rl.NewColor(255, 226, 151, uint8(235*fade)))
	for i := 0; i < 8; i++ {
		angle := (float64(i) + 0.25) * math.Pi / 4
		y, x := math.Sincos(angle)
		distance := radius * (0.55 + float32(i%3)*0.20)
		fragment := rl.NewVector2(center.X+float32(x)*distance, center.Y+float32(y)*distance)
		rl.DrawCircleV(fragment, 1+2*fade, rl.NewColor(255, 223, 151, uint8(230*fade)))
	}
}
