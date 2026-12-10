package ui

import rl "github.com/gen2brain/raylib-go/raylib"

const (
	bookScale       = 2
	bookSpreadWidth = 517
	bookWidth       = bookSpreadWidth + 25
	bookHeight      = 320
)

var blankBookOrigin = rl.Vector2{X: 96, Y: 144}

func drawBook(texture rl.Texture2D, origin rl.Vector2, width float32) rl.Rectangle {
	source := rl.NewRectangle(origin.X, origin.Y, width, bookHeight)
	book := rl.NewRectangle(
		(float32(rl.GetScreenWidth())-width*bookScale)/2,
		(float32(rl.GetScreenHeight())-bookHeight*bookScale)/2,
		width*bookScale, bookHeight*bookScale,
	)
	rl.DrawTexturePro(texture, source, book, rl.Vector2{}, 0, rl.White)
	return book
}
