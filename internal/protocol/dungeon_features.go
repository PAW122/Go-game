package protocol

const DungeonFeatureRange = 24

type DungeonFeatureKind string

const (
	FeatureShop  DungeonFeatureKind = "shop"
	FeatureChest DungeonFeatureKind = "chest"
)

type DungeonFeature struct {
	Kind DungeonFeatureKind `json:"kind"`
	Tile Tile               `json:"tile"`
	Room int                `json:"room"`
}

func (floor *DungeonFloor) Feature(kind DungeonFeatureKind) (DungeonFeature, bool) {
	for _, feature := range floor.Features {
		if feature.Kind == kind {
			return feature, true
		}
	}
	return DungeonFeature{}, false
}

func DungeonShopPrice(item ItemKind) int {
	switch item {
	case ItemHealingPotion:
		return 10
	case ItemSpear:
		return 25
	case ItemCrossbow:
		return 32
	default:
		return 0
	}
}

func ShopLoadoutSlot(item ItemKind) int {
	switch item {
	case ItemSpear:
		return 1
	case ItemCrossbow:
		return 2
	default:
		return -1
	}
}

func (combat *DungeonCombat) ActiveLoadout() [6]ItemKind {
	if combat == nil || combat.Loadout == ([6]ItemKind{}) {
		return DungeonLoadout()
	}
	return combat.Loadout
}

func (floor *DungeonFloor) validFeatures(occupied map[Tile]struct{}) bool {
	if len(floor.Features) > 2 {
		return false
	}
	chest, hasChest := floor.Feature(FeatureChest)
	mimics := 0
	for _, enemy := range floor.Enemies {
		if enemy.Kind == EnemyMimic {
			if !hasChest || enemy.Tile != chest.Tile || enemy.Wave != 0 {
				return false
			}
			mimics++
		}
	}
	if hasChest && mimics != 1 {
		return false
	}
	for i, feature := range floor.Features {
		if feature.Room < 0 || feature.Room >= len(floor.Rooms) || !floor.Walkable(feature.Tile) {
			return false
		}
		room := floor.Rooms[feature.Room]
		if !room.Contains(feature.Tile) || doorOnPerimeter(room, feature.Tile) || room.Waves != 0 ||
			room.Contains(floor.Spawn) || room.Contains(floor.Exit) {
			return false
		}
		for _, other := range floor.Features[:i] {
			if feature.Kind == other.Kind || feature.Room == other.Room {
				return false
			}
		}
		switch feature.Kind {
		case FeatureShop:
			if _, blocked := occupied[feature.Tile]; blocked {
				return false
			}
		case FeatureChest:
		default:
			return false
		}
	}
	return true
}

func (floor *DungeonFloor) validDungeonWaves() bool {
	var seen [maxDungeonRooms]uint8
	for _, spawn := range floor.Enemies {
		if spawn.Wave < 0 || spawn.Wave > 2 {
			return false
		}
		found := false
		for i, room := range floor.Rooms {
			if room.Waves != 0 && room.Contains(spawn.Tile) {
				if spawn.Wave >= room.Waves {
					return false
				}
				seen[i] |= 1 << spawn.Wave
				found = true
				break
			}
		}
		if spawn.Wave > 0 && !found {
			return false
		}
	}
	var hasDoor [maxDungeonRooms]bool
	for _, door := range floor.Doors {
		hasDoor[door.Room] = true
	}
	for i, room := range floor.Rooms {
		if seen[i] != (1<<room.Waves)-1 || (room.Waves != 0 && !hasDoor[i]) {
			return false
		}
	}
	return true
}

func (combat *DungeonCombat) validRoomState(floor *DungeonFloor) bool {
	potionSlot := false
	for _, item := range combat.ActiveLoadout() {
		if item == ItemHealingPotion {
			if potionSlot {
				return false
			}
			potionSlot = true
		} else if _, known := Weapon(item); !known && item != "" {
			return false
		}
	}
	if combat.Vitals.Potions > 0 && !potionSlot {
		return false
	}
	if combat.ChestOpened {
		if _, found := floor.Feature(FeatureChest); !found {
			return false
		}
	} else if combat.ChestMimic {
		return false
	}
	if len(combat.RoomWaves) != 0 && len(combat.RoomWaves) != len(floor.Rooms) {
		return false
	}
	for i, room := range floor.Rooms {
		if room.Waves > 0 && (len(combat.RoomWaves) == 0 || combat.RoomWaves[i] < 1 || combat.RoomWaves[i] > room.Waves) {
			return false
		}
		if room.Waves == 0 && len(combat.RoomWaves) != 0 && combat.RoomWaves[i] != 0 {
			return false
		}
	}
	for i, enemy := range floor.Enemies {
		if combat.EnemyHP[i] == 0 {
			continue
		}
		if enemy.Kind == EnemyMimic && !combat.ChestOpened {
			return false
		}
		if enemy.Wave > 0 {
			for j, room := range floor.Rooms {
				if room.Contains(enemy.Tile) && (len(combat.RoomWaves) == 0 || combat.RoomWaves[j] != enemy.Wave+1) {
					return false
				}
			}
		}
	}
	return true
}
