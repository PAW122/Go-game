package server

import (
	"math"
	"time"

	"game/internal/protocol"
)

const enemyMeleeRecovery = 550 * time.Millisecond

type dungeonEnemyMelee struct {
	startedAt time.Time
	struckAt  time.Time
	direction combatPoint
}

type dungeonMeleeHit struct {
	damage int
	from   combatPoint
}

func (r *onlineRoom) advanceDungeonMelee(now time.Time) bool {
	targets := r.dungeonEnemyTargets()
	var hits map[string]dungeonMeleeHit
	changed := false
	for index := range r.combat.enemies {
		enemy := &r.combat.enemies[index]
		weapon, armed := protocol.EnemyMeleeWeapon(r.dungeon.Enemies[index].Kind)
		if !armed || r.combat.enemyHP[index] == 0 {
			continue
		}
		switch {
		case enemy.melee.startedAt.IsZero():
			target, visible := r.nearestVisibleEnemyTarget(enemy.position, targets, weapon.Range, enemy.home)
			if visible {
				enemy.melee = dungeonEnemyMelee{startedAt: now, direction: combatDirection(enemy.position, target.position)}
				enemy.moving = false
				changed = true
			}
		case enemy.melee.struckAt.IsZero() && now.Sub(enemy.melee.startedAt) >= weapon.Windup:
			enemy.melee.struckAt = now
			changed = true
			damage := r.dungeon.EnemyPower(weapon.Damage)
			minimumDot := math.Cos(weapon.HalfAngle)
			for _, target := range targets {
				if damage <= hits[target.id].damage || !r.dungeonEnemyCanStrike(index, target.position) {
					continue
				}
				direction := combatDirection(enemy.position, target.position)
				if enemy.position != target.position && direction.x*enemy.melee.direction.x+direction.y*enemy.melee.direction.y < minimumDot {
					continue
				}
				if hits == nil {
					hits = make(map[string]dungeonMeleeHit)
				}
				hits[target.id] = dungeonMeleeHit{damage: damage, from: enemy.position}
			}
		case !enemy.melee.struckAt.IsZero() && now.Sub(enemy.melee.struckAt) >= enemyMeleeRecovery:
			enemy.melee = dungeonEnemyMelee{}
			changed = true
		}
	}
	for id, hit := range hits {
		player := r.members[id]
		if !now.Before(player.combat.nextDamage) {
			player.takeDungeonDamage(hit.damage, hit.from, now)
		}
	}
	return changed
}

func (r *onlineRoom) dungeonEnemyCanStrike(index int, position combatPoint) bool {
	weapon, armed := protocol.EnemyMeleeWeapon(r.dungeon.Enemies[index].Kind)
	if !armed || r.combat.enemyHP[index] == 0 ||
		!r.dungeonTargetInRoom(r.combat.enemies[index].home, position) {
		return false
	}
	from := r.enemyPosition(index)
	dx, dy := position.x-from.x, position.y-from.y
	distance := math.Hypot(dx, dy)
	return distance <= weapon.Range && r.dungeonLineClear(from, dx, dy, distance)
}

func combatDirection(from, to combatPoint) combatPoint {
	dx, dy := to.x-from.x, to.y-from.y
	if distance := math.Hypot(dx, dy); distance > 0 {
		return combatPoint{dx / distance, dy / distance}
	}
	return combatPoint{y: 1}
}
