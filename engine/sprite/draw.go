package sprite

import rl "github.com/gen2brain/raylib-go/raylib"

// Draw places the frame's pivot at destination.X and destination.Y.
func (frame Frame) Draw(texture rl.Texture2D, destination rl.Rectangle, rotation float32, tint rl.Color) {
	rl.DrawTexturePro(texture, frame.Source, destination, frame.scalePoint(frame.Pivot, destination), rotation, tint)
}

// PointToDestination uses the same scale, pivot and rotation as Draw.
func (frame Frame) PointToDestination(point rl.Vector2, destination rl.Rectangle, rotation float32) rl.Vector2 {
	local := frame.scalePoint(rl.Vector2Subtract(point, frame.Pivot), destination)
	return rl.Vector2Add(rl.NewVector2(destination.X, destination.Y), rl.Vector2Rotate(local, rotation*rl.Deg2rad))
}

func (frame Frame) scalePoint(point rl.Vector2, destination rl.Rectangle) rl.Vector2 {
	return rl.NewVector2(point.X*destination.Width/frame.Source.Width, point.Y*destination.Height/frame.Source.Height)
}
