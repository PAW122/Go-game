package client

import (
	"math"
	"strconv"

	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type dungeonEnemyVisual struct {
	kind     string
	position rl.Vector2
	pose     protocol.DungeonEnemyState
	hp       int
	maxHP    int
}

func (g *game) dungeonEnemyVisual(index int) dungeonEnemyVisual {
	spawn := g.dungeonFloor.Enemies[index]
	maxHP := g.dungeonFloor.EnemyMaxHP(spawn.Kind)
	visual := dungeonEnemyVisual{kind: spawn.Kind, position: tileCenter(spawn.Tile.Column, spawn.Tile.Row), hp: maxHP, maxHP: maxHP}
	if combat := g.onlineState.Combat; combat != nil && index < len(combat.EnemyHP) {
		visual.hp = combat.EnemyHP[index]
	}
	if index < len(g.onlineState.EnemyPositions) {
		visual.pose = g.onlineState.EnemyPositions[index]
		visual.position = rl.NewVector2(visual.pose.X, visual.pose.Y)
	}
	return visual
}

func (g *game) dungeonEnemyLevelLabel() string {
	if g.settings.ShowEnemyLevels {
		return "Lv " + strconv.Itoa(g.dungeonFloor.Level)
	}
	return ""
}

func (g *game) drawDungeonEnemyLaser(enemy dungeonEnemyVisual, now int64) {
	if enemy.kind != protocol.EnemySniper || !enemy.pose.Aiming {
		return
	}
	weapon, _ := protocol.EnemyRangedWeapon(enemy.kind)
	pose := enemy.pose
	from := g.renderDungeonWeaponPoint(rl.NewVector2(pose.AimFromX, pose.AimFromY))
	target := g.renderDungeonWeaponPoint(rl.NewVector2(pose.AimX, pose.AimY))
	drawSniperLaser(from, target, enemyCharge(pose, now, weapon.Windup.Milliseconds()))
}

func (g *game) drawDungeonEnemy(index int, enemy dungeonEnemyVisual, now int64, levelLabel string) {
	position := enemy.position
	if g.elevatedDungeon() {
		position.Y -= protocol.EnemySpriteBottomOffset
	}
	shadow := rl.NewColor(22, 18, 30, 130)
	attackPose := enemyMeleePose(enemy, now)
	sprite := rl.Vector2Add(position, attackPose.offset)
	if enemy.kind == protocol.EnemyMimic {
		rl.DrawEllipse(int32(position.X), int32(position.Y+5), 14, 4, shadow)
		drawDungeonTreasure(sprite, true)
		drawEnemyHealth(position.X, position.Y-23, enemy.hp, enemy.maxHP, levelLabel)
		return
	}
	texture := g.skeletonTexture
	width, height := protocol.EnemySpriteDimensions(enemy.kind)
	frame := 0
	tint := dungeonEnemyColor(enemy.kind)
	weapon, ranged := protocol.EnemyRangedWeapon(enemy.kind)
	if enemy.kind == protocol.EnemySlime {
		texture = g.slimeTexture
		idleFrames := [...]int{0, 1, 2, 1}
		tick := int(max(0, now) / 166 % int64(len(idleFrames)))
		frame = idleFrames[(tick+index)%len(idleFrames)]
	} else if ranged && enemy.pose.Aiming {
		tint = rl.NewColor(255, 192, 154, 255)
	}
	source := rl.NewRectangle(float32(frame*width), 0, float32(width), float32(height))
	rl.DrawEllipse(int32(position.X), int32(position.Y+5), 10, 4, shadow)
	scaledWidth, scaledHeight := source.Width*protocol.EnemySpriteScale, source.Height*protocol.EnemySpriteScale
	labelHeight := position.Y + protocol.EnemySpriteBottomOffset - scaledHeight - 5
	if enemy.kind == protocol.EnemySlime {
		scaledWidth *= 1 + .26*attackPose.charge - .12*attackPose.strike
		scaledHeight *= 1 - .25*attackPose.charge + .3*attackPose.strike
	}
	destination := rl.NewRectangle(sprite.X, sprite.Y+protocol.EnemySpriteBottomOffset, scaledWidth, scaledHeight)
	rl.DrawTexturePro(texture, source, destination, rl.NewVector2(scaledWidth/2, scaledHeight), attackPose.rotation, tint)
	if ranged {
		g.drawEnemyWeapon(enemy.position, enemy.pose, weapon, now)
	} else if protocol.IsDungeonMage(enemy.kind) {
		drawDungeonMageStaff(position, tint)
	} else if enemy.kind == protocol.EnemySkeleton {
		g.drawSkeletonStrikeWeapon(rl.NewVector2(sprite.X, sprite.Y-5), enemy.pose, attackPose)
	}
	drawEnemyHealth(position.X, labelHeight, enemy.hp, enemy.maxHP, levelLabel)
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
	grip := rl.NewVector2(position.X, position.Y+protocol.ArcherGripY)
	if !g.worldUnobstructed(grip.X, grip.Y) {
		grip = position
	}
	angle := 0.0
	var progress float32
	if pose.Aiming {
		if pose.AimFromX != 0 || pose.AimFromY != 0 {
			grip = rl.NewVector2(pose.AimFromX, pose.AimFromY)
		}
		from := g.renderDungeonWeaponPoint(grip)
		to := g.renderDungeonWeaponPoint(rl.NewVector2(pose.AimX, pose.AimY))
		angle = math.Atan2(float64(to.Y-from.Y), float64(to.X-from.X))
		progress = enemyCharge(pose, now, weapon.Windup.Milliseconds())
	}
	direction := rl.NewVector2(float32(math.Cos(angle)), float32(math.Sin(angle)))
	hand := g.renderDungeonWeaponPoint(grip)
	hand.X += 10 * direction.X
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
