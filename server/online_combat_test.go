package server

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"game/internal/dungeon"
	"game/internal/protocol"

	"github.com/gorilla/websocket"
)

func TestDungeonArmorRecoveryAndPotionHealing(t *testing.T) {
	player := dungeonPlayerCombat{vitals: protocol.DefaultVitals()}
	now := time.Unix(100, 0)
	if player.drinkPotion() {
		t.Fatal("a potion was consumed at full health")
	}
	player.damage(20, now)
	if player.vitals.HP != protocol.MaxHP || player.vitals.Armor != 5 {
		t.Fatalf("armor did not absorb damage first: %+v", player.vitals)
	}
	player.damage(25, now.Add(time.Second))
	if player.vitals.HP != 80 || player.vitals.Armor != 0 {
		t.Fatalf("damage past armor did not lower health: %+v", player.vitals)
	}
	if player.recoverArmor(now.Add(3 * time.Second)) {
		t.Fatal("armor recovered before the delay from the latest hit")
	}
	if !player.recoverArmor(now.Add(4*time.Second)) || player.vitals.Armor != 5 {
		t.Fatalf("armor did not start recovering: %+v", player.vitals)
	}
	player.recoverArmor(now.Add(10 * time.Second))
	if player.vitals.HP != 80 || player.vitals.Armor != protocol.MaxArmor {
		t.Fatalf("recovery affected health or failed to cap armor: %+v", player.vitals)
	}
	if !player.drinkPotion() || player.vitals.HP != protocol.MaxHP || player.vitals.Potions != protocol.StartingPotions-1 {
		t.Fatalf("healing did not consume one potion and cap health: %+v", player.vitals)
	}
	player.damage(1000, now.Add(12*time.Second))
	if player.recoverArmor(now.Add(16*time.Second)) || player.drinkPotion() || player.vitals.HP != 0 {
		t.Fatalf("a defeated player recovered: %+v", player.vitals)
	}
}

func TestDungeonWallBlocksAllDamage(t *testing.T) {
	floor := &protocol.DungeonFloor{
		Width: 7, Height: 5, Tiles: "#######" +
			"#..#..#" +
			"#..#..#" +
			"#..#..#" +
			"#######",
		Enemies: []protocol.EnemySpawn{
			{Tile: protocol.Tile{Column: 4, Row: 2}, Kind: protocol.EnemySkeleton},
		},
	}
	room := &onlineRoom{dungeon: floor, combat: &dungeonCombat{
		enemyHP: []int{56}, enemies: []dungeonEnemy{newDungeonEnemy(floor, floor.Enemies[0].Tile, 0)},
	}}
	from := combatTileCenter(protocol.Tile{Column: 2, Row: 2})
	direction := combatPoint{x: 1}
	reach, _ := traceDungeonRay(floor.Walkable, from, direction, 200)
	if reach != 8 {
		t.Fatalf("the shot stops at %v, want the wall at 8", reach)
	}
	if target, _ := room.nearestProjectileEnemy(dungeonProjectile{from: from, direction: direction, reach: reach}, -1); target >= 0 {
		t.Fatal("a shot hit an enemy through a wall")
	}
	weapon, _ := protocol.Weapon(protocol.ItemSword)
	if _, hit := room.dungeonMelee(from, direction, weapon, nil); hit {
		t.Fatal("a melee attack hit an enemy through a wall")
	}
	if room.dungeonEnemyCanStrike(0, combatPoint{47, 40}) || room.combat.enemyHP[0] != 56 {
		t.Fatal("the wall failed to prevent damage")
	}
}

func TestDungeonMeleeHitsTheVisibleEnemyAtTheEdge(t *testing.T) {
	for _, item := range []protocol.ItemKind{protocol.ItemAxe, protocol.ItemSword} {
		t.Run(string(item), func(t *testing.T) {
			weapon, _ := protocol.Weapon(item)
			from := combatPoint{40, 40}
			reach := float64(weapon.Range)
			room, _, _ := projectileTestRoom([]protocol.EnemySpawn{
				{Kind: protocol.EnemySkeleton, Tile: protocol.Tile{Column: 6, Row: 2}},
				{Kind: protocol.EnemySkeleton, Tile: protocol.Tile{Column: 7, Row: 2}},
			})
			room.combat.enemies[0].position = combatPoint{from.x + reach + 8, from.y}
			room.combat.enemies[1].position = combatPoint{from.x + reach + 17, from.y}
			fullHP := protocol.EnemyMaxHP(protocol.EnemySkeleton)
			_, hit := room.dungeonMelee(from, combatPoint{x: 1}, weapon, nil)
			if !hit || room.combat.enemyHP[0] != fullHP-weapon.Damage || room.combat.enemyHP[1] != fullHP {
				t.Fatalf("expected one hit at the sprite edge and no hit beyond the sweep, HP %v", room.combat.enemyHP)
			}
		})
	}
}

func TestDungeonMeleeHitsHeadOutsideTheFeetArc(t *testing.T) {
	room, _, _ := projectileTestRoom([]protocol.EnemySpawn{
		{Kind: protocol.EnemySkeleton, Tile: protocol.Tile{Column: 4, Row: 3}},
		{Kind: protocol.EnemySkeleton, Tile: protocol.Tile{Column: 2, Row: 3}},
	})
	room.combat.enemies[0].position = combatPoint{74, 60}
	room.combat.enemies[1].position = combatPoint{47, 60}
	weapon, _ := protocol.Weapon(protocol.ItemSword)
	fullHP := protocol.EnemyMaxHP(protocol.EnemySkeleton)
	_, hit := room.dungeonMelee(combatPoint{40, 20}, combatPoint{x: 1}, weapon, nil)
	if !hit || room.combat.enemyHP[0] != fullHP-weapon.Damage || room.combat.enemyHP[1] != fullHP {
		t.Fatalf("the swing should touch the first enemy's head and only transparent pixels of the second, HP %v", room.combat.enemyHP)
	}
}

func TestDungeonMeleeClipsEachDirectionAtAWallCorner(t *testing.T) {
	room, _, floor := projectileTestRoom([]protocol.EnemySpawn{
		{Kind: protocol.EnemySkeleton, Tile: protocol.Tile{Column: 4, Row: 3}},
		{Kind: protocol.EnemySkeleton, Tile: protocol.Tile{Column: 5, Row: 3}},
	})
	wall := 3*floor.Width + 3
	floor.Tiles = floor.Tiles[:wall] + "#" + floor.Tiles[wall+1:]
	room.combat.enemies[0].position = combatPoint{76, 56}
	room.combat.enemies[1].position = combatPoint{95, 56}
	weapon, _ := protocol.Weapon(protocol.ItemSword)
	fullHP := protocol.EnemyMaxHP(protocol.EnemySkeleton)
	sweep, hit := room.dungeonMelee(combatPoint{32, 56}, combatPoint{x: 1}, weapon, nil)
	if !hit || room.combat.enemyHP[0] != fullHP-weapon.Damage || room.combat.enemyHP[1] != fullHP {
		t.Fatalf("expected the sweep to reach only the exposed enemy, HP %v", room.combat.enemyHP)
	}
	for _, point := range sweep {
		if point.Y > 48 && point.Y < 64 && point.X > 48 {
			t.Fatalf("sweep continued through the wall at %+v", point)
		}
	}
}

func TestDungeonCombatSharesEnemyDamageAndRetainsVitals(t *testing.T) {
	address, hub := onlineTestServer(t, reconnectGrace)
	host, identity := onlineConnect(t, address, "Ada", "")
	guest, peer := onlineConnect(t, address, "Jan", "")
	lobby := onlineJoinRoom(t, host, identity.ID, guest, peer.ID)
	// Use a repeatable encounter with a clear lane for the projectile.
	floor := dungeon.GenerateForParty(123, 1, 2)
	hub.mu.Lock()
	hub.switchRoomWorld(hub.rooms[lobby.Room], protocol.DungeonWorld(1), floor)
	hub.mu.Unlock()
	first := readDungeonFloor(t, host, 1)
	peerFirst := readDungeonFloor(t, guest, 1)
	if !first.Combat.Valid(first.Dungeon) || first.Combat.Vitals != protocol.DefaultVitals() ||
		!reflect.DeepEqual(first.Combat, peerFirst.Combat) {
		t.Fatal("party members did not receive the initial combat state")
	}

	enemy := first.Dungeon.Enemies[0]
	aim := combatTileCenter(enemy.Tile)
	if enemy.Kind == protocol.EnemySkeleton {
		aim.y -= 24
	} else {
		aim.y -= 13
	}
	shooter := combatTileCenter(protocol.Tile{Column: enemy.Tile.Column - 2, Row: enemy.Tile.Row})
	sendOnline(t, host, onlinePosition(first.Room, first.World, float32(shooter.x), float32(shooter.y), false))
	readOnlineAction(t, host, "animation")
	sendOnline(t, host, protocol.Message{
		Action: protocol.ActionDungeonUse, Room: first.Room, World: first.World,
		Item: protocol.ItemPistol, X: float32(aim.x), Y: float32(aim.y),
	})
	launch := readOnlineAction(t, host, protocol.ActionDungeonProjectile)
	peerLaunch := readOnlineAction(t, guest, protocol.ActionDungeonProjectile)
	if !launch.Projectile.Valid(first.Dungeon) || !peerLaunch.Projectile.Valid(first.Dungeon) ||
		launch.Projectile.Item != protocol.ItemPistol || launch.Projectile.FromY != float32(shooter.y+protocol.DungeonWeaponGripY) ||
		*launch.Projectile != *peerLaunch.Projectile || launch.ServerTime != peerLaunch.ServerTime {
		t.Fatalf("players did not receive the same projectile: %+v, %+v", launch.Projectile, peerLaunch.Projectile)
	}
	impact := readOnlineAction(t, host, protocol.ActionDungeonImpact)
	peerImpact := readOnlineAction(t, guest, protocol.ActionDungeonImpact)
	if !impact.Impact.Valid(first.Dungeon) || !peerImpact.Impact.Valid(first.Dungeon) ||
		!impact.Impact.Enemy || impact.Impact.ID != launch.Projectile.ID ||
		*impact.Impact != *peerImpact.Impact || impact.ServerTime != peerImpact.ServerTime {
		t.Fatalf("players did not receive the same impact: %+v, %+v", impact.Impact, peerImpact.Impact)
	}
	if elapsed := impact.ServerTime - launch.ServerTime; elapsed < 25 {
		t.Fatalf("a projectile starting 32 pixels away hit after only %dms", elapsed)
	}
	weapon, _ := protocol.Weapon(protocol.ItemPistol)
	expectedHP := protocol.EnemyMaxHP(enemy.Kind) - weapon.Damage
	for _, connection := range []*websocket.Conn{host, guest} {
		afterShot := readOnlineUntil(t, connection, func(message protocol.Message) bool {
			return message.Action == protocol.ActionDungeonCombat && message.Combat.EnemyHP[0] == expectedHP
		})
		if !afterShot.Combat.Valid(first.Dungeon) {
			t.Fatalf("invalid combat update: %+v", afterShot.Combat)
		}
	}

	clearDungeonEncounterForTest(t, hub, first.Room, 0)
	exit := combatTileCenter(first.Dungeon.Exit)
	hub.mu.Lock()
	// This test skips the walk to the exit and exercises combat state across the transition.
	player := hub.players[identity.ID]
	player.position.X, player.position.Y = float32(exit.x), float32(exit.y)
	player.combat.vitals = protocol.DefaultVitals()
	player.combat.damage(protocol.MaxArmor+50, time.Now())
	hub.mu.Unlock()
	sendOnline(t, host, protocol.Message{
		Action: protocol.ActionDungeonUse, Room: first.Room, World: first.World, Item: protocol.ItemHealingPotion,
	})
	expectedVitals := protocol.Vitals{HP: 50 + protocol.PotionHeal, Potions: protocol.StartingPotions - 1}
	healed := readOnlineUntil(t, host, func(message protocol.Message) bool {
		return message.Action == protocol.ActionDungeonCombat && message.Combat.Vitals.Potions == expectedVitals.Potions
	})
	if healed.Combat.Vitals != expectedVitals {
		t.Fatalf("the potion did not heal the host: %+v", healed.Combat.Vitals)
	}

	if err := host.Close(); err != nil {
		t.Fatal(err)
	}
	resumed, _ := onlineConnect(t, address, "Ada", identity.Token)
	restored := readDungeonFloor(t, resumed, 1)
	if !restored.Combat.Valid(restored.Dungeon) || restored.Combat.Vitals != healed.Combat.Vitals ||
		!slices.Equal(restored.Combat.EnemyHP, healed.Combat.EnemyHP) || !slices.Equal(restored.Combat.CrateHP, healed.Combat.CrateHP) {
		t.Fatal("reconnecting changed health, inventory or enemy damage")
	}
	sendOnline(t, resumed, protocol.Message{Action: "dungeon_next", Room: first.Room, World: first.World})
	next := readDungeonFloor(t, resumed, 2)
	peerNext := readDungeonFloor(t, guest, 2)
	if !next.Combat.Valid(next.Dungeon) || next.Combat.Vitals != expectedVitals || peerNext.Combat.Vitals != protocol.DefaultVitals() ||
		!reflect.DeepEqual(next.Combat.EnemyHP, peerNext.Combat.EnemyHP) {
		t.Fatal("advancing did not preserve personal stats and synchronize enemies")
	}
	for index, enemy := range next.Dungeon.Enemies {
		expectedHP := 0
		if enemy.Kind != protocol.EnemyMimic && enemy.Wave == 0 {
			baseHP := protocol.EnemyMaxHP(enemy.Kind)
			expectedHP = baseHP + (baseHP+2)/5
		}
		if next.Combat.EnemyHP[index] != expectedHP {
			t.Fatalf("enemy %d on a fresh floor has %d HP, want %d", index, next.Combat.EnemyHP[index], expectedHP)
		}
	}
}
