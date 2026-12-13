package server

import "game/internal/protocol"

func (player *onlinePlayer) recordDungeonInventory() {
	for _, item := range player.combat.activeLoadout() {
		if item != protocol.ItemHealingPotion {
			player.discoveries.AddItem(item)
		}
	}
	if player.combat.vitals.Potions > 0 {
		player.discoveries.AddItem(protocol.ItemHealingPotion)
	}
}

func (player *onlinePlayer) dungeonDiscoverySnapshot() *protocol.DungeonDiscoveries {
	// Copy the slice headers. Discoveries are append-only, so queued messages keep their original entries.
	snapshot := player.discoveries
	if len(snapshot.Enemies) == 0 && len(snapshot.Items) == 0 {
		return nil
	}
	return &snapshot
}
