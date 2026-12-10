package ui

import (
	"strconv"

	"game/internal/assetsmanager"
	"game/internal/types"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	itemsPage       = 2
	multiplayerPage = 6
)

var bookOrigins = [...]rl.Vector2{
	blankBookOrigin,
	{X: 735, Y: 144},
	{X: 1376, Y: 144},
	{X: 2016, Y: 144},
	{X: 96, Y: 592},
	{X: 736, Y: 592},
}

type Inventory struct {
	page int
}

func DrawHealth(assets *assetsmanager.AssetsManager, stats types.PlayerObj, cam rl.Camera2D) {
	heart, err := assets.GetAssetObj("Heart_Asset_Obj")
	if err != nil {
		return
	}
	x, y := int32(cam.Target.X), int32(cam.Target.Y)
	rl.DrawText(strconv.Itoa(int(stats.Hp)), x+20, y, 10, rl.White)
	heart.DrawTextureFromData_Idle(rl.NewRectangle(float32(x+30), float32(y), 14, 10))
}

func (inventory *Inventory) MultiplayerActive() bool {
	return inventory.page == multiplayerPage
}

func (inventory *Inventory) Draw(texture rl.Texture2D, buttons *types.ButtonList, settings *types.Settings, multiplayer *MultiplayerMenu) {
	origin := blankBookOrigin
	if !inventory.MultiplayerActive() {
		origin = bookOrigins[inventory.page]
	}
	book := drawBook(texture, origin, bookWidth)

	for page := 1; page < len(bookOrigins); page++ {
		nextPage := page
		width := float32(19)
		if inventory.page == page {
			width += 5
		}
		*buttons = append(*buttons, types.Button{
			Rect: rl.NewRectangle(
				book.X+book.Width-25*bookScale,
				book.Y+float32(31+27*(page-1))*bookScale,
				width*bookScale, 18*bookScale,
			),
			Action: func() {
				inventory.page = nextPage
				multiplayer.Blur()
			},
		})
	}

	*buttons = append(*buttons, types.Button{
		Rect:   drawMultiplayerTab(texture, book, inventory.MultiplayerActive()),
		Action: func() { inventory.page = multiplayerPage },
	})

	switch inventory.page {
	case multiplayerPage:
		multiplayer.draw(book, buttons)
	case itemsPage:
		drawItemsPage(texture, book, buttons, settings)
	}
}
