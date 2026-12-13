package server

import (
	"testing"
	"time"

	"game/internal/protocol"
)

func TestDungeonMeleeTelegraphMatchesStrikeAndReplicatedRecoil(t *testing.T) {
	room, player, floor := projectileTestRoom([]protocol.EnemySpawn{
		{Kind: protocol.EnemySkeleton, Tile: protocol.Tile{Column: 3, Row: 2}},
	})
	start := time.Unix(1_800_000_000, 0)
	weapon, _ := protocol.EnemyMeleeWeapon(protocol.EnemySkeleton)
	if !room.advanceDungeonMelee(start) {
		t.Fatal("a nearby player did not trigger a windup")
	}
	windup := player.combatSnapshot(room.dungeonCombatSnapshot(start))
	if pose := windup.EnemyPositions[0]; !windup.Valid(floor) || pose.MeleeStartedAt != start.UnixMilli() ||
		pose.MeleeStruckAt != 0 || pose.MeleeDX != -1 || len(windup.PlayerHits) != 0 {
		t.Fatalf("the windup did not publish the locked attack direction without damage: %+v", windup)
	}
	if room.advanceDungeonMelee(start.Add(weapon.Windup-time.Millisecond)) || player.combat.vitals != protocol.DefaultVitals() {
		t.Fatal("the windup damaged the player before the strike")
	}
	strike := start.Add(weapon.Windup)
	if !room.advanceDungeonMelee(strike) {
		t.Fatal("the attack did not strike after its complete windup")
	}
	snapshot := player.combatSnapshot(room.dungeonCombatSnapshot(strike))
	if !snapshot.Valid(floor) || snapshot.EnemyPositions[0].MeleeStruckAt != strike.UnixMilli() ||
		snapshot.Vitals.Armor != protocol.MaxArmor-weapon.Damage || len(snapshot.PlayerHits) != 1 ||
		snapshot.PlayerHits[0].At != strike.UnixMilli() || snapshot.PlayerHits[0].DX != -1 ||
		snapshot.PlayerHits[0].PlayerID != player.id {
		t.Fatalf("the strike and hurt pose did not share the damage timestamp: %+v", snapshot)
	}
	room.advanceDungeonMelee(strike.Add(dungeonCombatInterval))
	if player.combat.vitals != snapshot.Vitals {
		t.Fatal("the attack dealt damage again during recovery")
	}
	if recent := room.dungeonCombatSnapshot(strike.Add(protocol.DungeonPlayerHurtMillis * time.Millisecond)); len(recent.PlayerHits) != 0 {
		t.Fatal("an expired hurt pose remained in shared snapshots")
	}
}

func TestDungeonMeleeCanBeDodgedInsideItsRange(t *testing.T) {
	room, player, _ := projectileTestRoom([]protocol.EnemySpawn{
		{Kind: protocol.EnemySkeleton, Tile: protocol.Tile{Column: 3, Row: 2}},
	})
	start := time.Unix(1_800_000_000, 0)
	weapon, _ := protocol.EnemyMeleeWeapon(protocol.EnemySkeleton)
	room.advanceDungeonMelee(start)
	player.position.X = 72
	if !room.dungeonEnemyCanStrike(0, combatPoint{72, 40}) {
		t.Fatal("the dodge fixture did not stay inside the attack's radius")
	}
	if !room.advanceDungeonMelee(start.Add(weapon.Windup)) || player.combat.vitals != protocol.DefaultVitals() {
		t.Fatal("the enemy tracked a player outside the locked attack direction")
	}
}
