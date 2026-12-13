package server

import (
	"slices"
	"time"

	"game/internal/protocol"
)

const (
	dungeonCombatInterval = 100 * time.Millisecond
	enemyContactInterval  = 850 * time.Millisecond
	armorRecoveryDelay    = 3 * time.Second
	armorRecoveryInterval = time.Second
	armorPerInterval      = 5
)

type dungeonCombat struct {
	enemyHP         []int
	enemies         []dungeonEnemy
	coins           []protocol.DungeonCoin
	items           []protocol.DungeonItemDrop
	nextItemDropID  uint64
	chestOpened     bool
	chestMimic      bool
	magic           dungeonMagic
	crates          dungeonCrates
	doors           dungeonDoors
	obstacles       map[protocol.Tile]protocol.DungeonObstacleKind
	timer           *time.Timer
	projectiles     []dungeonProjectile
	projectileTimer *time.Timer
}

type dungeonPlayerCombat struct {
	vitals     protocol.Vitals
	coins      int
	loadout    [6]protocol.ItemKind
	nextUse    time.Time
	nextDamage time.Time
	nextArmor  time.Time
	bowDrawAt  time.Time
	lastHit    protocol.DungeonPlayerHit
}

func (r *onlineRoom) setDungeonCombat(floor *protocol.DungeonFloor) {
	newRun := r.dungeon == nil
	if r.combat != nil {
		r.stopCombat()
	}
	r.combat = nil
	if floor == nil {
		r.dungeonPausedAt = time.Time{}
		r.dungeonPauseDuration = 0
	}
	if floor != nil {
		r.combat = &dungeonCombat{
			enemyHP:    make([]int, len(floor.Enemies)),
			enemies:    make([]dungeonEnemy, len(floor.Enemies)),
			crates:     newDungeonCrates(floor.Crates),
			doors:      newDungeonDoors(floor),
			obstacles:  indexDungeonObstacles(floor.Obstacles),
			chestMimic: rollDungeonMimic(floor),
		}
		for i, enemy := range floor.Enemies {
			if enemy.Kind != protocol.EnemyMimic && enemy.Wave == 0 {
				r.combat.enemyHP[i] = floor.EnemyMaxHP(enemy.Kind)
			}
			r.combat.enemies[i] = newDungeonEnemy(floor, enemy.Tile, i)
		}
	}
	for _, member := range r.members {
		if newRun || floor == nil {
			member.combat = dungeonPlayerCombat{vitals: protocol.DefaultVitals()}
		} else {
			member.combat.bowDrawAt = time.Time{}
			member.combat.lastHit = protocol.DungeonPlayerHit{}
		}
		if floor != nil {
			member.recordDungeonInventory()
		}
	}
}

func (r *onlineRoom) stopCombat() {
	if r.combat.timer != nil {
		r.combat.timer.Stop()
		r.combat.timer = nil
	}
	if r.combat.projectileTimer != nil {
		r.combat.projectileTimer.Stop()
		r.combat.projectileTimer = nil
	}
}

func (h *onlineHub) scheduleDungeonCombat(room *onlineRoom) {
	combat := room.combat
	if combat == nil || combat.timer != nil || !room.dungeonPausedAt.IsZero() {
		return
	}
	var timer *time.Timer
	timer = time.AfterFunc(dungeonCombatInterval, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if room.combat != combat || combat.timer != timer {
			return
		}
		combat.timer = nil
		now := room.dungeonTime(time.Now())
		active := false
		roomChanged := room.refreshDungeonDoors()
		var changedVitals []*onlinePlayer
		for _, member := range room.members {
			if member.session == nil || member.session.stopped {
				continue
			}
			if !active {
				active = true
				meleeChanged := room.advanceDungeonMelee(now)
				moved := room.advanceDungeonEnemies(dungeonCombatInterval)
				rangedChanged := h.advanceDungeonRangedEnemies(room, now)
				spellsChanged := h.advanceDungeonSpells(room, now)
				roomChanged = roomChanged || meleeChanged || moved || rangedChanged || spellsChanged
			}
			if room.damagePlayerOnSpikes(member, member.position, now) {
				roomChanged = true
			} else if member.combat.recoverArmor(now) {
				changedVitals = append(changedVitals, member)
			}
			h.stopDefeatedDungeonPlayer(member, now)
		}
		if active && room.advanceDungeonCoins(dungeonCombatInterval) {
			roomChanged = true
		}
		if room.refreshDungeonDoors() || roomChanged {
			h.broadcastDungeonCombat(room, now)
		} else if len(changedVitals) > 0 {
			shared := room.dungeonCombatSnapshot(now)
			for _, member := range changedVitals {
				member.sendCombat(shared, now)
			}
		}
		if active {
			h.scheduleDungeonCombat(room)
		}
	})
	combat.timer = timer
}

func (h *onlineHub) stopDefeatedDungeonPlayer(member *onlinePlayer, now time.Time) {
	if member.combat.vitals.HP != 0 || member.position.ID == "" || member.position.Ghost {
		return
	}
	wallTime := now.Add(member.room.dungeonPauseDuration).UnixMilli()
	member.sequence++
	member.position.Seq = member.sequence
	member.position.Moving = false
	member.position.Ghost = true
	member.position.ServerTime = wallTime
	member.position.AnimationStart = wallTime
	h.broadcastRoomPosition(member)
}

func (p *dungeonPlayerCombat) damage(damage int, now time.Time) {
	absorbed := min(damage, p.vitals.Armor)
	p.vitals.Armor -= absorbed
	p.vitals.HP = max(0, p.vitals.HP-(damage-absorbed))
	p.nextDamage = now.Add(enemyContactInterval)
	p.nextArmor = now.Add(armorRecoveryDelay)
	if p.vitals.HP == 0 {
		p.bowDrawAt = time.Time{}
	}
}

func (p *onlinePlayer) takeDungeonDamage(damage int, from combatPoint, now time.Time) {
	direction := combatDirection(from, combatPoint{float64(p.position.X), float64(p.position.Y)})
	p.combat.damage(damage, now)
	p.combat.lastHit = protocol.DungeonPlayerHit{PlayerID: p.id, At: now.UnixMilli(),
		DX: float32(direction.x), DY: float32(direction.y)}
}

func (p *dungeonPlayerCombat) recoverArmor(now time.Time) bool {
	if p.vitals.HP == 0 || p.vitals.Armor == protocol.MaxArmor || now.Before(p.nextArmor) {
		return false
	}
	intervals := min(int(now.Sub(p.nextArmor)/armorRecoveryInterval)+1, protocol.MaxArmor/armorPerInterval)
	p.vitals.Armor = min(protocol.MaxArmor, p.vitals.Armor+intervals*armorPerInterval)
	p.nextArmor = p.nextArmor.Add(time.Duration(intervals) * armorRecoveryInterval)
	return true
}

func (p *dungeonPlayerCombat) drinkPotion() bool {
	if p.vitals.HP == 0 || p.vitals.HP == protocol.MaxHP || p.vitals.Potions == 0 {
		return false
	}
	p.vitals.HP = min(protocol.MaxHP, p.vitals.HP+protocol.PotionHeal)
	p.vitals.Potions--
	return true
}

func (c *dungeonCombat) snapshot() protocol.DungeonCombat {
	positions := make([]protocol.DungeonEnemyState, len(c.enemies))
	var paths [][]protocol.Tile
	for i, enemy := range c.enemies {
		alive := c.enemyHP[i] > 0
		positions[i] = protocol.DungeonEnemyState{
			X: float32(enemy.position.x), Y: float32(enemy.position.y),
			Moving: enemy.moving && alive,
		}
		if alive && !enemy.aim.fireAt.IsZero() {
			positions[i].Aiming = true
			positions[i].AimX = float32(enemy.aim.target.position.x)
			positions[i].AimY = float32(enemy.aim.target.position.y)
			positions[i].AimFromX = float32(enemy.aim.from.x)
			positions[i].AimFromY = float32(enemy.aim.from.y)
			positions[i].AimUntil = enemy.aim.fireAt.UnixMilli()
		}
		if alive && !enemy.melee.startedAt.IsZero() {
			positions[i].MeleeStartedAt = enemy.melee.startedAt.UnixMilli()
			positions[i].MeleeDX = float32(enemy.melee.direction.x)
			positions[i].MeleeDY = float32(enemy.melee.direction.y)
			if !enemy.melee.struckAt.IsZero() {
				positions[i].MeleeStruckAt = enemy.melee.struckAt.UnixMilli()
			}
		}
		if alive && enemy.pathLen > 0 {
			if paths == nil {
				paths = make([][]protocol.Tile, len(c.enemies))
			}
			paths[i] = slices.Clone(enemy.path[:enemy.pathLen])
		}
	}
	return protocol.DungeonCombat{
		EnemyHP: slices.Clone(c.enemyHP), EnemyPositions: positions, EnemyPaths: paths,
		CrateHP: slices.Clone(c.crates.hp), ClosedRooms: slices.Clone(c.doors.closedRooms),
		CoinDrops: slices.Clone(c.coins), Spells: c.magic.snapshot(), ChestOpened: c.chestOpened,
		ChestMimic: c.chestOpened && c.chestMimic,
		ItemDrops:  slices.Clone(c.items),
		RoomWaves:  slices.Clone(c.doors.waves),
	}
}

func (r *onlineRoom) dungeonCombatSnapshot(now time.Time) protocol.DungeonCombat {
	shared := r.combat.snapshot()
	for _, member := range r.members {
		if hit := member.combat.lastHit; hit.At != 0 && now.UnixMilli()-hit.At < protocol.DungeonPlayerHurtMillis {
			shared.PlayerHits = append(shared.PlayerHits, hit)
		}
	}
	return shared
}

func (p *onlinePlayer) combatSnapshot(shared protocol.DungeonCombat) *protocol.DungeonCombat {
	shared.Vitals = p.combat.vitals
	shared.Coins = p.combat.coins
	shared.Loadout = p.combat.activeLoadout()
	return &shared
}

func (p *onlinePlayer) sendCombat(shared protocol.DungeonCombat, now time.Time) {
	p.send(protocol.Message{
		Action: protocol.ActionDungeonCombat, Room: p.room.id, World: p.room.world,
		Combat: p.combatSnapshot(shared), ServerTime: now.UnixMilli(),
		Discoveries: p.dungeonDiscoverySnapshot(),
	})
}

func (h *onlineHub) broadcastDungeonCombat(room *onlineRoom, now time.Time) {
	shared := room.dungeonCombatSnapshot(now)
	for _, member := range room.members {
		member.sendCombat(shared, now)
	}
}
