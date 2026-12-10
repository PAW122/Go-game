package protocol

import "time"

type EnemyRangedStats struct {
	Item            ItemKind
	Range           float32
	ProjectileSpeed float32
	Damage          int
	Pellets         int
	Spread          float64
	Windup          time.Duration
	Cooldown        time.Duration
}

func EnemyRangedWeapon(kind string) (EnemyRangedStats, bool) {
	switch kind {
	case EnemyArcher:
		return EnemyRangedStats{
			Item: ItemBow, Range: ArcherRange, ProjectileSpeed: ArcherProjectileSpeed, Damage: ArcherDamage,
			Pellets: 1, Windup: ArcherWindup, Cooldown: 2200 * time.Millisecond,
		}, true
	case EnemyShotgunner:
		return EnemyRangedStats{
			Item: ItemShotgun, Range: 8 * TileSize, ProjectileSpeed: 130, Damage: 4, Pellets: 7, Spread: 0.48,
			Windup: 450 * time.Millisecond, Cooldown: 2600 * time.Millisecond,
		}, true
	case EnemySniper:
		return EnemyRangedStats{
			Item: ItemRifle, Range: 16 * TileSize, ProjectileSpeed: 550, Damage: 16, Pellets: 1,
			Windup: 1100 * time.Millisecond, Cooldown: 3 * time.Second,
		}, true
	case EnemyGunner:
		return EnemyRangedStats{
			Item: ItemPistol, Range: 9 * TileSize, ProjectileSpeed: 110, Damage: 7, Pellets: 1,
			Windup: 500 * time.Millisecond, Cooldown: 1900 * time.Millisecond,
		}, true
	default:
		return EnemyRangedStats{}, false
	}
}

func hostileProjectileWeapon(item ItemKind) (WeaponStats, bool) {
	var kind string
	switch item {
	case ItemBow:
		kind = EnemyArcher
	case ItemShotgun:
		kind = EnemyShotgunner
	case ItemRifle:
		kind = EnemySniper
	case ItemPistol:
		kind = EnemyGunner
	default:
		return WeaponStats{}, false
	}
	weapon, _ := EnemyRangedWeapon(kind)
	return WeaponStats{Range: weapon.Range, ProjectileSpeed: weapon.ProjectileSpeed}, true
}
