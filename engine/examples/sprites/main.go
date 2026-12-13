// The sprite example creates its own atlas and previews it with the engine inspector.
package main

import (
	"errors"
	"log"
	"runtime"
	"time"

	"github.com/PAW122/Go-game/engine/inspector"
	"github.com/PAW122/Go-game/engine/loop"
	"github.com/PAW122/Go-game/engine/sprite"
	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	cellSize   = 16
	frameCount = 4
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	rl.InitWindow(960, 600, "Engine Sprite Demo")
	if !rl.IsWindowReady() {
		return errors.New("could not open the sprite demo window")
	}
	defer rl.CloseWindow()
	rl.SetExitKey(0)

	drone := makeDroneSprite()
	if !rl.IsTextureReady(drone.Atlas.Texture) {
		return errors.New("could not create the sprite demo atlas")
	}
	defer rl.UnloadTexture(drone.Atlas.Texture)
	rl.SetTextureFilter(drone.Atlas.Texture, rl.FilterPoint)

	assets := []sprite.Sprite{drone}
	var browser inspector.Inspector
	loop.Run(loop.DefaultFPS, func(_ loop.Frame) bool {
		closePressed := rl.IsKeyPressed(rl.KeyEscape)
		inspectPressed := rl.IsKeyPressed(rl.KeyF8)
		if browser.IsOpen() {
			if closePressed || inspectPressed {
				browser.Close()
			}
		} else if closePressed {
			return false
		} else if inspectPressed {
			browser.Open()
		}
		return true
	}, func(frame loop.Frame) {
		rl.ClearBackground(rl.NewColor(16, 23, 32, 255))
		if browser.IsOpen() {
			browser.Draw(assets, frame.Now, "F8/Esc  Close")
		} else {
			drawDrone(drone, frame.Elapsed)
		}
	})
	return nil
}

func drawDrone(drone sprite.Sprite, elapsed time.Duration) {
	frame, ok := drone.Clips[0].FrameAt(elapsed)
	if !ok {
		return
	}
	center := rl.GetScreenWidth() / 2
	ground := int32(365)
	rl.DrawText(drone.Name, int32(center)-rl.MeasureText(drone.Name, 34)/2, 67, 34, rl.RayWhite)
	rl.DrawLine(112, ground+8, int32(rl.GetScreenWidth())-112, ground+8, rl.NewColor(44, 63, 81, 255))
	rl.DrawEllipse(int32(center), ground, 63, 13, rl.NewColor(11, 16, 24, 255))
	frame.Draw(drone.Atlas.Texture, rl.NewRectangle(float32(center), float32(ground), 192, 192), 0, rl.White)
	const keys = "F8  Inspect atlas     Esc  Exit"
	rl.DrawText(keys, int32(center)-rl.MeasureText(keys, 19)/2, 522, 19, rl.NewColor(159, 177, 194, 255))
}

func makeDroneSprite() sprite.Sprite {
	atlas := rl.GenImageColor(cellSize*frameCount, cellSize, rl.Blank)
	defer rl.UnloadImage(atlas)

	outline := rl.NewColor(27, 49, 72, 255)
	body := rl.NewColor(81, 167, 193, 255)
	lid := rl.NewColor(160, 226, 218, 255)
	visor := rl.NewColor(22, 38, 58, 255)
	frames := make([]sprite.Frame, 0, frameCount)
	for index, lift := range []int32{0, 1, 2, 1} {
		x := int32(index * cellSize)
		y := int32(4) - lift
		pixelRect := func(left, top, width, height int32, color rl.Color) {
			rl.ImageDrawRectangle(atlas, x+left, y+top, width, height, color)
		}
		pixelRect(7, -1, 2, 2, lid)
		pixelRect(4, 1, 8, 1, outline)
		pixelRect(2, 2, 12, 6, outline)
		pixelRect(4, 8, 8, 1, outline)
		pixelRect(3, 3, 10, 4, body)
		pixelRect(4, 2, 8, 1, lid)
		pixelRect(5, 4, 6, 2, visor)
		pixelRect(int32(6+index), 4, 1, 2, lid)
		pixelRect(12, 5, 2, 2, rl.NewColor(255, 195, 106, 255))
		pixelRect(6, 9, 4, 1, body)
		frames = append(frames, sprite.Frame{
			Source:  rl.NewRectangle(float32(x), 0, cellSize, cellSize),
			Pivot:   rl.NewVector2(8, 15),
			Grip:    rl.NewVector2(13, float32(y)+6),
			HasGrip: true,
		})
	}

	return sprite.Sprite{
		Name:  "Lumen Drone",
		Atlas: sprite.Atlas{Name: "Lumen Drone", Texture: rl.LoadTextureFromImage(atlas)},
		Clips: []sprite.Clip{{Name: "Hover", Frames: frames, FrameMillis: 135}},
	}
}
