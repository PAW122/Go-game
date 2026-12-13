package protocol

import (
	"math"
	"time"
)

const (
	MaxHP           = 100
	MaxArmor        = 25
	StartingPotions = 3
	PotionHeal      = 35
	CrateMaxHP      = 36
	BowDrawTime     = 800 * time.Millisecond
	BowMinDamage    = 10
	bowMaxDamage    = 28
)

const (
	ArcherRange           = 12 * TileSize
	ArcherProjectileSpeed = 200
	ArcherDamage          = 10
	ArcherWindup          = 450 * time.Millisecond
	ArcherGripY           = -8
)

const (
	ActionDungeonUse               = "dungeon_use"
	ActionDungeonCombat            = "dungeon_combat"
	ActionDungeonAttack            = "dungeon_attack"
	ActionDungeonBowDraw           = "dungeon_bow_draw"
	ActionDungeonBowCancel         = "dungeon_bow_cancel"
	ActionDungeonProjectile        = "dungeon_projectile"
	ActionDungeonImpact            = "dungeon_impact"
	ActionDungeonPositionCorrected = "dungeon_position"
	ActionDungeonOpenChest         = "dungeon_open_chest"
	ActionDungeonPickup            = "dungeon_pickup"
	ActionDungeonBuy               = "dungeon_buy"
)

type ItemKind string

const (
	ItemAxe           ItemKind = "axe"
	ItemSword         ItemKind = "sword"
	ItemBow           ItemKind = "bow"
	ItemPistol        ItemKind = "pistol"
	ItemRifle         ItemKind = "rifle"
	ItemShotgun       ItemKind = "shotgun"
	ItemHealingPotion ItemKind = "healing_potion"
	ItemSpear         ItemKind = "spear"
	ItemCrossbow      ItemKind = "crossbow"
)

func DungeonLoadout() [6]ItemKind {
	return [...]ItemKind{ItemAxe, ItemSword, ItemBow, ItemPistol, ItemRifle, ItemHealingPotion}
}

type WeaponStats struct {
	Damage          int
	Range           float32
	Cooldown        time.Duration
	Melee           bool
	MeleeHalfAngle  float64 // Radians on either side of the aim direction.
	AutoFire        bool
	ProjectileSpeed float32
}

func Weapon(item ItemKind) (WeaponStats, bool) {
	switch item {
	case ItemAxe:
		return WeaponStats{Damage: 36, Range: 52, Cooldown: 530 * time.Millisecond, Melee: true, MeleeHalfAngle: 0.9}, true
	case ItemSword:
		return WeaponStats{Damage: 23, Range: 60, Cooldown: 320 * time.Millisecond, Melee: true, MeleeHalfAngle: 0.7}, true
	case ItemBow:
		return WeaponStats{Damage: bowMaxDamage, Range: 220, Cooldown: 540 * time.Millisecond, ProjectileSpeed: 230}, true
	case ItemPistol:
		return WeaponStats{Damage: 18, Range: 192, Cooldown: 270 * time.Millisecond, ProjectileSpeed: 360}, true
	case ItemRifle:
		return WeaponStats{Damage: 12, Range: 272, Cooldown: 150 * time.Millisecond, AutoFire: true, ProjectileSpeed: 480}, true
	case ItemSpear:
		return WeaponStats{Damage: 31, Range: 78, Cooldown: 470 * time.Millisecond, Melee: true, MeleeHalfAngle: 0.43}, true
	case ItemCrossbow:
		return WeaponStats{Damage: 40, Range: 260, Cooldown: 1000 * time.Millisecond, ProjectileSpeed: 330}, true
	default:
		return WeaponStats{}, false
	}
}

// BowDamage uses full damage only after the bow is fully drawn.
func BowDamage(elapsed time.Duration) int {
	held := min(max(elapsed, 0), BowDrawTime)
	return BowMinDamage + int((bowMaxDamage-BowMinDamage)*held/BowDrawTime)
}

func EnemyMaxHP(kind string) int {
	switch kind {
	case EnemySlime:
		return 36
	case EnemySkeleton:
		return 56
	case EnemyArcher:
		return 44
	case EnemyShotgunner:
		return 48
	case EnemySniper:
		return 40
	case EnemyGunner:
		return 42
	case EnemyHealer:
		return 46
	case EnemyMeteorMage:
		return 50
	case EnemyMimic:
		return 85
	default:
		return 0
	}
}

func (floor *DungeonFloor) EnemyMaxHP(kind string) int {
	return floor.scaleEnemyStat(EnemyMaxHP(kind), 20)
}

func (floor *DungeonFloor) EnemyPower(base int) int {
	return floor.scaleEnemyStat(base, 10)
}

func (floor *DungeonFloor) scaleEnemyStat(base, percentPerFloor int) int {
	increase := base * percentPerFloor
	// Avoid overflow for large floor levels received over the wire.
	depth := min(max(1, floor.Level)-1, (math.MaxInt-50)/max(1, increase))
	return base + (increase*depth+50)/100
}

type Vitals struct {
	HP      int `json:"hp"`
	Armor   int `json:"armor"`
	Potions int `json:"potions"`
}

func DefaultVitals() Vitals {
	return Vitals{HP: MaxHP, Armor: MaxArmor, Potions: StartingPotions}
}

type DungeonEnemyState struct {
	X              float32 `json:"x"`
	Y              float32 `json:"y"`
	Moving         bool    `json:"moving,omitempty"`
	Aiming         bool    `json:"aiming,omitempty"`
	AimX           float32 `json:"aim_x,omitempty"`
	AimY           float32 `json:"aim_y,omitempty"`
	AimFromX       float32 `json:"aim_from_x,omitempty"`
	AimFromY       float32 `json:"aim_from_y,omitempty"`
	AimUntil       int64   `json:"aim_until,omitempty"`
	MeleeStartedAt int64   `json:"melee_started_at,omitempty"`
	MeleeStruckAt  int64   `json:"melee_struck_at,omitempty"`
	MeleeDX        float32 `json:"melee_dx,omitempty"`
	MeleeDY        float32 `json:"melee_dy,omitempty"`
}

// DungeonCombat indexes enemies, crates and rooms in the order of the floor layout.
type DungeonCombat struct {
	Vitals         Vitals              `json:"vitals"`
	Coins          int                 `json:"coins"`
	Loadout        [6]ItemKind         `json:"loadout"`
	ChestOpened    bool                `json:"chest_opened,omitempty"`
	ChestMimic     bool                `json:"chest_mimic,omitempty"`
	RoomWaves      []int               `json:"room_waves,omitempty"`
	CoinDrops      []DungeonCoin       `json:"coin_drops,omitempty"`
	ItemDrops      []DungeonItemDrop   `json:"item_drops,omitempty"`
	Spells         []DungeonSpell      `json:"spells,omitempty"`
	PlayerHits     []DungeonPlayerHit  `json:"player_hits,omitempty"`
	EnemyHP        []int               `json:"enemy_hp"`
	EnemyPositions []DungeonEnemyState `json:"enemy_positions,omitempty"`
	CrateHP        []int               `json:"crate_hp,omitempty"`
	ClosedRooms    []bool              `json:"closed_rooms,omitempty"`
	EnemyPaths     [][]Tile            `json:"enemy_paths,omitempty"`
}

func (combat *DungeonCombat) Valid(floor *DungeonFloor) bool {
	if combat == nil || floor == nil || len(combat.EnemyHP) != len(floor.Enemies) ||
		len(combat.CrateHP) != len(floor.Crates) || !combat.validDropsAndSpells(floor) || !combat.validRoomState(floor) ||
		!validDungeonPlayerHits(combat.PlayerHits) {
		return false
	}
	if (len(floor.Doors) > 0 || len(combat.ClosedRooms) > 0) && len(combat.ClosedRooms) != len(floor.Rooms) {
		return false
	}
	if len(combat.EnemyPaths) > 0 && len(combat.EnemyPaths) != len(floor.Enemies) {
		return false
	}
	vitals := combat.Vitals
	if vitals.HP < 0 || vitals.HP > MaxHP || vitals.Armor < 0 || vitals.Armor > MaxArmor || vitals.Potions < 0 {
		return false
	}
	for index, hp := range combat.EnemyHP {
		if hp < 0 || hp > floor.EnemyMaxHP(floor.Enemies[index].Kind) {
			return false
		}
	}
	for _, hp := range combat.CrateHP {
		if hp < 0 || hp > CrateMaxHP {
			return false
		}
	}
	if len(combat.EnemyPositions) == 0 && len(combat.EnemyPaths) == 0 {
		return true
	}
	if (len(combat.EnemyPositions) > 0 && len(combat.EnemyPositions) != len(floor.Enemies)) ||
		floor.Width < 1 || floor.Height < 1 ||
		floor.Width > MaxDungeonSide || floor.Height > MaxDungeonSide || len(floor.Tiles) != floor.Width*floor.Height {
		return false
	}
	for _, path := range combat.EnemyPaths {
		if len(path) > MaxEnemyPath {
			return false
		}
		for _, tile := range path {
			if !floor.Walkable(tile) {
				return false
			}
		}
	}
	for index, enemy := range combat.EnemyPositions {
		if !(enemy.X >= 0 && enemy.X < float32(floor.Width*TileSize) &&
			enemy.Y >= 0 && enemy.Y < float32(floor.Height*TileSize)) ||
			!floor.Walkable(Tile{Column: int(enemy.X / TileSize), Row: int(enemy.Y / TileSize)}) {
			return false
		}
		if !enemy.validMelee(floor.Enemies[index].Kind, combat.EnemyHP[index]) {
			return false
		}
		if enemy.Aiming {
			_, ranged := EnemyRangedWeapon(floor.Enemies[index].Kind)
			if !ranged || enemy.AimUntil <= 0 || !dungeonPointValid(floor, enemy.AimX, enemy.AimY) ||
				!dungeonPointValid(floor, enemy.AimFromX, enemy.AimFromY) {
				return false
			}
		}
	}
	return true
}

const MaxDungeonAttackSweepPoints = 256

type DungeonAttackPoint struct {
	X float32 `json:"x"`
	Y float32 `json:"y"`
}

type DungeonAttack struct {
	Item       ItemKind             `json:"item"`
	FromX      float32              `json:"from_x"`
	FromY      float32              `json:"from_y"`
	ToX        float32              `json:"to_x"`
	ToY        float32              `json:"to_y"`
	Sweep      []DungeonAttackPoint `json:"sweep"` // Ordered endpoints on the boundary of the attack fan.
	ServerTime int64                `json:"-"`
}

func (attack *DungeonAttack) Valid(floor *DungeonFloor) bool {
	if attack == nil || floor == nil {
		return false
	}
	weapon, ok := Weapon(attack.Item)
	if !ok || !weapon.Melee || !dungeonPointValid(floor, attack.FromX, attack.FromY) ||
		!dungeonPointValid(floor, attack.ToX, attack.ToY) ||
		len(attack.Sweep) < 2 || len(attack.Sweep) > MaxDungeonAttackSweepPoints {
		return false
	}
	for _, point := range attack.Sweep {
		if !dungeonPointValid(floor, point.X, point.Y) {
			return false
		}
	}
	return true
}

// DungeonProjectile describes the flight until a wall or maximum range.
// The server can end it earlier with a DungeonImpact.
type DungeonProjectile struct {
	ID           uint64   `json:"id"`
	Item         ItemKind `json:"item"`
	FromX        float32  `json:"from_x"`
	FromY        float32  `json:"from_y"`
	ToX          float32  `json:"to_x"`
	ToY          float32  `json:"to_y"`
	FlightMillis int64    `json:"flight_millis"`
	Hostile      bool     `json:"hostile,omitempty"`
	ServerTime   int64    `json:"-"`
}

func (projectile *DungeonProjectile) Valid(floor *DungeonFloor) bool {
	if projectile == nil || projectile.ID == 0 || floor == nil || projectile.FlightMillis <= 0 {
		return false
	}
	weapon, found := projectileWeapon(projectile.Item, projectile.Hostile)
	if !found || weapon.ProjectileSpeed <= 0 {
		return false
	}
	maxFlight := int64(math.Ceil(float64(weapon.Range) * 1000 / float64(weapon.ProjectileSpeed)))
	return projectile.FlightMillis <= maxFlight && dungeonPointValid(floor, projectile.FromX, projectile.FromY) &&
		dungeonPointValid(floor, projectile.ToX, projectile.ToY)
}

type DungeonImpact struct {
	ID         uint64   `json:"id"`
	Item       ItemKind `json:"item"`
	X          float32  `json:"x"`
	Y          float32  `json:"y"`
	Enemy      bool     `json:"enemy,omitempty"`
	Hostile    bool     `json:"hostile,omitempty"`
	Player     bool     `json:"player,omitempty"`
	ServerTime int64    `json:"-"`
}

func (impact *DungeonImpact) Valid(floor *DungeonFloor) bool {
	if impact == nil || impact.ID == 0 || floor == nil || (impact.Hostile && impact.Enemy) ||
		(!impact.Hostile && impact.Player) {
		return false
	}
	weapon, found := projectileWeapon(impact.Item, impact.Hostile)
	return found && weapon.ProjectileSpeed > 0 && dungeonPointValid(floor, impact.X, impact.Y)
}

func projectileWeapon(item ItemKind, hostile bool) (WeaponStats, bool) {
	if hostile {
		return hostileProjectileWeapon(item)
	}
	return Weapon(item)
}

func dungeonPointValid(floor *DungeonFloor, x, y float32) bool {
	return x >= 0 && x <= float32(floor.Width*TileSize) && y >= 0 && y <= float32(floor.Height*TileSize)
}
