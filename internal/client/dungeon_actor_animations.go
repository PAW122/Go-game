package client

import (
	"math"

	"game/internal/gameclient"
	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type dungeonActorPose struct {
	offset   rl.Vector2
	rotation float32
	tint     rl.Color
}

func (g *game) dungeonPlayerHitPose(id string, now int64) dungeonActorPose {
	if combat := g.onlineState.Combat; combat != nil && g.dungeonFloor != nil {
		for _, hit := range combat.PlayerHits {
			age := max(0, now-hit.At)
			if hit.PlayerID == id && age < protocol.DungeonPlayerHurtMillis {
				progress := float32(age) / protocol.DungeonPlayerHurtMillis
				kick := (1 - progress) * (4 + 8*min(1, progress*7))
				tint := rl.White
				if progress < .43 {
					tint = rl.NewColor(255, uint8(119+180*progress), uint8(137+150*progress), 255)
				}
				return dungeonActorPose{
					offset: rl.NewVector2(hit.DX*kick, hit.DY*kick), rotation: (2 + 11*hit.DX) * (1 - progress), tint: tint,
				}
			}
		}
	}
	return dungeonActorPose{tint: rl.White}
}

func dungeonWeaponActionDuration(item protocol.ItemKind) int64 {
	switch item {
	case protocol.ItemAxe:
		return 240
	case protocol.ItemSword:
		return 190
	case protocol.ItemSpear:
		return 210
	default:
		return 125
	}
}

func dungeonActionDirection(action gameclient.DungeonWeaponAction, facing int) rl.Vector2 {
	if action.DX != 0 || action.DY != 0 {
		return rl.NewVector2(action.DX, action.DY)
	}
	switch facing {
	case 1:
		return rl.NewVector2(0, -1)
	case 2:
		return rl.NewVector2(-1, 0)
	case 3:
		return rl.NewVector2(1, 0)
	default:
		return rl.NewVector2(0, 1)
	}
}

func (g *game) drawPlayerWeaponAction(id string, grip rl.Vector2, facing int, now int64) bool {
	action, found := g.onlineState.WeaponActions[id]
	_, armed := protocol.Weapon(action.Item)
	duration := dungeonWeaponActionDuration(action.Item)
	age := max(0, now-action.At)
	if !found || !armed || age >= duration {
		return false
	}
	progress := float32(age) / float32(duration)
	direction := dungeonActionDirection(action, facing)
	angle := math.Atan2(float64(direction.Y), float64(direction.X))
	handReach := float32(0)
	itemSize := float32(18)
	switch action.Item {
	case protocol.ItemAxe, protocol.ItemSword:
		swing := min(1, progress/.72)
		swing = swing * swing * (3 - 2*swing)
		halfArc := float64(.95)
		if action.Item == protocol.ItemAxe {
			halfArc = 1.24
		}
		if direction.X < 0 {
			halfArc = -halfArc
		}
		angle += (2*float64(swing) - 1) * halfArc
		handReach = 5 * float32(math.Sin(float64(progress)*math.Pi))
	case protocol.ItemSpear:
		handReach = 8 * max(0, 1-float32(math.Abs(float64(progress-.22)))*2)
		itemSize = 23
	default:
		recoil := 6 * (1 - progress) * (1 - progress)
		handReach = -recoil
		if action.Item == protocol.ItemPistol || action.Item == protocol.ItemRifle {
			angle -= float64(recoil*.045) * math.Copysign(1, float64(direction.X))
		}
	}
	gripDirection := rl.NewVector2(float32(math.Cos(angle)), float32(math.Sin(angle)))
	hand := projectileOffset(grip, gripDirection, handReach, 0)
	if hand != grip {
		rl.DrawLineEx(grip, hand, 4, rl.NewColor(60, 49, 88, 255))
		rl.DrawLineEx(grip, hand, 2, rl.NewColor(146, 122, 194, 255))
		rl.DrawCircleV(hand, 1.8, rl.NewColor(221, 213, 222, 255))
	}
	rotation := float32(angle * 180 / math.Pi)
	g.drawCombatItemIcon(action.Item, hand, itemSize, rotation)
	if age < 45 && (action.Item == protocol.ItemPistol || action.Item == protocol.ItemRifle) {
		muzzle := combatActionMuzzle(action.Item, hand, itemSize, rotation)
		rl.DrawCircleV(muzzle, 2.5, rl.NewColor(255, 201, 111, 190))
		rl.DrawLineEx(muzzle, projectileOffset(muzzle, gripDirection, 6, 0), 2, rl.NewColor(255, 235, 181, 240))
	}
	return true
}

func combatActionMuzzle(item protocol.ItemKind, hand rl.Vector2, size, angle float32) rl.Vector2 {
	sprite, _ := combatItemArt(item)
	frame := combatItemAtlasFrame(sprite)
	barrel := rl.NewVector2(14, 6)
	if item == protocol.ItemRifle {
		barrel = rl.NewVector2(16, 6.5)
	}
	rotation, facingLeft := uprightItemRotation(angle)
	if facingLeft {
		barrel.X = frame.Source.Width - barrel.X
		frame.Pivot.X = frame.Source.Width - frame.Pivot.X
	}
	return frame.PointToDestination(barrel, rl.NewRectangle(hand.X, hand.Y, size, size), rotation)
}
