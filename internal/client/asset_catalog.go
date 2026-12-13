package client

import (
	"game/internal/protocol"

	"github.com/PAW122/Go-game/engine/sprite"
	rl "github.com/gen2brain/raylib-go/raylib"
)

func combatItemClips() []sprite.Clip {
	var clips []sprite.Clip
	for _, item := range protocol.DungeonLoadout() {
		index, name := combatItemArt(item)
		if index >= 0 {
			clips = append(clips, sprite.Clip{Name: name, Frames: []sprite.Frame{combatItemAtlasFrame(index)}})
		}
	}
	return clips
}

func combatItemAtlasFrame(index int) sprite.Frame {
	return sprite.Frame{
		Source: rl.NewRectangle(float32(index*combatIconSize), 0, combatIconSize, combatIconSize),
		Pivot:  combatItemGrips[index],
	}
}

func mapTileAtlasFrame(index, columns, size int32) sprite.Frame {
	source := rl.NewRectangle(float32(index%columns*size), float32(index/columns*size), float32(size), float32(size))
	return sprite.Frame{Source: source}
}

func mapTileClip(texture rl.Texture2D, size int32) sprite.Clip {
	columns, rows := texture.Width/size, texture.Height/size
	frames := make([]sprite.Frame, columns*rows)
	for index := range frames {
		frames[index] = mapTileAtlasFrame(int32(index), columns, size)
	}
	return sprite.Clip{Name: "Tile grid", Frames: frames}
}

func enemyAtlasFrame(kind string, index int) sprite.Frame {
	width, height := protocol.EnemySpriteDimensions(kind)
	return sprite.Frame{
		Source: rl.NewRectangle(float32(index*width), 0, float32(width), float32(height)),
		Pivot:  rl.NewVector2(float32(width)/2, float32(height)),
	}
}

var slimeIdleClip = sprite.Clip{
	Name: "Idle", FrameMillis: 166,
	Frames: []sprite.Frame{
		enemyAtlasFrame(protocol.EnemySlime, 0), enemyAtlasFrame(protocol.EnemySlime, 1),
		enemyAtlasFrame(protocol.EnemySlime, 2), enemyAtlasFrame(protocol.EnemySlime, 1),
	},
}

var portalIdleClip = sprite.Clip{
	Name: "Portal loop", FrameMillis: 111,
	Frames: []sprite.Frame{
		{Source: rl.NewRectangle(256, 144, 16, 16)}, {Source: rl.NewRectangle(272, 144, 16, 16)},
		{Source: rl.NewRectangle(288, 144, 16, 16)}, {Source: rl.NewRectangle(304, 144, 16, 16)},
	},
}
