package client

import (
	"fmt"
	"strconv"
	"time"

	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	combatHUDHeight = 94
	combatHUDMargin = 18
	combatIconSize  = 16
)

type hotbarCooldown struct {
	item     protocol.ItemKind
	started  time.Time
	duration time.Duration
}

func (cooldown hotbarCooldown) progress(now time.Time) float32 {
	if cooldown.duration <= 0 {
		return 1
	}
	return min(1, max(0, float32(now.Sub(cooldown.started))/float32(cooldown.duration)))
}

func (g *game) syncHotbarCooldown() {
	action := g.onlineState.WeaponActions[g.onlineState.ID]
	if g.dungeonFloor == nil || action.At <= 0 || action.At <= g.itemCooldown.started.UnixMilli() {
		return
	}
	if weapon, found := protocol.Weapon(action.Item); found {
		g.itemCooldown = hotbarCooldown{item: action.Item, started: time.UnixMilli(action.At), duration: weapon.Cooldown}
	}
}

func (g *game) combatVitals() protocol.Vitals {
	if g.onlineState.Combat != nil {
		return g.onlineState.Combat.Vitals
	}
	return protocol.DefaultVitals()
}

func (g *game) drawCombatVitals() {
	vitals := g.combatVitals()
	x, y := int32(combatHUDMargin), int32(rl.GetScreenHeight())-combatHUDHeight
	const width, height, inset = 216, combatHUDHeight - combatHUDMargin, 12
	drawCombatPanel(x, y, width, height)
	drawVitalMeter("HP", x+inset, y+10, width-2*inset, vitals.HP, protocol.MaxHP, rl.NewColor(223, 87, 111, 255))
	drawVitalMeter("ARMOR", x+inset, y+42, width-2*inset, vitals.Armor, protocol.MaxArmor, rl.NewColor(128, 187, 225, 255))
	if g.dungeonFloor == nil {
		return
	}
	coins := 0
	if g.onlineState.Combat != nil {
		coins = g.onlineState.Combat.Coins
	}
	label := fmt.Sprintf("Coins %d", coins)
	const coinTextSize = 15
	drawCombatPanel(x, y-31, rl.MeasureText(label, coinTextSize)+37, 25)
	drawDungeonCoin(rl.NewVector2(float32(x+13), float32(y-19)))
	rl.DrawText(label, x+25, y-26, coinTextSize, rl.NewColor(250, 231, 195, 255))
}

func drawVitalMeter(label string, x, y, width int32, value, maximum int, color rl.Color) {
	const textSize, barHeight = 15, 7
	labelInk := rl.NewColor(231, 228, 240, 255)
	rl.DrawText(label, x, y, textSize, labelInk)
	text := fmt.Sprintf("%d / %d", value, maximum)
	rl.DrawText(text, x+width-rl.MeasureText(text, textSize), y, textSize, labelInk)
	barY := y + 18
	rl.DrawRectangle(x, barY, width, barHeight, rl.NewColor(16, 16, 23, 255))
	filled := width * int32(min(max(value, 0), maximum)) / int32(maximum)
	rl.DrawRectangle(x, barY, filled, barHeight, color)
}

func (g *game) drawCombatHUD() {
	g.drawCombatVitals()
	loadout := g.onlineState.Combat.ActiveLoadout()
	selected := min(max(g.hotbarSlot, 0), len(loadout)-1)
	potions := g.combatVitals().Potions
	const slotSize, gap, titleSize = 48, 6, 16
	width := int32(len(loadout)*slotSize + (len(loadout)-1)*gap)
	screenWidth, screenHeight := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
	left, y := (screenWidth-width)/2, screenHeight-combatHUDMargin-slotSize
	recovery := g.itemCooldown.progress(time.UnixMilli(g.dungeonClock()))

	_, title := combatItemArt(loadout[selected])
	titleWidth := rl.MeasureText(title, titleSize) + 22
	titleX, titleY := (screenWidth-titleWidth)/2, screenHeight-combatHUDHeight
	drawCombatPanel(titleX, titleY, titleWidth, 22)
	rl.DrawText(title, titleX+11, titleY+3, titleSize, rl.NewColor(250, 231, 195, 255))

	for slot, item := range loadout {
		x := left + int32(slot*(slotSize+gap))
		drawCombatPanel(x, y, slotSize, slotSize)
		if slot == selected {
			rl.DrawRectangle(x+1, y+1, slotSize-2, slotSize-2, rl.NewColor(52, 50, 62, 255))
			rl.DrawRectangleLinesEx(rl.NewRectangle(float32(x), float32(y), slotSize, slotSize), 2, rl.NewColor(242, 197, 125, 255))
		}
		center := rl.NewVector2(float32(x)+slotSize/2, float32(y)+slotSize/2+2)
		sprite, _ := combatItemArt(item)
		tint := rl.White
		if item == protocol.ItemHealingPotion && potions == 0 {
			tint.A = 108
		}
		if sprite >= 0 {
			g.drawCombatItemSprite(sprite, center, slotSize, 0, rl.NewVector2(slotSize/2, slotSize/2), false, tint)
		} else {
			drawDungeonShopWeapon(item, center, 21, -25)
		}
		if recovery < 1 && item != "" && (item == g.itemCooldown.item || slot == selected) {
			drawHotbarRecovery(x, y, slotSize, recovery)
		}
		rl.DrawText(strconv.Itoa(slot+1), x+5, y+4, 14, rl.NewColor(186, 183, 199, 255))
		if item == protocol.ItemHealingPotion {
			count := strconv.Itoa(potions)
			const countSize = 14
			countWidth := rl.MeasureText(count, countSize)
			countX := x + slotSize - countWidth - 5
			rl.DrawRectangle(countX-2, y+slotSize-16, countWidth+4, 14, rl.NewColor(22, 21, 32, 255))
			rl.DrawText(count, countX, y+slotSize-16, countSize, rl.NewColor(250, 231, 195, 255))
		}
	}
}

func drawHotbarRecovery(x, y, size int32, progress float32) {
	const inset, barHeight = 3, 2
	width := size - 2*inset
	remaining := int32(float32(width) * (1 - progress))
	if remaining > 0 {
		rl.DrawRectangle(x+inset, y+inset, width, remaining, rl.NewColor(13, 14, 23, 150))
	}
	barY := y + size - barHeight - 1
	rl.DrawRectangle(x+inset, barY, width, barHeight, rl.NewColor(16, 16, 24, 230))
	filled := int32(float32(width) * progress)
	if filled > 0 {
		rl.DrawRectangle(x+inset, barY, filled, barHeight, rl.NewColor(110, 211, 199, 255))
	}
}

func drawCombatPanel(x, y, width, height int32) {
	rl.DrawRectangle(x+2, y+3, width, height, rl.NewColor(0, 0, 0, 94))
	rl.DrawRectangle(x, y, width, height, rl.NewColor(33, 32, 42, 244))
	rl.DrawRectangleLines(x, y, width, height, rl.NewColor(96, 91, 114, 226))
}

func combatItemArt(item protocol.ItemKind) (int, string) {
	switch item {
	case protocol.ItemAxe:
		return 0, "Axe"
	case protocol.ItemSword:
		return 1, "Sword"
	case protocol.ItemBow:
		return 2, "Bow"
	case protocol.ItemPistol:
		return 3, "Pistol"
	case protocol.ItemRifle:
		return 4, "Rifle"
	case protocol.ItemHealingPotion:
		return 5, "Healing Potion"
	case protocol.ItemSpear:
		return -1, "Spear"
	case protocol.ItemCrossbow:
		return -1, "Crossbow"
	case "":
		return -1, "Empty"
	default:
		return -1, ""
	}
}

// Coordinates in the item atlas, measured from each sprite's top-left corner.
var combatItemGrips = [...]rl.Vector2{
	{X: 3.5, Y: 6.5}, {X: 2.5, Y: 7.5}, {X: 11, Y: 8},
	{X: 2.5, Y: 10}, {X: 6.5, Y: 9.5}, {X: 8, Y: 8},
}

func (g *game) drawCombatItemIcon(item protocol.ItemKind, hand rl.Vector2, size, rotation float32) {
	sprite, _ := combatItemArt(item)
	if sprite >= 0 {
		rotation, facingLeft := uprightItemRotation(rotation)
		origin := rl.Vector2Scale(combatItemGrips[sprite], size/combatIconSize)
		g.drawCombatItemSprite(sprite, hand, size, rotation, origin, facingLeft, rl.White)
	} else {
		drawDungeonShopWeapon(item, hand, size, rotation)
	}
}

func uprightItemRotation(angle float32) (rotation float32, facingLeft bool) {
	switch {
	case angle > 90:
		return angle - 180, true
	case angle < -90:
		return angle + 180, true
	default:
		return angle, false
	}
}

func (g *game) drawCombatItemSprite(sprite int, position rl.Vector2, size, rotation float32, origin rl.Vector2, facingLeft bool, tint rl.Color) {
	source := rl.NewRectangle(float32(sprite*combatIconSize), 0, combatIconSize, combatIconSize)
	if facingLeft {
		source.Width = -source.Width
		origin.X = size - origin.X
	}
	destination := rl.NewRectangle(position.X, position.Y, size, size)
	rl.DrawTexturePro(g.combatItemTexture, source, destination, origin, rotation, tint)
}
