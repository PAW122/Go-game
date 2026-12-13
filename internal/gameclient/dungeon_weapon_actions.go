package gameclient

import (
	"math"

	"game/internal/protocol"
)

// DungeonWeaponAction is the most recent accepted swing or shot for a player.
type DungeonWeaponAction struct {
	Item protocol.ItemKind
	At   int64
	DX   float32
	DY   float32
}

func (o *Online) recordDungeonWeaponAction(id string, item protocol.ItemKind, at int64, fromX, fromY, toX, toY float32) {
	previous := o.state.WeaponActions[id]
	if id == "" || at < previous.At {
		return
	}
	dx, dy := toX-fromX, toY-fromY
	if distance := math.Hypot(float64(dx), float64(dy)); distance > 0 {
		dx, dy = dx/float32(distance), dy/float32(distance)
	}
	if o.state.WeaponActions == nil {
		o.state.WeaponActions = make(map[string]DungeonWeaponAction)
	}
	o.state.WeaponActions[id] = DungeonWeaponAction{Item: item, At: at, DX: dx, DY: dy}
}
