package protocol

import "slices"

const maxDungeonDiscoveryKinds = 32

// DungeonDiscoveries lists monsters defeated and items carried by one player.
type DungeonDiscoveries struct {
	Enemies []string   `json:"enemies,omitempty"`
	Items   []ItemKind `json:"items,omitempty"`
}

func (d *DungeonDiscoveries) Valid() bool {
	if d == nil || len(d.Enemies) > maxDungeonDiscoveryKinds || len(d.Items) > maxDungeonDiscoveryKinds {
		return false
	}
	for index, kind := range d.Enemies {
		if EnemyMaxHP(kind) == 0 || slices.Contains(d.Enemies[:index], kind) {
			return false
		}
	}
	for index, item := range d.Items {
		if !discoverableDungeonItem(item) || slices.Contains(d.Items[:index], item) {
			return false
		}
	}
	return true
}

func (d *DungeonDiscoveries) AddEnemy(kind string) bool {
	if EnemyMaxHP(kind) == 0 || slices.Contains(d.Enemies, kind) {
		return false
	}
	d.Enemies = append(d.Enemies, kind)
	return true
}

func (d *DungeonDiscoveries) AddItem(item ItemKind) bool {
	if !discoverableDungeonItem(item) || slices.Contains(d.Items, item) {
		return false
	}
	d.Items = append(d.Items, item)
	return true
}

func (d *DungeonDiscoveries) Merge(other DungeonDiscoveries) bool {
	changed := false
	for _, kind := range other.Enemies {
		changed = d.AddEnemy(kind) || changed
	}
	for _, item := range other.Items {
		changed = d.AddItem(item) || changed
	}
	return changed
}

func discoverableDungeonItem(item ItemKind) bool {
	_, weapon := Weapon(item)
	return weapon || item == ItemHealingPotion
}
