package server

import (
	"math"
	"slices"

	"game/internal/protocol"
)

func (r *onlineRoom) dungeonMelee(from, direction combatPoint, weapon protocol.WeaponStats, attacker *onlinePlayer) ([]protocol.DungeonAttackPoint, bool) {
	const arcSegments = 24
	reach := float64(weapon.Range)
	halfAngle := weapon.MeleeHalfAngle
	aim := math.Atan2(direction.y, direction.x)
	attackRoom := r.dungeonAttackRoom(enemyTile(from))
	walkable := r.dungeonAttackWalkable(attackRoom, r.dungeonWalkable)
	angles := make([]float64, 0, arcSegments+1)
	for i := 0; i <= arcSegments; i++ {
		angles = append(angles, -halfAngle+2*halfAngle*float64(i)/arcSegments)
	}
	angles = addMeleeCornerAngles(angles, from, direction, reach, halfAngle, walkable)
	slices.Sort(angles)

	sweep := make([]protocol.DungeonAttackPoint, 0, len(angles))
	crates := make(map[int]struct{})
	for _, angle := range angles {
		dy, dx := math.Sincos(aim + angle)
		distance, blocker := traceDungeonRay(walkable, from, combatPoint{dx, dy}, reach)
		sweep = append(sweep, protocol.DungeonAttackPoint{X: float32(from.x + dx*distance), Y: float32(from.y + dy*distance)})
		if index := r.crateAt(blocker); distance < reach && index >= 0 && r.dungeonAttackCanReachTile(attackRoom, blocker) {
			crates[index] = struct{}{}
		}
	}

	hit := len(crates) != 0
	for index, enemy := range r.dungeon.Enemies {
		if r.combat.enemyHP[index] == 0 {
			continue
		}
		position := r.enemyPosition(index)
		if !r.dungeonAttackCanReachTile(attackRoom, enemyTile(position)) {
			continue
		}
		sprite, bands := enemySpriteHitbox(enemy.Kind, position)
		if sprite.right < from.x-reach || sprite.left > from.x+reach ||
			sprite.bottom < from.y-reach || sprite.top > from.y+reach {
			continue
		}
		if sweepHitsEnemy(from, sweep, sprite, bands) {
			hit = r.damageEnemy(index, weapon.Damage, attacker) || hit
		}
	}
	for index := range crates {
		r.damageCrate(index, weapon.Damage)
	}
	return sweep, hit
}

// Trace both sides of obstacle corners so the outline follows tile edges where
// the unobstructed distance changes abruptly.
func addMeleeCornerAngles(angles []float64, from, direction combatPoint, reach, halfAngle float64, walkable func(protocol.Tile) bool) []float64 {
	const epsilon = 0.000001
	left, right := int(math.Floor((from.x-reach)/protocol.TileSize)), int((from.x+reach)/protocol.TileSize)
	top, bottom := int(math.Floor((from.y-reach)/protocol.TileSize)), int((from.y+reach)/protocol.TileSize)
	for row := top; row <= bottom; row++ {
		for column := left; column <= right; column++ {
			dx := float64(column*protocol.TileSize) - from.x
			dy := float64(row*protocol.TileSize) - from.y
			distanceSquared := dx*dx + dy*dy
			if distanceSquared == 0 || distanceSquared >= reach*reach {
				continue
			}
			angle := math.Atan2(direction.x*dy-direction.y*dx, direction.x*dx+direction.y*dy)
			if angle <= -halfAngle || angle >= halfAngle {
				continue
			}
			open := 0
			for _, tile := range [...]protocol.Tile{
				{Column: column - 1, Row: row - 1}, {Column: column, Row: row - 1},
				{Column: column - 1, Row: row}, {Column: column, Row: row},
			} {
				if walkable(tile) {
					open++
				}
			}
			if open > 0 && open < 4 {
				angles = append(angles, max(-halfAngle, angle-epsilon), min(halfAngle, angle+epsilon))
			}
		}
	}
	return angles
}

func sweepHitsEnemy(from combatPoint, sweep []protocol.DungeonAttackPoint, sprite combatRect, bands []enemyHitBand) bool {
	for i := 1; i < len(sweep); i++ {
		a := combatPoint{float64(sweep[i-1].X), float64(sweep[i-1].Y)}
		b := combatPoint{float64(sweep[i].X), float64(sweep[i].Y)}
		if (a.x-from.x)*(b.y-from.y)-(a.y-from.y)*(b.x-from.x) <= 0 {
			continue
		}
		triangle := [3]combatPoint{from, a, b}
		if !meleeTriangleIntersects(triangle, sprite) {
			continue
		}
		for _, band := range bands {
			if meleeTriangleIntersects(triangle, band.bounds(sprite)) {
				return true
			}
		}
	}
	return false
}

// The box axes and the triangle edge normals cover all separating axes.
func meleeTriangleIntersects(triangle [3]combatPoint, box combatRect) bool {
	a, b, c := triangle[0], triangle[1], triangle[2]
	if max(a.x, b.x, c.x) < box.left || min(a.x, b.x, c.x) > box.right ||
		max(a.y, b.y, c.y) < box.top || min(a.y, b.y, c.y) > box.bottom {
		return false
	}
	for i, point := range triangle {
		next := triangle[(i+1)%len(triangle)]
		dx, dy := next.x-point.x, next.y-point.y
		x, y := box.right, box.bottom
		if dy > 0 {
			x = box.left
		}
		if dx < 0 {
			y = box.top
		}
		if dx*(y-point.y)-dy*(x-point.x) < 0 {
			return false
		}
	}
	return true
}
