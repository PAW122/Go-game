package protocol

import (
	"math"
	"strings"
	"testing"
	"time"
)

func TestBowDamageScalesToFullDraw(t *testing.T) {
	tests := []struct {
		held time.Duration
		want int
	}{
		{0, BowMinDamage},
		{BowDrawTime / 2, 19},
		{BowDrawTime - time.Nanosecond, 27},
		{BowDrawTime, 28},
		{2 * BowDrawTime, 28},
	}
	for _, test := range tests {
		if got := BowDamage(test.held); got != test.want {
			t.Errorf("bow held for %v dealt %d, want %d", test.held, got, test.want)
		}
	}
}

func TestHostileArrowRequiresAnArcherProjectile(t *testing.T) {
	floor := &DungeonFloor{Width: 16, Height: 20}
	projectile := DungeonProjectile{
		ID: 1, Item: ItemBow, FromX: 24, FromY: 72, ToX: 24 + ArcherRange, ToY: 72,
		FlightMillis: ArcherRange * 1000 / ArcherProjectileSpeed, Hostile: true,
	}
	if !projectile.Valid(floor) {
		t.Fatal("an archer's full-range arrow was rejected")
	}
	projectile.FlightMillis++
	if projectile.Valid(floor) {
		t.Fatal("the hostile arrow exceeded its flight limit")
	}
	projectile.FlightMillis = 100
	projectile.Item = ItemAxe
	if projectile.Valid(floor) {
		t.Fatal("a hostile melee projectile was accepted")
	}

	impact := DungeonImpact{ID: 1, Item: ItemBow, X: 24, Y: 72, Hostile: true, Player: true}
	if !impact.Valid(floor) {
		t.Fatal("a hostile arrow hit on a player was rejected")
	}
	impact.Hostile = false
	if impact.Valid(floor) {
		t.Fatal("a friendly shot cannot mark a player hit")
	}
	impact.Hostile, impact.Player, impact.Enemy = true, false, true
	if impact.Valid(floor) {
		t.Fatal("an archer shot cannot mark an enemy hit")
	}
}

func TestRangedEnemyProjectilesUseHostileSpecs(t *testing.T) {
	floor := &DungeonFloor{Width: 24, Height: 20}
	for _, kind := range []string{EnemyShotgunner, EnemySniper, EnemyGunner} {
		spec, ok := EnemyRangedWeapon(kind)
		if !ok {
			t.Fatalf("no ranged stats for %s", kind)
		}
		projectile := DungeonProjectile{
			ID: 1, Item: spec.Item, FromX: 24, ToX: 24 + spec.Range, FromY: 72, ToY: 72,
			FlightMillis: int64(math.Ceil(float64(spec.Range) * 1000 / float64(spec.ProjectileSpeed))), Hostile: true,
		}
		if !projectile.Valid(floor) {
			t.Errorf("a full-range %s projectile was rejected", kind)
		}
		projectile.FlightMillis++
		if projectile.Valid(floor) {
			t.Errorf("a %s projectile exceeded its flight limit", kind)
		}
		impact := DungeonImpact{ID: 1, Item: spec.Item, X: 24, Y: 72, Hostile: true, Player: true}
		if !impact.Valid(floor) {
			t.Errorf("a %s hit on a player was rejected", kind)
		}
	}
	pellet := DungeonProjectile{ID: 1, Item: ItemShotgun, FromX: 24, ToX: 34, FlightMillis: 77}
	if pellet.Valid(floor) {
		t.Fatal("enemy shotgun ammunition was accepted as a player weapon")
	}
}

func TestDungeonCombatValidatesArcherAim(t *testing.T) {
	floor := &DungeonFloor{
		Width: 8, Height: 8, Tiles: strings.Repeat(".", 64),
		Enemies: []EnemySpawn{{Tile: Tile{Column: 1, Row: 1}, Kind: EnemyArcher}},
	}
	aim := DungeonEnemyState{X: 24, Y: 24, Aiming: true, AimX: 56, AimY: 56, AimUntil: 1000}
	combat := &DungeonCombat{Vitals: DefaultVitals(), EnemyHP: []int{EnemyMaxHP(EnemyArcher)},
		EnemyPositions: []DungeonEnemyState{aim}}
	if !combat.Valid(floor) {
		t.Fatal("valid archer aim was rejected")
	}
	floor.Enemies[0].Kind = EnemySkeleton
	if combat.Valid(floor) {
		t.Fatal("a melee skeleton cannot aim a bow")
	}
	floor.Enemies[0].Kind = EnemyArcher
	combat.EnemyPositions[0].AimUntil = 0
	if combat.Valid(floor) {
		t.Fatal("an aiming archer needs a windup deadline")
	}
	combat.EnemyPositions[0] = aim
	combat.EnemyPositions[0].AimX = 129
	if combat.Valid(floor) {
		t.Fatal("an archer cannot aim outside the floor")
	}
	combat.EnemyPositions[0] = aim
	combat.EnemyPositions[0].AimFromX = -1
	if combat.Valid(floor) {
		t.Fatal("a ranged attack cannot start outside the floor")
	}
}

func TestDungeonCombatValidatesCoinDropsAndSpells(t *testing.T) {
	floor := &DungeonFloor{Width: 3, Height: 3, Tiles: "####.####"}
	combat := &DungeonCombat{
		Vitals: DefaultVitals(), Coins: 12,
		CoinDrops: []DungeonCoin{{ID: 1, X: 24, Y: 26, Value: 1}},
		Spells:    []DungeonSpell{{Kind: SpellHeal, X: 24, Y: 24, At: 1200}, {Kind: SpellMeteor, X: 28, Y: 24, At: 1400}},
	}
	if !combat.Valid(floor) {
		t.Fatal("valid drops and spells were rejected")
	}
	combat.CoinDrops = append(combat.CoinDrops, combat.CoinDrops[0])
	if combat.Valid(floor) {
		t.Fatal("combat accepted two drops with the same ID")
	}
	combat.CoinDrops = combat.CoinDrops[:1]
	combat.CoinDrops[0].Y = 8
	if combat.Valid(floor) {
		t.Fatal("combat accepted a drop on a wall")
	}
	combat.CoinDrops[0].Y = 26
	combat.Spells[0].At = 0
	if combat.Valid(floor) {
		t.Fatal("combat accepted a spell without a timestamp")
	}
}

func TestDungeonCombatValidatesHealingTargets(t *testing.T) {
	floor := &DungeonFloor{
		Width: 3, Height: 3, Tiles: "####.####",
		Enemies: []EnemySpawn{{Kind: EnemySkeleton}, {Kind: EnemyArcher}},
	}
	combat := &DungeonCombat{Vitals: DefaultVitals(), EnemyHP: []int{30, 30}}
	for _, test := range []struct {
		spell   DungeonSpellKind
		targets []int
		valid   bool
	}{
		{SpellHeal, nil, true},
		{SpellHeal, []int{0, 1}, true},
		{SpellHeal, []int{-1}, false},
		{SpellHeal, []int{2}, false},
		{SpellHeal, []int{1, 1}, false},
		{SpellMeteor, []int{0}, false},
	} {
		combat.Spells = []DungeonSpell{{Kind: test.spell, X: 24, Y: 24, At: 1200, Targets: test.targets}}
		if got := combat.Valid(floor); got != test.valid {
			t.Errorf("%s targets %v: got valid = %t, want %t", test.spell, test.targets, got, test.valid)
		}
	}
}

func TestDungeonAttackValidatesMeleeSweep(t *testing.T) {
	floor := &DungeonFloor{Width: 8, Height: 8}
	sweep := []DungeonAttackPoint{{X: 65, Y: 13}, {X: 84, Y: 48}, {X: 65, Y: 83}}
	attack := DungeonAttack{Item: ItemSword, FromX: 24, FromY: 48, ToX: 84, ToY: 48, Sweep: sweep}
	if !attack.Valid(floor) {
		t.Fatal("valid melee sweep was rejected")
	}
	for _, invalid := range [][]DungeonAttackPoint{
		nil,
		sweep[:1],
		make([]DungeonAttackPoint, MaxDungeonAttackSweepPoints+1),
		{{X: 129, Y: 48}, {X: 65, Y: 83}},
		{{X: 24, Y: float32(math.NaN())}, {X: 65, Y: 83}},
	} {
		attack.Sweep = invalid
		if attack.Valid(floor) {
			t.Errorf("invalid melee sweep accepted with %d points", len(invalid))
		}
	}
	attack.Sweep = sweep
	attack.Item = ItemPistol
	if attack.Valid(floor) {
		t.Fatal("ranged weapon was accepted as a melee swing")
	}
}

func TestProjectileAndImpactValidateFlightAndBounds(t *testing.T) {
	floor := &DungeonFloor{Width: 16, Height: 20}
	projectile := DungeonProjectile{
		ID: 1, Item: ItemBow, FromX: 24, FromY: 72, ToX: 244, ToY: 72, FlightMillis: 957,
	}
	if !projectile.Valid(floor) {
		t.Fatal("a full-range arrow was rejected")
	}
	for _, invalid := range []DungeonProjectile{
		{ID: 0, Item: ItemBow, FromX: 24, ToX: 32, FlightMillis: 35},
		{ID: 1, Item: ItemSword, FromX: 24, ToX: 32, FlightMillis: 35},
		{ID: 1, Item: ItemBow, FromX: 24, ToX: float32(math.NaN()), FlightMillis: 35},
		{ID: 1, Item: ItemBow, FromX: 24, ToX: 260, FlightMillis: 35},
		{ID: 1, Item: ItemBow, FromX: 24, ToX: 244, FlightMillis: 958},
	} {
		if invalid.Valid(floor) {
			t.Errorf("invalid projectile accepted: %+v", invalid)
		}
	}
	impact := DungeonImpact{ID: 1, Item: ItemPistol, X: 256, Y: 320}
	if !impact.Valid(floor) {
		t.Fatal("a boundary impact was rejected")
	}
	impact.Y++
	if impact.Valid(floor) {
		t.Fatal("an impact outside the map was accepted")
	}
}
