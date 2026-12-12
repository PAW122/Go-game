package client

import (
	"math"
	"strconv"

	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *game) drawDungeonEnemies() {
	idleFrames := [...]int{0, 1, 2, 1}
	now := g.dungeonClock()
	tick := int(max(0, now) / 166 % int64(len(idleFrames)))
	shadow := rl.NewColor(22, 18, 30, 130)
	topLeft, bottomRight := g.dungeonViewport()
	levelLabel := ""
	if g.settings.ShowEnemyLevels {
		levelLabel = "Lv " + strconv.Itoa(g.dungeonFloor.Level)
	}
	const spriteMargin = 3 * tileSize
	for index, enemy := range g.dungeonFloor.Enemies {
		maxHP := g.dungeonFloor.EnemyMaxHP(enemy.Kind)
		hp := maxHP
		if combat := g.onlineState.Combat; combat != nil && index < len(combat.EnemyHP) {
			hp = combat.EnemyHP[index]
		}
		if hp <= 0 {
			continue
		}
		position := tileCenter(enemy.Tile.Column, enemy.Tile.Row)
		var pose protocol.DungeonEnemyState
		if index < len(g.onlineState.EnemyPositions) {
			pose = g.onlineState.EnemyPositions[index]
			position = rl.NewVector2(pose.X, pose.Y)
		}
		weapon, ranged := protocol.EnemyRangedWeapon(enemy.Kind)
		if enemy.Kind == protocol.EnemySniper && pose.Aiming {
			drawSniperLaser(rl.NewVector2(pose.AimFromX, pose.AimFromY), rl.NewVector2(pose.AimX, pose.AimY),
				enemyCharge(pose, now, weapon.Windup.Milliseconds()))
		}
		if position.X < topLeft.X-spriteMargin || position.X > bottomRight.X+spriteMargin ||
			position.Y < topLeft.Y-spriteMargin || position.Y > bottomRight.Y+spriteMargin {
			continue
		}
		if enemy.Kind == protocol.EnemyMimic {
			rl.DrawEllipse(int32(position.X), int32(position.Y+5), 14, 4, shadow)
			drawDungeonTreasure(position, true)
			drawEnemyHealth(position.X, position.Y-23, hp, maxHP, levelLabel)
			continue
		}
		texture := g.skeletonTexture
		width, height := protocol.EnemySpriteDimensions(enemy.Kind)
		frame := 0
		tint := dungeonEnemyColor(enemy.Kind)
		if enemy.Kind == protocol.EnemySlime {
			texture = g.slimeTexture
			frame = idleFrames[(tick+index)%len(idleFrames)]
		} else if ranged {
			if pose.Aiming {
				tint = rl.NewColor(255, 192, 154, 255)
			}
		}
		source := rl.NewRectangle(float32(frame*width), 0, float32(width), float32(height))
		rl.DrawEllipse(int32(position.X), int32(position.Y+5), 10, 4, shadow)
		scaledWidth, scaledHeight := source.Width*protocol.EnemySpriteScale, source.Height*protocol.EnemySpriteScale
		destination := rl.NewRectangle(position.X-scaledWidth/2, position.Y+protocol.EnemySpriteBottomOffset-scaledHeight,
			scaledWidth, scaledHeight)
		rl.DrawTexturePro(texture, source, destination, rl.Vector2{}, 0, tint)
		if ranged {
			g.drawEnemyWeapon(position, pose, weapon, now)
		} else if protocol.IsDungeonMage(enemy.Kind) {
			drawDungeonMageStaff(position, tint)
		}
		drawEnemyHealth(position.X, destination.Y-5, hp, maxHP, levelLabel)
	}
}

func dungeonEnemyColor(kind string) rl.Color {
	switch kind {
	case protocol.EnemyArcher:
		return rl.NewColor(190, 166, 255, 255)
	case protocol.EnemyShotgunner:
		return rl.NewColor(230, 173, 104, 255)
	case protocol.EnemySniper:
		return rl.NewColor(125, 223, 212, 255)
	case protocol.EnemyGunner:
		return rl.NewColor(230, 150, 178, 255)
	case protocol.EnemyHealer:
		return rl.NewColor(139, 236, 155, 255)
	case protocol.EnemyMeteorMage:
		return rl.NewColor(224, 135, 117, 255)
	default:
		return rl.White
	}
}

func drawDungeonMageStaff(position rl.Vector2, gem rl.Color) {
	base := rl.NewVector2(position.X+9, position.Y+2)
	tip := rl.NewVector2(position.X+14, position.Y-18)
	rl.DrawLineEx(base, tip, 4, rl.NewColor(51, 35, 38, 255))
	rl.DrawLineEx(base, tip, 2, rl.NewColor(165, 104, 68, 255))
	rl.DrawPoly(tip, 4, 5.2, 0, rl.NewColor(54, 35, 48, 255))
	rl.DrawPoly(tip, 4, 3.6, 0, gem)
}

func enemyCharge(pose protocol.DungeonEnemyState, now, windup int64) float32 {
	return min(1, max(0, 1-float32(pose.AimUntil-now)/float32(windup)))
}

func (g *game) drawEnemyWeapon(position rl.Vector2, pose protocol.DungeonEnemyState, weapon protocol.EnemyRangedStats, now int64) {
	gripY := position.Y + protocol.ArcherGripY
	if !g.canWalk(position.X, gripY) {
		gripY = position.Y
	}
	angle := 0.0
	var progress float32
	if pose.Aiming {
		fromX, fromY := pose.AimFromX, pose.AimFromY
		if fromX == 0 && fromY == 0 {
			fromX, fromY = position.X, gripY
		}
		gripY = fromY
		angle = math.Atan2(float64(pose.AimY-fromY), float64(pose.AimX-fromX))
		progress = enemyCharge(pose, now, weapon.Windup.Milliseconds())
	}
	direction := rl.NewVector2(float32(math.Cos(angle)), float32(math.Sin(angle)))
	hand := rl.NewVector2(position.X+10*direction.X, gripY)
	switch {
	case weapon.Item == protocol.ItemBow && pose.Aiming:
		drawDrawnBow(hand, direction, progress)
	case weapon.Item == protocol.ItemShotgun:
		drawEnemyShotgun(hand, direction, progress)
	default:
		g.drawCombatItemIcon(weapon.Item, hand, 18, float32(angle*180/math.Pi))
	}
}

func drawEnemyShotgun(hand, direction rl.Vector2, progress float32) {
	stock := projectileOffset(hand, direction, -5, 0)
	base := projectileOffset(hand, direction, 3, 0)
	muzzle := projectileOffset(hand, direction, 13, 0)
	rl.DrawLineEx(stock, muzzle, 6, rl.NewColor(44, 32, 32, 255))
	rl.DrawLineEx(stock, base, 3.5, rl.NewColor(166, 99, 62, 255))
	for _, side := range [...]float32{-1.2, 1.2} {
		rl.DrawLineEx(projectileOffset(base, direction, 0, side), projectileOffset(muzzle, direction, 0, side),
			1.4, rl.NewColor(200, 190, 161, 255))
	}
	if progress > 0 {
		rl.DrawCircleV(muzzle, 1+1.6*progress, rl.NewColor(255, 181, 90, uint8(90+165*progress)))
	}
}

func drawSniperLaser(from, target rl.Vector2, progress float32) {
	rl.DrawLineEx(from, target, 1.3, rl.NewColor(255, 71, 94, uint8(62+90*progress)))
	charge := rl.Vector2Lerp(from, target, progress)
	rl.DrawLineEx(from, charge, 2.4, rl.NewColor(255, 83, 102, uint8(155+100*progress)))
	rl.DrawCircleLines(int32(target.X), int32(target.Y), 3+2*(1-progress), rl.NewColor(255, 131, 118, 225))
	rl.DrawCircleV(target, 1.2, rl.NewColor(255, 163, 123, 245))
}

func drawEnemyHealth(x, y float32, hp, maxHP int, levelLabel string) {
	const width = 24
	left, top := int32(x)-width/2, int32(y)
	background := rl.NewColor(18, 19, 26, 245)
	rl.DrawRectangle(left-1, top-1, width+2, 5, background)
	rl.DrawRectangle(left, top, width, 3, rl.NewColor(79, 45, 59, 255))
	fill := max(1, int32(width*hp/maxHP))
	rl.DrawRectangle(left, top, fill, 3, rl.NewColor(226, 102, 113, 255))
	if levelLabel != "" {
		const fontSize = 10
		textWidth := rl.MeasureText(levelLabel, fontSize)
		textX, textY := int32(x)-textWidth/2, top-fontSize-3
		rl.DrawRectangle(textX-3, textY-1, textWidth+6, fontSize+2, background)
		rl.DrawText(levelLabel, textX, textY, fontSize, rl.NewColor(248, 215, 144, 255))
	}
}
