package client

import (
	"math"

	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type dungeonEnemyAttackPose struct {
	offset   rl.Vector2
	charge   float32
	strike   float32
	rotation float32
}

func enemyMeleePose(enemy dungeonEnemyVisual, now int64) dungeonEnemyAttackPose {
	state := enemy.pose
	weapon, found := protocol.EnemyMeleeWeapon(enemy.kind)
	if !found || state.MeleeStartedAt == 0 {
		return dungeonEnemyAttackPose{}
	}
	direction := rl.NewVector2(state.MeleeDX, state.MeleeDY)
	if state.MeleeStruckAt == 0 || state.MeleeStruckAt > now {
		progress := min(1, max(0, float32(now-state.MeleeStartedAt)/float32(weapon.Windup.Milliseconds())))
		return dungeonEnemyAttackPose{
			offset: rl.Vector2Scale(direction, -4*progress), charge: progress, rotation: -12 * direction.X * progress,
		}
	}
	remaining := max(0, 1-float32(now-state.MeleeStruckAt)/protocol.DungeonEnemyStrikeMillis)
	impulse := remaining * remaining
	offset := rl.Vector2Scale(direction, 10*impulse)
	offset.Y -= 3 * impulse
	return dungeonEnemyAttackPose{offset: offset, strike: remaining, rotation: 17 * direction.X * impulse}
}

func (g *game) drawDungeonEnemyMelee(enemy dungeonEnemyVisual, now int64) {
	state := enemy.pose
	if state.MeleeStartedAt == 0 {
		return
	}
	weapon, found := protocol.EnemyMeleeWeapon(enemy.kind)
	if !found {
		return
	}
	pose := enemyMeleePose(enemy, now)
	if state.MeleeStruckAt > 0 && pose.strike == 0 && pose.charge == 0 {
		return
	}
	center := math.Atan2(float64(state.MeleeDY), float64(state.MeleeDX))
	var sweep [13]protocol.DungeonAttackPoint
	for index := range sweep {
		angle := center + weapon.HalfAngle*(2*float64(index)/float64(len(sweep)-1)-1)
		sin, cos := math.Sincos(angle)
		direction := rl.NewVector2(float32(cos), float32(sin))
		end := enemy.position
		for distance := float32(2); distance <= float32(weapon.Range)+1; distance += 2 {
			next := rl.Vector2Add(enemy.position, rl.Vector2Scale(direction, min(distance, float32(weapon.Range))))
			if !g.worldUnobstructed(next.X, next.Y) {
				break
			}
			end = next
		}
		sweep[index] = protocol.DungeonAttackPoint{X: end.X, Y: end.Y}
	}
	ink := rl.NewColor(255, 104, 96, uint8(100+110*pose.charge))
	if pose.strike > 0 {
		ink = rl.NewColor(255, 180, 118, uint8(255*pose.strike))
	}
	g.drawMeleeSweep(enemy.position, sweep[:], ink)
}

func (g *game) drawSkeletonStrikeWeapon(center rl.Vector2, state protocol.DungeonEnemyState, pose dungeonEnemyAttackPose) {
	if pose.strike == 0 && pose.charge == 0 {
		return
	}
	angle := math.Atan2(float64(state.MeleeDY), float64(state.MeleeDX))
	if pose.charge > 0 {
		angle -= math.Copysign(float64(pose.charge)*1.75, float64(state.MeleeDX))
	} else {
		angle += math.Copysign((1-float64(pose.strike))*1.65, float64(state.MeleeDX))
	}
	direction := rl.NewVector2(float32(math.Cos(angle)), float32(math.Sin(angle)))
	hand := projectileOffset(center, direction, 9+5*pose.strike, 0)
	g.drawCombatItemIcon(protocol.ItemSword, hand, 17, float32(angle*180/math.Pi))
}
