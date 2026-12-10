package gameclient

import (
	"slices"

	"game/internal/protocol"
)

func (o *Online) startProjectile(projectile protocol.DungeonProjectile) {
	if slices.ContainsFunc(o.state.Projectiles, func(active protocol.DungeonProjectile) bool {
		return active.ID == projectile.ID
	}) || o.hasImpact(projectile.ID) {
		return
	}
	o.state.Projectiles = appendCombatEvent(o.state.Projectiles, projectile, maxProjectileEvents)
}

func (o *Online) finishProjectile(impact protocol.DungeonImpact) {
	if o.hasImpact(impact.ID) {
		return
	}
	o.state.Projectiles = slices.DeleteFunc(o.state.Projectiles, func(projectile protocol.DungeonProjectile) bool {
		return projectile.ID == impact.ID
	})
	o.state.Impacts = appendCombatEvent(o.state.Impacts, impact, maxProjectileEvents)
}

func (o *Online) hasImpact(id uint64) bool {
	return slices.ContainsFunc(o.state.Impacts, func(impact protocol.DungeonImpact) bool {
		return impact.ID == id
	})
}

func appendCombatEvent[T any](events []T, event T, limit int) []T {
	if len(events) == limit {
		events = slices.Delete(events, 0, 1)
	}
	return append(events, event)
}
