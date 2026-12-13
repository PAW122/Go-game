package protocol

import "time"

const (
	DungeonEnemyStrikeMillis = 220
	DungeonPlayerHurtMillis  = 260
)

type EnemyMeleeStats struct {
	Range, HalfAngle float64
	Damage           int
	Windup           time.Duration
}

func EnemyMeleeWeapon(kind string) (EnemyMeleeStats, bool) {
	switch kind {
	case EnemySlime:
		return EnemyMeleeStats{Range: 22, HalfAngle: 1.05, Damage: 8, Windup: 400 * time.Millisecond}, true
	case EnemySkeleton:
		return EnemyMeleeStats{Range: 28, HalfAngle: .95, Damage: 12, Windup: 500 * time.Millisecond}, true
	case EnemyMimic:
		return EnemyMeleeStats{Range: 23, HalfAngle: .8, Damage: 16, Windup: 400 * time.Millisecond}, true
	default:
		return EnemyMeleeStats{}, false
	}
}

type DungeonPlayerHit struct {
	PlayerID string  `json:"player_id"`
	At       int64   `json:"at"`
	DX       float32 `json:"dx"`
	DY       float32 `json:"dy"`
}

func dungeonUnitDirection(x, y float32) bool {
	lengthSquared := x*x + y*y
	return lengthSquared >= .999 && lengthSquared <= 1.001
}

func (enemy DungeonEnemyState) validMelee(kind string, hp int) bool {
	if enemy.MeleeStartedAt == 0 {
		return enemy.MeleeStruckAt == 0 && enemy.MeleeDX == 0 && enemy.MeleeDY == 0
	}
	weapon, found := EnemyMeleeWeapon(kind)
	return found && hp > 0 && enemy.MeleeStartedAt > 0 && !enemy.Moving &&
		(enemy.MeleeStruckAt == 0 || enemy.MeleeStruckAt-enemy.MeleeStartedAt >= weapon.Windup.Milliseconds()) &&
		dungeonUnitDirection(enemy.MeleeDX, enemy.MeleeDY)
}

func validDungeonPlayerHits(hits []DungeonPlayerHit) bool {
	seen := make(map[string]bool, len(hits))
	for _, hit := range hits {
		if hit.PlayerID == "" || seen[hit.PlayerID] || hit.At <= 0 || !dungeonUnitDirection(hit.DX, hit.DY) {
			return false
		}
		seen[hit.PlayerID] = true
	}
	return true
}
