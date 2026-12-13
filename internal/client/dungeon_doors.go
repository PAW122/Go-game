package client

import (
	"cmp"
	"slices"

	"game/internal/gameclient"
	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *game) dungeonDoorClosed(room int) bool {
	combat := g.onlineState.Combat
	return combat != nil && room >= 0 && room < len(combat.ClosedRooms) && combat.ClosedRooms[room]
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
	return index > 0 && g.dungeonDoorClosed(g.dungeonFloor.Doors[index-1].Room)
}

func (g *game) dungeonDoorwayAt(x, y float32) bool {
	if len(g.dungeonDoorIndex) == 0 {
		return false
	}
	column, row := int(x/tileSize), int(y/tileSize)
	return column >= 0 && column < g.world.Width && row >= 0 && row < g.world.Height &&
		g.dungeonDoorIndex[row*g.world.Width+column] != 0
}

type dungeonGateRun struct {
	room        int
	horizontal  bool
	line        int
	outward     int
	first, last int
}

func buildDungeonGateRuns(floor *protocol.DungeonFloor) []dungeonGateRun {
	runs := make([]dungeonGateRun, 0, len(floor.Doors))
	for _, door := range floor.Doors {
		room := floor.Rooms[door.Room]
		line, along, minimum := door.Tile.Column, door.Tile.Row, room.Column
		if door.Horizontal {
			line, along, minimum = door.Tile.Row, door.Tile.Column, room.Row
		}
		outward := 1
		if line == minimum {
			outward = -1
		}
		runs = append(runs, dungeonGateRun{room: door.Room, horizontal: door.Horizontal, line: line,
			outward: outward, first: along, last: along})
	}
	slices.SortFunc(runs, func(a, b dungeonGateRun) int {
		if a.room != b.room {
			return cmp.Compare(a.room, b.room)
		}
		if a.horizontal != b.horizontal {
			if a.horizontal {
				return -1
			}
			return 1
		}
		if a.outward != b.outward {
			return cmp.Compare(a.outward, b.outward)
		}
		if a.line != b.line {
			return cmp.Compare(a.line, b.line)
		}
		return cmp.Compare(a.first, b.first)
	})
	spans := runs[:0]
	for _, run := range runs {
		if count := len(spans); count != 0 {
			previous := &spans[count-1]
			if previous.room == run.room && previous.horizontal == run.horizontal &&
				previous.outward == run.outward && previous.line == run.line && previous.last+1 == run.first {
				previous.last = run.last
				continue
			}
		}
		spans = append(spans, run)
	}
	return spans
}

func (gate dungeonGateRun) width() float32 {
	return float32((gate.last - gate.first + 1) * tileSize)
}

// point starts at the corridor-facing tile edge. Positive inside goes into the room.
func (gate dungeonGateRun) point(along, inside float32) rl.Vector2 {
	boundary := float32((gate.line + (1+gate.outward)/2) * tileSize)
	normal := boundary - float32(gate.outward)*inside
	cross := float32(gate.first*tileSize) + along
	if gate.horizontal {
		return rl.NewVector2(cross, normal)
	}
	return rl.NewVector2(normal, cross)
}

func (gate dungeonGateRun) footprint(first, last, outside, inside float32) [4]rl.Vector2 {
	a, b := gate.point(first, outside), gate.point(last, inside)
	center := rl.Vector2Lerp(a, b, .5)
	return dungeonPropFootprint(center, (max(a.X, b.X)-min(a.X, b.X))/2, (max(a.Y, b.Y)-min(a.Y, b.Y))/2)
}

func (gate dungeonGateRun) visible(topLeft, bottomRight rl.Vector2) bool {
	base := gate.footprint(-8, gate.width()+8, -8, tileSize+8)
	return base[2].X >= topLeft.X && base[0].X <= bottomRight.X &&
		base[2].Y >= topLeft.Y && base[0].Y <= bottomRight.Y
}

func (gate dungeonGateRun) drawThreshold(closed bool) {
	width := gate.width()
	sill := rl.NewColor(109, 106, 101, 175)
	trim := rl.NewColor(153, 138, 108, 245)
	if closed {
		sill = rl.NewColor(46, 37, 39, 220)
		trim = rl.NewColor(169, 105, 70, 255)
	}
	base := gate.footprint(0, width, 0, tileSize)
	drawDungeonQuad(base[0], base[1], base[2], base[3], sill)
	shadow := gate.footprint(0, width, 0, 6)
	drawDungeonQuad(shadow[0], shadow[1], shadow[2], shadow[3], rl.NewColor(23, 21, 33, 75))
	rl.DrawLineEx(gate.point(0, 1), gate.point(width, 1), 1.6, trim)
	rl.DrawLineEx(gate.point(0, tileSize-1), gate.point(width, tileSize-1), 1, trim)
	for rivet := float32(6); rivet < width-3; rivet += 12 {
		rl.DrawCircleV(gate.point(rivet, tileSize-4), .85, trim)
	}
}

func (gate dungeonGateRun) drawJamb(along float32, masonry *dungeonMasonry) {
	pedestal := gate.footprint(along-4, along+4, -4, 8)
	shaft := gate.footprint(along-3, along+3, -2.5, 6.5)
	cap := gate.footprint(along-4.25, along+4.25, -4.5, 8.5)
	drawDungeonBox(pedestal, raiseDungeonFootprint(pedestal, 5), masonry.cap, masonry.side, masonry.front)
	drawDungeonBox(raiseDungeonFootprint(shaft, 5), raiseDungeonFootprint(shaft, 26),
		masonry.cap, masonry.side, masonry.front)
	for _, course := range [...]float32{11, 19} {
		band := raiseDungeonFootprint(shaft, course)
		rl.DrawLineEx(band[1], band[2], .8, masonry.mortar)
		rl.DrawLineEx(band[2], band[3], .8, masonry.mortar)
	}
	crown := raiseDungeonFootprint(cap, 30)
	drawDungeonBox(raiseDungeonFootprint(cap, 26), crown, masonry.capAccent, masonry.side, masonry.front)
	rl.DrawLineEx(crown[3], crown[2], 1, masonry.capHighlight)
}

func (gate dungeonGateRun) drawPortcullis(closed bool) {
	width := gate.width()
	iron := rl.NewColor(47, 42, 48, 255)
	ironLight := rl.NewColor(113, 109, 112, 255)
	brass := rl.NewColor(210, 165, 104, 255)
	sides := rl.NewColor(65, 53, 49, 255)
	if !closed {
		arm := min(7, width*.22)
		for _, end := range [...][2]float32{{-2, arm}, {width - arm, width + 2}} {
			fitting := gate.footprint(end[0], end[1], -.8, 5)
			top := raiseDungeonFootprint(fitting, 29)
			drawDungeonBox(raiseDungeonFootprint(fitting, 24), top, ironLight, iron, sides)
			rl.DrawLineEx(top[3], top[2], 1.15, brass)
		}
		return
	}
	left, right := gate.point(0, 1), gate.point(width, 1)
	drawDungeonQuad(left, right, raiseDungeonPoint(right, 26), raiseDungeonPoint(left, 26),
		rl.NewColor(35, 29, 34, 160))
	barCount := max(1, int(width/5))
	for i := range barCount {
		along := (float32(i) + .5) * width / float32(barCount)
		bar := gate.footprint(along-1.05, along+1.05, .2, 2.6)
		drawDungeonBox(raiseDungeonFootprint(bar, 2), raiseDungeonFootprint(bar, 25), ironLight, iron, ironLight)
		tip := gate.point(along, 1.4)
		rl.DrawLineEx(raiseDungeonPoint(tip, 2), raiseDungeonPoint(tip, .4), 1.45, ironLight)
	}
	rail := gate.footprint(-1, width+1, 0, 3.9)
	for _, height := range [...]float32{6, 14} {
		top := raiseDungeonFootprint(rail, height+2.7)
		drawDungeonBox(raiseDungeonFootprint(rail, height), top, ironLight, iron, sides)
		rl.DrawLineEx(top[3], top[2], .7, brass)
	}
	track := gate.footprint(-2, width+2, -.8, 5)
	trackTop := raiseDungeonFootprint(track, 29)
	drawDungeonBox(raiseDungeonFootprint(track, 24), trackTop, ironLight, iron, sides)
	rl.DrawLineEx(trackTop[3], trackTop[2], 1.35, brass)
}
