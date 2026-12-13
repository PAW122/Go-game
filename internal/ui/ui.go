package ui

import (
	"game/internal/types"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	itemsPage        = 2
	multiplayerPage  = 6
	encyclopediaPage = 7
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
	page         int
	encyclopedia encyclopediaBrowser
}

func (inventory *Inventory) MultiplayerActive() bool {
	return inventory.page == multiplayerPage
}

func (inventory *Inventory) EncyclopediaActive() bool {
	return inventory.page == encyclopediaPage
}

func (inventory *Inventory) Draw(texture rl.Texture2D, buttons *types.ButtonList, settings *types.Settings, multiplayer *MultiplayerMenu, view EncyclopediaView) {
	origin := blankBookOrigin
	if inventory.page < len(bookOrigins) {
		origin = bookOrigins[inventory.page]
	}
	if inventory.EncyclopediaActive() {
		rl.DrawRectangle(0, 0, int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight()), pauseShade)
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
	case encyclopediaPage:
		inventory.encyclopedia.draw(book, buttons, view)
	}
	*buttons = append(*buttons, types.Button{
		Rect: drawEncyclopediaTab(book, inventory.EncyclopediaActive()),
		Action: func() {
			inventory.page = encyclopediaPage
			multiplayer.Blur()
		},
	})
}
