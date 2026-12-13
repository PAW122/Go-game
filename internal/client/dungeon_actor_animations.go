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

func (g *game) drawPlayerWeaponAction(id string, player rl.Vector2, facing int, now int64) bool {
	action, found := g.onlineState.WeaponActions[id]
	weapon, armed := protocol.Weapon(action.Item)
	duration := dungeonWeaponActionDuration(action.Item)
	age := max(0, now-action.At)
	if !found || !armed || age >= duration {
		return false
	}
	progress := float32(age) / float32(duration)
	direction := dungeonActionDirection(action, facing)
	angle := math.Atan2(float64(direction.Y), float64(direction.X))
	handReach := float32(9)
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
		handReach += 9 * float32(math.Sin(float64(progress)*math.Pi))
	case protocol.ItemSpear:
		handReach += 8 * max(0, 1-float32(math.Abs(float64(progress-.22)))*2)
		itemSize = 23
	default:
		recoil := 6 * (1 - progress) * (1 - progress)
		handReach -= recoil
		if action.Item == protocol.ItemPistol || action.Item == protocol.ItemRifle {
			angle -= float64(recoil*.045) * math.Copysign(1, float64(direction.X))
		}
	}
	grip := g.renderDungeonWeaponPoint(g.dungeonPlayerWeaponGrip(player, weapon))
	gripDirection := rl.NewVector2(float32(math.Cos(angle)), float32(math.Sin(angle)))
	shoulder := projectileOffset(grip, gripDirection, 4, 0)
	hand := projectileOffset(grip, gripDirection, handReach, 0)
	rl.DrawLineEx(shoulder, hand, 4, rl.NewColor(60, 49, 88, 255))
	rl.DrawLineEx(shoulder, hand, 2, rl.NewColor(146, 122, 194, 255))
	rl.DrawCircleV(hand, 1.8, rl.NewColor(241, 220, 159, 255))
	g.drawCombatItemIcon(action.Item, hand, itemSize, float32(angle*180/math.Pi))
	if age < 45 && (action.Item == protocol.ItemPistol || action.Item == protocol.ItemRifle) {
		muzzle := projectileOffset(hand, direction, 16, 0)
		rl.DrawCircleV(muzzle, 4, rl.NewColor(255, 201, 111, 190))
		rl.DrawLineEx(muzzle, projectileOffset(muzzle, direction, 8, 0), 2, rl.NewColor(255, 235, 181, 240))
	}
	return true
}
