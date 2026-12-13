package client

import (
	"slices"
	"time"

	"github.com/PAW122/Go-game/engine/sprite"
	rl "github.com/gen2brain/raylib-go/raylib"
)

var playerSpriteFrames = func() [4][4]sprite.Frame {
	// These points follow the visible glove in every 48×48 atlas cell.
	grips := [4][4]rl.Vector2{
		{{X: 19.5, Y: 28}, {X: 20.5, Y: 28}, {X: 19.5, Y: 27.5}, {X: 19.5, Y: 29}},
		{{X: 28.5, Y: 28}, {X: 27.5, Y: 28}, {X: 28.5, Y: 27.5}, {X: 28.5, Y: 29}},
		{{X: 26.5, Y: 28}, {X: 26.5, Y: 27}, {X: 26.5, Y: 28}, {X: 23.5, Y: 28}},
		{{X: 21.5, Y: 28}, {X: 21.5, Y: 27}, {X: 21.5, Y: 28}, {X: 24.5, Y: 28}},
	}
	var frames [4][4]sprite.Frame
	for direction := range frames {
		for frame := range frames[direction] {
			frames[direction][frame] = sprite.Frame{
				Source: rl.NewRectangle(float32(frame*frameSize), float32(direction*frameSize), frameSize, frameSize),
				Pivot:  rl.NewVector2(frameSize/2, 32), Grip: grips[direction][frame], HasGrip: true,
			}
		}
	}
	return frames
}()

var playerAnimationClips = func() [4][2]sprite.Clip {
	directions := [...]string{"down", "up", "left", "right"}
	var clips [4][2]sprite.Clip
	for direction, name := range directions {
		frames := playerSpriteFrames[direction][:]
		clips[direction] = [2]sprite.Clip{
			{Name: "Idle / " + name, Frames: frames[:2], FrameMillis: 750},
			{Name: "Walk / " + name, Frames: frames, FrameMillis: 133},
		}
	}
	return clips
}()

func playerAnimationFrame(direction int, moving bool, at, started int64) int {
	direction = min(max(direction, 0), len(playerAnimationClips)-1)
	clip := playerAnimationClips[direction][0]
	if moving {
		clip = playerAnimationClips[direction][1]
	}
	elapsed := time.Duration(max(0, at-started)) * time.Millisecond
	index, _ := clip.FrameIndexAt(elapsed)
	return index
}

func playerSpriteFrame(direction, frame int) sprite.Frame {
	direction = min(max(direction, 0), len(playerSpriteFrames)-1)
	frame = min(max(frame, 0), len(playerSpriteFrames[direction])-1)
	return playerSpriteFrames[direction][frame]
}

func playerSpriteClips() []sprite.Clip {
	clips := make([]sprite.Clip, 0, len(playerAnimationClips)*2)
	for _, direction := range playerAnimationClips {
		for _, clip := range direction {
			clip.Frames = slices.Clone(clip.Frames)
			clips = append(clips, clip)
		}
	}
	return clips
}
