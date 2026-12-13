package server

import (
	"slices"
	"testing"
	"time"

	"game/internal/protocol"
)

func TestDungeonProjectileKillStaysWithItsDisconnectedShooter(t *testing.T) {
	room, shooter, floor := projectileTestRoom([]protocol.EnemySpawn{
		{Kind: protocol.EnemySlime, Tile: protocol.Tile{Column: 7, Row: 2}},
	})
	shooter.token = "shooter-token"
	room.host = shooter
	helper := &onlinePlayer{id: "helper", room: room, session: &onlineSession{outgoing: make(chan protocol.Message, 16), done: make(chan struct{})}}
	helper.combat.vitals = protocol.DefaultVitals()
	helper.recordDungeonInventory()
	room.members[helper.id] = helper
	hub := newOnlineHub(2)
	hub.players[shooter.id], hub.players[helper.id] = shooter, helper
	hub.tokens[shooter.token] = shooter
	hub.rooms[room.id] = room
	t.Cleanup(func() {
		hub.mu.Lock()
		defer hub.mu.Unlock()
		room.stopCombat()
	})

	weapon, _ := protocol.Weapon(protocol.ItemPistol)
	health := floor.EnemyMaxHP(protocol.EnemySlime)
	if !room.damageEnemy(0, health-weapon.Damage, helper) || len(helper.discoveries.Enemies) != 0 {
		t.Fatal("an assist counted as a kill")
	}
	now := time.Now()
	hub.mu.Lock()
	hub.launchDungeonProjectile(shooter, protocol.ItemPistol, weapon, combatPoint{40, 40}, combatPoint{x: 1}, now)
	shooter.position.X = 24
	shooter.session = nil
	hub.advanceDungeonProjectiles(room, now.Add(time.Second))
	hub.mu.Unlock()
	if room.combat.enemyHP[0] != 0 || !slices.Equal(shooter.discoveries.Enemies, []string{protocol.EnemySlime}) {
		t.Fatalf("the late projectile kill did not credit its shooter: HP %d, discoveries %+v", room.combat.enemyHP[0], shooter.discoveries)
	}
	readProjectileMessage(t, helper)
	readProjectileMessage(t, helper)
	if update := readProjectileMessage(t, helper); update.Combat == nil || !update.Discoveries.Valid() || len(update.Discoveries.Enemies) != 0 {
		t.Fatalf("the helper received a private kill discovery: %+v", update)
	}

	resumed, initial, err := hub.attach(&onlineSession{outgoing: make(chan protocol.Message, 16), done: make(chan struct{})}, protocol.Message{Token: shooter.token})
	if err != nil || resumed != shooter {
		t.Fatalf("failed to resume the shooter: %v", err)
	}
	for _, message := range initial[:2] {
		if !message.Discoveries.Valid() || !slices.Equal(message.Discoveries.Enemies, []string{protocol.EnemySlime}) {
			t.Fatalf("resume action %s missed the kill that landed while disconnected: %+v", message.Action, message.Discoveries)
		}
	}
	hub.mu.Lock()
	left := hub.leaveRoom(shooter)
	hub.mu.Unlock()
	if !left || len(shooter.discoveries.Enemies) != 1 {
		t.Fatal("leaving the dungeon lost the kill discovery")
	}
	for len(shooter.session.outgoing) > 0 {
		message := readProjectileMessage(t, shooter)
		if message.Action == "room" && message.Room == "" {
			if !message.Discoveries.Valid() || !slices.Equal(message.Discoveries.Enemies, []string{protocol.EnemySlime}) {
				t.Fatalf("lobby transition missed the kill discovery: %+v", message.Discoveries)
			}
			return
		}
	}
	t.Fatal("missing room leave update")
}

func TestDungeonPotionDiscoveryRequiresCarryingAPotion(t *testing.T) {
	player := onlinePlayer{}
	player.combat.loadout = protocol.DungeonLoadout()
	player.recordDungeonInventory()
	if slices.Contains(player.discoveries.Items, protocol.ItemHealingPotion) {
		t.Fatal("an empty potion slot discovered the potion")
	}
	player.combat.loadout[5] = ""
	player.combat.vitals.Potions = 1
	player.recordDungeonInventory()
	if !slices.Contains(player.discoveries.Items, protocol.ItemHealingPotion) {
		t.Fatal("a carried potion was ignored without a hotbar slot")
	}
}
