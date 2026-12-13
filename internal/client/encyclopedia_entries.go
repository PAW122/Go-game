package client

import (
	"fmt"
	"time"

	"game/internal/protocol"
	"game/internal/ui"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var encyclopediaEnemies = [...]struct {
	kind, name, description string
}{
	{protocol.EnemySlime, "Slime", "Compresses before lunging at close range. Move out of the marked cone during the windup."},
	{protocol.EnemySkeleton, "Skeleton", "Chases players through its room and winds up a broad sword strike. Dodge the strike to create an opening."},
	{protocol.EnemyArcher, "Archer", "Keeps its distance and draws before firing a single arrow. Move across its line of fire while it aims."},
	{protocol.EnemyShotgunner, "Shotgunner", "Fires a wide fan of pellets after a brief windup. Back away or step to the side before it fires."},
	{protocol.EnemySniper, "Sniper", "Marks its shot with a red laser and fires a fast, long-range projectile. Step out of the laser's path before it fires."},
	{protocol.EnemyGunner, "Gunner", "Keeps its distance and fires single pistol shots in quick succession. Keep moving to avoid their path."},
	{protocol.EnemyHealer, "Healer", "Retreats behind allies and restores health to nearby wounded enemies. Target it to stop it undoing your damage."},
	{protocol.EnemyMeteorMage, "Meteor Mage", "Marks the ground beneath a player before dropping a meteor. Leave the warning circle before impact."},
	{protocol.EnemyMimic, "Mimic", "Disguises itself as a treasure chest. When opened, it lunges at nearby players and can chase the opener beyond the room."},
}

var encyclopediaItems = [...]struct {
	kind        protocol.ItemKind
	description string
}{
	{protocol.ItemAxe, "A heavy swing with the widest melee arc. It can catch several enemies when they close in together."},
	{protocol.ItemSword, "A quick slash with a narrower arc than the axe. Its short cooldown lets you strike again sooner."},
	{protocol.ItemSpear, "A long, narrow thrust that reaches farther than the other melee weapons. Aim carefully to line up the strike."},
	{protocol.ItemBow, "Hold attack to draw, then release to shoot. A full draw deals the listed maximum damage."},
	{protocol.ItemCrossbow, "Fires a heavy bolt for high damage. Leave room to move while it reloads."},
	{protocol.ItemPistol, "A single-shot sidearm with a quick follow-up. Press attack again for each shot."},
	{protocol.ItemRifle, "An automatic weapon with long reach and fast projectiles. Hold attack to keep firing."},
	{protocol.ItemHealingPotion, "Drink to restore lost health. Each use consumes one potion from your stack."},
}

func (g *game) encyclopediaView() ui.EncyclopediaView {
	var view ui.EncyclopediaView
	for _, entry := range encyclopediaEnemies {
		if !g.encyclopedia.enemies[entry.kind] {
			continue
		}
		view.Enemies = append(view.Enemies, ui.EncyclopediaEntry{
			ID: entry.kind, Name: entry.name, Description: entry.description,
			DrawIcon: func(bounds rl.Rectangle) {
				g.drawEncyclopediaEnemy(bounds, entry.kind)
			},
		})
	}
	for _, entry := range encyclopediaItems {
		if !g.encyclopedia.items[entry.kind] {
			continue
		}
		_, name := combatItemArt(entry.kind)
		view.Items = append(view.Items, ui.EncyclopediaEntry{
			ID: string(entry.kind), Name: name, Description: entry.description,
			Stats: encyclopediaItemStats(entry.kind),
			DrawIcon: func(bounds rl.Rectangle) {
				g.drawEncyclopediaItem(bounds, entry.kind)
			},
		})
	}
	return view
}

func encyclopediaItemStats(item protocol.ItemKind) []ui.EncyclopediaStat {
	var stats []ui.EncyclopediaStat
	if weapon, armed := protocol.Weapon(item); armed {
		damage := fmt.Sprint(weapon.Damage)
		if item == protocol.ItemBow {
			damage = fmt.Sprintf("%d-%d", protocol.BowMinDamage, weapon.Damage)
		}
		stats = append(stats,
			ui.EncyclopediaStat{Label: "Damage", Value: damage},
			ui.EncyclopediaStat{Label: "Range", Value: fmt.Sprintf("%g tiles", weapon.Range/protocol.TileSize)},
			ui.EncyclopediaStat{Label: "Cooldown", Value: encyclopediaDuration(weapon.Cooldown)})
		if weapon.ProjectileSpeed > 0 {
			stats = append(stats, ui.EncyclopediaStat{Label: "Projectile speed",
				Value: fmt.Sprintf("%g tiles/s", weapon.ProjectileSpeed/protocol.TileSize)})
		}
		if item == protocol.ItemBow {
			stats = append(stats, ui.EncyclopediaStat{Label: "Full draw", Value: encyclopediaDuration(protocol.BowDrawTime)})
		}
		if weapon.AutoFire {
			stats = append(stats, ui.EncyclopediaStat{Label: "Fire mode", Value: "Automatic"})
		}
	} else if item == protocol.ItemHealingPotion {
		stats = append(stats, ui.EncyclopediaStat{Label: "Healing", Value: fmt.Sprintf("%d HP", protocol.PotionHeal)})
	}
	if price := protocol.DungeonShopPrice(item); price > 0 {
		stats = append(stats, ui.EncyclopediaStat{Label: "Shop price", Value: fmt.Sprintf("%d coins", price)})
	}
	return stats
}

func encyclopediaDuration(duration time.Duration) string {
	if duration < time.Second {
		return fmt.Sprintf("%d ms", duration.Milliseconds())
	}
	return fmt.Sprintf("%g s", duration.Seconds())
}

func (g *game) drawEncyclopediaItem(bounds rl.Rectangle, item protocol.ItemKind) {
	center := rl.NewVector2(bounds.X+bounds.Width/2, bounds.Y+bounds.Height/2)
	size := min(bounds.Width, bounds.Height)
	sprite, _ := combatItemArt(item)
	if sprite >= 0 {
		g.drawCombatItemSprite(sprite, center, size, 0, rl.NewVector2(size/2, size/2), false, rl.White)
		return
	}
	drawDungeonShopWeapon(item, center, size*.57, -22)
}

func (g *game) drawEncyclopediaEnemy(bounds rl.Rectangle, kind string) {
	if kind == protocol.EnemyMimic {
		drawEncyclopediaMimic(bounds)
		return
	}
	texture := g.skeletonTexture
	if kind == protocol.EnemySlime {
		texture = g.slimeTexture
	}
	width, height := protocol.EnemySpriteDimensions(kind)
	source := rl.NewRectangle(0, 0, float32(width), float32(height))
	scale := .86 * min(bounds.Width/source.Width, bounds.Height/source.Height)
	widthOnScreen, heightOnScreen := source.Width*scale, source.Height*scale
	destination := rl.NewRectangle(bounds.X+(bounds.Width-widthOnScreen)/2,
		bounds.Y+(bounds.Height-heightOnScreen)/2, widthOnScreen, heightOnScreen)
	rl.DrawTexturePro(texture, source, destination, rl.Vector2{}, 0, dungeonEnemyColor(kind))
}

func drawEncyclopediaMimic(bounds rl.Rectangle) {
	scale := min(bounds.Width, bounds.Height) / 30
	x, y := bounds.X+(bounds.Width-28*scale)/2, bounds.Y+(bounds.Height-22*scale)/2
	rect := func(left, top, width, height float32, ink rl.Color) {
		rl.DrawRectangleRec(rl.NewRectangle(x+left*scale, y+top*scale, width*scale, height*scale), ink)
	}
	outline := rl.NewColor(56, 32, 38, 255)
	wood := rl.NewColor(159, 93, 52, 255)
	trim := rl.NewColor(224, 172, 87, 255)
	rect(4, 0, 20, 6, outline)
	rect(0, 5, 28, 17, outline)
	rect(5, 1, 18, 5, wood)
	rect(2, 6, 24, 14, wood)
	rect(2, 6, 24, 2, trim)
	rect(4, 9, 20, 8, rl.NewColor(47, 17, 24, 255))
	for tooth := range 5 {
		rect(float32(5+tooth*4), 9, 2, 3, rl.NewColor(246, 232, 197, 255))
	}
	red := rl.NewColor(254, 94, 92, 255)
	rect(7, 3, 3, 3, red)
	rect(18, 3, 3, 3, red)
}
