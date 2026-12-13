// Package loop runs a Raylib update and draw cycle for an initialized window.
package loop

import (
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const DefaultFPS = 60

// Frame carries the same timing values to an iteration's update and draw callbacks.
type Frame struct {
	Now     time.Time
	Delta   time.Duration // Duration of the previous Raylib frame; initially zero on a new window.
	Elapsed time.Duration // Monotonic time since Run began.
}

// Run calls update and draw on the caller's Raylib thread until the window closes
// or update returns false. The caller owns the window and both callbacks. Draw
// runs between Raylib's BeginDrawing and EndDrawing. A nonpositive targetFPS
// uses DefaultFPS.
func Run(targetFPS int32, update func(Frame) bool, draw func(Frame)) {
	if targetFPS <= 0 {
		targetFPS = DefaultFPS
	}
	rl.SetTargetFPS(targetFPS)
	started := time.Now()
	for !rl.WindowShouldClose() {
		now := time.Now()
		frame := Frame{
			Now:     now,
			Delta:   time.Duration(float64(rl.GetFrameTime()) * float64(time.Second)),
			Elapsed: now.Sub(started),
		}
		if !update(frame) {
			return
		}
		rl.BeginDrawing()
		draw(frame)
		rl.EndDrawing()
	}
}
