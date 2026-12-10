package client

import (
	"game/internal/gameclient"
	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *game) dungeonDoorClosed(door protocol.DungeonDoor) bool {
	combat := g.onlineState.Combat
	return combat != nil && door.Room >= 0 && door.Room < len(combat.ClosedRooms) && combat.ClosedRooms[door.Room]
}

func (g *game) notifyDungeonRoomSeal(previous gameclient.OnlineSnapshot) {
	combat := g.onlineState.Combat
	if combat == nil || g.dungeonFloor == nil {
		return
	}
	tile := protocol.Tile{Column: int(g.playerDest.X / tileSize), Row: int(g.playerDest.Y / tileSize)}
	for index, closed := range combat.ClosedRooms {
		if !closed || !g.dungeonFloor.Rooms[index].Contains(tile) {
			continue
		}
		if previous.World != g.zone || previous.Combat == nil || index >= len(previous.Combat.ClosedRooms) ||
			!previous.Combat.ClosedRooms[index] {
			g.notify("Doors locked. Defeat the enemies to reopen them.")
		}
		return
	}
}

func (g *game) dungeonDoorBlocks(column, row int) bool {
	if len(g.dungeonDoorIndex) == 0 {
		return false
	}
	index := g.dungeonDoorIndex[row*g.world.Width+column]
	return index > 0 && g.dungeonDoorClosed(g.dungeonFloor.Doors[index-1])
}

func (g *game) drawDungeonDoors() {
	topLeft, bottomRight := g.dungeonViewport()
	for _, door := range g.dungeonFloor.Doors {
		x, y := int32(door.Tile.Column*tileSize), int32(door.Tile.Row*tileSize)
		if float32(x+tileSize) < topLeft.X || float32(x) > bottomRight.X ||
			float32(y+tileSize) < topLeft.Y || float32(y) > bottomRight.Y {
			continue
		}
		drawDungeonDoor(x, y, door.Horizontal, g.dungeonDoorClosed(door))
	}
}

func drawDungeonDoor(x, y int32, horizontal, closed bool) {
	frame := rl.NewColor(116, 95, 78, 255)
	metal := rl.NewColor(57, 48, 57, 255)
	glint := rl.NewColor(182, 146, 98, 255)
	bar := func(along, across, length, width int32, color rl.Color) {
		if horizontal {
			rl.DrawRectangle(x+along, y+across, length, width, color)
		} else {
			rl.DrawRectangle(x+across, y+along, width, length, color)
		}
	}
	bar(0, 5, tileSize, 6, frame)
	if !closed {
		bar(1, 7, tileSize-2, 2, metal)
		return
	}
	bar(0, 2, tileSize, 12, metal)
	bar(0, 3, tileSize, 2, frame)
	bar(0, 11, tileSize, 2, frame)
	for _, post := range [...]int32{2, 7, 12} {
		bar(post, 3, 2, 10, glint)
	}
}
