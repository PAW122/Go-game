package client

import (
	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type minimapMode uint8

const (
	minimapNormal minimapMode = iota
	minimapTranslucent
	minimapHidden
	minimapModeCount
)

func (g *game) drawDungeonMinimap() int32 {
	floor := g.dungeonFloor
	if floor == nil || g.dungeonMapMode == minimapHidden {
		return 0
	}

	translucent := g.dungeonMapMode == minimapTranslucent
	tint := func(color rl.Color) rl.Color {
		if translucent {
			color.A /= 2
		}
		return color
	}
	const margin, padding, viewport = 16, 8, 192
	const panelSize = viewport + 2*padding
	if !translucent {
		rl.DrawRectangle(margin+3, margin+4, panelSize, panelSize, rl.NewColor(0, 0, 0, 90))
		rl.DrawRectangle(margin, margin, panelSize, panelSize, rl.NewColor(34, 33, 42, 245))
	}
	rl.DrawRectangleLines(margin, margin, panelSize, panelSize, tint(rl.NewColor(101, 96, 116, 225)))
	backdrop := rl.NewColor(15, 16, 23, 255)
	if translucent {
		backdrop.A = 105
	}
	rl.DrawRectangle(margin+padding, margin+padding, viewport, viewport, backdrop)

	scale := float32(viewport) / float32(max(floor.Width, floor.Height))
	left := margin + padding + (viewport-float32(floor.Width)*scale)/2
	top := margin + padding + (viewport-float32(floor.Height)*scale)/2
	stone := rl.NewColor(131, 123, 151, 255)
	if floor.Layout == protocol.DungeonLayoutCastle {
		stone = rl.NewColor(126, 146, 130, 255)
	}
	if translucent {
		// The stone sits over the translucent backdrop.
		stone.A = 48
	}
	for _, run := range g.dungeonMap.visibleRuns {
		rl.DrawRectangleRec(rl.NewRectangle(
			left+float32(run.start)*scale, top+float32(run.row)*scale,
			float32(run.end-run.start)*scale, scale,
		), stone)
	}
	for _, obstacle := range floor.Obstacles {
		if !g.dungeonMap.discovered(obstacle.Tile) {
			continue
		}
		ink := rl.NewColor(203, 151, 100, 255)
		if obstacle.Kind == protocol.ObstacleWater {
			ink = rl.NewColor(85, 173, 194, 255)
		}
		point := rl.NewRectangle(left+float32(obstacle.Tile.Column)*scale, top+float32(obstacle.Tile.Row)*scale, scale, scale)
		rl.DrawRectangleRec(point, tint(ink))
	}

	outline := tint(rl.NewColor(13, 16, 24, 255))
	if g.dungeonMap.discovered(floor.Exit) {
		exit := rl.NewVector2(left+(float32(floor.Exit.Column)+0.5)*scale, top+(float32(floor.Exit.Row)+0.5)*scale)
		rl.DrawPoly(exit, 4, 6, 0, outline)
		rl.DrawPoly(exit, 4, 4, 0, tint(rl.NewColor(245, 194, 109, 255)))
	}
	for _, feature := range floor.Features {
		if !g.dungeonMap.discovered(feature.Tile) ||
			(feature.Kind == protocol.FeatureChest && g.onlineState.Combat != nil && g.onlineState.Combat.ChestOpened) {
			continue
		}
		center := rl.NewVector2(left+(float32(feature.Tile.Column)+0.5)*scale, top+(float32(feature.Tile.Row)+0.5)*scale)
		ink := rl.NewColor(222, 146, 83, 255)
		if feature.Kind == protocol.FeatureShop {
			ink = rl.NewColor(127, 219, 180, 255)
		}
		rl.DrawRectangleRec(rl.NewRectangle(center.X-3, center.Y-3, 6, 6), outline)
		rl.DrawRectangleRec(rl.NewRectangle(center.X-2, center.Y-2, 4, 4), tint(ink))
	}
	player := rl.NewVector2(left+g.playerDest.X*scale/tileSize, top+g.playerDest.Y*scale/tileSize)
	rl.DrawCircleV(player, 4, outline)
	rl.DrawCircleV(player, 2.5, tint(rl.NewColor(196, 243, 238, 255)))

	return margin + panelSize
}
