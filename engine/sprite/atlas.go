// Package sprite describes sprite sheets and draws their frames through Raylib.
package sprite

import (
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Atlas struct {
	Name    string
	Path    string
	Texture rl.Texture2D
}

// Frame describes part of an atlas. Pivot and Grip are relative to the source rectangle.
type Frame struct {
	Source  rl.Rectangle
	Pivot   rl.Vector2
	Grip    rl.Vector2
	HasGrip bool
}

type Clip struct {
	Name        string
	Frames      []Frame
	FrameMillis int64
}

// FrameAt returns the looping frame at elapsed time. A nonpositive frame period
// holds the first frame; an empty clip has no frame to draw.
func (clip Clip) FrameAt(elapsed time.Duration) (Frame, bool) {
	index, ok := clip.FrameIndexAt(elapsed)
	if !ok {
		return Frame{}, false
	}
	return clip.Frames[index], true
}

// FrameIndexAt returns the looping frame index at elapsed time. Empty clips
// return false, and nonpositive frame periods hold the first frame.
func (clip Clip) FrameIndexAt(elapsed time.Duration) (int, bool) {
	if len(clip.Frames) == 0 {
		return 0, false
	}
	return int(clip.frameSteps(elapsed) % int64(len(clip.Frames))), true
}

func (clip Clip) frameSteps(elapsed time.Duration) int64 {
	if elapsed <= 0 || clip.FrameMillis <= 0 {
		return 0
	}
	return elapsed.Milliseconds() / clip.FrameMillis
}

type Sprite struct {
	Name  string
	Atlas Atlas
	Clips []Clip
}
