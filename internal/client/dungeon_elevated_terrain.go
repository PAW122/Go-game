package client

import (
	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	elevatedWallHeight = 24
	elevatedWallCurb   = 5
	castlePillarHeight = 18
	wallTorchRadius    = 22
)

type dungeonMasonry struct {
	flagstones                             [6]rl.Color
	grout, shadow                          rl.Color
	front, side, mortar                    rl.Color
	cap, capAccent, capHighlight, capGrout rl.Color
	curb, curbHighlight                    rl.Color
}

var dungeonSlate = dungeonMasonry{
	flagstones: [6]rl.Color{
		rl.NewColor(77, 83, 106, 255), rl.NewColor(80, 85, 109, 255),
		rl.NewColor(84, 88, 110, 255), rl.NewColor(79, 81, 103, 255),
		rl.NewColor(87, 90, 112, 255), rl.NewColor(79, 85, 105, 255),
	},
	grout: rl.NewColor(57, 61, 81, 255), shadow: rl.NewColor(22, 23, 40, 100),
	front: rl.NewColor(70, 75, 97, 255), side: rl.NewColor(49, 54, 75, 255), mortar: rl.NewColor(38, 41, 58, 210),
	cap: rl.NewColor(108, 114, 139, 255), capAccent: rl.NewColor(115, 120, 144, 255),
	capHighlight: rl.NewColor(140, 147, 171, 255), capGrout: rl.NewColor(69, 74, 96, 255),
	curb: rl.NewColor(88, 94, 117, 255), curbHighlight: rl.NewColor(103, 110, 135, 255),
}

var castleLimestone = dungeonMasonry{
	flagstones: [6]rl.Color{
		rl.NewColor(88, 97, 89, 255), rl.NewColor(96, 103, 94, 255),
		rl.NewColor(102, 108, 97, 255), rl.NewColor(92, 100, 92, 255),
		rl.NewColor(105, 109, 97, 255), rl.NewColor(98, 103, 91, 255),
	},
	grout: rl.NewColor(68, 78, 71, 255), shadow: rl.NewColor(23, 34, 30, 105),
	front: rl.NewColor(83, 90, 79, 255), side: rl.NewColor(57, 67, 61, 255), mortar: rl.NewColor(47, 56, 49, 220),
	cap: rl.NewColor(117, 124, 107, 255), capAccent: rl.NewColor(127, 131, 111, 255),
	capHighlight: rl.NewColor(148, 153, 130, 255), capGrout: rl.NewColor(75, 85, 74, 255),
	curb: rl.NewColor(94, 102, 91, 255), curbHighlight: rl.NewColor(113, 120, 102, 255),
}

func (g *game) drawElevatedDungeonTerrain() {
	topLeft := rl.GetScreenToWorld2D(rl.Vector2{}, g.camera)
	bottomRight := rl.GetScreenToWorld2D(rl.NewVector2(float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())), g.camera)
	firstColumn := max(0, int(topLeft.X/tileSize))
	lastColumn := min(g.world.Width-1, int(bottomRight.X/tileSize))
	firstRow := max(0, int(topLeft.Y/tileSize))
	lastRow := min(g.world.Height-1, int(bottomRight.Y/tileSize))
	seed := g.dungeonFloor.Seed
	castle := g.dungeonFloor.Layout == protocol.DungeonLayoutCastle
	masonry := &dungeonSlate
	if castle {
		masonry = &castleLimestone
	}
	for row := firstRow; row <= lastRow; row++ {
		for column := firstColumn; column <= lastColumn; column++ {
			if g.world.Walkable(column, row) {
				stoneColumn, verticalJoint := column, true
				if castle {
					// The castle uses paired flagstones with staggered mortar courses.
					stoneColumn = (column + row%2) / 2
					verticalJoint = (column+row%2)%2 == 0
				}
				masonry.drawFlagstone(int32(column*tileSize), int32(row*tileSize), dungeonStoneVariation(seed, stoneColumn, row),
					verticalJoint, !g.world.Walkable(column-1, row), !g.world.Walkable(column, row-1))
			}
		}
	}

	// Wall tops can enter the view before their ground tile, and torches light nearby stone.
	overhang := raiseDungeonPoint(rl.Vector2{}, elevatedWallHeight)
	firstColumn = max(0, int((topLeft.X-wallTorchRadius)/tileSize))
	lastColumn = min(g.world.Width-1, int((bottomRight.X-overhang.X+wallTorchRadius)/tileSize))
	firstRow = max(0, int((topLeft.Y-wallTorchRadius)/tileSize))
	lastRow = min(g.world.Height-1, int((bottomRight.Y-overhang.Y+wallTorchRadius)/tileSize))
	now := g.dungeonClock()
	for row := firstRow; row <= lastRow; row++ {
		for column := firstColumn; column <= lastColumn; column++ {
			if g.world.Walkable(column, row) {
				continue
			}
			height := g.elevatedWallTileHeight(column, row)
			if height <= 0 {
				continue
			}
			origin := rl.NewVector2(float32(column*tileSize), float32(row*tileSize))
			variation := dungeonStoneVariation(seed, column, row)
			masonry.drawWall(origin, height, variation)
			if height == elevatedWallHeight {
				g.drawWallTorch(origin, column, row, variation, now)
			}
		}
	}
}

func (g *game) elevatedWallTileHeight(column, row int) float32 {
	if g.dungeonFloor.Layout == protocol.DungeonLayoutCastle && len(g.dungeonFloor.Rooms) != 0 &&
		g.dungeonFloor.Rooms[0].Contains(protocol.Tile{Column: column, Row: row}) {
		return castlePillarHeight
	}
	// Keep edges between the viewer and the floor low enough to expose the room.
	if g.world.Walkable(column-1, row) || g.world.Walkable(column, row-1) {
		return elevatedWallCurb
	}
	if g.world.Walkable(column+1, row) || g.world.Walkable(column, row+1) || g.world.Walkable(column+1, row+1) {
		return elevatedWallHeight
	}
	// Diagonal caps join the ends of the perimeter at corners.
	if g.world.Walkable(column-1, row-1) || g.world.Walkable(column-1, row+1) || g.world.Walkable(column+1, row-1) {
		return elevatedWallCurb
	}
	return 0
}

func dungeonStoneVariation(seed int64, column, row int) uint64 {
	return uint64(seed) ^ (uint64(column) * 73856093) ^ (uint64(row) * 19349663)
}

func (masonry *dungeonMasonry) drawFlagstone(x, y int32, variation uint64, verticalJoint, shadyWest, shadyNorth bool) {
	stone := masonry.flagstones[variation%uint64(len(masonry.flagstones))]
	rl.DrawRectangle(x, y, tileSize, tileSize, stone)
	rl.DrawRectangle(x, y, tileSize, 1, masonry.grout)
	if verticalJoint {
		rl.DrawRectangle(x, y+1, 1, tileSize-1, masonry.grout)
		if variation%11 == 0 {
			offset := 3 + int32(variation%9)
			rl.DrawLine(x+offset, y+1, x+offset-2, y+4, masonry.grout)
			rl.DrawLine(x+offset-2, y+4, x+offset-1, y+6, masonry.grout)
		}
	}
	clear := masonry.shadow
	clear.A = 0
	if shadyWest {
		rl.DrawRectangleGradientH(x, y, 5, tileSize, masonry.shadow, clear)
	}
	if shadyNorth {
		rl.DrawRectangleGradientV(x, y, tileSize, 5, masonry.shadow, clear)
	}
}

func (masonry *dungeonMasonry) drawWall(origin rl.Vector2, height float32, variation uint64) {
	southWest := rl.NewVector2(origin.X, origin.Y+tileSize)
	southEast := rl.NewVector2(origin.X+tileSize, origin.Y+tileSize)
	northEast := rl.NewVector2(origin.X+tileSize, origin.Y)
	masonry.drawWallFace(southWest, southEast, height, masonry.front, variation)
	masonry.drawWallFace(southEast, northEast, height, masonry.side, variation>>4)

	top := raiseDungeonPoint(origin, height)
	cap, highlight := masonry.cap, masonry.capHighlight
	if height == elevatedWallCurb {
		cap, highlight = masonry.curb, masonry.curbHighlight
	} else if variation%3 == 0 {
		cap = masonry.capAccent
	}
	rl.DrawRectangleRec(rl.NewRectangle(top.X, top.Y, tileSize, tileSize), cap)
	rl.DrawRectangleRec(rl.NewRectangle(top.X, top.Y, tileSize, 1), masonry.capGrout)
	rl.DrawRectangleRec(rl.NewRectangle(top.X, top.Y+1, 1, tileSize-1), masonry.capGrout)
	rl.DrawRectangleRec(rl.NewRectangle(top.X+1, top.Y+tileSize-1, tileSize-1, 1), highlight)
	rl.DrawRectangleRec(rl.NewRectangle(top.X+tileSize-1, top.Y+1, 1, tileSize-2), rl.Fade(highlight, 0.75))
}

func (masonry *dungeonMasonry) drawWallFace(start, end rl.Vector2, height float32, stone rl.Color, variation uint64) {
	upperStart, upperEnd := raiseDungeonPoint(start, height), raiseDungeonPoint(end, height)
	drawDungeonQuad(start, end, upperEnd, upperStart, stone)
	rl.DrawLineEx(start, end, 1, masonry.mortar)
	if height == elevatedWallCurb {
		return
	}
	for course := range 3 {
		lower := float32(course) * height / 3
		upper := lower + height/3
		if course > 0 {
			rl.DrawLineEx(raiseDungeonPoint(start, lower), raiseDungeonPoint(end, lower), 0.9, masonry.mortar)
		}
		offset := 0.24 + 0.38*float32((variation+uint64(course))%2)
		joint := rl.Vector2Lerp(start, end, offset)
		rl.DrawLineEx(raiseDungeonPoint(joint, lower), raiseDungeonPoint(joint, upper), 0.8, masonry.mortar)
	}
}

func (g *game) drawWallTorch(origin rl.Vector2, column, row int, variation uint64, now int64) {
	phase := int(uint64(g.dungeonFloor.Seed) % 12)
	var face, outward rl.Vector2
	switch {
	case (column+row*3+phase)%12 == 0 && g.world.Walkable(column, row+1):
		face = rl.NewVector2(origin.X+tileSize*0.55, origin.Y+tileSize)
		outward = rl.NewVector2(0, 1)
	case (row+column*3+phase)%12 == 0 && g.world.Walkable(column+1, row):
		face = rl.NewVector2(origin.X+tileSize, origin.Y+tileSize*0.55)
		outward = rl.NewVector2(1, 0)
	default:
		return
	}
	mount := raiseDungeonPoint(face, 8)
	stand := rl.Vector2Add(face, rl.Vector2Scale(outward, 5))
	handle := raiseDungeonPoint(stand, 10)
	bowl := raiseDungeonPoint(stand, 20)
	light := rl.Vector2Add(stand, rl.Vector2Scale(outward, 5))
	flicker := [...]float32{0, 1.6, 0.5, 2.8, 1}
	frame := int(uint64(max(int64(0), now))/135+variation%5) % len(flicker)
	rl.DrawCircleGradient(int32(light.X), int32(light.Y), wallTorchRadius,
		rl.NewColor(244, 154, 73, 52), rl.NewColor(244, 154, 73, 0))
	rl.DrawCircleGradient(int32(bowl.X), int32(bowl.Y-4), 16+flicker[frame],
		rl.NewColor(255, 159, 67, 112), rl.NewColor(255, 159, 67, 0))
	metal := rl.NewColor(63, 42, 42, 255)
	rl.DrawRectangleRec(rl.NewRectangle(mount.X-2, mount.Y-3, 4, 6), metal)
	rl.DrawLineEx(mount, handle, 2.6, metal)
	rl.DrawLineEx(handle, bowl, 3.2, rl.NewColor(111, 63, 41, 255))
	rl.DrawLineEx(handle, bowl, 1.3, rl.NewColor(173, 104, 55, 255))
	base := dungeonPropFootprint(stand, 3.6, 2.7)
	drawDungeonBox(raiseDungeonFootprint(base, 17), raiseDungeonFootprint(base, 21),
		rl.NewColor(206, 132, 61, 255), rl.NewColor(91, 49, 41, 255), rl.NewColor(145, 78, 44, 255))
	flameBottom := rl.NewVector2(bowl.X, bowl.Y+0.5)
	flameTip := raiseDungeonPoint(flameBottom, 13+flicker[frame]*1.8)
	flameLeft := rl.NewVector2(flameBottom.X-3.7, flameBottom.Y-3.6)
	flameRight := rl.NewVector2(flameBottom.X+3.6, flameBottom.Y-3.8)
	drawDungeonQuad(flameBottom, flameLeft, flameTip, flameRight, rl.NewColor(244, 123, 49, 255))
	drawDungeonQuad(rl.NewVector2(flameBottom.X, flameBottom.Y-0.8), rl.NewVector2(flameBottom.X-2, flameBottom.Y-3.8),
		raiseDungeonPoint(flameBottom, 7.5+flicker[frame]), rl.NewVector2(flameBottom.X+1.6, flameBottom.Y-3.6), rl.NewColor(255, 226, 137, 255))
	if frame != 0 {
		rl.DrawRectangleRec(rl.NewRectangle(flameTip.X+3, flameTip.Y-2-float32(frame), 1.3, 1.3), rl.NewColor(255, 194, 94, 225))
	}
}

// drawDungeonQuad draws four convex perimeter points in either winding order.
func drawDungeonQuad(a, b, c, d rl.Vector2, color rl.Color) {
	if (b.X-a.X)*(c.Y-a.Y)-(b.Y-a.Y)*(c.X-a.X) > 0 {
		b, d = d, b
	}
	rl.DrawTriangleFan([]rl.Vector2{a, b, c, d}, color)
}
