package server

import (
	"slices"
	"time"

	"game/internal/protocol"
)

const (
	dungeonHealAmount     = 12
	dungeonHealCooldown   = 4 * time.Second
	dungeonMeteorDamage   = 22
	dungeonMeteorCooldown = 4200 * time.Millisecond
)

type dungeonMagic struct {
	nextCast [protocol.MaxDungeonEnemies]time.Time
	effects  []dungeonSpellEffect
}

type dungeonSpellEffect struct {
	spell  protocol.DungeonSpell
	home   int
	landed bool
}

func (magic *dungeonMagic) snapshot() []protocol.DungeonSpell {
	if len(magic.effects) == 0 {
		return nil
	}
	effects := make([]protocol.DungeonSpell, len(magic.effects))
	for i, effect := range magic.effects {
		effects[i] = effect.spell
		effects[i].Targets = slices.Clone(effect.spell.Targets)
	}
	return effects
}

func (h *onlineHub) advanceDungeonSpells(room *onlineRoom, now time.Time) bool {
	magic := &room.combat.magic
	changed := h.advanceDungeonSpellEffects(room, now)
	var targets []dungeonEnemyTarget
	for index, enemy := range room.combat.enemies {
		kind := room.dungeon.Enemies[index].Kind
		if !protocol.IsDungeonMage(kind) || room.combat.enemyHP[index] == 0 || now.Before(magic.nextCast[index]) {
			continue
		}
		if targets == nil {
			targets = room.dungeonEnemyTargets()
			if len(targets) == 0 {
				break
			}
		}
		switch kind {
		case protocol.EnemyHealer:
			engaged := slices.ContainsFunc(targets, func(target dungeonEnemyTarget) bool {
				return room.dungeonTargetInRoom(enemy.home, target.position)
			})
			if !engaged {
				continue
			}
			healed := room.healDungeonAllies(index)
			if len(healed) == 0 {
				continue
			}
			magic.effects = append(magic.effects, dungeonSpellEffect{
				spell: protocol.DungeonSpell{
					Kind: protocol.SpellHeal, X: float32(enemy.position.x), Y: float32(enemy.position.y),
					At: now.UnixMilli(), Targets: healed,
				},
				home: enemy.home, landed: true,
			})
			magic.nextCast[index] = now.Add(dungeonHealCooldown)
			changed = true
		case protocol.EnemyMeteorMage:
			target, visible := room.nearestVisibleEnemyTarget(enemy.position, targets, protocol.DungeonMageRange, enemy.home)
			if !visible {
				continue
			}
			magic.effects = append(magic.effects, dungeonSpellEffect{
				spell: protocol.DungeonSpell{Kind: protocol.SpellMeteor, X: float32(target.position.x), Y: float32(target.position.y), At: now.Add(protocol.DungeonMeteorWindup).UnixMilli()},
				home:  enemy.home,
			})
			magic.nextCast[index] = now.Add(dungeonMeteorCooldown)
			changed = true
		}
	}
	return changed
}

func (r *onlineRoom) healDungeonAllies(caster int) []int {
	healer := r.combat.enemies[caster]
	healAmount := r.dungeon.EnemyPower(dungeonHealAmount)
	var healed []int
	for index, enemy := range r.combat.enemies {
		hp := r.combat.enemyHP[index]
		if index == caster || hp == 0 || enemy.home != healer.home {
			continue
		}
		dx, dy := enemy.position.x-healer.position.x, enemy.position.y-healer.position.y
		if dx*dx+dy*dy > protocol.DungeonHealRadius*protocol.DungeonHealRadius {
			continue
		}
		maxHP := r.dungeon.EnemyMaxHP(r.dungeon.Enemies[index].Kind)
		if hp < maxHP {
			r.combat.enemyHP[index] = min(maxHP, hp+healAmount)
			healed = append(healed, index)
		}
	}
	return healed
}

func (h *onlineHub) advanceDungeonSpellEffects(room *onlineRoom, now time.Time) bool {
	magic := &room.combat.magic
	remaining := magic.effects[:0]
	changed := false
	for _, effect := range magic.effects {
		age := now.UnixMilli() - effect.spell.At
		lifetime := int64(protocol.DungeonHealEffectMillis)
		if effect.spell.Kind == protocol.SpellMeteor {
			lifetime = protocol.DungeonMeteorEffectMillis
			if age >= 0 && !effect.landed {
				h.landDungeonMeteor(room, effect, now)
				effect.landed = true
				changed = true
			}
		}
		if age < lifetime {
			remaining = append(remaining, effect)
		} else {
			changed = true
		}
	}
	magic.effects = remaining
	return changed
}

func (h *onlineHub) landDungeonMeteor(room *onlineRoom, effect dungeonSpellEffect, now time.Time) {
	damage := room.dungeon.EnemyPower(dungeonMeteorDamage)
	for _, player := range room.members {
		target, active := activeDungeonEnemyTarget(player)
		if !active || !room.dungeonTargetInRoom(effect.home, target.position) {
			continue
		}
		dx, dy := target.position.x-float64(effect.spell.X), target.position.y-float64(effect.spell.Y)
		if dx*dx+dy*dy <= protocol.DungeonMeteorRadius*protocol.DungeonMeteorRadius {
			player.takeDungeonDamage(damage, combatPoint{float64(effect.spell.X), float64(effect.spell.Y)}, now)
			h.stopDefeatedDungeonPlayer(player, now)
		}
	}
}
