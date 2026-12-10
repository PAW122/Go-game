package server

import (
	"math"

	"game/internal/protocol"
)

type enemyHitBand struct {
	inset, top, bottom int
}

type combatRect struct {
	left, top, right, bottom float64
}

// Each band covers rows of the enemy sprite with the same opaque width.
// The slime uses the combined outline of its three idle frames.
var skeletonHitBands = [...]enemyHitBand{
	{5, 0, 1}, {4, 1, 2}, {3, 2, 6}, {4, 6, 7}, {3, 7, 8}, {2, 8, 9},
	{1, 9, 11}, {2, 11, 12}, {4, 12, 14},
}

var slimeHitBands = [...]enemyHitBand{
	{6, 2, 3}, {5, 3, 4}, {4, 4, 5}, {3, 5, 6},
	{2, 6, 7}, {1, 7, 9}, {2, 9, 10}, {3, 10, 11},
}

var mimicHitBands = [...]enemyHitBand{{3, 0, 3}, {1, 3, 10}, {2, 10, 12}}

func enemySpriteHitbox(kind string, center combatPoint) (combatRect, []enemyHitBand) {
	width, height := protocol.EnemySpriteDimensions(kind)
	const scale = protocol.EnemySpriteScale
	halfWidth := float64(width*scale) / 2
	bottom := center.y + protocol.EnemySpriteBottomOffset
	bands := skeletonHitBands[:]
	switch kind {
	case protocol.EnemySlime:
		bands = slimeHitBands[:]
	case protocol.EnemyMimic:
		bands = mimicHitBands[:]
	}
	return combatRect{center.x - halfWidth, bottom - float64(height*scale), center.x + halfWidth, bottom}, bands
}

func (band enemyHitBand) bounds(sprite combatRect) combatRect {
	const scale = protocol.EnemySpriteScale
	inset := float64(band.inset * scale)
	return combatRect{sprite.left + inset, sprite.top + float64(band.top*scale),
		sprite.right - inset, sprite.top + float64(band.bottom*scale)}
}

func projectileEnemyDistance(projectile dungeonProjectile, kind string, center combatPoint) float64 {
	sprite, bands := enemySpriteHitbox(kind, center)
	limit := projectile.reach
	if projectileBoxDistance(projectile, sprite, limit) >= limit {
		return limit
	}
	for _, band := range bands {
		limit = projectileBoxDistance(projectile, band.bounds(sprite), limit)
	}
	return limit
}

// Clip the ray against both axes and return the first shared point.
func projectileBoxDistance(p dungeonProjectile, box combatRect, limit float64) float64 {
	startX, endX := projectileAxisDistances(p.from.x, p.direction.x, box.left, box.right)
	startY, endY := projectileAxisDistances(p.from.y, p.direction.y, box.top, box.bottom)
	entry, exit := max(0, startX, startY), min(limit, endX, endY)
	if entry > exit {
		return limit
	}
	return entry
}

func projectileAxisDistances(origin, direction, low, high float64) (float64, float64) {
	if direction == 0 {
		if origin < low || origin >= high {
			return math.Inf(1), math.Inf(-1)
		}
		return math.Inf(-1), math.Inf(1)
	}
	start, end := (low-origin)/direction, (high-origin)/direction
	return min(start, end), max(start, end)
}
