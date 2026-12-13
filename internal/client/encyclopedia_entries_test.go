package client

import (
	"fmt"
	"testing"

	"game/internal/protocol"
)

func TestEncyclopediaViewShowsOnlyDiscoveredEntries(t *testing.T) {
	g := game{encyclopedia: encyclopedia{
		enemies: map[string]bool{protocol.EnemySlime: true, protocol.EnemyMimic: false, "unknown": true},
		items:   map[protocol.ItemKind]bool{protocol.ItemBow: true, protocol.ItemShotgun: true},
	}}
	view := g.encyclopediaView()
	if len(view.Enemies) != 1 || view.Enemies[0].ID != protocol.EnemySlime || view.Enemies[0].Description == "" ||
		view.Enemies[0].DrawIcon == nil {
		t.Fatalf("expected only the discovered slime, got %+v", view.Enemies)
	}
	if len(view.Items) != 1 || view.Items[0].ID != string(protocol.ItemBow) || view.Items[0].Description == "" ||
		view.Items[0].DrawIcon == nil {
		t.Fatalf("expected only the discovered player bow, got %+v", view.Items)
	}
}

func TestEncyclopediaItemStatsFollowCombatSpecs(t *testing.T) {
	g := game{encyclopedia: encyclopedia{items: make(map[protocol.ItemKind]bool)}}
	for _, item := range protocol.DungeonLoadout() {
		g.encyclopedia.items[item] = true
	}
	for _, item := range dungeonShopItems {
		g.encyclopedia.items[item] = true
	}
	view := g.encyclopediaView()
	if len(view.Items) != len(g.encyclopedia.items) {
		t.Fatalf("some obtainable items are missing from the encyclopedia: %+v", view.Items)
	}
	for _, entry := range view.Items {
		item := protocol.ItemKind(entry.ID)
		stats := make(map[string]string, len(entry.Stats))
		for _, stat := range entry.Stats {
			stats[stat.Label] = stat.Value
		}
		if item == protocol.ItemHealingPotion {
			if want := fmt.Sprintf("%d HP", protocol.PotionHeal); stats["Healing"] != want {
				t.Fatalf("potion healing = %q, want %q", stats["Healing"], want)
			}
			continue
		}
		weapon, found := protocol.Weapon(item)
		if !found || stats["Cooldown"] == "" || stats["Range"] == "" {
			t.Fatalf("%s is missing combat stats: %+v", item, stats)
		}
		wantDamage := fmt.Sprint(weapon.Damage)
		if item == protocol.ItemBow {
			wantDamage = fmt.Sprintf("%d-%d", protocol.BowMinDamage, protocol.BowDamage(protocol.BowDrawTime))
			if stats["Full draw"] == "" {
				t.Fatal("the bow is missing its full draw time")
			}
		}
		if stats["Damage"] != wantDamage || (weapon.ProjectileSpeed > 0 && stats["Projectile speed"] == "") {
			t.Fatalf("%s damage = %q, want %q, stats %+v", item, stats["Damage"], wantDamage, stats)
		}
	}
}
