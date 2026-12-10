package server

import (
	"math"
	"testing"
	"time"

	"game/internal/protocol"
)

func TestDungeonCratesBlockMovementUntilDestroyed(t *testing.T) {
	tile := protocol.Tile{Column: 1, Row: 1}
	floor := &protocol.DungeonFloor{Width: 3, Height: 3, Tiles: "####.####", Crates: []protocol.Tile{tile}}
	room := &onlineRoom{dungeon: floor, combat: &dungeonCombat{crates: newDungeonCrates(floor.Crates)}}
	coordinate := float32(protocol.TileSize * 1.5)
	if room.crateAt(tile) != 0 || room.dungeonWalkable(tile) || room.dungeonPositionWalkable(coordinate, coordinate) {
		t.Fatal("an intact crate should block both tile and world movement")
	}
	if room.damageCrate(-1, protocol.CrateMaxHP) || room.damageCrate(0, 0) {
		t.Fatal("invalid damage changed a crate")
	}
	if !room.damageCrate(0, protocol.CrateMaxHP-1) || room.dungeonWalkable(tile) {
		t.Fatal("partial damage should leave the crate in place")
	}
	if !room.damageCrate(0, 2) || room.crateAt(tile) >= 0 || room.combat.crates.hp[0] != 0 ||
		!room.dungeonWalkable(tile) || !room.dungeonPositionWalkable(coordinate, coordinate) {
		t.Fatal("destroying a crate should open its tile and clamp HP to zero")
	}
	if room.damageCrate(0, 1) || room.dungeonWalkable(protocol.Tile{}) ||
		room.dungeonPositionWalkable(float32(math.NaN()), coordinate) {
		t.Fatal("destroyed crate changed again or allowed movement outside the floor")
	}
}

func TestDungeonMeleeDestroysFirstCrateInItsPath(t *testing.T) {
	room, player, floor := projectileTestRoom(nil)
	floor.Crates = []protocol.Tile{{Column: 3, Row: 2}, {Column: 4, Row: 2}}
	room.combat.crates = newDungeonCrates(floor.Crates)
	aim := combatTileCenter(floor.Crates[0])

	hub := &onlineHub{}
	hub.useDungeonItem(player, protocol.Message{
		Action: protocol.ActionDungeonUse, Room: room.id, World: room.world,
		Item: protocol.ItemAxe, X: float32(aim.x), Y: float32(aim.y),
	})
	attack := readProjectileMessage(t, player)
	update := readProjectileMessage(t, player)
	if attack.Action != protocol.ActionDungeonAttack || !attack.Attack.Valid(floor) ||
		attack.Attack.ToX != float32(floor.Crates[0].Column*protocol.TileSize) || update.Action != protocol.ActionDungeonCombat ||
		!update.Combat.Valid(floor) || update.Combat.CrateHP[0] != 0 ||
		update.Combat.CrateHP[1] != protocol.CrateMaxHP || !room.dungeonWalkable(floor.Crates[0]) {
		t.Fatalf("the axe should destroy the first obstructing crate: %+v", update.Combat)
	}
}

func TestDungeonProjectileDamagesCratesBeforeReachingEnemies(t *testing.T) {
	room, player, floor := projectileTestRoom([]protocol.EnemySpawn{
		{Tile: protocol.Tile{Column: 5, Row: 2}, Kind: protocol.EnemySkeleton},
	})
	floor.Crates = []protocol.Tile{{Column: 3, Row: 2}}
	room.combat.crates = newDungeonCrates(floor.Crates)
	aim := combatTileCenter(floor.Enemies[0].Tile)
	weapon, _ := protocol.Weapon(protocol.ItemPistol)
	maxEnemyHP := protocol.EnemyMaxHP(protocol.EnemySkeleton)
	observer := &onlinePlayer{
		id: "observer", room: room, combat: dungeonPlayerCombat{vitals: protocol.DefaultVitals()},
		session: &onlineSession{outgoing: make(chan protocol.Message, 8)},
	}
	room.members[observer.id] = observer

	hub := &onlineHub{}
	hub.mu.Lock()
	defer hub.mu.Unlock()
	defer room.setDungeonCombat(nil)
	for shot, result := range []struct {
		crateHP, enemyHP int
	}{
		{crateHP: protocol.CrateMaxHP - weapon.Damage, enemyHP: maxEnemyHP},
		{crateHP: 0, enemyHP: maxEnemyHP},
		{crateHP: 0, enemyHP: maxEnemyHP - weapon.Damage},
	} {
		player.combat.nextUse = time.Time{}
		hub.useDungeonItem(player, protocol.Message{
			Action: protocol.ActionDungeonUse, Room: room.id, World: room.world,
			Item: protocol.ItemPistol, X: float32(aim.x), Y: float32(aim.y),
		})
		hub.advanceDungeonProjectiles(room, time.Now().Add(time.Second))
		for _, member := range []*onlinePlayer{player, observer} {
			launch := readProjectileMessage(t, member)
			impact := readProjectileMessage(t, member)
			update := readProjectileMessage(t, member)
			if launch.Projectile == nil || impact.Impact == nil || impact.Impact.ID != launch.Projectile.ID ||
				impact.Impact.Enemy != (result.enemyHP < maxEnemyHP) {
				t.Fatalf("shot %d for %s: unexpected projectile impact: %+v", shot+1, member.id, impact.Impact)
			}
			if !update.Combat.Valid(floor) || update.Combat.CrateHP[0] != result.crateHP ||
				update.Combat.EnemyHP[0] != result.enemyHP {
				t.Fatalf("shot %d for %s: unexpected combat update: %+v", shot+1, member.id, update.Combat)
			}
		}
	}
}
